package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
	"altinn.studio/app-lib-go/internal/platform/register"
	"altinn.studio/app-lib-go/internal/platform/storage"
)

// instanceRoutes registers the routes of instances, form data, bootstrap and parties. The routes not registered
// here are the stubs in stubs.go.
func (s *Server) instanceRoutes(mux router, p string) {
	mux.HandleFunc("POST "+p+"/instances", s.handleInstantiate)
	mux.HandleFunc("GET "+p+"/instances/{partyId}/active", s.handleActiveInstances)
	mux.HandleFunc("GET "+p+"/instances/{partyId}/{instanceGuid}/enriched", s.handleEnriched)
	mux.HandleFunc("GET "+p+"/instances/{partyId}/{instanceGuid}/bootstrap-form/{uiFolder}", s.handleBootstrapForm)
	mux.HandleFunc("GET "+p+"/instances/{partyId}/{instanceGuid}/validate", s.handleValidate)
	mux.HandleFunc("GET "+p+"/instances/{partyId}/{instanceGuid}/data/{dataGuid}", s.handleGetData)
	mux.HandleFunc("GET "+p+"/instances/{partyId}/{instanceGuid}/data/{dataGuid}/type/{dataType}", s.handleGetData)
	mux.HandleFunc("PATCH "+p+"/instances/{partyId}/{instanceGuid}/data", s.handlePatchData)
	mux.HandleFunc("GET "+p+"/api/v1/parties", s.handleParties)
	mux.HandleFunc("PUT "+p+"/api/v1/parties/{partyId}", s.handleSelectParty)
	mux.HandleFunc("POST "+p+"/api/v1/parties/validateInstantiation", s.handleValidateInstantiation)
}

// instantiateRequest is the part of an instance template the handler reads.
type instantiateTemplate struct {
	InstanceOwner *struct {
		PartyID            *string `json:"partyId"`
		PersonNumber       *string `json:"personNumber"`
		OrganisationNumber *string `json:"organisationNumber"`
	} `json:"instanceOwner"`
}

// handleInstantiate is InstancesController.Post. Differences: the process state comes in the template (no workflow
// engine yet), multipart bodies with prefill are not supported, and the PDP decision is Storage's.
func (s *Server) handleInstantiate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
		return
	}
	if s.storage == nil || s.register == nil {
		s.unavailable(w, "storage and register")
		return
	}
	process := s.files.Process()
	if process == nil {
		s.log.ErrorContext(r.Context(), "the app has no config/process/process.bpmn")
		writeProblem(w, http.StatusInternalServerError, "The app has no usable process definition.", nil)
		return
	}
	first, err := process.FirstTask()
	if err != nil {
		s.log.ErrorContext(r.Context(), "process definition", "error", err)
		writeProblem(w, http.StatusInternalServerError, "The app has no usable process definition.", nil)
		return
	}
	org, app := s.files.Org(), s.files.App()
	if s.cfg.IsProduction() && s.files.DisallowUserInstantiation() && p.Org == "" {
		writeText(w, http.StatusForbidden, "User instantiation is disabled for this application "+org+"/"+app)
		return
	}

	q := r.URL.Query()
	var queryParty *int
	if v := q.Get("instanceOwnerPartyId"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeTitled(w, http.StatusBadRequest, "", "Bad Request", "The value '"+v+"' is not valid for instanceOwnerPartyId.", nil)
			return
		}
		queryParty = &n
	}
	var tmpl instantiateTemplate
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); strings.HasPrefix(ct, "multipart/") {
		s.notImplemented(w, "instantiation with prefill data (multipart)", "later")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeText(w, http.StatusBadRequest, "Could not read the request body.")
		return
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &tmpl); err != nil {
			writeText(w, http.StatusBadRequest, "The instance template is not valid JSON.")
			return
		}
	}
	templateParty := tmpl.InstanceOwner != nil && tmpl.InstanceOwner.PartyID != nil
	switch {
	case queryParty == nil && tmpl.InstanceOwner == nil:
		writeText(w, http.StatusBadRequest, "Cannot create an instance without an instanceOwner.partyId. Either provide instanceOwner party Id as a query parameter or an instanceTemplate object in the body.")
		return
	case queryParty != nil && templateParty:
		writeText(w, http.StatusBadRequest, "You cannot provide an instanceOwnerPartyId as a query param as well as an instance template in the body. Choose one or the other.")
		return
	}

	party, err := s.lookupOwner(r, p, queryParty, tmpl.InstanceOwner)
	if err != nil {
		s.partyLookupFailed(w, r, err)
		return
	}
	if !accessmanagement.IsPartyAllowedToInstantiate(party, partyTypes(s.files)) {
		writeText(w, http.StatusForbidden, fmt.Sprintf("Party %d is not allowed to instantiate this application %s/%s", party.PartyID, org, app))
		return
	}

	// The instance starts in the first task of process.bpmn: there is no workflow engine to start the process.
	now := time.Now().UTC()
	flow := 2 // the start event is flow 1
	var external *string
	if party.PartyTypeName == register.PartyTypeSelfIdentified && s.profile != nil {
		if prof, err := s.profile.GetUserProfile(r.Context(), p.Token, p.UserID); err == nil {
			external = prof.ExternalIdentity
		}
	}
	owner := register.OwnerOf(party, external)
	tpl := instance.Instance{
		Org:           org,
		InstanceOwner: owner,
		Status:        &instance.InstanceStatus{},
		Process: &instance.ProcessState{Status: instance.ProcessStatusIdle, Started: &now, StartEvent: process.StartEvent,
			CurrentTask: &instance.ProcessElementInfo{Flow: &flow, Started: &now, ElementID: first.ID, Name: first.Name,
				AltinnTaskType: first.Type, FlowType: "CompleteCurrentMoveToNext"}},
	}
	if p.Kind != auth.KindServiceOwner {
		tpl.Status.ReadStatus = instance.ReadStatusRead
	}

	created, err := s.storage.CreateInstance(r.Context(), org, app, tpl)
	if err != nil {
		s.storageError(w, r, fmt.Errorf("creating instance for party %d: %w", party.PartyID, err), "instantiation for party "+owner.PartyID)
		return
	}
	final, err := s.createInitialData(r, created, first.ID, q.Get("language"))
	if err != nil {
		s.log.ErrorContext(r.Context(), "creating the initial data failed, deleting the instance", "instance", created.ID, "error", err)
		if _, derr := s.storage.DeleteInstance(r.Context(), created.ID, true); derr != nil {
			s.log.ErrorContext(r.Context(), "could not delete the half-created instance", "instance", created.ID, "error", derr)
		}
		var he internalError
		if errors.As(err, &he) {
			writeProblem(w, http.StatusInternalServerError, "", nil)
			return
		}
		s.storageError(w, r, err, "initial data of instance "+created.ID)
		return
	}
	resp := instanceResponse(r, final, plainProcess(final.Process), party)
	w.Header().Set("Location", resp.SelfLinks.Apps)
	writeJSON(w, http.StatusCreated, resp)
}

