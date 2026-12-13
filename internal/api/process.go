package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/authorization"
	"altinn.studio/app-lib-go/internal/expr"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/internal/platform/register"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/workflowengine"
	"altinn.studio/app-lib-go/internal/process"
	"altinn.studio/app-lib-go/internal/workflow"
	"altinn.studio/app-lib-go/validation"
)

const (
	// defaultWaitTimeout is how long process/next waits for its chain (WorkflowEngineService.cs:23).
	defaultWaitTimeout = 100 * time.Second
	// maxProcessNextBody bounds the body of process/next: {"action":..., "actionOnBehalfOf":...}.
	maxProcessNextBody = 64 << 10
	// callbackPattern is the route of the workflow engine's callbacks (WorkflowEngineCallbackController).
	callbackPattern = "POST /{org}/{app}/instances/{partyId}/{instanceGuid}/workflow-engine-callbacks/{commandKey}"
)

func (s *Server) processRoutes(mux router, p string) {
	mux.HandleFunc("PUT "+p+"/instances/{partyId}/{instanceGuid}/process/next", s.handleProcessNext)
	mux.HandleFunc("POST "+p+"/instances/{partyId}/{instanceGuid}/process/resume", s.handleProcessResume)
	mux.HandleFunc("GET "+p+"/instances/{partyId}/{instanceGuid}/process", s.handleGetProcess)
	mux.HandleFunc("GET "+p+"/instances/{partyId}/{instanceGuid}/process/history", s.handleProcessHistory)
	mux.HandleFunc(callbackPattern, s.handleCallback)
}

// NewProcessModel checks process.bpmn (design/process.md 5.2) and returns the model to navigate. A pdf task whose
// ui/{task}/Settings.json names a pdfLayoutName without that layout is reported here, as .NET does
// (PdfServiceTask.GetUnrenderableConfigurationReason).
func NewProcessModel(files *appfiles.Files) (*process.Model, error) {
	var findings []error
	pdfLayout := func(taskID string) bool {
		name := pdfLayoutName(files, taskID)
		if name == "" {
			return false
		}
		if !slices.ContainsFunc(files.LayoutPages(taskID), func(p appfiles.LayoutPage) bool { return p.Name == name }) {
			findings = append(findings, fmt.Errorf("PDF service task '%s' sets pdfLayoutName '%s' in 'ui/%s/Settings.json', but there is no layout 'ui/%s/layouts/%s.json'",
				taskID, name, taskID, taskID, name))
		}
		return true
	}
	m, err := process.NewModel(files.Process(), nil, pdfLayout, func(id string) bool { return files.DataType(id) != nil })
	if err != nil {
		findings = append([]error{err}, findings...)
	}
	if len(findings) > 0 {
		return nil, errors.Join(findings...)
	}
	return m, nil
}

// pdfLayoutName is pages.pdfLayoutName of ui/{folder}/Settings.json, "" when unset.
func pdfLayoutName(files *appfiles.Files, folder string) string {
	var settings struct {
		Pages struct {
			PDFLayoutName string `json:"pdfLayoutName"`
		} `json:"pages"`
	}
	if raw := files.FolderSettings(folder); raw != nil {
		_ = json.Unmarshal(raw, &settings)
	}
	return strings.TrimSpace(settings.Pages.PDFLayoutName)
}

// member is one extension member of a process problem, written in the order given.
type member struct {
	key   string
	value any
}

// writeProcessProblem writes the ProblemDetails the process controllers build themselves (ProcessController
// GetResultForError, WorkflowEngineCallbackController NonRetryableProblem): no type, no title when empty, the
// extensions in insertion order.
func writeProcessProblem(w http.ResponseWriter, status int, title, detail string, ext ...member) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	add := func(k string, v any) {
		b, err := json.Marshal(v)
		if err != nil {
			b = []byte("null")
		}
		if buf.Len() > 1 {
			buf.WriteByte(',')
		}
		kb, _ := json.Marshal(k)
		buf.Write(kb)
		buf.WriteByte(':')
		buf.Write(b)
	}
	if title != "" {
		add("title", title)
	}
	add("status", status)
	if detail != "" {
		add("detail", detail)
	}
	for _, m := range ext {
		add(m.key, m.value)
	}
	buf.WriteByte('}')
	writeBytes(w, status, "application/problem+json; charset=utf-8", buf.Bytes())
}

