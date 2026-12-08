package api

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/storage/storagetest"
)

// filesWithDataTypes loads an app whose application metadata has the given data type objects.
func filesWithDataTypes(t *testing.T, dataTypes ...string) *appfiles.Files {
	t.Helper()
	meta := fmt.Sprintf(`{"id":"ttd/go-form-app","dataTypes":[%s]}`, strings.Join(dataTypes, ","))
	files, err := appfiles.Load(fstest.MapFS{"config/applicationmetadata.json": {Data: []byte(meta)}}, ".")
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestAutoCreateForTask(t *testing.T) {
	form := func(id, autoCreate, taskIDs string) string {
		return fmt.Sprintf(`{"id":%q,"taskIds":%s,"appLogic":{"classRef":"C.%s"%s}}`, id, taskIDs, id, autoCreate)
	}
	const yes, no, absent = `,"autoCreate":true`, `,"autoCreate":false`, ``
	tests := []struct {
		name     string
		types    []string
		existing []string // data types the instance already has
		task     string
		want     []string
	}{
		{"bound to the task and missing", []string{form("a", yes, `["Task_1"]`)}, nil, "Task_1", []string{"a"}},
		{"already present", []string{form("a", yes, `["Task_1"]`)}, []string{"a"}, "Task_1", nil},
		{"bound to another task", []string{form("a", yes, `["Task_2"]`)}, nil, "Task_1", nil},
		{"autoCreate false", []string{form("a", no, `["Task_1"]`)}, nil, "Task_1", nil},
		{"autoCreate absent", []string{form("a", absent, `["Task_1"]`)}, nil, "Task_1", nil},
		{"taskIds with several tasks", []string{form("a", yes, `["Task_1","Task_3"]`)}, nil, "Task_3", []string{"a"}},
		{"no binding at all", []string{form("a", yes, `null`)}, nil, "Task_1", nil},
		{"without app logic", []string{`{"id":"a","taskIds":["Task_1"]}`}, nil, "Task_1", nil},
		{"empty classRef is not form data", []string{`{"id":"a","taskIds":["Task_1"],"appLogic":{"classRef":"","autoCreate":true}}`}, nil, "Task_1", nil},
		{"two types, one present", []string{form("a", yes, `["Task_1"]`), form("b", yes, `["Task_1"]`)}, []string{"a"}, "Task_1", []string{"b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := storagetest.New()
			s := &Server{storage: store, files: filesWithDataTypes(t, tc.types...)}
			ctx := context.Background()
			in, err := store.CreateInstance(ctx, "ttd", "go-form-app", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}})
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range tc.existing {
				el, _ := store.CreateData(ctx, in.ID, id, "application/json", []byte("{}"), storage.DataOptions{})
				in.Data = append(in.Data, *el)
			}
			got, err := s.autoCreateForTask(ctx, in, tc.task)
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
			again, err := s.autoCreateForTask(ctx, in, tc.task)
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
	files := filesWithDataTypes(t, `{"id":"a","taskId":"Task_1","appLogic":{"classRef":"C.a","autoCreate":true}}`)
	dt := files.DataType("a")
	if autoCreatedIn(dt, "Task_1") || dt.BoundTo("Task_1") || dt.HasTaskBinding() {
		t.Errorf("taskId bound the data type: %+v", dt)
	}
}
