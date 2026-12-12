package workflowengine

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/internal/httpx"
)

const testInstanceGUID = "11111111-2222-3333-4444-555555555555"

func validRequest() EnqueueRequest {
	ref := "a"
	return EnqueueRequest{
		Context: AppContext{Org: "ttd", App: "app", InstanceOwnerPartyID: 1, InstanceGUID: testInstanceGUID, CallbackToken: "t"},
		Workflows: []Workflow{{Ref: &ref, OperationID: "wf", Steps: []Step{
			{OperationID: "s", Command: AppCommand("key", nil)},
		}}},
	}
}

func TestFakeEnqueueRefusesWhatEngineRefuses(t *testing.T) {
	ref := func(s string) *string { return &s }
	cases := map[string]func(r *EnqueueRequest){
		"no workflows":        func(r *EnqueueRequest) { r.Workflows = nil },
		"no org":              func(r *EnqueueRequest) { r.Context.Org = "" },
		"no app":              func(r *EnqueueRequest) { r.Context.App = " " },
		"no party":            func(r *EnqueueRequest) { r.Context.InstanceOwnerPartyID = 0 },
		"no instance guid":    func(r *EnqueueRequest) { r.Context.InstanceGUID = "" },
		"empty instance guid": func(r *EnqueueRequest) { r.Context.InstanceGUID = "00000000-0000-0000-0000-000000000000" },
		"no callback token":   func(r *EnqueueRequest) { r.Context.CallbackToken = "" },
		"no steps":            func(r *EnqueueRequest) { r.Workflows[0].Steps = nil },
		"51 steps":            func(r *EnqueueRequest) { r.Workflows[0].Steps = make([]Step, 51) },
		"blank workflow op":   func(r *EnqueueRequest) { r.Workflows[0].OperationID = "  " },
		"long workflow op":    func(r *EnqueueRequest) { r.Workflows[0].OperationID = strings.Repeat("x", 101) },
		"blank step op":       func(r *EnqueueRequest) { r.Workflows[0].Steps[0].OperationID = "" },
		"long step op":        func(r *EnqueueRequest) { r.Workflows[0].Steps[0].OperationID = strings.Repeat("x", 101) },
		"empty command type":  func(r *EnqueueRequest) { r.Workflows[0].Steps[0].Command.Type = "" },
		"webhook command":     func(r *EnqueueRequest) { r.Workflows[0].Steps[0].Command.Type = "webhook" },
		"no command key":      func(r *EnqueueRequest) { r.Workflows[0].Steps[0].Command.Data.CommandKey = "" },
		"unknown ref":         func(r *EnqueueRequest) { r.Workflows[0].DependsOn = []string{"nope"} },
		"unknown workflow id": func(r *EnqueueRequest) { r.Workflows[0].DependsOn = []string{"99999999-2222-3333-4444-555555555555"} },
		"self reference":      func(r *EnqueueRequest) { r.Workflows[0].DependsOn = []string{"a"} },
		"duplicate ref":       func(r *EnqueueRequest) { w := r.Workflows[0]; r.Workflows = append(r.Workflows, w) },
		"cycle": func(r *EnqueueRequest) {
			b := r.Workflows[0]
			b.Ref, b.DependsOn = ref("b"), []string{"a"}
			r.Workflows[0].DependsOn = []string{"b"}
			r.Workflows = append(r.Workflows, b)
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			f := NewFake()
			r := validRequest()
			mutate(&r)
			_, err := f.Enqueue(context.Background(), "ttd", "app", "k", "", r)
			if !httpx.IsStatus(err, http.StatusBadRequest) {
				t.Fatalf("err = %v, want a 400 *httpx.Error", err)
			}
			if len(f.Enqueues) != 0 || len(f.Workflows) != 0 {
				t.Errorf("a refused enqueue was recorded: %+v", f.Enqueues)
			}
		})
	}
}

