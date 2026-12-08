package storagetest_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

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