// processConflict is the 409 of a process request that ProcessEngine refuses (ProcessErrorType.Conflict).
func processConflict(w http.ResponseWriter, title, detail string, issues []validation.Issue, ext ...member) {
	writeProcessProblem(w, http.StatusConflict, title, detail, append([]member{{"validationIssues", issues}}, ext...)...)
}

// processReady answers 501 when a client the process needs is missing. The PDP is one of them: without it the
// action check of process/next and process/resume would permit everything, and the transition's writes are made
// with the service owner's token, so Storage would not check the user's action either (review PA-2).
func (s *Server) processReady(w http.ResponseWriter) bool {
	switch {
	case s.storage == nil:
		s.unavailable(w, "storage")
	case s.process == nil:
		s.notConfigured(w, "process definition")
	case s.engine == nil || s.codes == nil || s.orgToken == nil:
		s.notConfigured(w, "workflow engine")
	case s.authz == nil:
		s.notConfigured(w, "authorization (PDP)")
	default:
		return true
	}
	return false
}

// currentTask is TryGetCurrentTaskIdAndAltinnTaskType: the 409s of an instance that has no task to move from.
func currentTask(w http.ResponseWriter, in *instance.Instance) (taskID, taskType string, ok bool) {
	p := in.Process
	detail := ""
	switch {
	case p == nil:
		detail = "The instance is missing process information."
	case p.Ended != nil:
		detail = "Process is ended."
	case p.CurrentTask == nil || p.CurrentTask.ElementID == "":
		detail = "Process is not started. Use start!"
	case p.CurrentTask.AltinnTaskType == "":
		detail = "Instance does not have current altinn task type information!"
	default:
		return p.CurrentTask.ElementID, p.CurrentTask.AltinnTaskType, true
	}
	processConflict(w, "", detail, nil)
	return "", "", false
}

type processNextBody struct {
	Action *string `json:"action"`
	// ActionOnBehalfOf is accepted and ignored: no user action handler uses it here.
	ActionOnBehalfOf json.RawMessage `json:"actionOnBehalfOf"`
}

