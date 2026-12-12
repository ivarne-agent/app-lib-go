package api_test

import (
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"testing"

	"altinn.studio/app-lib-go/internal/workflow"
)

// side1With is ui/Task_1/layouts/Side1.json of the fixture with components changed by id.
func side1With(t *testing.T, change map[string]func(map[string]any)) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/process-app/App/ui/Task_1/layouts/Side1.json")
	if err != nil {
		t.Fatal(err)
	}
	var l map[string]any
	if err := json.Unmarshal(raw, &l); err != nil {
		t.Fatal(err)
	}
	for _, c := range l["data"].(map[string]any)["layout"].([]any) {
		comp := c.(map[string]any)
		if fn := change[comp["id"].(string)]; fn != nil {
			fn(comp)
		}
	}
	b, _ := json.Marshal(l)
	return string(b)
}

// dataTypeOf returns the data type object of the metadata with the id.
func dataTypeOf(meta map[string]any, id string) map[string]any {
	for _, dt := range meta["dataTypes"].([]any) {
		if m := dt.(map[string]any); m["id"] == id {
			return m
		}
	}
	return nil
}

// openAnswer opens the state of a callback's 200 answer.
func openAnswer(t *testing.T, guid string, c stepCall) workflow.State {
	t.Helper()
	var resp struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(c.Body, &resp); err != nil {
		t.Fatal(err)
	}
	st, err := workflow.Open(testCodes, resp.State, "530001/"+guid, driverBase)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func callsOf(calls []stepCall, workflow, key string) []stepCall {
	var out []stepCall
	for _, c := range calls {
		if c.Workflow == workflow && c.Key == key {
			out = append(out, c)
		}
	}
	return out
}

// TestCallbackReplayedStep: a step sent twice (its first answer lost) with the same step id and incoming state
// changes Storage once; the second answer continues from what Storage has. A replayed acquire joins the primary
// workflow its first attempt enqueued.
func TestCallbackReplayedStep(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, el := e.instantiate()
	e.fill(guid, el, dataJa)
	e.drv.setHook(func(s stepInfo) stepAction {
		return stepAction{Twice: s.Key == "AcquireProcessingStatus" || s.Workflow == "Process next: Task_1 -> Task_2" && s.Key == "CommitProcessState"}
	})
	e.mustNext(guid, "")

	if fes := enqueues(e); len(fes) != 3 || fes[1].IdempotencyKey != fes[2].IdempotencyKey || len(e.drv.workflows()) != 2 {
		t.Errorf("%d enqueues, %d workflows: the replayed acquire did not join its primary", len(fes), len(e.drv.workflows()))
	}

	calls := callsOf(e.drv.callLog(), "Process next: Task_1 -> Task_2", "CommitProcessState")
	if len(calls) != 2 || calls[0].StepID != calls[1].StepID || calls[0].StateIn != calls[1].StateIn {
		t.Fatalf("%d calls of the step", len(calls))
	}
	if !slices.Equal(calls[0].Ops, []string{"Mutate"}) || len(calls[1].Ops) < 2 || calls[1].Ops[0] != "Mutate" || calls[1].Ops[1] != "GetInstanceVersioned" {
		t.Errorf("Storage calls of the two attempts: %v, %v (the replay reads the instance again)", calls[0].Ops, calls[1].Ops)
	}
	first, second := openAnswer(t, guid, calls[0]), openAnswer(t, guid, calls[1])
	if first.InstanceVersion != second.InstanceVersion || first.ProcessStateVersion != second.ProcessStateVersion {
		t.Errorf("versions %d/%d then %d/%d", first.InstanceVersion, first.ProcessStateVersion, second.InstanceVersion, second.ProcessStateVersion)
	}
	if second.Instance.Process.CurrentTask.ElementID != "Task_2" || len(second.FormData) != 1 || string(second.FormData[0].Data) != string(first.FormData[0].Data) {
		t.Errorf("replayed state %+v", second)
	}
	if got := eventTypes(e.store.Events("530001/" + guid)); !slices.Equal(got, []string{"process_EndTask(Task_1)", "process_StartTask(Task_2)"}) {
		t.Errorf("events %v", got)
	}
	if in, _ := e.instance(guid); in.Process.CurrentTask.ElementID != "Task_2" || in.Process.Status != "idle" {
		t.Errorf("process %+v", in.Process)
	}
}

// TestTaskEndRemovesHiddenData: CommonTaskFinalization removes hidden values, hidden rows and row ids when a task
// completes; an abandoned task keeps its data; AppSettings__RemoveHiddenData=false keeps hidden data.
func TestTaskEndRemovesHiddenData(t *testing.T) {
	layout := side1With(t, map[string]func(map[string]any){
		"etternavn": func(c map[string]any) { c["hidden"] = []any{"equals", []any{"dataModel", "alder"}, 99.0} },
		"varer":     func(c map[string]any) { c["hiddenRow"] = []any{"equals", []any{"dataModel", "varer.navn"}, "skjult"} },
	})
	// skjema bound to Task_2 too, so that a finalization of Task_2 would touch it.
	bothTasks := func(m map[string]any) { dataTypeOf(m, "skjema")["taskIds"] = []any{"Task_1", "Task_2"} }
	const data = `{"navn":"Kari","etternavn":"Skjult","alder":99,"harKommentar":"ja","kommentar":"k","varer":[` +
		`{"altinnRowId":"6c2a5b1e-0d0f-4f57-9a43-2f5b8a1d0c01","navn":"Epler","antall":1},` +
		`{"altinnRowId":"6c2a5b1e-0d0f-4f57-9a43-2f5b8a1d0c02","navn":"skjult","antall":2}]}`
	files := map[string]string{"ui/Task_1/layouts/Side1.json": layout}

	t.Run("removed at task end, kept on reject", func(t *testing.T) {
		e := newProcEnv(t, procOpts{files: files, metadata: bothTasks})
		guid, el := e.instantiate()
		e.fill(guid, el, data)
		e.mustNext(guid, "")
		got := e.storedJSON(guid, el)
		if got["etternavn"] != nil || got["kommentar"] != "k" || got["navn"] != "Kari" {
			t.Errorf("after Task_1: %v", got)
		}
		sameJSON(t, "rows after Task_1", got["varer"], []any{map[string]any{"navn": "Epler", "antall": 1.0}})

		// Back at Task_2 with row ids and a hidden value: reject must not finalize Task_2.
		e.fill(guid, el, data)
		before, _ := e.store.GetData(e.orgCtx(), "530001/"+guid, el)
		e.mustNext(guid, `{"action":"reject"}`)
		after, _ := e.store.GetData(e.orgCtx(), "530001/"+guid, el)
		if string(after.Bytes) != string(before.Bytes) || after.BlobVersionID != before.BlobVersionID {
			t.Errorf("reject changed the data:\n%s\n%s", before.Bytes, after.Bytes)
		}

		// Completing Task_2 does finalize it: the row ids go (Task_2 has no layout that hides anything).
		e.mustNext(guid, "")
		e.mustNext(guid, `{"action":"confirm"}`)
		got = e.storedJSON(guid, el)
		for _, row := range got["varer"].([]any) {
			if _, ok := row.(map[string]any)["altinnRowId"]; ok {
				t.Errorf("row ids kept after confirm: %v", got["varer"])
			}
		}
	})

	t.Run("RemoveHiddenData false", func(t *testing.T) {
		e := newProcEnv(t, procOpts{files: files, environ: []string{"AppSettings__RemoveHiddenData=false"}})
		guid, el := e.instantiate()
		e.fill(guid, el, data)
		e.mustNext(guid, "")
		got := e.storedJSON(guid, el)
		if got["etternavn"] != "Skjult" {
			t.Errorf("hidden value removed: %v", got)
		}
		sameJSON(t, "rows", got["varer"], []any{map[string]any{"navn": "Epler", "antall": 1.0}, map[string]any{"navn": "skjult", "antall": 2.0}})
	})
}

// TestTaskStartAutoCreate: entering a task creates its autoCreate data types once (CommonTaskInitialization, as the
// service owner), also when the step is sent twice, and not again when the task is entered again.
func TestTaskStartAutoCreate(t *testing.T) {
	e := newProcEnv(t, procOpts{
		metadata: func(m map[string]any) {
			m["dataTypes"] = append(m["dataTypes"].([]any), map[string]any{"id": "tillegg", "allowedContentTypes": []any{"application/json"},
				"appLogic": map[string]any{"autoCreate": true, "classRef": "Altinn.App.Models.tillegg"}, "taskIds": []any{"Task_2"},
				"maxCount": 1, "minCount": 0})
		},
		files: map[string]string{"models/tillegg.schema.json": `{"$schema":"https://json-schema.org/draft/2020-12/schema",` +
			`"@xsdRootElement":"tillegg","type":"object","properties":{"merknad":{"type":"string"}}}`},
	})
	guid, el := e.instantiate()
	e.fill(guid, el, dataJa)
	e.drv.setHook(func(s stepInfo) stepAction {
		return stepAction{Twice: s.Key == "CommonTaskInitialization" && s.Workflow == "Process next: Task_1 -> Task_2"}
	})
	got := e.mustNext(guid, "")
	added := elementsOf(got, "tillegg")
	if len(added) != 1 {
		t.Fatalf("%d tillegg elements: %v", len(added), got["data"])
	}
	if c := e.storedJSON(guid, added[0]["id"].(string)); len(c) != 1 || c["merknad"] != nil {
		t.Errorf("created %v", c)
	}
	init := callsOf(e.drv.callLog(), "Process next: Task_1 -> Task_2", "CommonTaskInitialization")
	if len(init) != 2 || !slices.Contains(init[0].Ops, "Mutate") {
		t.Errorf("CommonTaskInitialization calls %+v", init)
	}

	e.mustNext(guid, `{"action":"reject"}`)
	got = e.mustNext(guid, "")
	if n := len(elementsOf(got, "tillegg")); n != 1 {
		t.Errorf("%d tillegg elements after entering Task_2 again", n)
	}
	if in, _ := e.instance(guid); len(in.DataElementsOfType("tillegg")) != 1 || len(in.DataElementsOfType("skjema")) != 1 {
		t.Errorf("data %+v", in.Data)
	}
}

// TestProcessEndDeletes: autoDeleteOnProcessEnd on a data type deletes its elements at the end
// (DeleteDataOnProcessEnd); on the application it hard deletes the instance in the release save.
func TestProcessEndDeletes(t *testing.T) {
	t.Run("data type", func(t *testing.T) {
		e := newProcEnv(t, procOpts{metadata: func(m map[string]any) {
			dataTypeOf(m, "skjema")["appLogic"].(map[string]any)["autoDeleteOnProcessEnd"] = true
		}})
		guid, el := e.instantiate()
		e.fill(guid, el, dataNei)
		got := e.mustNext(guid, "")
		if len(elementsOf(got, "skjema")) != 0 || len(elementsOf(got, "ref-data-as-pdf")) != 1 {
			t.Errorf("data at the end %v", got["data"])
		}
		del := callsOf(e.drv.callLog(), "Process next: Task_Pdf -> EndEvent_1", "DeleteDataOnProcessEnd")
		if len(del) != 1 || !slices.Equal(del[0].Ops, []string{"Mutate"}) {
			t.Errorf("DeleteDataOnProcessEnd %+v", del)
		}
		if _, err := e.store.GetData(e.orgCtx(), "530001/"+guid, el); err == nil {
			t.Error("the skjema content is still stored")
		}
	})

	t.Run("application", func(t *testing.T) {
		e := newProcEnv(t, procOpts{metadata: func(m map[string]any) { m["autoDeleteOnProcessEnd"] = true }})
		guid, el := e.instantiate()
		e.fill(guid, el, dataNei)
		w := e.next(guid, "")
		release := callsOf(e.drv.callLog(), "Process next: Task_Pdf -> EndEvent_1", "ReleaseProcessingStatus")
		if len(release) != 1 || release[0].Status != 200 || !slices.Equal(release[0].Ops, []string{"Mutate"}) {
			t.Errorf("release %+v", release)
		}
		if _, err := e.store.GetInstance(e.orgCtx(), "530001/"+guid); err == nil {
			t.Error("the instance was not deleted")
		}
		// The instance is gone when process/next reads it again.
		if w.Code != http.StatusNotFound {
			t.Errorf("process/next after the hard delete: %d %s", w.Code, w.Body)
		}
	})

	// Review PA-3: the release that hard deleted the instance, delivered again (its first answer lost), finds the
	// instance gone and answers 200 with the state it was given instead of failing as retryable.
	t.Run("application, release replayed", func(t *testing.T) {
		e := newProcEnv(t, procOpts{metadata: func(m map[string]any) { m["autoDeleteOnProcessEnd"] = true }})
		guid, el := e.instantiate()
		e.fill(guid, el, dataNei)
		e.drv.setHook(func(s stepInfo) stepAction {
			return stepAction{Twice: s.Workflow == "Process next: Task_Pdf -> EndEvent_1" && s.Key == "ReleaseProcessingStatus"}
		})
		e.next(guid, "")
		release := callsOf(e.drv.callLog(), "Process next: Task_Pdf -> EndEvent_1", "ReleaseProcessingStatus")
		if len(release) != 2 || release[0].Status != 200 || release[1].Status != 200 || release[0].StateIn != release[1].StateIn {
			for _, c := range release {
				t.Logf("release attempt: %d %s (Storage calls %v)", c.Status, c.Body, c.Ops)
			}
			t.Fatalf("%d release attempts, want two that answer 200 to the same state", len(release))
		}
		if !slices.Equal(release[1].Ops, []string{"Mutate"}) {
			t.Errorf("Storage calls of the replayed release: %v", release[1].Ops)
		}
		if first, second := openAnswer(t, guid, release[0]), openAnswer(t, guid, release[1]); second.InstanceVersion == 0 ||
			second.Instance == nil || second.Instance.ID != first.Instance.ID {
			t.Errorf("replayed release answered %+v", second)
		}
		if _, err := e.store.GetInstance(e.orgCtx(), "530001/"+guid); err == nil {
			t.Error("the instance was not deleted")
		}
	})
}
