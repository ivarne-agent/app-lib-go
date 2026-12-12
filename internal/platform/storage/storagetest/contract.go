package storagetest

import (
	"context"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
)

// ContractConfig names the app and party a contract run uses. The app needs a JSON data type DataType bound to
// TaskID in its application metadata when api talks to a real Storage.
type ContractConfig struct {
	Org, App string
	PartyID  string
	DataType string
	TaskID   string
}

// Contract runs the flow the handlers rely on against api and fails t when it behaves differently from what
// the handlers expect: create an instance in a task, add, read, replace and delete form data, list active
// instances, set data values and presentation texts, delete. ctx must carry whatever authentication api needs.
// Everything it creates is deleted again.
func Contract(t *testing.T, ctx context.Context, api storage.API, cfg ContractConfig) {
	t.Helper()
	flow := 2
	started := time.Now().UTC().Truncate(time.Second)
	created, err := api.CreateInstance(ctx, cfg.Org, cfg.App, instance.Instance{
		InstanceOwner: instance.InstanceOwner{PartyID: cfg.PartyID},
		Process: &instance.ProcessState{
			Started: &started, StartEvent: "StartEvent_1",
			CurrentTask: &instance.ProcessElementInfo{
				Flow: &flow, Started: &started, ElementID: cfg.TaskID, Name: "Skjema", AltinnTaskType: "data",
				FlowType: "CompleteCurrentMoveToNext",
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateInstance: %v", err)
	}
	id := created.ID
	t.Cleanup(func() {
		if _, err := api.DeleteInstance(ctx, id, true); err != nil {
			t.Logf("cleanup: delete instance %s: %v", id, err)
		}
	})

	if _, _, err := instance.SplitID(id); err != nil || !strings.HasPrefix(id, cfg.PartyID+"/") {
		t.Fatalf("instance id %q", id)
	}
	if created.InstanceOwner.PartyID != cfg.PartyID || created.Org != cfg.Org || created.AppID != cfg.Org+"/"+cfg.App {
		t.Errorf("created = %+v", created)
	}
	if created.Created == nil || created.Status == nil || created.Status.ReadStatus != instance.ReadStatusUnread {
		t.Errorf("created status/time = %+v %+v", created.Created, created.Status)
	}
	assertTask := func(in *instance.Instance) {
		t.Helper()
		ct := in.Process.CurrentTask
		if in.Process == nil || ct == nil || ct.ElementID != cfg.TaskID || ct.AltinnTaskType != "data" ||
			ct.Flow == nil || *ct.Flow != 2 || in.Process.StartEvent != "StartEvent_1" {
			t.Errorf("process = %+v", in.Process)
		}
	}
	assertTask(created)

	got, err := api.GetInstance(ctx, id)
	if err != nil || got.ID != id || len(got.Data) != 0 {
		t.Fatalf("GetInstance = %+v, %v", got, err)
	}
	assertTask(got)

	form := []byte(`{"navn":"Ola"}`)
	el, err := api.CreateData(ctx, id, cfg.DataType, "application/json", form, storage.DataOptions{})
	if err != nil {
		t.Fatalf("CreateData: %v", err)
	}
	if el.ID == "" || el.DataType != cfg.DataType || el.ContentType != "application/json" || el.Size != int64(len(form)) || el.InstanceGUID != got.GUID() {
		t.Errorf("created element = %+v", el)
	}
	content, err := api.GetData(ctx, id, el.ID)
	if err != nil || string(content.Bytes) != string(form) || !strings.HasPrefix(content.ContentType, "application/json") {
		t.Fatalf("GetData = %+v, %v", content, err)
	}

	updated := []byte(`{"navn":"Kari","etternavn":"Nordmann"}`)
	el2, err := api.ReplaceData(ctx, id, el.ID, "application/json", updated, storage.DataOptions{})
	if err != nil || el2.ID != el.ID || el2.Size != int64(len(updated)) {
		t.Fatalf("ReplaceData = %+v, %v", el2, err)
	}
	if el2.BlobVersionID == el.BlobVersionID {
		t.Errorf("blob version did not change: %q", el2.BlobVersionID)
	}
	if content, err = api.GetData(ctx, id, el.ID); err != nil || string(content.Bytes) != string(updated) {
		t.Fatalf("GetData after replace = %+v, %v", content, err)
	}

	tagged := *el2
	tagged.Tags = []string{"contract"}
	el3, err := api.UpdateDataElement(ctx, id, tagged)
	if err != nil || el3.ID != el.ID || len(el3.Tags) != 1 || el3.Tags[0] != "contract" || el3.Size != el2.Size || el3.BlobVersionID != el2.BlobVersionID {
		t.Fatalf("UpdateDataElement = %+v, %v", el3, err)
	}
	changed := tagged
	changed.DataType = cfg.DataType + "-changed"
	if _, err := api.UpdateDataElement(ctx, id, changed); !httpx.IsStatus(err, 400) {
		t.Errorf("UpdateDataElement with another data type: %v, want 400", err)
	}
	if got, err = api.GetInstance(ctx, id); err != nil || len(got.Data) != 1 || got.Data[0].ID != el.ID || len(got.Data[0].Tags) != 1 {
		t.Fatalf("instance data after create = %+v, %v", got, err)
	}

	active, err := api.ActiveInstances(ctx, cfg.Org, cfg.App, atoi(t, cfg.PartyID))
	if err != nil || !containsInstance(active, id) {
		t.Errorf("ActiveInstances missing %s: %v %v", id, ids(active), err)
	}

	withVals, err := api.UpdateDataValues(ctx, id, map[string]string{"navn": "Kari"})
	if err != nil || withVals.DataValues["navn"] != "Kari" {
		t.Errorf("UpdateDataValues = %+v, %v", withVals, err)
	}
	withText, err := api.UpdatePresentationTexts(ctx, id, map[string]string{"title": "Skjema"})
	if err != nil || withText.PresentationTexts["title"] != "Skjema" {
		t.Errorf("UpdatePresentationTexts = %+v, %v", withText, err)
	}

	if err := api.DeleteData(ctx, id, el.ID, false); err != nil {
		t.Fatalf("DeleteData: %v", err)
	}
	if _, err := api.GetData(ctx, id, el.ID); !httpx.IsStatus(err, 404) {
		t.Errorf("GetData after delete: %v, want 404", err)
	}
	if got, err = api.GetInstance(ctx, id); err != nil || len(got.Data) != 0 {
		t.Errorf("instance data after delete = %+v, %v", got, err)
	}

	if _, err := api.GetInstance(ctx, cfg.PartyID+"/00000000-0000-4000-8000-000000000000"); !httpx.IsStatus(err, 404) {
		t.Errorf("GetInstance of unknown id: %v, want 404", err)
	}
}

func atoi(t *testing.T, s string) int {
	t.Helper()
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			t.Fatalf("party id %q", s)
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func containsInstance(list []instance.Instance, id string) bool {
	for _, in := range list {
		if in.ID == id {
			return true
		}
	}
	return false
}

func ids(list []instance.Instance) []string {
	out := make([]string, 0, len(list))
	for _, in := range list {
		out = append(out, in.ID)
	}
	return out
}