func TestFakeEnqueueAcceptsValid(t *testing.T) {
	f := NewFake()
	r := validRequest()
	r.Workflows[0].Steps = make([]Step, 50)
	for i := range r.Workflows[0].Steps {
		r.Workflows[0].Steps[i] = Step{OperationID: strings.Repeat("x", 100), Command: AppCommand("k", nil)}
	}
	out, err := f.Enqueue(context.Background(), "ttd", "app", "k", "", r)
	if err != nil {
		t.Fatal(err)
	}
	// A dependsOn on a known id and on a ref of the batch is fine.
	r2 := validRequest()
	b := r2.Workflows[0]
	b.Ref, b.DependsOn = nil, []string{"a", out.Workflows[0].DatabaseID}
	r2.Workflows = append(r2.Workflows, b)
	if _, err := f.Enqueue(context.Background(), "ttd", "app", "k2", "", r2); err != nil {
		t.Fatal(err)
	}
}

func TestFakeResumeAndCancelStatuses(t *testing.T) {
	ctx := context.Background()
	f := NewFake()
	id := func(n string) string { return "00000000-0000-0000-0000-00000000000" + n }
	for n, st := range map[string]string{"1": StatusFailed, "2": StatusProcessing, "3": StatusCompleted, "4": StatusCanceled} {
		f.Workflows[id(n)] = &WorkflowStatus{DatabaseID: id(n), Namespace: "ttd/app", OverallStatus: st}
	}
	unknown := id("9")

	if err := f.Resume(ctx, "ttd", "app", unknown, false); !httpx.IsStatus(err, http.StatusNotFound) {
		t.Errorf("resume unknown = %v, want 404", err)
	}
	if err := f.Resume(ctx, "ttd", "app", id("2"), false); !httpx.IsStatus(err, http.StatusConflict) {
		t.Errorf("resume processing = %v, want 409", err)
	}
	if err := f.Resume(ctx, "ttd", "app", id("3"), false); !httpx.IsStatus(err, http.StatusConflict) {
		t.Errorf("resume completed = %v, want 409", err)
	}
	if err := f.Resume(ctx, "ttd", "app", id("1"), false); err != nil || f.Workflows[id("1")].OverallStatus != StatusEnqueued {
		t.Errorf("resume failed = %v, status %s", err, f.Workflows[id("1")].OverallStatus)
	}

	if err := f.Cancel(ctx, "ttd", "app", unknown); !httpx.IsStatus(err, http.StatusNotFound) {
		t.Errorf("cancel unknown = %v, want 404", err)
	}
	if err := f.Cancel(ctx, "ttd", "app", "not-a-guid"); err == nil {
		t.Error("cancel of a non-GUID id succeeded; the client refuses it")
	}
	if err := f.Cancel(ctx, "ttd", "app", id("3")); !httpx.IsStatus(err, http.StatusConflict) {
		t.Errorf("cancel completed = %v, want 409", err)
	}
	for range 2 { // repeated cancel stays ok
		if err := f.Cancel(ctx, "ttd", "app", id("2")); err != nil {
			t.Errorf("cancel processing = %v", err)
		}
	}
	if f.Workflows[id("2")].OverallStatus != StatusCanceled {
		t.Errorf("status = %s", f.Workflows[id("2")].OverallStatus)
	}
}

func TestFakeListWorkflowsRole(t *testing.T) {
	ctx := context.Background()
	f := NewFake()
	f.Workflows["a"] = &WorkflowStatus{DatabaseID: "a", Namespace: "ttd/app", Role: "Primary"}
	f.Workflows["b"] = &WorkflowStatus{DatabaseID: "b", Namespace: "ttd/app", Role: "Auxiliary"}
	for role, want := range map[string]string{"primary": "a", "Auxiliary": "b"} {
		got, err := f.ListWorkflows(ctx, "ttd", "app", ListQuery{Role: role})
		if err != nil || len(got) != 1 || got[0].DatabaseID != want {
			t.Errorf("role %q = %+v, %v; want only %s", role, got, err, want)
		}
	}
	if got, _ := f.ListWorkflows(ctx, "ttd", "app", ListQuery{}); len(got) != 2 {
		t.Errorf("no role filter = %d workflows", len(got))
	}
	if _, err := f.ListWorkflows(ctx, "ttd", "app", ListQuery{Role: "bogus"}); !httpx.IsStatus(err, http.StatusBadRequest) {
		t.Errorf("unknown role = %v, want 400", err)
	}
}
