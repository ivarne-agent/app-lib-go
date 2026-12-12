//go:build integration

package workflowengine

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/guid"
)

// Run with: go test -tags integration ./internal/platform/workflowengine (needs the localtest-v2 stack with the
// workflow engine, see docs/m0-localtest-runbook.md).
//
// The workflow goes to a namespace no app serves: its callback reaches the front door, which answers 404 without
// the non-retryable marker, so the engine keeps retrying it until the test cancels it.

func engineURL() string {
	if v := os.Getenv("WORKFLOW_ENGINE_URL"); v != "" {
		return v
	}
	return "http://workflow-engine.local.altinn.cloud:8000/api/v1/"
}

func TestIntegrationEnqueueReadCancel(t *testing.T) {
	c, err := New(Options{BaseURL: engineURL()})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	const org, app = "ttd", "go-wp2-probe"
	if _, err := c.Collection(ctx, org, app, guid.New()); err != nil {
		t.Skipf("workflow engine not reachable: %v", err)
	}

	instanceGUID := guid.New()
	key := "go-wp2-probe-" + instanceGUID
	payload, state := `{"$type":"probe"}`, `{"payload":"{}","signature":"","secretId":"none"}`
	req := EnqueueRequest{
		Labels:  map[string]string{"processNextTargetTask": "Task_1"},
		Context: AppContext{Org: org, App: app, InstanceOwnerPartyID: 530001, InstanceGUID: instanceGUID, CallbackToken: "not-a-token"},
		Workflows: []Workflow{{
			OperationID: "Go WP2 probe",
			Steps: []Step{{OperationID: "Probe", Command: Command{Type: CommandTypeApp, MaxExecutionTime: ptr(TimeSpan(10 * time.Second)),
				Data: CommandData{CommandKey: "Probe", Payload: &payload}}, Labels: map[string]string{"processNextElement": "Task_1"}}},
			State:          &state,
			DependsOnHeads: true,
		}},
	}
	got, err := c.Enqueue(ctx, org, app, key, instanceGUID, req)
	if err != nil {
		t.Fatal(err)
	}
	id := got.Workflows[0].DatabaseID
	t.Cleanup(func() { _ = c.Cancel(context.Background(), org, app, id) })
	if got.Replayed || got.Workflows[0].Namespace != org+"/"+app {
		t.Fatalf("enqueued %+v", got)
	}

	// The same key and fingerprint join the workflow, even with another token; another fingerprint is a conflict.
	again := req
	again.Context.CallbackToken = "another-token"
	replay, err := c.Enqueue(ctx, org, app, key, instanceGUID, again)
	if err != nil || !replay.Replayed || replay.Workflows[0].DatabaseID != id {
		t.Fatalf("replay %+v, %v", replay, err)
	}
	other := req
	other.Workflows = []Workflow{req.Workflows[0]}
	other.Workflows[0].OperationID = "Go WP2 probe, changed"
	if _, err := c.Enqueue(ctx, org, app, key, instanceGUID, other); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("conflict: %v", err)
	}

	col, err := c.Collection(ctx, org, app, instanceGUID)
	if err != nil || col == nil || col.Key != instanceGUID || len(col.Heads) != 1 || col.Heads[0].DatabaseID != id ||
		!Active(col.Heads[0].Status) || col.Heads[0].Labels["processNextTargetTask"] != "Task_1" {
		t.Fatalf("collection %+v, %v", col, err)
	}
	list, err := c.ListWorkflows(ctx, org, app, ListQuery{CollectionKey: instanceGUID})
	if err != nil || len(list) != 1 || list[0].DatabaseID != id || list[0].InitialState != nil ||
		list[0].IdempotencyKey != key || len(list[0].Steps) != 1 || list[0].Steps[0].Labels["processNextElement"] != "Task_1" {
		t.Fatalf("list %+v, %v", list, err)
	}
	withState, err := c.ListWorkflows(ctx, org, app, ListQuery{CollectionKey: instanceGUID, IncludeState: true})
	if err != nil || len(withState) != 1 || withState[0].InitialState == nil || *withState[0].InitialState != state {
		t.Fatalf("list with state %+v, %v", withState, err)
	}
	if none, err := c.ListWorkflows(ctx, org, app, ListQuery{CollectionKey: guid.New()}); err != nil || len(none) != 0 {
		t.Fatalf("empty list %+v, %v", none, err)
	}
	if w, err := c.Workflow(ctx, org, app, id); err != nil || w == nil || w.OperationID != "Go WP2 probe" {
		t.Fatalf("workflow %+v, %v", w, err)
	}
	if w, err := c.Workflow(ctx, org, app, guid.New()); err != nil || w != nil {
		t.Fatalf("unknown workflow %+v, %v", w, err)
	}

	// Cancel, wait for the head to settle, resume it and cancel it again.
	if err := c.Cancel(ctx, org, app, id); err != nil {
		t.Fatal(err)
	}
	waitStatus(ctx, t, c, org, app, instanceGUID, StatusCanceled)
	if err := c.Resume(ctx, org, app, id, true); err != nil {
		t.Fatal(err)
	}
	if err := c.Cancel(ctx, org, app, id); err != nil {
		t.Fatal(err)
	}
	waitStatus(ctx, t, c, org, app, instanceGUID, StatusCanceled)
}

func waitStatus(ctx context.Context, t *testing.T, c *Client, org, app, key, status string) {
	t.Helper()
	for {
		col, err := c.Collection(ctx, org, app, key)
		if err != nil {
			t.Fatal(err)
		}
		if len(col.Heads) == 1 && col.Heads[0].Status == status {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("head never became %s: %+v", status, col.Heads)
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func ptr[T any](v T) *T { return &v }
