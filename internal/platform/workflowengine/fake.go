package workflowengine

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"altinn.studio/app-lib-go/internal/guid"
	"altinn.studio/app-lib-go/internal/httpx"
)

// Fake is an in-memory API for handler tests. It refuses what the engine refuses: an invalid enqueue is a 400
// *httpx.Error (validateEnqueue), Resume and Cancel answer the engine's 404 and 409. Enqueue keeps the engine's
// idempotency rule (same key and fingerprint: the original workflows, Replayed; same key, other fingerprint:
// ErrIdempotencyConflict) and records each workflow as Enqueued. Collections are whatever the test puts in Collections; OnEnqueue can drive them.
type Fake struct {
	mu sync.Mutex
	// Err, when set, is returned by every call.
	Err error
	// OnEnqueue, when set, runs (under the lock) after a new enqueue was recorded, with its workflow ids.
	OnEnqueue func(f *Fake, org, app, collectionKey string, r EnqueueRequest, ids []string)

	// Collections by key; Workflows by id.
	Collections map[string]*Collection
	Workflows   map[string]*WorkflowStatus

	// Enqueues records every Enqueue call that got past Err, replays and conflicts included.
	Enqueues []FakeEnqueue
	// Resumed and Canceled record the ids of Resume (with cascade) and Cancel calls.
	Resumed  []FakeResume
	Canceled []string

	keys map[string]fakeKey
}

// FakeEnqueue is one recorded Enqueue call.
type FakeEnqueue struct {
	Org, App, IdempotencyKey, CollectionKey string
	Request                                 EnqueueRequest
}

// FakeResume is one recorded Resume call.
type FakeResume struct {
	ID      string
	Cascade bool
}

type fakeKey struct {
	fingerprint string
	result      []EnqueuedWorkflow
}

var _ API = (*Fake)(nil)

// NewFake returns an empty Fake.
func NewFake() *Fake {
	return &Fake{Collections: map[string]*Collection{}, Workflows: map[string]*WorkflowStatus{}}
}

// Lock and Unlock guard the maps for a test that changes them while calls run.
func (f *Fake) Lock()   { f.mu.Lock() }
func (f *Fake) Unlock() { f.mu.Unlock() }

// Enqueue implements API.
func (f *Fake) Enqueue(_ context.Context, org, app, idempotencyKey, collectionKey string, r EnqueueRequest) (*Enqueued, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	ns := org + "/" + app
	if msg := f.validateEnqueue(ns, collectionKey, r); msg != "" {
		return nil, fakeStatusError(http.MethodPost, ns+"/workflows", http.StatusBadRequest, "workflowengine: enqueue", msg)
	}
	f.Enqueues = append(f.Enqueues, FakeEnqueue{org, app, idempotencyKey, collectionKey, r})
	fp := fingerprint(collectionKey, r)
	if f.keys == nil {
		f.keys = map[string]fakeKey{}
	}
	if k, ok := f.keys[ns+"\x00"+idempotencyKey]; ok {
		if k.fingerprint != fp {
			return nil, fmt.Errorf("%w: key %q", ErrIdempotencyConflict, idempotencyKey)
		}
		return &Enqueued{Workflows: slices.Clone(k.result), Replayed: true}, nil
	}
	now := time.Now().UTC()
	out := &Enqueued{}
	ids := make([]string, len(r.Workflows))
	for i, w := range r.Workflows {
		id := guid.New()
		ids[i] = id
		out.Workflows = append(out.Workflows, EnqueuedWorkflow{Ref: w.Ref, DatabaseID: id, Namespace: ns})
		ws := &WorkflowStatus{DatabaseID: id, CollectionKey: collectionKey, OperationID: w.OperationID,
			IdempotencyKey: idempotencyKey, Namespace: ns, CreatedAt: &now, Labels: r.Labels,
			OverallStatus: StatusEnqueued, IsHead: w.IsHead, Role: "Primary"}
		if w.IsHead != nil && !*w.IsHead {
			ws.Role = "Auxiliary"
		}
		for j, s := range w.Steps {
			st := StepStatus{DatabaseID: guid.New(), OperationID: s.OperationID, ProcessingOrder: j,
				Labels: s.Labels, Status: StatusEnqueued}
			st.Command.Type = s.Command.Type
			ws.Steps = append(ws.Steps, st)
		}
		f.Workflows[id] = ws
	}
	f.keys[ns+"\x00"+idempotencyKey] = fakeKey{fp, slices.Clone(out.Workflows)}
	if f.OnEnqueue != nil {
		f.OnEnqueue(f, org, app, collectionKey, r, ids)
	}
	return out, nil
}

