package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/guid"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/workflowengine"
	"altinn.studio/app-lib-go/internal/process"
	"altinn.studio/app-lib-go/internal/workflow"
)

// maxCallbackBody bounds a callback body: the sealed state (at most 32 MiB, workflow.Open) and a few fields.
const maxCallbackBody = 33 << 20

// commandContext is what a command runs with.
type commandContext struct {
	Payload    *string
	StepID     string
	WorkflowID string
	At         time.Time // executionReferenceTime: stable across retries, the time of everything saved
	Actor      workflow.Actor
	Work       *unitOfWork
}

// commandResult is the outcome of a command. Permanent answers 422 with the marker (the engine gives up),
// Retryable 500 (the engine retries). Continue asks for the next transition from the current task after the save.
type commandResult struct {
	Permanent error
	Retryable error
	Continue  bool
}

// command runs one command key. It only stages in the unit of work; the callback saves.
type command func(s *Server, ctx context.Context, c *commandContext) commandResult

// handleCallback is WorkflowEngineCallbackController.ExecuteCommand (design/process.md 2.5): one step of a workflow.
// It is reachable from the network and acts as the service owner, so before anything else it checks the route
// names this app and a well-formed instance, then the callback token (signed with an app code, for this instance,
// listing this command), then the sealed state (signed, for this instance). Every Storage call goes to the route's
// instance, which token and state both name. Neither the token nor the state is logged.
func (s *Server) handleCallback(w http.ResponseWriter, r *http.Request) {
	if s.storage == nil || s.process == nil || s.engine == nil || s.codes == nil || s.orgToken == nil {
		// Retried by the engine: the app may be in the middle of a deploy.
		writeEmptyStatus(w, http.StatusServiceUnavailable)
		return
	}
	partyID, err := strconv.Atoi(r.PathValue("partyId"))
	instanceGUID := strings.ToLower(r.PathValue("instanceGuid"))
	key := r.PathValue("commandKey")
	if err != nil || partyID <= 0 || !guid.Valid(instanceGUID) ||
		!strings.EqualFold(r.PathValue("org"), s.files.Org()) || !strings.EqualFold(r.PathValue("app"), s.files.App()) {
		writeEmptyStatus(w, http.StatusNotFound)
		return
	}
	ctx := r.Context()
	instanceID := strconv.Itoa(partyID) + "/" + instanceGUID
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	claims, err := workflow.ValidateToken(s.codes, strings.TrimSpace(token), instanceGUID, key, s.now())
	if err != nil {
		s.log.WarnContext(ctx, "workflow callback refused: token", "instance", instanceID, "command", key)
		writeEmptyStatus(w, http.StatusUnauthorized)
		return
	}

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCallbackBody))
	if err != nil {
		nonRetryable(w, http.StatusRequestEntityTooLarge, "Invalid Body", "The callback body could not be read or is too large.")
		return
	}
	var cb workflowengine.CallbackRequest
	if err := json.Unmarshal(raw, &cb); err != nil {
		nonRetryable(w, http.StatusBadRequest, "Invalid Body", "The callback body is not valid JSON.")
		return
	}
	switch {
	case cb.CommandKey != key:
		nonRetryable(w, http.StatusBadRequest, "Invalid Body", "The body's command key differs from the route's.")
		return
	case !guid.Valid(cb.StepID) || !guid.Valid(cb.WorkflowID) || cb.ExecutionReferenceTime.IsZero():
		nonRetryable(w, http.StatusBadRequest, "Invalid Body", "The callback has no valid stepId, workflowId or executionReferenceTime.")
		return
	case cb.State == nil:
		nonRetryable(w, http.StatusUnprocessableEntity, "Missing State", "State blob is missing from callback payload.")
		return
	}
	run, known := commands[key]
	if key != process.KeyAcquireProcessingStatus && !known {
		s.log.ErrorContext(ctx, "workflow app command not found", "instance", instanceID, "command", key)
		nonRetryable(w, http.StatusNotFound, "Command Not Found", "Workflow app command not found.")
		return
	}
	st, err := workflow.Open(s.codes, *cb.State, instanceID, s.now())
	if err == nil && !strings.EqualFold(st.Instance.AppID, s.files.Org()+"/"+s.files.App()) {
		err = errors.New("the state's instance belongs to another app")
	}
	if err != nil {
		s.log.ErrorContext(ctx, "workflow callback refused: state", "instance", instanceID, "command", key)
		nonRetryable(w, http.StatusUnprocessableEntity, "Invalid State", "Workflow callback state could not be restored for this instance.")
		return
	}
	octx, err := s.ownerContext(ctx)
	if err != nil {
		s.callbackFailed(w, r, key, instanceID, err)
		return
	}
	cc := &commandContext{Payload: cb.Payload, StepID: cb.StepID, WorkflowID: cb.WorkflowID, At: cb.ExecutionReferenceTime,
		Actor: claims.Actor}
	if key == process.KeyAcquireProcessingStatus {
		s.acquire(w, r, octx, cc, st, *cb.State)
		return
	}

	cc.Work = newUnitOfWork(s, st)
	res := s.runCommand(octx, run, cc)
	switch {
	case res.Permanent != nil:
		s.log.ErrorContext(ctx, "workflow command failed for good", "instance", instanceID, "command", key, "error", res.Permanent)
		nonRetryable(w, http.StatusUnprocessableEntity, "Command Failed", res.Permanent.Error())
		return
	case res.Retryable != nil:
		s.callbackFailed(w, r, key, instanceID, res.Retryable)
		return
	}
	next, saved, err := cc.Work.Save(octx, cb.StepID)
	if err != nil {
		s.callbackSaveFailed(w, r, key, instanceID, err)
		return
	}
	sealed := *cb.State
	if saved {
		if sealed, err = workflow.Seal(s.codes, next, s.now()); err != nil {
			s.callbackFailed(w, r, key, instanceID, err)
			return
		}
	}
	if res.Continue {
		if res := s.continueAfterServiceTask(octx, cc, next, sealed); res.Permanent != nil || res.Retryable != nil {
			if res.Permanent != nil {
				s.log.ErrorContext(ctx, "the transition after the service task cannot be made", "instance", instanceID, "error", res.Permanent)
				nonRetryable(w, http.StatusUnprocessableEntity, "Command Failed", res.Permanent.Error())
				return
			}
			s.callbackFailed(w, r, key, instanceID, res.Retryable)
			return
		}
	}
	writeJSON(w, http.StatusOK, workflowengine.CallbackResponse{State: &sealed})
}