// errInvalidOwner is a template whose owner cannot be looked up: no usable party id, person number or organisation number.
var errInvalidOwner = errors.New("invalid instance owner")

// partyLookupFailed answers for an owner that could not be looked up. The client gets a fixed text: what Register said
// (its body, its URL) goes to the log only.
//
// A party that is not found, or a lookup Register refuses with a client error, is 404 as in .NET ("Cannot lookup
// party"; 401 from the lookup is 403). Register being down is 502, not .NET's 404: the frontend reads a 404 as an
// unknown party, which would be wrong during an outage. That deviation awaits the owner's confirmation.
func (s *Server) partyLookupFailed(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
	var se *register.StatusError
	switch {
	case errors.As(err, &se) && se.Status == http.StatusUnauthorized:
		writeProblem(w, http.StatusForbidden, "", nil)
	case errors.Is(err, register.ErrPartyNotFound), errors.Is(err, errInvalidOwner), errors.As(err, &se) && se.Status < http.StatusInternalServerError:
		s.log.InfoContext(r.Context(), "owner party not found")
		s.log.DebugContext(r.Context(), "owner party lookup refused", "error", err)
		writeText(w, http.StatusNotFound, "Cannot lookup party.")
	default:
		s.log.WarnContext(r.Context(), "owner party lookup failed", "error", err)
		writeProblem(w, http.StatusBadGateway, "The instance owner could not be looked up.", nil)
	}
}

// internalError marks an error that is the app's own, an app hook or a document that cannot be shaped, which is a 500
// and not a Storage status.
type internalError struct{ err error }

func (e internalError) Error() string { return e.err.Error() }
func (e internalError) Unwrap() error { return e.err }

// lookupOwner is LookupParty: by party id, else by national identity or organisation number.
func (s *Server) lookupOwner(r *http.Request, p *auth.Principal, queryParty *int, tmpl *struct {
	PartyID            *string `json:"partyId"`
	PersonNumber       *string `json:"personNumber"`
	OrganisationNumber *string `json:"organisationNumber"`
}) (*register.Party, error) {
	switch {
	case queryParty != nil:
		return s.register.GetParty(r.Context(), p.Token, *queryParty)
	case tmpl != nil && tmpl.PartyID != nil:
		id, err := strconv.Atoi(*tmpl.PartyID)
		if err != nil {
			return nil, fmt.Errorf("%w: partyId %q is not a number", errInvalidOwner, *tmpl.PartyID)
		}
		return s.register.GetParty(r.Context(), p.Token, id)
	case tmpl != nil && tmpl.PersonNumber != nil && *tmpl.PersonNumber != "":
		return s.register.LookupParty(r.Context(), p.Token, register.Lookup{SSN: *tmpl.PersonNumber})
	case tmpl != nil && tmpl.OrganisationNumber != nil && *tmpl.OrganisationNumber != "":
		return s.register.LookupParty(r.Context(), p.Token, register.Lookup{OrgNo: *tmpl.OrganisationNumber})
	}
	return nil, fmt.Errorf("%w: no party id, person number or organisation number", errInvalidOwner)
}