// fakeStatusError is the error the client returns for a non-2xx answer: an *httpx.Error under the client's prefix.
func fakeStatusError(method, url string, status int, prefix, detail string) error {
	return fmt.Errorf("%s: %w", prefix, &httpx.Error{Method: method, URL: url, Status: status, BodyExcerpt: detail,
		Problem: &httpx.ProblemDetails{Detail: detail, Status: status}})
}

// Limits of the engine: Defaults.cs:12-14 (workflows per request, labels), Defaults.cs:13 (steps per workflow),
// the operationId columns (StepEntity.cs:16, WorkflowEntity.cs:16) and WorkflowNamespace.cs:12.
const (
	maxWorkflowsPerRequest = 100
	maxStepsPerWorkflow    = 50
	maxLabels              = 50
	maxOperationIDLength   = 100
)

// validateEnqueue runs the engine's enqueue checks and returns the first violation, "" when the request is valid:
// Engine.cs ValidateRequestConstraints (limits), ValidationUtils.cs:21-140 (graph, operationIds, steps),
// AppCommand.cs:54-82 (command key and context). A dependsOn entry that is a GUID is a workflow id and must exist
// (EngineRepository.Writes.cs:528); any other entry is a ref in the batch.
func (f *Fake) validateEnqueue(ns, collectionKey string, r EnqueueRequest) string {
	if len(r.Workflows) == 0 {
		return "no workflows to enqueue"
	}
	if len(r.Workflows) > maxWorkflowsPerRequest {
		return fmt.Sprintf("Request contains %d workflows, maximum is %d.", len(r.Workflows), maxWorkflowsPerRequest)
	}
	if len(r.Labels) > maxLabels {
		return fmt.Sprintf("Request contains %d labels, maximum is %d.", len(r.Labels), maxLabels)
	}
	if len(collectionKey) > maxKeyLength {
		return fmt.Sprintf("CollectionKey is longer than %d characters.", maxKeyLength)
	}
	label := func(i int) string {
		if r.Workflows[i].Ref != nil {
			return *r.Workflows[i].Ref
		}
		return fmt.Sprintf("#%d", i)
	}
	for i, w := range r.Workflows {
		if len(w.Steps) > maxStepsPerWorkflow {
			return fmt.Sprintf("Workflow '%s' contains %d steps, maximum is %d.", label(i), len(w.Steps), maxStepsPerWorkflow)
		}
		if w.Mailbox != nil && string(w.Mailbox) != "null" {
			return fmt.Sprintf("Workflow '%s' declares a mailbox, which the fake does not support.", label(i))
		}
	}
	refs := map[string]int{}
	for i, w := range r.Workflows {
		if strings.TrimSpace(w.OperationID) == "" || len(w.OperationID) > maxOperationIDLength || len(w.Steps) == 0 {
			return fmt.Sprintf("Workflow at index %d (%s) is invalid.", i, label(i))
		}
		for _, s := range w.Steps {
			if strings.TrimSpace(s.Command.Type) == "" || strings.TrimSpace(s.OperationID) == "" ||
				len(s.OperationID) > maxOperationIDLength {
				return fmt.Sprintf("Workflow at index %d (%s) is invalid.", i, label(i))
			}
		}
		if w.Ref != nil {
			if _, dup := refs[*w.Ref]; dup {
				return fmt.Sprintf("Duplicate ref '%s' in batch.", *w.Ref)
			}
			refs[*w.Ref] = i
		}
	}
	// Kahn's algorithm, as ValidationUtils.ValidateWorkflowGraph.
	inDegree := make([]int, len(r.Workflows))
	dependents := make([][]int, len(r.Workflows))
	for i, w := range r.Workflows {
		for _, dep := range w.DependsOn {
			if guid.Valid(dep) {
				if _, ok := f.Workflows[dep]; !ok || f.Workflows[dep].Namespace != ns {
					return fmt.Sprintf("DependsOn workflow id '%s' in workflow '%s' does not exist.", dep, label(i))
				}
				continue
			}
			if w.Ref != nil && dep == *w.Ref {
				return fmt.Sprintf("Workflow '%s' has a self-reference in DependsOn.", label(i))
			}
			j, ok := refs[dep]
			if !ok {
				return fmt.Sprintf("DependsOn ref '%s' in workflow '%s' is not present in the batch.", dep, label(i))
			}
			dependents[j] = append(dependents[j], i)
			inDegree[i]++
		}
	}
	var queue []int
	for i, d := range inDegree {
		if d == 0 {
			queue = append(queue, i)
		}
	}
	processed := 0
	for len(queue) > 0 {
		idx := queue[0]
		queue = queue[1:]
		processed++
		for _, d := range dependents[idx] {
			if inDegree[d]--; inDegree[d] == 0 {
				queue = append(queue, d)
			}
		}
	}
	if processed != len(r.Workflows) {
		return "Dependency cycle detected in batch."
	}
	// Engine.cs ValidateCommands: the app command (AppCommand.cs:54-82).
	for i, w := range r.Workflows {
		for j, s := range w.Steps {
			if s.Command.Type != CommandTypeApp {
				return fmt.Sprintf("Unknown command type '%s' in workflow '%s' step #%d.", s.Command.Type, label(i), j)
			}
			if len(s.Labels) > maxLabels {
				return fmt.Sprintf("Step '%s' contains %d labels, maximum is %d.", s.OperationID, len(s.Labels), maxLabels)
			}
			if strings.TrimSpace(s.Command.Data.CommandKey) == "" {
				return "AppCommand requires a 'commandKey' in command data"
			}
		}
	}
	c := r.Context
	switch {
	case strings.TrimSpace(c.Org) == "" || strings.TrimSpace(c.App) == "":
		return "AppCommand requires 'org' and 'app' in workflow context"
	case c.InstanceOwnerPartyID <= 0:
		return "AppCommand requires a valid 'instanceOwnerPartyId' (> 0) in workflow context"
	case !guid.Valid(c.InstanceGUID) || strings.Trim(c.InstanceGUID, "0-") == "":
		return "AppCommand requires a non-empty 'instanceGuid' in workflow context"
	case strings.TrimSpace(c.CallbackToken) == "":
		return "AppCommand requires a 'callbackToken' in workflow context"
	}
	return ""
}