// handleProcessNext is ProcessController.NextElement with ProcessEngine.ProcessNext (design/process.md 1.3): read the
// instance with its versions, check the task and the action, refuse while the process is being moved, validate,
// evaluate the gateways as the service owner, enqueue the acquire workflow and wait until the chain has settled.
func (s *Server) handleProcessNext(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok || !s.processReady(w) {
		return
	}
	q := r.URL.Query()
	returnInstance, ok := boolQuery(w, q.Get("returnInstance"), "returnInstance")
	if !ok {
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxProcessNextBody))
	if err != nil {
		badRequest(w, "processNext", "The request body could not be read.")
		return
	}
	var body processNextBody
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &body); err != nil {
			badRequest(w, "processNext", "The request body is not valid JSON.")
			return
		}
	}
	action := ""
	if body.Action != nil {
		action = *body.Action
	}
	language := q.Get("language")
	if language == "" {
		language = q.Get("lang")
	}
	if language != "" && !validLanguage(language) {
		// The language rides in the callback token's actor, so it is bounded here (review PA-1).
		badRequest(w, "language", "The language must be a language code of 2 to 16 letters and hyphens, such as nb or nb-NO.")
		return
	}

	ref, versions, ok := s.loadInstanceVersioned(w, r)
	if !ok {
		return
	}
	in := ref.Inst
	ctx := r.Context()
	taskID, taskType, ok := currentTask(w, in)
	if !ok {
		return
	}
	allowed, err := s.authorizeProcessNext(ctx, p, in, taskID, taskType, action)
	if err != nil {
		s.processFailed(w, r, err, "Process next failed.")
		return
	}
	if !allowed {
		writeProcessProblem(w, http.StatusForbidden, "Unauthorized", fmt.Sprintf(
			"User is not authorized to perform process next. Task ID: %s. Task type: %s. Action: %s.", taskID, taskType, orNone(action)))
		return
	}
	if !s.processIdle(w, r, in) {
		return
	}
	rejectAllowed := action == process.ActionReject && s.process.RejectAllowed(taskID)
	if s.process.IsServiceTask(taskID) && !rejectAllowed {
		// .NET starts an idle service task again (the v8 path, CheckServiceTaskRestart); a Go instance is never
		// idle in a service task, since the task's workflow holds the processing status until it moves on.
		processConflict(w, "Service task restart is not supported.",
			"The instance is idle in service task "+taskID+"; this runtime does not start a service task again.", nil)
		return
	}
	if !rejectAllowed {
		work := DataWork{Instance: in, TaskID: taskID, Language: language, Docs: docSource{s}}
		work.Loader = s.newLoader(in, &work)
		pairs, err := s.runValidation(ctx, work, validationRequest{})
		if err != nil {
			s.validationFailed(w, r, in, err)
			return
		}
		issues := flatten(pairs)
		errs := 0
		for _, i := range issues {
			if i.Severity == validation.SeverityError {
				errs++
			}
		}
		if errs > 0 {
			processConflict(w, "Validation failed for task", fmt.Sprintf("%d validation errors found for task %s", errs, taskID), issues)
			return
		}
	}

	actor, err := s.actorOf(ctx, p, language)
	if err != nil {
		if errors.Is(err, workflow.ErrActorForbidden) {
			writeProcessProblem(w, http.StatusForbidden, "Unauthorized", err.Error())
			return
		}
		s.processFailed(w, r, err, "Process next failed.")
		return
	}

	// The action is authorized: from here the data is read as the service owner (ProcessEngine.cs:505-511).
	octx, err := s.ownerContext(ctx)
	if err != nil {
		s.processFailed(w, r, err, "Process next failed.")
		return
	}
	loader := &dataLoader{s: s, in: in, docs: map[string]*formdata.Document{}}
	target, err := s.process.Next(ctx, taskID, s.gatewayCondition(octx, in, taskID, action, loader.FormData, actor.Language))
	var t process.Transition
	if err == nil {
		t, err = process.Compute(in, target, action)
	}
	if err != nil {
		s.log.ErrorContext(ctx, "could not prepare the process transition", "instance", in.ID, "task", taskID, "action", action, "error", err)
		writeProcessProblem(w, http.StatusInternalServerError, "The process could not move on from the current task.",
			"Could not prepare the next process transition.")
		return
	}
	state, err := s.captureState(octx, in, versions, loader.FormData)
	if err != nil {
		s.processFailed(w, r, err, "Process next failed.")
		return
	}
	sealed, err := workflow.Seal(s.codes, state, s.now())
	if err != nil {
		s.processFailed(w, r, err, "Process next failed.")
		return
	}

	acquire := process.AcquireStep(t)
	anchor, err := s.enqueueWorkflow(ctx, in, actor, enqueueSpec{
		key:       process.AcquireIdempotencyKey(ref.GUID, int64(versions.Instance)),
		operation: process.AcquireOperationID,
		steps:     []process.Step{acquire},
		labels:    process.Labels(t, ref.GUID),
		state:     sealed,
	})
	if err != nil {
		if errors.Is(err, workflowengine.ErrIdempotencyConflict) {
			s.log.WarnContext(ctx, "the engine refused a second transition from the same instance version", "instance", in.ID)
			writeProcessProblem(w, http.StatusConflict, "Concurrent process transition attempt.",
				"Another process transition was submitted from the same instance version. Refresh the instance and try again.",
				member{"processNextState", "concurrentTransition"})
			return
		}
		s.processFailed(w, r, err, "Process next failed.")
		return
	}

	out, fresh, ok := s.waitAndRefetch(w, r, in, anchor, "Process next failed.")
	if !ok {
		return
	}
	if out.Failure != nil {
		if out.Failure.Kind == failureDependencyFailed {
			writeBlocked(w, processNextResumeRequired)
			return
		}
		s.writeWorkflowFailure(w, r, "Something went wrong while moving to the next task.", out, fresh)
		return
	}
	if !hasAdvanced(in.Process, fresh.Process) {
		processConflict(w, "The instance changed before the transition started.",
			"The instance changed after this request read it, so the process did not move on. Refresh the instance and try again.",
			nil, member{"processNextState", "instanceChanged"})
		return
	}
	s.writeProcessResult(w, r, p, ref, fresh, out.Parked, returnInstance)
}

