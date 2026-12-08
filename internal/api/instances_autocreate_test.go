package api

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/storage/storagetest"
)

func TestAutoCreateForTask(t *testing.T) {
	files, err := appfiles.Load(os.DirFS("testdata/m1"), "App")
	if err != nil {
		t.Fatal(err)
	}
	yes, no := true, false
	form := func(id string, auto *bool, taskIDs []string) *dataType {
		dt := &dataType{ID: id, TaskIDs: taskIDs}
		dt.AppLogic = &struct {
			ClassRef   string `json:"classRef"`
			AutoCreate *bool  `json:"autoCreate"`
		}{ClassRef: "C." + id, AutoCreate: auto}
		return dt
	}
	tests := []struct {
		name     string
		types    []*dataType
		existing []string // data types the instance already has
		task     string
		want     []string
	}{
		{"bound to the task and missing", []*dataType{form("a", &yes, []string{"Task_1"})}, nil, "Task_1", []string{"a"}},
		{"already present", []*dataType{form("a", &yes, []string{"Task_1"})}, []string{"a"}, "Task_1", nil},
		{"bound to another task", []*dataType{form("a", &yes, []string{"Task_2"})}, nil, "Task_1", nil},
		{"autoCreate false", []*dataType{form("a", &no, []string{"Task_1"})}, nil, "Task_1", nil},
		{"autoCreate absent", []*dataType{form("a", nil, []string{"Task_1"})}, nil, "Task_1", nil},
		{"taskIds with several tasks", []*dataType{form("a", &yes, []string{"Task_1", "Task_3"})}, nil, "Task_3", []string{"a"}},
		{"no binding at all", []*dataType{form("a", &yes, nil)}, nil, "Task_1", nil},
		{"without app logic", []*dataType{{ID: "a", TaskIDs: []string{"Task_1"}}}, nil, "Task_1", nil},
		{"two types, one present", []*dataType{form("a", &yes, []string{"Task_1"}), form("b", &yes, []string{"Task_1"})}, []string{"a"}, "Task_1", []string{"b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := storagetest.New()
			s := &Server{storage: store, files: files}
			m := &appModel{dataTypes: tc.types, files: files, schemas: map[string]*formdata.Schema{}}
			ctx := context.Background()
			in, err := store.CreateInstance(ctx, "ttd", "go-form-app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range tc.existing {
				el, _ := store.CreateData(ctx, in.ID, id, "application/json", []byte("{}"), storage.DataOptions{})
				in.Data = append(in.Data, *el)
			}
			got, err := s.autoCreateForTask(ctx, m, in, tc.task)
			if err != nil {
				t.Fatal(err)
			}
			var types []string
			for _, c := range got {
				types = append(types, c.el.DataType)
				if c.el.ID == "" {
					t.Errorf("element without id")
				}
			}
			if len(types) != len(tc.want) || (len(types) > 0 && types[0] != tc.want[0]) {
				t.Fatalf("created %v, want %v", types, tc.want)
			}
			// A second call for the same task creates nothing.
			again, err := s.autoCreateForTask(ctx, m, in, tc.task)
			if err != nil || len(again) != 0 {
				t.Errorf("second call created %d (err %v)", len(again), err)
			}
			fresh, _ := store.GetInstance(ctx, in.ID)
			if len(fresh.Data) != len(tc.existing)+len(tc.want) {
				t.Errorf("Storage has %d elements, want %d", len(fresh.Data), len(tc.existing)+len(tc.want))
			}
		})
	}
}

// The v8 single "taskId" binds nothing, neither for auto creation nor for the task binding checks (owner decision).
func TestLegacyTaskIDIsNotRead(t *testing.T) {
	var dt dataType
	raw := `{"id":"a","taskId":"Task_1","appLogic":{"classRef":"C.a","autoCreate":true}}`
	if err := json.Unmarshal([]byte(raw), &dt); err != nil {
		t.Fatal(err)
	}
	if dt.autoCreatedIn("Task_1") || dt.boundTo("Task_1") || dt.taskBound() {
		t.Errorf("taskId bound the data type: %+v", dt)
	}
}