// runCommand runs a command; a panic is a retryable failure, as any other 500.
func (s *Server) runCommand(ctx context.Context, run command, c *commandContext) (res commandResult) {
	defer func() {
		if v := recover(); v != nil {
			res = commandResult{Retryable: errors.New("the command panicked")}
			s.log.ErrorContext(ctx, "workflow command panicked", "panic", v)
		}
	}()
	return run(s, ctx, c)
}

// nonRetryable is NonRetryableProblem: a problem with "nonRetryable": true, which stops the engine's retries.
func nonRetryable(w http.ResponseWriter, status int, title, detail string) {
	writeProcessProblem(w, status, title, detail, member{"nonRetryable", true})
}

// callbackFailed answers a failure the engine retries: 500 with a fixed text; the cause goes to the log.
func (s *Server) callbackFailed(w http.ResponseWriter, r *http.Request, key, instanceID string, err error) {
	if errors.Is(err, workflow.ErrStateTooLarge) {
		// The same state never fits: retrying cannot help.
		s.log.ErrorContext(r.Context(), "workflow callback failed for good", "instance", instanceID, "command", key, "error", err)
		nonRetryable(w, http.StatusUnprocessableEntity, "State Too Large", err.Error())
		return
	}
	if httpx.IsStatus(err, http.StatusForbidden) {
		// The callbacks act as the service owner, so a 403 from Storage almost always means the app's policy does not
		// give the org read and write (as .NET's ServiceOwnerAuthorizationDiagnostics says). Seen on the full
		// localtest stack with a policy variant without org write: retried until the user's wait times out (504).
		s.log.ErrorContext(r.Context(), "workflow callback failed, the engine retries: Storage refused the service owner; "+
			"check that config/authorization/policy.xml gives the org [org] read and write",
			"instance", instanceID, "command", key, "org", s.files.Org(), "error", err)
		writeProcessProblem(w, http.StatusInternalServerError, "Callback Failed", "The command failed and can be retried.")
		return
	}
	s.log.ErrorContext(r.Context(), "workflow callback failed, the engine retries", "instance", instanceID, "command", key, "error", err)
	writeProcessProblem(w, http.StatusInternalServerError, "Callback Failed", "The command failed and can be retried.")
}