// createInitialData is the end of instantiation: auto creation for the first task, the Instantiated hooks, and the
// save of what the hooks changed. It returns the instance as Storage has it afterwards.
func (s *Server) createInitialData(r *http.Request, in *instance.Instance, taskID, language string) (*instance.Instance, error) {
	ctx := r.Context()
	created, err := s.autoCreateForTask(ctx, in, taskID)
	if err != nil {
		return nil, err
	}
	// The elements exist in Storage. Previous is the document as it was stored, so the save step replaces the
	// ones a hook changed.
	changes := make([]ChangedData, len(created))
	for i, c := range created {
		changes[i] = ChangedData{DataElement: c.el, DataType: c.el.DataType, Previous: c.doc.Clone(), Current: c.doc}
	}
	work := DataWork{Instance: in, TaskID: taskID, Language: language, Docs: docSource{s}}
	// The hooks see the elements as created in this request: no previous state.
	work.Changed = make([]ChangedData, len(created))
	for i, c := range created {
		work.Changed[i] = ChangedData{DataElement: c.el, DataType: c.el.DataType, Current: c.doc}
	}
	work.Loader = s.newLoader(in, &work)
	outcome, err := s.hooks.Instantiated(ctx, work)
	if err != nil {
		return nil, internalError{fmt.Errorf("instantiated hook: %w", err)}
	}
	// As CommonTaskInitialization: the created elements are calculated after the hooks, so the form loads with
	// the values it would calculate itself.
	if len(created) > 0 {
		if err := s.runCalculations(ctx, work, changes, &outcome); err != nil {
			return nil, err
		}
	}
	if _, err := s.saveWork(ctx, in, changes, outcome); err != nil {
		return nil, err
	}
	final, err := s.storage.GetInstance(ctx, in.ID)
	if err != nil {
		return nil, fmt.Errorf("reading the created instance: %w", err)
	}
	return final, nil
}

type autoCreated struct {
	el  instance.DataElement
	doc *formdata.Document
}

// autoCreateForTask is what happens to the data when the instance enters a task: for every data type with
// appLogic.autoCreate whose taskIds include the task, a form data element
// is created in Storage with the initial document (every schema property null, row ids), unless the instance
// already has an element of that data type. It is idempotent: a second call for the same task creates nothing.
// Instantiation calls it for the first task; process next will call it for later tasks. The elements are added to
// in.Data. Prefill and the hooks are not run here (the Instantiated hooks run afterwards, on what is returned).
//
// .NET: at instantiation the v9 library does this in the workflow engine's CommonTaskInitialization callback
// (task start), so at instantiation and at every later task start alike, for data types with IsBoundToTask(taskId)
// (taskIds only; the v8 taskId binds nothing, here as there) and AutoCreate == true, only if no element of the type
// exists; it then prefills, runs IInstantiationProcessor.DataCreation and the calculators and saves with the service
// owner's token. Here nothing is prefilled or calculated (createInitialData calculates after the hooks), and the
// user's token is used.
func (s *Server) autoCreateForTask(ctx context.Context, in *instance.Instance, taskID string) ([]autoCreated, error) {
	var out []autoCreated
	for _, dt := range s.files.DataTypes() {
		if !autoCreatedIn(dt, taskID) || len(in.DataElementsOfType(dt.ID)) > 0 {
			continue
		}
		doc := formdata.New(s.docOptions(dt.ID)...)
		el, err := s.storage.CreateData(ctx, in.ID, dt.ID, jsonContentType, doc.Bytes(), storage.DataOptions{})
		if err != nil {
			return nil, fmt.Errorf("creating data element of type %s: %w", dt.ID, err)
		}
		in.Data = append(in.Data, *el)
		out = append(out, autoCreated{el: *el, doc: doc})
	}
	return out, nil
}

