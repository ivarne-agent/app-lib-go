package process

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
)

func atTask(taskID, taskType string, flow *int) *instance.Instance {
	started := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	return &instance.Instance{ID: "1/abc", InstanceOwner: instance.InstanceOwner{PartyID: "1"},
		Process: &instance.ProcessState{Started: &started, StartEvent: "S", Status: instance.ProcessStatusIdle,
			CurrentTask: &instance.ProcessElementInfo{Flow: flow, Started: &started, ElementID: taskID, Name: taskID, AltinnTaskType: taskType,
				FlowType: FlowTypeComplete}}}
}

func eventTypes(tr Transition) string {
	var s []string
	for _, e := range tr.Events {
		s = append(s, e.EventType)
	}
	return strings.Join(s, ",")
}

func keys(steps []Step) string {
	var s []string
	for _, st := range steps {
		s = append(s, st.OperationID+"@"+st.Element)
	}
	return strings.Join(s, " ")
}

func TestCompute(t *testing.T) {
	task2 := Target{ID: "T2", Name: "Second", TaskType: "confirmation", Kind: TargetTask}
	tests := []struct {
		name     string
		in       *instance.Instance
		target   Target
		action   string
		events   string
		flow     int
		flowType string
	}{
		{"to a task", atTask("T1", "data", new(2)), task2, "", "process_EndTask,process_StartTask", 3, FlowTypeComplete},
		{"no flow yet", atTask("T1", "data", nil), task2, "confirm", "process_EndTask,process_StartTask", 1, FlowTypeComplete},
		{"reject", atTask("T1", "data", new(2)), task2, "reject", "process_AbandonTask,process_StartTask", 3, FlowTypeAbandon},
		{"to the end", atTask("T1", "data", new(2)), Target{ID: "E", Kind: TargetEndEvent}, "",
			"process_EndTask,process_EndEvent,Submited", 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr, err := Compute(tt.in, tt.target, tt.action)
			if err != nil {
				t.Fatal(err)
			}
			if got := eventTypes(tr); got != tt.events {
				t.Errorf("events = %s, want %s", got, tt.events)
			}
			if tr.Old.Status != "" || tr.Old.CurrentTask.ElementID != "T1" || tr.Old.CurrentTask == tt.in.Process.CurrentTask {
				t.Errorf("old = %+v: a copy without status", tr.Old)
			}
			for _, e := range tr.Events {
				if e.InstanceID != "1/abc" || e.InstanceOwnerPartyID != "1" || e.Created != nil || e.User != nil {
					t.Errorf("event %+v", e)
				}
			}
			if tt.target.Kind == TargetEndEvent {
				if tr.New.CurrentTask != nil || tr.New.EndEvent != "E" || tr.New.Ended != nil {
					t.Errorf("new = %+v", tr.New)
				}
				return
			}
			ct := tr.New.CurrentTask
			if *ct.Flow != tt.flow || ct.FlowType != tt.flowType || ct.Name != "Second" || ct.AltinnTaskType != "confirmation" || ct.Started != nil {
				t.Errorf("new task = %+v", ct)
			}
			if tr.Reject != (tt.action == "reject") {
				t.Errorf("reject = %v", tr.Reject)
			}
		})
	}
	for _, in := range []*instance.Instance{nil, {}, {Process: &instance.ProcessState{}}} {
		if _, err := Compute(in, Target{ID: "E", Kind: TargetEndEvent}, ""); err != ErrNoCurrentTask {
			t.Errorf("Compute(%+v) err = %v", in, err)
		}
	}
	if _, err := Compute(atTask("T1", "data", nil), Target{ID: "X"}, ""); err == nil {
		t.Error("a target without kind")
	}
}