// callbackSaveFailed answers a failed save: permanent for what Storage refuses for good, else retried.
func (s *Server) callbackSaveFailed(w http.ResponseWriter, r *http.Request, key, instanceID string, err error) {
	var refused errSaveRefused
	if errors.As(err, &refused) {
		s.log.ErrorContext(r.Context(), "workflow callback save refused", "instance", instanceID, "command", key, "error", err)
		nonRetryable(w, http.StatusUnprocessableEntity, refused.title, "Storage refused the save of the workflow callback.")
		return
	}
	s.callbackFailed(w, r, key, instanceID, err)
}

// acquire is ProcessingStatusAcquirer.Acquire: stamp the transition, set the process status idle -> processing with
// the state's versions as fences, and enqueue the primary workflow with the re-sealed state. A lost race (412, or
// 409 process_status_conflict) is "superseded": 200 with the incoming state and nothing enqueued.
func (s *Server) acquire(w http.ResponseWriter, r *http.Request, ctx context.Context, c *commandContext, st workflow.State, incoming string) {
	key := process.KeyAcquireProcessingStatus
	id := st.Instance.ID
	t, err := readAcquirePayload(c.Payload)
	if err != nil {
		nonRetryable(w, http.StatusUnprocessableEntity, "InvalidPayloadException", "AcquireProcessingStatus payload is invalid")
		return
	}
	collection := r.Header.Get("Collection-Key")
	if !strings.EqualFold(collection, st.Instance.GUID()) {
		nonRetryable(w, http.StatusUnprocessableEntity, "Missing Collection-Key",
			"Workflow callback is missing the Collection-Key header of the instance, required for process-next continuation.")
		return
	}
	if st.Instance.Process == nil {
		nonRetryable(w, http.StatusUnprocessableEntity, "InvalidOperationException",
			"Workflow process status acquisition requires an initialized process state.")
		return
	}
	t.Stamp(c.At, c.Actor.PlatformUser())
	processing := cloneJSON(st.Instance.Process)
	processing.Status = instance.ProcessStatusProcessing
	res, err := s.storage.Mutate(ctx, id, storage.Mutation{ExpectedProcessStatus: instance.ProcessStatusIdle,
		ProcessState: &instance.ProcessStateUpdate{State: processing}}, nil,
		storage.MutationOptions{IfInstanceVersion: st.InstanceVersion, IfProcessStateVersion: st.ProcessStateVersion, IdempotencyKey: c.StepID})
	if err != nil {
		if httpx.StatusOf(err) == http.StatusPreconditionFailed || storage.ProblemType(err) == storage.ProblemProcessStatusConflict {
			s.log.InfoContext(r.Context(), "process/next acquire lost to a newer change and completes without a transition",
				"instance", id, "status", httpx.StatusOf(err))
			writeJSON(w, http.StatusOK, workflowengine.CallbackResponse{State: &incoming})
			return
		}
		s.callbackSaveFailed(w, r, key, id, classifySave(err))
		return
	}
	if res.Instance == nil || res.Versions.Instance == 0 || res.Versions.ProcessState == 0 {
		s.callbackFailed(w, r, key, id, errors.New("storage did not return the instance and its versions after the acquire"))
		return
	}
	// The acquire changes only the status, so the captured form data must still be what Storage has.
	for _, fd := range st.FormData {
		before, ok1 := instanceElement(st.Instance.Data, fd.ID)
		after, ok2 := instanceElement(res.Instance.Data, fd.ID)
		if !ok1 || !ok2 || before.BlobVersionID != after.BlobVersionID {
			nonRetryable(w, http.StatusUnprocessableEntity, "InvalidOperationException",
				"Captured form data element "+fd.ID+" does not match the acquired Storage snapshot.")
			return
		}
	}
	acquired := workflow.State{Instance: res.Instance, InstanceVersion: res.Versions.Instance,
		ProcessStateVersion: res.Versions.ProcessState, FormData: st.FormData}
	sealed, err := workflow.Seal(s.codes, acquired, s.now())
	if err != nil {
		s.callbackFailed(w, r, key, id, err)
		return
	}
	if err := s.enqueueNext(ctx, res.Instance, c, t, sealed); err != nil {
		s.callbackFailed(w, r, key, id, err)
		return
	}
	writeJSON(w, http.StatusOK, workflowengine.CallbackResponse{State: &sealed})
}

