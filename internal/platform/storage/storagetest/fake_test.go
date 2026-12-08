package storagetest_test

import (
	"context"
	"errors"
	"net/http"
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