func TestStamp(t *testing.T) {
	at := time.Date(2026, 12, 12, 11, 0, 0, 5, time.FixedZone("CET", 3600))
	org := instance.PlatformUser{OrgID: "ttd", AuthenticationLevel: 3}
	tr, _ := Compute(atTask("T1", "data", new(1)), Target{ID: "T2", Kind: TargetTask}, "")
	tr.Stamp(at, org)
	if !tr.New.CurrentTask.Started.Equal(at) || tr.New.CurrentTask.Started.Location() != time.UTC {
		t.Errorf("started = %v", tr.New.CurrentTask.Started)
	}
	if tr.Events[1].ProcessInfo.CurrentTask.Started == nil || !tr.Events[1].ProcessInfo.CurrentTask.Started.Equal(at) {
		t.Error("the start event's task is stamped")
	}
	if tr.Events[0].ProcessInfo.CurrentTask.Started.Equal(at) {
		t.Error("the end event keeps the old task's start")
	}
	for _, e := range tr.Events {
		if !e.Created.Equal(at) || e.User.OrgID != "ttd" || e.User.AuthenticationLevel != 3 {
			t.Errorf("event %+v", e)
		}
	}

	tr, _ = Compute(atTask("T1", "data", new(1)), Target{ID: "E", Kind: TargetEndEvent}, "")
	tr.Stamp(at, org)
	if !tr.New.Ended.Equal(at) || !tr.Events[1].ProcessInfo.Ended.Equal(at) || !tr.Events[2].ProcessInfo.Ended.Equal(at) ||
		tr.Events[0].ProcessInfo.Ended != nil {
		t.Errorf("ended: new %v, events %+v", tr.New.Ended, tr.Events)
	}
}

func TestTransitionJSON(t *testing.T) {
	tr, _ := Compute(atTask("T1", "data", new(1)), Target{ID: "Task_Pdf", Name: "PDF", TaskType: "pdf", Kind: TargetServiceTask}, "")
	b, err := json.Marshal(tr)
	if err != nil {
		t.Fatal(err)
	}
	var top map[string]json.RawMessage
	_ = json.Unmarshal(b, &top)
	if len(top) != 3 || top["oldProcessState"] == nil || top["newProcessState"] == nil || top["events"] == nil {
		t.Errorf("keys of %s", b)
	}
	var back Transition
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back.Target != tr.Target || back.Reject {
		t.Errorf("read back %+v", back.Target)
	}

	tr, _ = Compute(atTask("T2", "confirmation", new(1)), Target{ID: "E", Name: "End", Kind: TargetEndEvent}, "reject")
	b, _ = json.Marshal(tr)
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back.Target != (Target{ID: "E", Kind: TargetEndEvent}) || !back.Reject {
		t.Errorf("read back %+v %v", back.Target, back.Reject)
	}
}

func TestPlan(t *testing.T) {
	toEnd, _ := Compute(atTask("T1", "data", new(2)), Target{ID: "E", Kind: TargetEndEvent}, "")
	toPDF, _ := Compute(atTask("T1", "data", new(2)), Target{ID: "P", TaskType: "pdf", Kind: TargetServiceTask}, "")
	reject, _ := Compute(atTask("T2", "confirmation", new(2)), Target{ID: "T1", TaskType: "data", Kind: TargetTask}, "reject")
	tests := []struct {
		name    string
		t       Transition
		o       PlanOptions
		want    string
		release bool
	}{
		// (a) of design/process.md 1.4, not captured: the tail of the captured Task_Pdf -> EndEvent_1.
		{"data task to the end", toEnd, PlanOptions{RemoveHiddenData: true},
			"CommonTaskFinalization@T1 CommitProcessState@ DeleteDataOnProcessEnd@ ReleaseProcessingStatus@", true},
		{"confirm on end", toEnd, PlanOptions{ConfirmOnEnd: true},
			"CommonTaskFinalization@T1 CommitProcessState@ DeleteDataOnProcessEnd@ ConfirmCompleteOnProcessEnd@ ReleaseProcessingStatus@", true},
		{"to a service task", toPDF, PlanOptions{},
			"CommonTaskFinalization@T1 CommitProcessState@ CleanupGeneratedFromTask@P CommonTaskInitialization@P ExecuteServiceTask: 0@", false},
		{"reject", reject, PlanOptions{},
			"CommitProcessState@ CleanupGeneratedFromTask@T1 CommonTaskInitialization@T1 ReleaseProcessingStatus@", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps, release := Plan(tt.t, tt.o)
			if got := keys(steps); got != tt.want || release != tt.release {
				t.Errorf("Plan = %s, %v\n want %s, %v", got, release, tt.want, tt.release)
			}
		})
	}
	steps, _ := Plan(toPDF, PlanOptions{})
	if got := string(steps[4].Payload); got != `{"$type":"executeServiceTask","serviceTaskType":"pdf","itemIndex":0}` || steps[4].MaxExecutionTime != 10*time.Minute {
		t.Errorf("service task step %s %v", got, steps[4].MaxExecutionTime)
	}
	if got := string(steps[3].Payload); got != `{"$type":"commonTaskInitialization","prefill":null}` {
		t.Errorf("init payload %s", got)
	}
}

