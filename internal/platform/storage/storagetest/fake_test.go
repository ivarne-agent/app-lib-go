package storagetest_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/storage/storagetest"
)

func TestFakeSatisfiesContract(t *testing.T) {
	storagetest.Contract(t, context.Background(), storagetest.New(), storagetest.ContractConfig{
		Org: "ttd", App: "go-form-app", PartyID: "530001", DataType: "skjema", TaskID: "Task_1",
	})
}

func TestFakeHardDeleteRemovesAndSoftDeleteHidesFromActive(t *testing.T) {
	f := storagetest.New()
	ctx := context.Background()
	a, _ := f.CreateInstance(ctx, "ttd", "app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
	b, _ := f.CreateInstance(ctx, "ttd", "app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
	other, _ := f.CreateInstance(ctx, "ttd", "other", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
	_ = other
	if _, err := f.DeleteInstance(ctx, a.ID, false); err != nil {
		t.Fatal(err)
	}
	active, _ := f.ActiveInstances(ctx, "ttd", "app", 1)
	if len(active) != 1 || active[0].ID != b.ID {
		t.Errorf("active = %v", active)
	}
	if _, err := f.DeleteInstance(ctx, b.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := f.GetInstance(ctx, b.ID); !httpx.IsStatus(err, http.StatusNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestFakeRejectsTemplateWithoutOwnerAndInjectsFailures(t *testing.T) {
	f := storagetest.New()
	ctx := context.Background()
	if _, err := f.CreateInstance(ctx, "ttd", "app", instance.Instance{}); !httpx.IsStatus(err, 400) {
		t.Errorf("err = %v", err)
	}
	boom := &httpx.Error{Status: 503}
	f.Fail = func(op string) error {
		if op == "GetInstance" {
			return boom
		}
		return nil
	}
	if _, err := f.GetInstance(ctx, "1/x"); !errors.Is(err, boom) {
		t.Errorf("err = %v", err)
	}
	if len(f.Calls) != 2 || f.Calls[1] != "GetInstance" {
		t.Errorf("calls = %v", f.Calls)
	}
}

func TestFakeDataValuesAndTextsMergeAndRemove(t *testing.T) {
	f := storagetest.New()
	ctx := context.Background()
	in, _ := f.CreateInstance(ctx, "ttd", "app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
	_, _ = f.UpdateDataValues(ctx, in.ID, map[string]string{"a": "1", "b": "2"})
	got, _ := f.UpdateDataValues(ctx, in.ID, map[string]string{"a": ""})
	if len(got.DataValues) != 1 || got.DataValues["b"] != "2" {
		t.Errorf("values = %v", got.DataValues)
	}
}

func TestFakeProcessUpdates(t *testing.T) {
	f := storagetest.New()
	ctx := context.Background()
	in, _ := f.CreateInstance(ctx, "ttd", "app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
	got, err := f.UpdateProcess(ctx, in.ID, instance.ProcessState{StartEvent: "S", CurrentTask: &instance.ProcessElementInfo{ElementID: "Task_1"}})
	if err != nil || got.Process.CurrentTask.ElementID != "Task_1" {
		t.Fatalf("%+v %v", got, err)
	}
	got, err = f.UpdateProcessAndEvents(ctx, in.ID, instance.ProcessStateUpdate{State: &instance.ProcessState{EndEvent: "End"}})
	if err != nil || got.Process.EndEvent != "End" {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := f.UpdateProcessAndEvents(ctx, in.ID, instance.ProcessStateUpdate{}); !httpx.IsStatus(err, 400) {
		t.Errorf("err = %v", err)
	}
}

var _ storage.API = (*storagetest.Fake)(nil)

func TestFakePaginatesAndStopsAtPageLimit(t *testing.T) {
	f := storagetest.New()
	ctx := context.Background()
	for range 5 {
		if _, err := f.CreateInstance(ctx, "ttd", "app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}}); err != nil {
			t.Fatal(err)
		}
	}
	f.PageSize = 2
	got, err := f.QueryInstances(ctx, nil)
	if err != nil || len(got) != 5 {
		t.Fatalf("got %d, %v", len(got), err)
	}
	if n := len(f.Calls); n != 5+3 { // 5 creates, 3 pages
		t.Errorf("calls = %d, want 8", n)
	}
	f.MaxPages = 2
	var limit *storage.PageLimitError
	if _, err := f.QueryInstances(ctx, nil); !errors.As(err, &limit) || limit.Limit != 2 {
		t.Errorf("err = %v", err)
	}
}

func TestFakeRequireTokenFailsWith401AndRecordsTokens(t *testing.T) {
	f := storagetest.New()
	f.RequireToken = true
	if _, err := f.CreateInstance(context.Background(), "ttd", "app", instance.Instance{}); !httpx.IsStatus(err, http.StatusUnauthorized) {
		t.Errorf("without token: %v", err)
	}
	f.TokenFromContext = func(ctx context.Context) (string, bool) { v, ok := ctx.Value(ctxKey{}).(string); return v, ok }
	a, err := f.CreateInstance(storage.WithUserToken(context.Background(), "A"), "ttd", "app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.GetInstance(context.WithValue(context.Background(), ctxKey{}, "B"), a.ID); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range f.Record() {
		got = append(got, c.Op+":"+c.Token+":"+c.InstanceID)
	}
	want := []string{"CreateInstance::", "CreateInstance:A:", "GetInstance:B:" + a.ID}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("record = %v", got)
	}
}

type ctxKey struct{}

func TestFakeFindsInstanceByGUIDIgnoringPartyLikeStorage(t *testing.T) {
	f := storagetest.New()
	ctx := context.Background()
	a, _ := f.CreateInstance(ctx, "ttd", "app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
	got, err := f.GetInstance(ctx, "2/"+a.GUID())
	if err != nil || got.ID != a.ID {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestFakeRejectsMalformedIDsWithPlainError(t *testing.T) {
	f := storagetest.New()
	_, err := f.GetInstance(context.Background(), "1/not-a-guid")
	var he *httpx.Error
	if err == nil || errors.As(err, &he) {
		t.Errorf("err = %v, want a plain error like the real client", err)
	}
}

func newDataFake(t *testing.T) (*storagetest.Fake, *instance.Instance, *instance.DataElement) {
	t.Helper()
	f := storagetest.New()
	ctx := context.Background()
	in, err := f.CreateInstance(ctx, "ttd", "app", instance.Instance{
		InstanceOwner: instance.InstanceOwner{PartyID: "1"},
		Process:       &instance.ProcessState{StartEvent: "S", CurrentTask: &instance.ProcessElementInfo{ElementID: "Task_1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	el, err := f.CreateData(ctx, in.ID, "vedlegg", "text/plain", []byte("x"), storage.DataOptions{Filename: "a+b %41 æ.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if el.Filename != "a+b %41 æ.txt" {
		t.Errorf("filename = %q", el.Filename)
	}
	return f, in, el
}

func TestFakeUpdateDataElementCopiesOnlyStorageProperties(t *testing.T) {
	f, in, el := newDataFake(t)
	ctx := context.Background()
	upd := *el
	upd.Tags = []string{"x"}
	upd.Locked = true
	upd.Filename, upd.Size, upd.ContentType = "evil", 99, "application/evil"
	got, err := f.UpdateDataElement(ctx, in.ID, upd)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tags) != 1 || got.Tags[0] != "x" || !got.Locked || got.Filename != el.Filename || got.Size != el.Size || got.ContentType != el.ContentType || got.BlobVersionID != el.BlobVersionID {
		t.Errorf("got %+v", got)
	}
	// The lock is ignored by Update, as Storage's controller sets IgnoreLock.
	upd.Tags = nil
	if got, err = f.UpdateDataElement(ctx, in.ID, upd); err != nil || len(got.Tags) != 0 {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestFakeUpdateDataElementRefusals(t *testing.T) {
	f, in, el := newDataFake(t)
	ctx := context.Background()
	other := func(mod func(*instance.DataElement)) instance.DataElement { e := *el; mod(&e); return e }
	for name, tc := range map[string]struct {
		el   instance.DataElement
		want int
	}{
		"id mismatch":       {other(func(e *instance.DataElement) { e.ID = "de09c372-b082-4aab-8d78-de26239e9c4c" }), 404},
		"instance mismatch": {other(func(e *instance.DataElement) { e.InstanceGUID = "de09c372-b082-4aab-8d78-de26239e9c4c" }), 400},
		"no instance guid":  {other(func(e *instance.DataElement) { e.InstanceGUID = "" }), 400},
		"no id":             {other(func(e *instance.DataElement) { e.ID = "" }), 400},
		"data type changed": {other(func(e *instance.DataElement) { e.DataType = "annet" }), 400},
	} {
		if _, err := f.UpdateDataElement(ctx, in.ID, tc.el); !httpx.IsStatus(err, tc.want) {
			t.Errorf("%s: err = %v, want %d", name, err, tc.want)
		}
	}
	if _, err := f.UpdateProcess(ctx, in.ID, instance.ProcessState{StartEvent: "S", Status: instance.ProcessStatusProcessing}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.UpdateDataElement(ctx, in.ID, *el); !httpx.IsStatus(err, 409) {
		t.Errorf("while processing: %v", err)
	}
}

func TestFakeTaskBindings(t *testing.T) {
	f, in, el := newDataFake(t)
	ctx := context.Background()
	f.TaskBindings = map[string][]string{"vedlegg": {"Task_2"}, "annet": {"Task_1"}}
	conflict := func(op string, err error) {
		t.Helper()
		var he *httpx.Error
		if !errors.As(err, &he) || he.Status != 409 || he.Problem == nil || he.Problem.Type != "task_binding_conflict" {
			t.Errorf("%s: err = %v, want 409 task_binding_conflict", op, err)
		}
	}
	_, err := f.CreateData(ctx, in.ID, "vedlegg", "text/plain", []byte("x"), storage.DataOptions{})
	conflict("create", err)
	_, err = f.ReplaceData(ctx, in.ID, el.ID, "text/plain", []byte("y"), storage.DataOptions{})
	conflict("replace", err)
	_, err = f.UpdateDataElement(ctx, in.ID, *el)
	conflict("update", err)
	conflict("delete", f.DeleteData(ctx, in.ID, el.ID, false))
	if _, err := f.CreateData(ctx, in.ID, "annet", "text/plain", []byte("x"), storage.DataOptions{}); err != nil {
		t.Errorf("bound to the current task: %v", err)
	}
	if _, err := f.CreateData(ctx, in.ID, "fri", "text/plain", []byte("x"), storage.DataOptions{}); err != nil {
		t.Errorf("unbound type: %v", err)
	}
	// After the process ended, only a delayed-delete type may be deleted.
	end := time.Now()
	if _, err := f.UpdateProcess(ctx, in.ID, instance.ProcessState{StartEvent: "S", Ended: &end, EndEvent: "End"}); err != nil {
		t.Fatal(err)
	}
	conflict("delete after end", f.DeleteData(ctx, in.ID, el.ID, false))
	f.AutoDeleteOnProcessEnd = map[string]bool{"vedlegg": true}
	if err := f.DeleteData(ctx, in.ID, el.ID, false); err != nil {
		t.Errorf("autoDeleteOnProcessEnd after end: %v", err)
	}
}