// readAcquirePayload reads and checks the payload of AcquireProcessingStatus (ProcessingStatusAcquirer.TryReadPayload):
// a transition from a task to a task or an end event, with events.
func readAcquirePayload(payload *string) (process.Transition, error) {
	if payload == nil {
		return process.Transition{}, errors.New("no payload")
	}
	var p process.AcquirePayload
	if err := json.Unmarshal([]byte(*payload), &p); err != nil {
		return process.Transition{}, err
	}
	t := p.Change
	ok := p.Type == process.PayloadAcquire && t.Old.CurrentTask != nil && t.Old.CurrentTask.ElementID != "" && len(t.Events) > 0
	active := t.New.CurrentTask != nil && t.New.CurrentTask.ElementID != "" && t.New.EndEvent == ""
	ended := t.New.CurrentTask == nil && t.New.EndEvent != ""
	for _, e := range t.Events {
		ok = ok && e.EventType != "" && e.ProcessInfo != nil
	}
	if !ok || !(active || ended) {
		return process.Transition{}, errors.New("not a process transition")
	}
	return t, nil
}

// enqueueNext enqueues the transition t as the workflow that depends on the callback's workflow, with key
// process-next-dependent-{workflowId:N}: a retried callback joins the workflow its first attempt enqueued. On the
// engine's 409 for that key, the one existing continuation with the same source task and flow is accepted
// (WorkflowEngineService.EnqueueDependentWorkflow).
func (s *Server) enqueueNext(ctx context.Context, in *instance.Instance, c *commandContext, t process.Transition, sealed string) error {
	steps, _ := process.Plan(t, process.PlanOptions{RemoveHiddenData: s.cfg.RemoveHiddenData, ConfirmOnEnd: s.files.ConfirmOnProcessEnd()})
	if len(steps) == 0 {
		return errors.New("the transition has no steps")
	}
	guidD := strings.ToLower(in.GUID())
	labels := process.Labels(t, guidD)
	key := process.DependentIdempotencyKey(c.WorkflowID)
	_, err := s.enqueueWorkflow(ctx, in, c.Actor, enqueueSpec{key: key, operation: process.OperationID(t), steps: steps,
		labels: labels, state: sealed, dependsOn: []string{c.WorkflowID}})
	if !errors.Is(err, workflowengine.ErrIdempotencyConflict) {
		return err
	}
	list, lerr := s.engine.ListWorkflows(ctx, s.files.Org(), s.files.App(), workflowengine.ListQuery{CollectionKey: guidD})
	if lerr != nil {
		return errors.Join(err, lerr)
	}
	var match []workflowengine.WorkflowStatus
	for _, wf := range list {
		if wf.IdempotencyKey == key && strings.EqualFold(wf.CollectionKey, guidD) && wf.OverallStatus != workflowengine.StatusAbandoned &&
			!strings.EqualFold(wf.Role, "Auxiliary") && wf.Labels[process.LabelSourceTask] == labels[process.LabelSourceTask] &&
			wf.Labels[process.LabelSourceFlow] == labels[process.LabelSourceFlow] {
			match = append(match, wf)
		}
	}
	if len(match) == 1 {
		detail, derr := s.engine.Workflow(ctx, s.files.Org(), s.files.App(), match[0].DatabaseID)
		if derr == nil && detail != nil && detail.OverallStatus != workflowengine.StatusAbandoned {
			for dep := range detail.Dependencies {
				if strings.EqualFold(dep, c.WorkflowID) {
					return nil
				}
			}
		}
	}
	return err
}

// continueAfterServiceTask plans the transition from the service task that just ended (ExecuteServiceTask, then
// ServiceTaskRelay): the gateways are evaluated on the saved state's form data, the events stamped with the step's
// executionReferenceTime, and the next workflow enqueued before the callback answers.
func (s *Server) continueAfterServiceTask(ctx context.Context, c *commandContext, next workflow.State, sealed string) commandResult {
	u := newUnitOfWork(s, next)
	in := u.in
	taskID := currentTaskID(in)
	target, err := s.process.Next(ctx, taskID, s.gatewayCondition(ctx, in, taskID, "", u.FormData, c.Actor.Language))
	if err != nil {
		return commandResult{Permanent: err}
	}
	t, err := process.Compute(in, target, "")
	if err != nil {
		return commandResult{Permanent: err}
	}
	t.Stamp(c.At, c.Actor.PlatformUser())
	if err := s.enqueueNext(ctx, in, c, t, sealed); err != nil {
		return commandResult{Retryable: err}
	}
	return commandResult{}
}