// handleEnriched is InstancesController.GetEnriched.
func (s *Server) handleEnriched(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
		return
	}
	if s.storage == nil || s.register == nil {
		s.unavailable(w, "storage and register")
		return
	}
	ref, ok := s.loadInstance(w, r)
	if !ok {
		return
	}
	in := ref.Inst
	process := s.files.Process()
	if process == nil {
		s.log.ErrorContext(r.Context(), "the app has no config/process/process.bpmn")
		writeProblem(w, http.StatusInternalServerError, "", nil)
		return
	}
	// .NET marks the instance read here (PUT readstatus); storage.API has no call for it yet.
	party, err := s.register.GetParty(r.Context(), p.Token, ref.PartyID)
	if err != nil {
		s.log.WarnContext(r.Context(), "owner party lookup failed", "party", ref.PartyID, "error", err)
		writeProblem(w, http.StatusBadGateway, "The instance owner could not be looked up.", nil)
		return
	}
	perms := s.taskPermissions(in)
	ep := wireEnrichedProcess{Status: "", ProcessTasks: []wireProcessTask{}}
	if in.Process != nil {
		ep.Status, ep.Started, ep.StartEvent, ep.Ended, ep.EndEvent = string(in.Process.Status), in.Process.Started, in.Process.StartEvent, in.Process.Ended, optString(in.Process.EndEvent)
		ep.CurrentTask = taskInfo(in.Process.CurrentTask)
	}
	for _, t := range process.Tasks {
		ep.ProcessTasks = append(ep.ProcessTasks, wireProcessTask{AltinnTaskType: t.Type, ElementID: t.ID, ElementType: "Task"})
	}
	if t := process.Task(currentTaskID(in)); t != nil && ep.CurrentTask != nil {
		ep.CurrentTask.Actions, ep.CurrentTask.UserActions = perms.actionsMap(), perms.Actions
		ep.CurrentTask.Read, ep.CurrentTask.Write = &perms.Read, &perms.Write
		ep.CurrentTask.ElementType = "Task"
	}
	if v := r.URL.Query().Get("includeWorkflowStatus"); !strings.EqualFold(v, "false") {
		// There is no workflow engine, so the process is never being processed.
		ep.Workflow = &wireWorkflow{Status: "idle"}
	}
	writeJSON(w, http.StatusOK, instanceResponse(r, in, ep, party))
}

// simpleInstance is SimpleInstance, the element of GET active.
type simpleInstance struct {
	ID                string            `json:"id"`
	PresentationTexts map[string]string `json:"presentationTexts"`
	DueBefore         *time.Time        `json:"dueBefore"`
	LastChanged       *time.Time        `json:"lastChanged"`
	LastChangedBy     string            `json:"lastChangedBy"`
}

// handleActiveInstances is InstancesController.GetActiveInstances.
func (s *Server) handleActiveInstances(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
		return
	}
	if s.storage == nil {
		s.unavailable(w, "storage")
		return
	}
	partyID, err := strconv.Atoi(r.PathValue("partyId"))
	if err != nil {
		writeProblem(w, http.StatusNotFound, "", nil)
		return
	}
	list, err := s.storage.ActiveInstances(r.Context(), s.files.Org(), s.files.App(), partyID)
	if err != nil {
		s.storageError(w, r, fmt.Errorf("listing active instances of party %d: %w", partyID, err), "active instances")
		return
	}
	// Newest first, as the capture shows (the Storage order is not relied on).
	slices.SortStableFunc(list, func(a, b instance.Instance) int {
		switch {
		case a.LastChanged == nil && b.LastChanged == nil:
			return 0
		case a.LastChanged == nil:
			return 1
		case b.LastChanged == nil:
			return -1
		}
		return b.LastChanged.Compare(*a.LastChanged)
	})
	names := map[string]string{}
	for _, in := range list {
		by := in.LastChangedBy
		if _, done := names[by]; done || by == "" {
			continue
		}
		names[by] = s.displayName(r, p, by)
	}
	out := make([]simpleInstance, 0, len(list))
	for _, in := range list {
		out = append(out, simpleInstance{ID: in.ID, PresentationTexts: in.PresentationTexts, DueBefore: in.DueBefore,
			LastChanged: in.LastChanged, LastChangedBy: names[in.LastChangedBy]})
	}
	writeJSON(w, http.StatusOK, out)
}

// displayName resolves a lastChangedBy value: nine digits is an organisation number, other digits a user id. A
// failed lookup gives "", as in .NET.
func (s *Server) displayName(r *http.Request, p *auth.Principal, by string) string {
	if len(by) == 9 && s.register != nil {
		if party, err := s.register.LookupParty(r.Context(), p.Token, register.Lookup{OrgNo: by}); err == nil && party != nil {
			return party.Name
		}
		return ""
	}
	if id, err := strconv.Atoi(by); err == nil && s.profile != nil {
		if prof, err := s.profile.GetUserProfile(r.Context(), p.Token, id); err == nil && prof != nil && prof.Party != nil {
			return prof.Party.Name
		}
	}
	return ""
}