// fingerprint is what the engine hashes (WorkflowEnqueueRequest.cs:35-89): the collection key and the workflows
// without state and labels; not the context.
func fingerprint(collectionKey string, r EnqueueRequest) string {
	ws := make([]Workflow, len(r.Workflows))
	for i, w := range r.Workflows {
		w.State = nil
		steps := make([]Step, len(w.Steps))
		for j, s := range w.Steps {
			s.Labels = nil
			steps[j] = s
		}
		w.Steps = steps
		ws[i] = w
	}
	b, _ := json.Marshal(struct {
		C string
		W []Workflow
	}{collectionKey, ws})
	return string(b)
}

// Collection implements API: a copy of Collections[key], nil when absent.
func (f *Fake) Collection(_ context.Context, _, _, key string) (*Collection, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	c, ok := f.Collections[key]
	if !ok || c == nil {
		return nil, nil
	}
	cp := *c
	cp.Heads = slices.Clone(c.Heads)
	return &cp, nil
}

// Workflow implements API: a copy of Workflows[id], nil when absent.
func (f *Fake) Workflow(_ context.Context, _, _, id string) (*WorkflowStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	w, ok := f.Workflows[id]
	if !ok || w == nil {
		return nil, nil
	}
	cp := *w
	cp.Steps = slices.Clone(w.Steps)
	return &cp, nil
}

