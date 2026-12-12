package workflowengine

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"

	"altinn.studio/app-lib-go/internal/guid"
)

// Fake is an in-memory API for handler tests. Enqueue keeps the engine's idempotency rule (same key and
// fingerprint: the original workflows, Replayed; same key, other fingerprint: ErrIdempotencyConflict) and records
// each workflow as Enqueued. Collections are whatever the test puts in Collections; OnEnqueue can drive them.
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
	f.Enqueues = append(f.Enqueues, FakeEnqueue{org, app, idempotencyKey, collectionKey, r})
	fp := fingerprint(collectionKey, r)
	ns := org + "/" + app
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
	var out []WorkflowStatus
	for _, w := range f.Workflows {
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

// Resume implements API: records the call; the workflow, if known, goes back to Enqueued.
func (f *Fake) Resume(_ context.Context, _, _, id string, cascade bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Resumed = append(f.Resumed, FakeResume{id, cascade})
	if w, ok := f.Workflows[id]; ok {
		w.OverallStatus = StatusEnqueued
	}
	return nil
}

// Cancel implements API: records the call; the workflow, if known and active, becomes Canceled.
func (f *Fake) Cancel(_ context.Context, _, _, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Canceled = append(f.Canceled, id)
	if w, ok := f.Workflows[id]; ok && Active(w.OverallStatus) {
		w.OverallStatus = StatusCanceled
	}
	return nil
}