func TestLabelsAndKeys(t *testing.T) {
	toEnd, _ := Compute(atTask("T1", "data", nil), Target{ID: "E", Kind: TargetEndEvent}, "")
	want := map[string]string{LabelSourceTask: "T1", LabelSourceFlow: "0", LabelInstanceGUID: "36d311dce87e40bfbe5d04977d3edb73"}
	if got := Labels(toEnd, "36D311DC-E87E-40BF-BE5D-04977D3EDB73"); !reflect.DeepEqual(got, want) {
		t.Errorf("labels = %v", got)
	}
	if got := OperationID(toEnd); got != "Process next: T1 -> E" {
		t.Errorf("operation id %q", got)
	}
	if got := OperationID(Transition{New: instance.ProcessState{StartEvent: "S"}}); got != "Process next: S -> End event" {
		t.Errorf("operation id %q", got)
	}
	if got := AcquireIdempotencyKey("36d311dc-e87e-40bf-be5d-04977d3edb73", 9); got != "process-next-operation-36d311dce87e40bfbe5d04977d3edb73-9" {
		t.Errorf("acquire key %q", got)
	}
	if got := DependentIdempotencyKey("01a26c27-275a-7ced-a403-5f6c9ba8f245"); got != "process-next-dependent-01a26c27275a7ceda4035f6c9ba8f245" {
		t.Errorf("dependent key %q", got)
	}
	if (Step{}).Labels() != nil || !reflect.DeepEqual(Step{Element: "T"}.Labels(), map[string]string{LabelElement: "T"}) {
		t.Error("step labels")
	}
}

// PP-13: stamping a copy of a transition does not stamp the original, and events do not share the actor's user.
func TestStampCopiesSharedState(t *testing.T) {
	at := time.Date(2026, 12, 12, 11, 0, 0, 0, time.UTC)
	uid := 7
	user := instance.PlatformUser{UserID: &uid, Extra: map[string]json.RawMessage{"x": json.RawMessage(`1`)}}
	for _, target := range []Target{{ID: "T2", Kind: TargetTask}, {ID: "E", Kind: TargetEndEvent}} {
		tr, err := Compute(atTask("T1", "data", new(1)), target, "")
		if err != nil {
			t.Fatal(err)
		}
		before, _ := json.Marshal(tr)
		cp := tr
		cp.Stamp(at, user)
		if after, _ := json.Marshal(tr); string(after) != string(before) {
			t.Errorf("%s: stamping a copy changed the original:\n%s\n%s", target.ID, before, after)
		}
		*cp.Events[0].User.UserID = 8
		cp.Events[0].User.Extra["x"] = json.RawMessage(`2`)
		if uid != 7 || string(user.Extra["x"]) != "1" || *cp.Events[1].User.UserID != 7 {
			t.Errorf("%s: events share the user: uid %d, extra %s", target.ID, uid, user.Extra["x"])
		}
	}
}