// writeProcessResult answers a process change: the enriched instance with returnInstance, else the process state;
// 202 when the chain is parked (ProcessChangeResponse).
func (s *Server) writeProcessResult(w http.ResponseWriter, r *http.Request, p *auth.Principal, ref instanceRef, fresh *instance.Instance, parked, returnInstance bool) {
	ep, err := s.enrichedProcess(r.Context(), p, fresh, true)
	if err != nil {
		s.processFailed(w, r, err, "Process next failed.")
		return
	}
	status := http.StatusOK
	if parked {
		status = http.StatusAccepted
	}
	if !returnInstance {
		writeJSON(w, status, ep)
		return
	}
	var party *register.Party
	if s.register != nil {
		if party, err = s.register.GetPartyUnchecked(r.Context(), p.Token, ref.PartyID); err != nil {
			s.log.WarnContext(r.Context(), "owner party lookup failed", "party", ref.PartyID, "error", err)
			writeProblem(w, http.StatusBadGateway, "The instance owner could not be looked up.", nil)
			return
		}
	}
	writeJSON(w, status, instanceResponse(r, fresh, ep, party))
}

// hasAdvanced is ProcessEngine.HasAdvanced: the current task or its flow changed.
func hasAdvanced(old, cur *instance.ProcessState) bool {
	task := func(p *instance.ProcessState) (string, int) {
		if p == nil || p.CurrentTask == nil || p.CurrentTask.ElementID == "" {
			return "", 0
		}
		flow := 0
		if p.CurrentTask.Flow != nil {
			flow = *p.CurrentTask.Flow
		}
		return p.CurrentTask.ElementID, flow
	}
	oid, oflow := task(old)
	nid, nflow := task(cur)
	return oid != nid || oflow != nflow
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

// boolQuery reads a bool query parameter as ASP.NET binds it: empty is false, true/false in any case, else 400.
func boolQuery(w http.ResponseWriter, v, name string) (bool, bool) {
	if v == "" {
		return false, true
	}
	b, err := strconv.ParseBool(strings.ToLower(v))
	if err != nil || (strings.ToLower(v) != "true" && strings.ToLower(v) != "false") {
		writeValidationProblem(w, map[string][]string{name: {"The value '" + v + "' is not valid."}})
		return false, false
	}
	return b, true
}

// processFailed is ExceptionResponse of the process controllers: a 500 with the controller's title. What failed
// goes to the log only.
func (s *Server) processFailed(w http.ResponseWriter, r *http.Request, err error, title string) {
	if errors.Is(err, context.Canceled) {
		return
	}
	s.log.ErrorContext(r.Context(), title, "error", err)
	if st := httpx.StatusOf(err); st == http.StatusForbidden || st == http.StatusNotFound || st == http.StatusConflict {
		writeProblem(w, st, "", nil)
		return
	}
	writeProcessProblem(w, http.StatusInternalServerError, title, "An error occurred while handling the process request.")
}

// authorizeProcessNext is ProcessEngineAuthorizer.AuthorizeProcessNext with one change (design/process.md Q10): an
// action that is neither in the task type's set nor declared on the task (read and write count as declared on every
// task, as the task's actions list them) is refused before the PDP is asked. processReady has made sure there is
// an Authorizer.
func (s *Server) authorizeProcessNext(ctx context.Context, p *auth.Principal, in *instance.Instance, taskID, taskType, action string) (bool, error) {
	allowed := process.AllowedActions(taskType)
	if action != "" {
		if !slices.Contains(allowed, action) && !s.taskDeclares(taskID, action) {
			return false, nil
		}
		ok, err := s.permits(ctx, p, in, taskID, action)
		if err != nil || !ok {
			return false, err
		}
		if slices.Contains(allowed, action) || (action == process.ActionReject && s.process.RejectAllowed(taskID)) {
			return true, nil
		}
	}
	for _, a := range allowed {
		ok, err := s.permits(ctx, p, in, taskID, a)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

// taskDeclares reports whether the action is read, write or one of the task's BPMN actions.
func (s *Server) taskDeclares(taskID, action string) bool {
	if action == "read" || action == process.ActionWrite {
		return true
	}
	t, ok := s.process.Task(taskID)
	return ok && slices.ContainsFunc(t.Actions, func(a appfiles.Action) bool { return a.ID == action })
}

// permits asks the PDP whether the user may perform the action in the task. A PDP that cannot be reached denies,
// as in .NET.
func (s *Server) permits(ctx context.Context, p *auth.Principal, in *instance.Instance, taskID, action string) (bool, error) {
	if s.authz == nil {
		return false, errors.New("no PDP: the process action cannot be authorized")
	}
	party, _ := strconv.Atoi(in.InstanceOwner.PartyID)
	d, err := s.authz.Authorize(ctx, p, authorization.Request{Org: s.files.Org(), App: s.files.App(), Action: action,
		PartyID: party, InstanceGUID: in.GUID(), Task: taskID})
	if err != nil {
		if errors.Is(err, authorization.ErrPDPUnavailable) {
			s.log.WarnContext(ctx, "PDP unavailable, the action is denied", "action", action, "error", err)
			return false, nil
		}
		return false, err
	}
	return d.Authorized, nil
}

// The processNextState values and the blocked answers of CreateCurrentTaskWorkflowBlockedResult.
const (
	processNextRetrying       = "retrying"
	processNextResumeRequired = "resumeRequired"
)

func writeBlocked(w http.ResponseWriter, state string) {
	switch state {
	case processNextRetrying:
		processConflict(w, "Task is still being processed.",
			"The current task is still being processed by the workflow engine. Wait for automatic retries to finish before trying again.",
			nil, member{"processNextState", processNextRetrying})
	default:
		processConflict(w, "Task must be resumed before it can continue.",
			"The current task has a failed workflow that must be resumed before it can continue.",
			nil, member{"processNextState", processNextResumeRequired})
	}
}

// processIdle is the status gate of process/next (ProcessEngine.cs:420-430,1244-1269): an instance whose process is
// not idle is refused with what the engine says about it.
func (s *Server) processIdle(w http.ResponseWriter, r *http.Request, in *instance.Instance) bool {
	st := in.Process.Status
	if st == "" || st == instance.ProcessStatusIdle {
		return true
	}
	ws, err := s.resolveWorkflowStatus(r.Context(), in)
	if err != nil {
		s.processFailed(w, r, err, "Process next failed.")
		return false
	}
	switch ws.Status {
	case workflowProcessing:
		writeBlocked(w, processNextRetrying)
	case workflowFailed:
		writeBlocked(w, processNextResumeRequired)
	default:
		// The transition finished after the read, or nothing owns the instance: only the status is certain
		// (ProcessStatusProblemResult, the answer PATCH gives too).
		writeTitled(w, http.StatusConflict, "instance-processing", "Instance mutation blocked.",
			"The instance cannot be changed while its process status is '"+strings.ToLower(string(st))+"'.",
			map[string]any{"processStatus": string(st)})
	}
	return false
}

// validLanguage reports whether a requested language is a language code this runtime passes on: 2 to 16 ASCII
// letters and hyphens, starting with a letter (nb, en, nb-NO, zh-Hant). .NET takes any string.
func validLanguage(s string) bool {
	if len(s) < 2 || len(s) > 16 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if !letter && (c != '-' || i == 0) {
			return false
		}
	}
	return true
}

// actorOf is the actor of the request (ProcessNextRequestFactory.cs:631-667): the user with the national identity
// number and the language of the profile, or the service owner. language is the request's; for a user without one
// the profile's language is used, else nb.
func (s *Server) actorOf(ctx context.Context, p *auth.Principal, language string) (workflow.Actor, error) {
	a, err := workflow.ActorFrom(p, language)
	if err != nil || p.Kind != auth.KindUser || s.profile == nil {
		return a, err
	}
	prof, err := s.profile.GetUserProfile(ctx, p.Token, p.UserID)
	if err != nil {
		return a, fmt.Errorf("reading the profile of user %d: %w", p.UserID, err)
	}
	if prof != nil && prof.Party != nil && prof.Party.SSN != nil && *prof.Party.SSN != "" {
		ssn := *prof.Party.SSN
		a.NationalIdentityNumber = &ssn
	}
	if language == "" && prof != nil && prof.ProfileSettingPreference != nil && prof.ProfileSettingPreference.Language != nil &&
		*prof.ProfileSettingPreference.Language != "" {
		a.Language = *prof.ProfileSettingPreference.Language
	}
	return a, nil
}

// ownerContext is ctx with the service owner token for the Storage calls made on the app's own behalf.
func (s *Server) ownerContext(ctx context.Context) (context.Context, error) {
	tok, err := s.orgToken.Token(ctx)
	if err != nil {
		return nil, fmt.Errorf("service owner token: %w", err)
	}
	return storage.WithUserToken(ctx, tok), nil
}

// gatewayCondition evaluates a gateway's flow condition (design/process.md 5.3, ExpressionsExclusiveGateway): over
// the first element of the gateway's connectedDataTypeId, else of the defaultDataType of the task being left, with
// the action as ["gatewayAction"], no hidden data removed. Only a JSON true holds.
func (s *Server) gatewayCondition(ctx context.Context, in *instance.Instance, leaving, action string,
	docs func(ctx context.Context, id string) (*formdata.Document, error), language string) process.Condition {
	return func(_ context.Context, gw process.Gateway, cond expr.Expr) (bool, error) {
		dataType := gw.ConnectedDataTypeID
		if dataType == "" {
			dataType = s.files.DefaultDataType(leaving)
		}
		elementID := ""
		if dataType != "" {
			if els := in.DataElementsOfType(dataType); len(els) > 0 {
				elementID = els[0].ID
			}
		}
		data := &evalData{ctx: ctx, s: s, in: in, docs: docs, language: language, action: action}
		v, err := layout.NewState(nil, data).NewContext(nil, elementID).Evaluate(cond, nil)
		if err != nil {
			return false, err
		}
		b, ok := v.AsBool()
		return ok && b, nil
	}
}

// captureState is the callback state of the transition: the instance as read, its versions, and every form data
// element (data types with appLogic.classRef) as the model's JSON.
func (s *Server) captureState(ctx context.Context, in *instance.Instance, v storage.Versions,
	docs func(ctx context.Context, id string) (*formdata.Document, error)) (workflow.State, error) {
	st := workflow.State{Instance: in, InstanceVersion: v.Instance, ProcessStateVersion: v.ProcessState, FormData: []workflow.FormData{}}
	for _, el := range in.Data {
		dt := s.files.DataType(el.DataType)
		if dt == nil || !dt.IsFormData() {
			continue
		}
		doc, err := docs(ctx, el.ID)
		if err != nil {
			return workflow.State{}, err
		}
		st.FormData = append(st.FormData, workflow.FormData{ID: el.ID, DataType: el.DataType, Data: doc.Bytes()})
	}
	return st, nil
}

// enqueueSpec is one workflow to enqueue.
type enqueueSpec struct {
	key, operation string
	steps          []process.Step
	labels         map[string]string
	state          string
	dependsOn      []string
}

// enqueueWorkflow enqueues one workflow in the instance's collection (keyed by the instance guid) with a callback
// token minted for exactly its commands, and returns the workflow id.
func (s *Server) enqueueWorkflow(ctx context.Context, in *instance.Instance, actor workflow.Actor, sp enqueueSpec) (string, error) {
	partyID, guid, err := instance.SplitID(in.ID)
	if err != nil {
		return "", err
	}
	guid = strings.ToLower(guid)
	if len(sp.steps) == 0 {
		return "", errors.New("a workflow needs at least one step")
	}
	steps := make([]workflowengine.Step, len(sp.steps))
	for i, st := range sp.steps {
		var payload *string
		if st.Payload != nil {
			p := string(st.Payload)
			payload = &p
		}
		cmd := workflowengine.AppCommand(st.Key, payload)
		maxExec := st.MaxExecutionTime
		var retry json.RawMessage
		if s.stepOverride != nil {
			// Test-only (Deps.StepOverride): both are part of the engine's idempotency fingerprint.
			var d time.Duration
			if retry, d = s.stepOverride(guid, st.Key); d > 0 {
				maxExec = d
			}
		}
		if maxExec > 0 {
			ts := workflowengine.TimeSpan(maxExec)
			cmd.MaxExecutionTime = &ts
		}
		steps[i] = workflowengine.Step{OperationID: st.OperationID, Command: cmd, Labels: st.Labels(), RetryStrategy: retry}
	}
	state := sp.state
	req := workflowengine.EnqueueRequest{
		Labels:  sp.labels,
		Context: workflowengine.AppContext{Org: s.files.Org(), App: s.files.App(), InstanceOwnerPartyID: partyID, InstanceGUID: guid},
		Workflows: []workflowengine.Workflow{{OperationID: sp.operation, Steps: steps, State: &state,
			DependsOn: sp.dependsOn, DependsOnHeads: true}},
	}
	if req.Context.Actor, err = json.Marshal(actor); err != nil {
		return "", err
	}
	if req.Context.CallbackToken, err = workflow.MintToken(s.codes, guid, actor, req.CommandKeys(), s.now()); err != nil {
		return "", err
	}
	res, err := s.engine.Enqueue(ctx, s.files.Org(), s.files.App(), sp.key, guid, req)
	if err != nil {
		return "", err
	}
	if len(res.Workflows) != 1 || res.Workflows[0].DatabaseID == "" {
		return "", fmt.Errorf("the engine answered %d workflows for one", len(res.Workflows))
	}
	return res.Workflows[0].DatabaseID, nil
}

// handleProcessResume is ProcessController.ResumeCurrentTask with ProcessEngine.ResumeCurrentTask: resume the
// failed workflow of the current task and wait as process/next does (design/process.md 2.9 rule 8).
func (s *Server) handleProcessResume(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok || !s.processReady(w) {
		return
	}
	ref, ok := s.loadInstance(w, r)
	if !ok {
		return
	}
	in := ref.Inst
	ctx := r.Context()
	taskID, taskType, ok := currentTask(w, in)
	if !ok {
		return
	}
	allowed, err := s.authorizeProcessNext(ctx, p, in, taskID, taskType, "")
	if err != nil {
		s.processFailed(w, r, err, "Resume current task failed.")
		return
	}
	if !allowed {
		writeProcessProblem(w, http.StatusForbidden, "Unauthorized", fmt.Sprintf(
			"User is not authorized to resume the current task. Task ID: %s. Task type: %s.", taskID, taskType))
		return
	}
	ws, err := s.resolveWorkflowStatus(ctx, in)
	if err != nil {
		s.processFailed(w, r, err, "Resume current task failed.")
		return
	}
	if ws.Status == workflowProcessing {
		writeBlocked(w, processNextRetrying)
		return
	}
	target := ""
	if ws.Status == workflowFailed && ws.failure != nil {
		target = ws.failure.RetryTargetWorkflowID
		if target == "" {
			target = ws.failure.WorkflowID
		}
	}
	if target == "" {
		processConflict(w, "Task does not need to be resumed.", "The current task does not have a failed workflow that can be resumed.", nil)
		return
	}
	if err := s.engine.Resume(ctx, s.files.Org(), s.files.App(), target, true); err != nil {
		s.processFailed(w, r, err, "Resume current task failed.")
		return
	}
	out, fresh, ok := s.waitAndRefetch(w, r, in, target, "Resume current task failed.")
	if !ok {
		return
	}
	if out.Failure != nil {
		s.writeWorkflowFailure(w, r, "Something went wrong while resuming the current task.", out, fresh)
		return
	}
	s.writeProcessResult(w, r, p, ref, fresh, out.Parked, false)
}

// handleGetProcess is ProcessController.GetProcessState: the enriched process state.
func (s *Server) handleGetProcess(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
		return
	}
	if s.storage == nil {
		s.unavailable(w, "storage")
		return
	}
	ref, ok := s.loadInstance(w, r)
	if !ok {
		return
	}
	include := !strings.EqualFold(r.URL.Query().Get("includeWorkflowStatus"), "false")
	ep, err := s.enrichedProcess(r.Context(), p, ref.Inst, include)
	if err != nil {
		s.processFailed(w, r, err, "Failed to access process for "+ref.id())
		return
	}
	writeJSON(w, http.StatusOK, ep)
}

// handleProcessHistory is ProcessController.GetProcessHistory: Storage's answer, passed on.
func (s *Server) handleProcessHistory(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.needAuth(w, r); !ok {
		return
	}
	if s.storage == nil {
		s.unavailable(w, "storage")
		return
	}
	ref, ok := s.loadInstance(w, r)
	if !ok {
		return
	}
	h, err := s.storage.ProcessHistory(r.Context(), ref.id())
	if err != nil {
		s.storageError(w, r, fmt.Errorf("reading the process history of %s: %w", ref.id(), err), "process history of "+ref.id())
		return
	}
	writeBytes(w, http.StatusOK, "application/json; charset=utf-8", h)
}