// ListWorkflows implements API, filtering by collection key, labels and statuses, newest first.
func (f *Fake) ListWorkflows(_ context.Context, org, app string, q ListQuery) ([]WorkflowStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	// The engine matches the role case-insensitively and answers 400 for an unknown one (EngineEndpoints.cs:514-523).
	if q.Role != "" && !strings.EqualFold(q.Role, "primary") && !strings.EqualFold(q.Role, "auxiliary") {
		return nil, fakeStatusError(http.MethodGet, org+"/"+app+"/workflows", http.StatusBadRequest, "workflowengine: list workflows",
			fmt.Sprintf("'%s' is not a valid workflow role.", q.Role))
	}
	var out []WorkflowStatus
	for _, w := range f.Workflows {
		if q.Role != "" && !strings.EqualFold(w.Role, q.Role) {
			continue
		}
		if w.Namespace != org+"/"+app || (q.CollectionKey != "" && w.CollectionKey != q.CollectionKey) ||
			(len(q.Statuses) > 0 && !slices.Contains(q.Statuses, w.OverallStatus)) {
			continue
		}
		match := true
		for k, v := range q.Labels {
			match = match && w.Labels[k] == v
		}
		if match {
			cp := *w
			cp.Steps = slices.Clone(w.Steps)
			out = append(out, cp)
		}
	}
	slices.SortFunc(out, func(a, b WorkflowStatus) int {
		if a.CreatedAt != nil && b.CreatedAt != nil && !a.CreatedAt.Equal(*b.CreatedAt) {
			return b.CreatedAt.Compare(*a.CreatedAt)
		}
		return cmp.Compare(b.DatabaseID, a.DatabaseID)
	})
	return out, nil
}

// workflowID is the client's check: a non-GUID id never reaches the engine, whose route would answer 404.
func workflowID(id string) error {
	if !guid.Valid(id) {
		return fmt.Errorf("workflowengine: workflow id %q is not a GUID", id)
	}
	return nil
}

// Resume implements API with the engine's rules (Engine.cs:364-388, EngineRepository.Writes.cs:1960): unknown is
// 404; a workflow that is not Failed, Canceled, DependencyFailed, Requeued, Abandoned or Waiting (Enqueued,
// Processing, Held, Completed) is 409. The call is recorded; the resumed workflow goes back to Enqueued.
func (f *Fake) Resume(_ context.Context, org, app, id string, cascade bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	if err := workflowID(id); err != nil {
		return err
	}
	f.Resumed = append(f.Resumed, FakeResume{id, cascade})
	url := org + "/" + app + "/workflows/" + id + "/resume"
	w, ok := f.Workflows[id]
	if !ok || w == nil || w.Namespace != org+"/"+app {
		return fakeStatusError(http.MethodPost, url, http.StatusNotFound, "workflowengine: resume", "")
	}
	switch w.OverallStatus {
	case StatusFailed, StatusCanceled, StatusDependencyFailed, StatusRequeued, StatusAbandoned, StatusWaiting:
		w.OverallStatus = StatusEnqueued
		return nil
	}
	return fakeStatusError(http.MethodPost, url, http.StatusConflict, "workflowengine: resume",
		"Workflow is "+w.OverallStatus+" and cannot be resumed.")
}

// Cancel implements API with the engine's rules (Engine.cs:336-361): unknown is 404, an active workflow becomes
// Canceled, an already Canceled one stays so (200), any other terminal one is 409.
func (f *Fake) Cancel(_ context.Context, org, app, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	if err := workflowID(id); err != nil {
		return err
	}
	f.Canceled = append(f.Canceled, id)
	url := org + "/" + app + "/workflows/" + id + "/cancel"
	w, ok := f.Workflows[id]
	if !ok || w == nil || w.Namespace != org+"/"+app {
		return fakeStatusError(http.MethodPost, url, http.StatusNotFound, "workflowengine: cancel", "")
	}
	switch {
	case Active(w.OverallStatus):
		w.OverallStatus = StatusCanceled
	case w.OverallStatus != StatusCanceled:
		return fakeStatusError(http.MethodPost, url, http.StatusConflict, "workflowengine: cancel",
			"Workflow is "+w.OverallStatus+" and cannot be canceled.")
	}
	return nil
}
