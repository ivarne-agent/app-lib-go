package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/platform/workflowengine"
)

// The data of the capture's runs: harKommentar "nei" takes Gateway_1's default flow to the PDF task, "ja" to Task_2.
const (
	dataNei = `{"navn":"Kari","etternavn":"Nordmann","alder":42,"harKommentar":"nei","kommentar":null,"varer":null}`
	dataJa  = `{"navn":"Kari","etternavn":"Nordmann","alder":42,"harKommentar":"ja","kommentar":"Første kommentar","varer":null}`
)

// wfShape is what the capture's engine records and the fake engine are compared on.
type wfShape struct {
	OperationID    string            `json:"operationId"`
	IdempotencyKey string            `json:"idempotencyKey"`
	Labels         map[string]string `json:"labels"`
	OverallStatus  string            `json:"overallStatus"`
	Steps          []stepShape       `json:"steps"`
}

type stepShape struct {
	OperationID string            `json:"operationId"`
	Labels      map[string]string `json:"labels"`
	CommandType string            `json:"commandType"`
	Status      string            `json:"status"`
}

// shapeKeys replaces the instance guid in the keys and labels, and a dependent key's workflow id by the position of
// that workflow in the list.
func shapeKeys(shapes []wfShape, ids []string, instanceGUID string) []wfShape {
	n := strings.ReplaceAll(strings.ToLower(instanceGUID), "-", "")
	pos := map[string]int{}
	for i, id := range ids {
		pos[strings.ReplaceAll(strings.ToLower(id), "-", "")] = i
	}
	for i := range shapes {
		s := &shapes[i]
		switch {
		case strings.HasPrefix(s.IdempotencyKey, "process-next-operation-"+n+"-"):
			s.IdempotencyKey = "process-next-operation-<guid>-<version>"
		case strings.HasPrefix(s.IdempotencyKey, "process-next-dependent-"):
			p, ok := pos[strings.TrimPrefix(s.IdempotencyKey, "process-next-dependent-")]
			s.IdempotencyKey = "process-next-dependent-<unknown workflow>"
			if ok {
				s.IdempotencyKey = "process-next-dependent-<workflow " + strconv.Itoa(p) + ">"
			}
		}
		for k, v := range s.Labels {
			if v == n {
				s.Labels[k] = "<guid>"
			}
		}
	}
	return shapes
}

// capturedWorkflows are the workflows of a capture run without .NET's instantiation workflow, which Go does not
// have (D5), in creation order.
func capturedWorkflows(t *testing.T, name string) []wfShape {
	t.Helper()
	var raw []struct {
		DatabaseID string `json:"databaseId"`
		wfShape
	}
	b, _ := json.Marshal(captured(t, name))
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	var shapes []wfShape
	var ids []string
	guid := ""
	for _, w := range raw {
		if w.OperationID == "Process next: StartEvent_1 -> Task_1" {
			guid = w.Labels["processNextInstanceGuid"]
			continue
		}
		shapes = append(shapes, w.wfShape)
		ids = append(ids, w.DatabaseID)
	}
	return shapeKeys(shapes, ids, guid)
}

// goWorkflows are the workflows the fake engine has, in enqueue order.
func (e *procEnv) goWorkflows(guid string) []wfShape {
	e.t.Helper()
	var shapes []wfShape
	var ids []string
	for _, r := range e.drv.workflows() {
		ws, err := e.eng.Workflow(context.Background(), "ttd", "go-process-app", r.id)
		if err != nil || ws == nil {
			e.t.Fatalf("workflow %s: %v", r.id, err)
		}
		s := wfShape{OperationID: ws.OperationID, IdempotencyKey: ws.IdempotencyKey, Labels: map[string]string{}, OverallStatus: ws.OverallStatus}
		for k, v := range ws.Labels {
			s.Labels[k] = v
		}
		for _, st := range ws.Steps {
			s.Steps = append(s.Steps, stepShape{OperationID: st.OperationID, Labels: st.Labels, CommandType: st.Command.Type, Status: st.Status})
		}
		shapes = append(shapes, s)
		ids = append(ids, r.id)
	}
	return shapeKeys(shapes, ids, guid)
}

func sameShapes(t *testing.T, got, want []wfShape) {
	t.Helper()
	g, _ := json.MarshalIndent(got, "", " ")
	w, _ := json.MarshalIndent(want, "", " ")
	if string(g) != string(w) {
		t.Errorf("the engine workflows differ from the capture.\n--- diff (got -> want)\n%s", lineDiff(string(g), string(w)))
	}
}

// commandsOf is the commands claim of the callback token of an enqueue.
func commandsOf(t *testing.T, fe workflowengine.FakeEnqueue) []string {
	t.Helper()
	c := tokenClaims(t, fe.Request.Context.CallbackToken)
	var out []string
	for _, v := range c["commands"].([]any) {
		out = append(out, v.(string))
	}
	return out
}

// payloadEvents are the events of a step's transition payload (AcquireProcessingStatus, CommitProcessState).
func payloadEvents(t *testing.T, s workflowengine.Step) []instance.InstanceEvent {
	t.Helper()
	var p struct {
		Change struct {
			Events []instance.InstanceEvent `json:"events"`
		} `json:"processStateChange"`
	}
	if s.Command.Data.Payload == nil {
		t.Fatalf("step %s has no payload", s.OperationID)
	}
	if err := json.Unmarshal([]byte(*s.Command.Data.Payload), &p); err != nil {
		t.Fatal(err)
	}
	return p.Change.Events
}

func stepOf(t *testing.T, w workflowengine.Workflow, key string) workflowengine.Step {
	t.Helper()
	for _, s := range w.Steps {
		if s.Command.Data.CommandKey == key {
			return s
		}
	}
	t.Fatalf("workflow %q has no step %s", w.OperationID, key)
	return workflowengine.Step{}
}

func eventTypes(events []instance.InstanceEvent) []string {
	var out []string
	for _, e := range events {
		task := ""
		if e.ProcessInfo != nil && e.ProcessInfo.CurrentTask != nil {
			task = "(" + e.ProcessInfo.CurrentTask.ElementID + ")"
		}
		out = append(out, e.EventType+task)
	}
	return out
}

// checkEventUser checks the event user is the test user (the acquire stamps userId, authenticationLevel and the national
// identity number of the profile).
func checkEventUser(t *testing.T, e instance.InstanceEvent) {
	t.Helper()
	u := e.User
	if u == nil || u.UserID == nil || *u.UserID != 30001 || u.NationalIdentityNumber != "01019050188" || u.AuthenticationLevel != 3 ||
		u.OrgID != "" || u.SystemUserID != "" {
		b, _ := json.Marshal(u)
		t.Errorf("event %s user %s", e.EventType, b)
	}
}

func elementsOf(in map[string]any, dataType string) []map[string]any {
	var out []map[string]any
	for _, d := range in["data"].([]any) {
		if el := d.(map[string]any); el["dataType"] == dataType {
			out = append(out, el)
		}
	}
	return out
}

// TestProcessNextDataTaskToEnd is run A: Task_1 -> Gateway_1 (default) -> Task_Pdf -> EndEvent_1 in one
// process/next, through three engine workflows.
func TestProcessNextDataTaskToEnd(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, el := e.instantiate()
	e.fill(guid, el, dataNei)
	_, v := e.instance(guid)

	got := e.mustNext(guid, "")

	p := got["process"].(map[string]any)
	if p["ended"] == nil || p["currentTask"] != nil || p["endEvent"] != "EndEvent_1" {
		t.Errorf("process %v", p)
	}
	sameJSON(t, "process.workflow", p["workflow"], map[string]any{"status": "idle"})
	if st := got["status"].(map[string]any); st["isArchived"] != true || st["archived"] != p["ended"] {
		t.Errorf("status %v", st)
	}
	pdfs := elementsOf(got, "ref-data-as-pdf")
	if len(pdfs) != 1 {
		t.Fatalf("%d ref-data-as-pdf elements: %v", len(pdfs), got["data"])
	}
	if pdfs[0]["filename"] != "Kvittering.pdf" || pdfs[0]["contentType"] != "application/pdf" {
		t.Errorf("pdf element %v", pdfs[0])
	}
	sameJSON(t, "pdf references", pdfs[0]["references"], []any{map[string]any{"value": "Task_Pdf", "relation": "GeneratedFrom", "valueType": "Task"}})
	if c, err := e.store.GetData(e.orgCtx(), "530001/"+guid, pdfs[0]["id"].(string)); err != nil || !strings.HasPrefix(string(c.Bytes), "%PDF") {
		t.Errorf("stored pdf %v", err)
	}

	// The workflows: operation ids, keys, labels and steps as in the capture.
	sameShapes(t, e.goWorkflows(guid), capturedWorkflows(t, "A-workflows.json"))
	runs := e.drv.workflows()
	if len(runs) != 3 {
		t.Fatalf("%d workflows", len(runs))
	}
	acq, primary, cont := runs[0], runs[1], runs[2]
	if want := "process-next-operation-" + strings.ReplaceAll(guid, "-", "") + "-" + strconv.Itoa(v.Instance); e.eng.Enqueues[0].IdempotencyKey != want {
		t.Errorf("acquire key %s, want %s (the instance version read)", e.eng.Enqueues[0].IdempotencyKey, want)
	}
	for i, fe := range e.eng.Enqueues {
		if fe.CollectionKey != guid {
			t.Errorf("enqueue %d collection %s", i, fe.CollectionKey)
		}
		if c := tokenClaims(t, fe.Request.Context.CallbackToken); c["jti"] != guid || c["secret_id"] != "local-dev" {
			t.Errorf("enqueue %d token claims %v", i, c)
		}
	}
	for i, want := range [][]string{
		{"AcquireProcessingStatus"},
		{"CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"},
		{"CommitProcessState", "CommonTaskFinalization", "DeleteDataOnProcessEnd", "ReleaseProcessingStatus"},
	} {
		if got := commandsOf(t, e.eng.Enqueues[i]); !slices.Equal(got, want) {
			t.Errorf("enqueue %d token commands %v, want %v", i, got, want)
		}
	}

	// Who enqueued what: the request the acquire, the acquire callback the primary, ExecuteServiceTask the
	// continuation (case 4), each depending on the one before.
	if acq.during != "" || primary.during != "Process next: Mark instance as processing/AcquireProcessingStatus" ||
		cont.during != "Process next: Task_1 -> Task_Pdf/ExecuteServiceTask: 0" {
		t.Errorf("enqueued during %q, %q, %q", acq.during, primary.during, cont.during)
	}
	if acq.wf.DependsOn != nil || !slices.Equal(primary.wf.DependsOn, []string{acq.id}) || !slices.Equal(cont.wf.DependsOn, []string{primary.id}) {
		t.Errorf("dependsOn %v %v %v", acq.wf.DependsOn, primary.wf.DependsOn, cont.wf.DependsOn)
	}
	if !acq.wf.DependsOnHeads || !primary.wf.DependsOnHeads || !cont.wf.DependsOnHeads {
		t.Error("dependsOnHeads not set")
	}
	if s := stepOf(t, primary.wf, "ExecuteServiceTask"); s.OperationID != "ExecuteServiceTask: 0" || s.Command.MaxExecutionTime == nil ||
		*s.Command.MaxExecutionTime != "00:10:00" || *s.Command.Data.Payload != `{"$type":"executeServiceTask","serviceTaskType":"pdf","itemIndex":0}` {
		t.Errorf("ExecuteServiceTask step %+v", s)
	}

	// The acquire payload is unstamped (it is part of the idempotency fingerprint); the acquire stamps the
	// primary's commit with its executionReferenceTime, ExecuteServiceTask the continuation's with its own.
	for _, ev := range payloadEvents(t, stepOf(t, acq.wf, "AcquireProcessingStatus")) {
		if ev.Created != nil || ev.User != nil {
			t.Errorf("acquire payload event %s is stamped", ev.EventType)
		}
	}
	for _, c := range []struct {
		run *wfRun
		at  time.Time
	}{{primary, acq.ert}, {cont, primary.ert}} {
		for _, ev := range payloadEvents(t, stepOf(t, c.run.wf, "CommitProcessState")) {
			if ev.Created == nil || !ev.Created.Equal(c.at) {
				t.Errorf("%s: event %s created %v, want %v", c.run.wf.OperationID, ev.EventType, ev.Created, c.at)
			}
			checkEventUser(t, ev)
		}
	}

	// Storage's events, in order, stamped by the step that enqueued the commit.
	events := e.store.Events("530001/" + guid)
	want := []string{"process_EndTask(Task_1)", "process_StartTask(Task_Pdf)", "process_EndTask(Task_Pdf)", "process_EndEvent", "Submited"}
	if got := eventTypes(events); !slices.Equal(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	for i, ev := range events {
		at := acq.ert
		if i >= 2 {
			at = primary.ert
		}
		if ev.Created == nil || !ev.Created.Equal(at) {
			t.Errorf("event %d %s created %v, want %v", i, ev.EventType, ev.Created, at)
		}
		checkEventUser(t, ev)
	}
	if ended, _ := time.Parse(time.RFC3339Nano, p["ended"].(string)); !ended.Equal(primary.ert) {
		t.Errorf("ended %v, want the ExecuteServiceTask step's executionReferenceTime %v", p["ended"], primary.ert)
	}

	// The PDF generator opened the receipt page as the service owner.
	reqs := e.pdf.requests()
	if len(reqs) != 1 {
		t.Fatalf("%d PDF requests", len(reqs))
	}
	if want := "http://local.altinn.cloud:8000/ttd/go-process-app/instance/530001/" + guid + "/Task_Pdf?pdf=1&lang=nb&task=Task_1"; reqs[0].URL != want {
		t.Errorf("PDF url %s, want %s", reqs[0].URL, want)
	}
	if c := reqs[0].Cookies; len(c) != 1 || c[0].Name != "AltinnStudioRuntime" || c[0].Value != orgToken || c[0].Domain != "local.altinn.cloud" {
		t.Errorf("PDF cookies %+v", c)
	}

	// Ten callbacks, all answered 200 with a state.
	if calls := e.drv.callLog(); len(calls) != 10 {
		t.Errorf("%d callbacks, want 10", len(calls))
	}

	// C-09: the ended process refuses the next process/next with exactly .NET's body.
	w := e.next(guid, "")
	if w.Code != http.StatusConflict || w.Body.String() != `{"status":409,"detail":"Process is ended.","validationIssues":null}` ||
		w.Header().Get("Content-Type") != "application/problem+json; charset=utf-8" {
		t.Errorf("next on ended: %d %s %s", w.Code, w.Header().Get("Content-Type"), w.Body)
	}
	sameJSON(t, "next on ended", decode(t, w.Body.Bytes()), captured(t, "next-on-ended.json"))
	if len(e.eng.Enqueues) != 3 {
		t.Errorf("an ended process enqueued: %d enqueues", len(e.eng.Enqueues))
	}
}

// currentTaskOf is process.currentTask of an enriched instance or process.
func currentTaskOf(t *testing.T, v map[string]any) map[string]any {
	t.Helper()
	if p, ok := v["process"].(map[string]any); ok {
		v = p
	}
	ct, ok := v["currentTask"].(map[string]any)
	if !ok {
		t.Fatalf("no current task: %v", v)
	}
	return ct
}

// TestProcessNextConfirmationAndReject is run B: Task_1 -> Task_2, reject back to Task_1, Task_1 -> Task_2 again,
// confirm -> Task_Pdf -> end.
func TestProcessNextConfirmationAndReject(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, el := e.instantiate()
	e.fill(guid, el, dataJa)

	got := e.mustNext(guid, "")
	ct := currentTaskOf(t, got)
	if ct["elementId"] != "Task_2" || ct["flow"] != float64(3) || ct["flowType"] != "CompleteCurrentMoveToNext" || ct["altinnTaskType"] != "confirmation" {
		t.Errorf("after next: %v", ct)
	}
	wantActions := map[string]any{"read": true, "write": true, "confirm": true, "reject": true}
	sameJSON(t, "actions in the process/next answer", ct["actions"], wantActions)
	w := e.do(http.MethodGet, "/instances/530001/"+guid+"/enriched", "")
	if w.Code != 200 {
		t.Fatalf("enriched %d %s", w.Code, w.Body)
	}
	sameJSON(t, "enriched actions", currentTaskOf(t, decode(t, w.Body.Bytes()))["actions"], wantActions)
	w = e.do(http.MethodGet, "/instances/530001/"+guid+"/process", "")
	gp := decode(t, w.Body.Bytes())
	sameJSON(t, "GET process actions", currentTaskOf(t, gp)["actions"], wantActions)
	sameJSON(t, "GET process userActions", currentTaskOf(t, gp)["userActions"], []any{
		map[string]any{"id": "read", "authorized": true, "type": "ProcessAction"},
		map[string]any{"id": "write", "authorized": true, "type": "ProcessAction"},
		map[string]any{"id": "confirm", "authorized": true, "type": "ProcessAction"},
		map[string]any{"id": "reject", "authorized": true, "type": "ProcessAction"},
	})

	// Reject: abandoned, no validation (only the service owner's read of the data), no CommonTaskFinalization.
	before := len(e.store.Record())
	got = e.mustNext(guid, `{"action":"reject"}`)
	for i, c := range e.store.Record()[before:] {
		if !e.drv.byCallback(before+i) && c.Op == "GetData" && c.Token != orgToken {
			t.Errorf("reject read the data as the user (validation ran)")
		}
	}
	ct = currentTaskOf(t, got)
	if ct["elementId"] != "Task_1" || ct["flow"] != float64(4) || ct["flowType"] != "AbandonCurrentMoveToNext" {
		t.Errorf("after reject: %v", ct)
	}
	reject := e.drv.workflows()[3]
	if reject.wf.OperationID != "Process next: Task_2 -> Task_1" {
		t.Fatalf("workflow 3 is %q", reject.wf.OperationID)
	}
	for _, s := range reject.wf.Steps {
		if s.Command.Data.CommandKey == "CommonTaskFinalization" {
			t.Error("the reject's primary finalizes the task")
		}
	}
	events := e.store.Events("530001/" + guid)
	if got := eventTypes(events[2:]); !slices.Equal(got, []string{"process_AbandonTask(Task_2)", "process_StartTask(Task_1)"}) {
		t.Errorf("reject events %v", got)
	}
	if c := e.storedJSON(guid, el); c["kommentar"] != "Første kommentar" || c["navn"] != "Kari" {
		t.Errorf("data after reject %v", c)
	}

	ct = currentTaskOf(t, e.mustNext(guid, ""))
	if ct["elementId"] != "Task_2" || ct["flow"] != float64(5) {
		t.Errorf("Task_2 again: %v", ct)
	}
	got = e.mustNext(guid, `{"action":"confirm"}`)
	if p := got["process"].(map[string]any); p["ended"] == nil || p["endEvent"] != "EndEvent_1" {
		t.Errorf("after confirm: %v", p)
	}
	if n := len(elementsOf(got, "ref-data-as-pdf")); n != 1 {
		t.Errorf("%d PDFs", n)
	}
	sameShapes(t, e.goWorkflows(guid), capturedWorkflows(t, "B-workflows.json"))
	want := []string{"process_EndTask(Task_1)", "process_StartTask(Task_2)", "process_AbandonTask(Task_2)", "process_StartTask(Task_1)",
		"process_EndTask(Task_1)", "process_StartTask(Task_2)", "process_EndTask(Task_2)", "process_StartTask(Task_Pdf)",
		"process_EndTask(Task_Pdf)", "process_EndEvent", "Submited"}
	if got := eventTypes(e.store.Events("530001/" + guid)); !slices.Equal(got, want) {
		t.Errorf("events %v", got)
	}
}

// TestProcessNextValidationFailure is C-03: a required field missing answers 409 with every issue and enqueues
// nothing.
func TestProcessNextValidationFailure(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, _ := e.instantiate()
	w := e.do(http.MethodPut, "/instances/530001/"+guid+"/process/next?language=nb", "")
	if w.Code != http.StatusConflict {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	sameJSON(t, "validation failure", problemOf(t, w), captured(t, "next-required-missing.json"))
	if len(e.eng.Enqueues) != 0 {
		t.Errorf("%d enqueues", len(e.eng.Enqueues))
	}
	for _, c := range e.store.Record() {
		if c.Op == "Mutate" {
			t.Error("a validation failure changed Storage")
		}
	}
}

// TestProcessNextDoubleSubmit: two process/next from the same instance version join one workflow when they ask for
// the same transition; a different transition from that version is refused.
func TestProcessNextDoubleSubmit(t *testing.T) {
	t.Run("same body", func(t *testing.T) {
		e := newProcEnv(t, procOpts{})
		guid, el := e.instantiate()
		e.fill(guid, el, dataJa)
		reached, release := e.drv.pauseAt("", "AcquireProcessingStatus")
		e.loose.Store(true)
		var wg sync.WaitGroup
		res := make([]map[string]any, 2)
		codes := make([]int, 2)
		for i := range 2 {
			wg.Go(func() {
				w := e.next(guid, "")
				codes[i] = w.Code
				_ = json.Unmarshal(w.Body.Bytes(), &res[i])
			})
		}
		waitFor(t, "the acquire", reached)
		deadline := time.Now().Add(5 * time.Second)
		for len(enqueues(e)) < 2 && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
		}
		release()
		wg.Wait()
		fes := enqueues(e)
		if len(fes) != 3 || fes[0].IdempotencyKey != fes[1].IdempotencyKey {
			t.Fatalf("%d enqueues", len(fes))
		}
		if n := len(e.drv.workflows()); n != 2 {
			t.Errorf("%d workflows, want the acquire and the primary", n)
		}
		for i := range 2 {
			if codes[i] != 200 || currentTaskOf(t, res[i])["elementId"] != "Task_2" {
				t.Errorf("request %d: %d %v", i, codes[i], res[i])
			}
		}
		sameJSON(t, "the two answers", res[0]["process"], res[1]["process"])
	})

	t.Run("different body", func(t *testing.T) {
		e := newProcEnv(t, procOpts{})
		guid, el := e.instantiate()
		e.fill(guid, el, dataJa)
		e.mustNext(guid, "")
		reached, release := e.drv.pauseAt("", "AcquireProcessingStatus")
		done := make(chan int)
		go func() { done <- e.next(guid, `{"action":"confirm"}`).Code }()
		waitFor(t, "the acquire", reached)
		w := e.next(guid, `{"action":"reject"}`)
		release()
		if code := <-done; code != 200 {
			t.Errorf("confirm: %d", code)
		}
		p := problemOf(t, w)
		if w.Code != http.StatusConflict || p["processNextState"] != "concurrentTransition" {
			t.Errorf("reject from the same version: %d %v", w.Code, p)
		}
	})
}

func enqueues(e *procEnv) []workflowengine.FakeEnqueue {
	e.eng.Lock()
	defer e.eng.Unlock()
	return slices.Clone(e.eng.Enqueues)
}

// TestProcessBusyWhileProcessing: while a chain runs, PATCH is refused with instance-processing and process/next
// with retrying.
func TestProcessBusyWhileProcessing(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, el := e.instantiate()
	e.fill(guid, el, dataJa)
	reached, release := e.drv.pauseAt("Process next: Task_1 -> Task_2", "CommitProcessState")
	done := make(chan int)
	go func() { done <- e.next(guid, "").Code }()
	waitFor(t, "the commit", reached)

	w := e.do(http.MethodPatch, "/instances/530001/"+guid+"/data?language=nb",
		patchBody(el, `[{"op":"replace","path":"/navn","value":"Ola"}]`))
	if p := problemOf(t, w); w.Code != http.StatusConflict || p["type"] != "instance-processing" || p["processStatus"] != "processing" {
		t.Errorf("PATCH while processing: %d %v", w.Code, p)
	}
	w = e.next(guid, "")
	if p := problemOf(t, w); w.Code != http.StatusConflict || p["processNextState"] != "retrying" {
		t.Errorf("process/next while processing: %d %v", w.Code, p)
	}
	w = e.do(http.MethodGet, "/instances/530001/"+guid+"/enriched", "")
	wf := decode(t, w.Body.Bytes())["process"].(map[string]any)["workflow"].(map[string]any)
	if wf["status"] != "processing" || wf["targetTask"] != "Task_2" {
		t.Errorf("enriched workflow while processing: %v", wf)
	}
	release()
	if code := <-done; code != 200 {
		t.Errorf("the first process/next: %d", code)
	}
	if c := e.storedJSON(guid, el); c["navn"] != "Kari" {
		t.Errorf("the refused PATCH changed the data: %v", c)
	}
}

// TestProcessNextStepFailedAndResume: a step that fails for good answers 500 stepFailed; enriched shows the failed
// workflow; process/resume resumes it with cascade and the chain completes.
func TestProcessNextStepFailedAndResume(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	e.drv.allowFailures()
	guid, el := e.instantiate()
	e.fill(guid, el, dataNei)
	e.pdf.fail(errors.New("the PDF generator is down"))

	w := e.next(guid, "")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	p := problemOf(t, w)
	primary := e.drv.workflows()[1]
	wantFailure := map[string]any{"kind": "stepFailed", "workflowId": primary.id, "workflowOperationId": "Process next: Task_1 -> Task_Pdf",
		"stepOperationId": "ExecuteServiceTask: 0", "commandType": "app", "retryCount": float64(0), "retryAction": "resumeWorkflow",
		"retryTargetWorkflowId": primary.id}
	if p["title"] != "Something went wrong while moving to the next task." || p["detail"] != "A workflow step failed while performing the process action." {
		t.Errorf("problem %v", p)
	}
	sameJSON(t, "workflowFailure", p["workflowFailure"], wantFailure)
	if p["processStateChanged"] != true || p["processState"].(map[string]any)["currentTask"].(map[string]any)["elementId"] != "Task_Pdf" {
		t.Errorf("processState %v %v", p["processStateChanged"], p["processState"])
	}

	w = e.do(http.MethodGet, "/instances/530001/"+guid+"/enriched", "")
	wf := decode(t, w.Body.Bytes())["process"].(map[string]any)["workflow"].(map[string]any)
	if wf["status"] != "failed" || wf["failure"].(map[string]any)["kind"] != "stepFailed" || wf["failure"].(map[string]any)["workflowId"] != primary.id {
		t.Errorf("enriched workflow %v", wf)
	}
	if w := e.next(guid, ""); w.Code != http.StatusConflict || problemOf(t, w)["processNextState"] != "resumeRequired" {
		t.Errorf("process/next on a failed workflow: %d %s", w.Code, w.Body)
	}

	e.pdf.fail(nil)
	w = e.do(http.MethodPost, "/instances/530001/"+guid+"/process/resume", "")
	if w.Code != http.StatusOK {
		t.Fatalf("resume: %d %s", w.Code, w.Body)
	}
	if got := e.eng.Resumed; len(got) != 1 || got[0].ID != primary.id || !got[0].Cascade {
		t.Errorf("resumed %+v", got)
	}
	if ps := decode(t, w.Body.Bytes()); ps["ended"] == nil || ps["currentTask"] != nil {
		t.Errorf("resume answer %v", ps)
	}
	if in, _ := e.instance(guid); in.Process.Ended == nil || in.Process.Status != instance.ProcessStatusIdle {
		t.Errorf("process after resume %+v", in.Process)
	}
}

// TestProcessNextTimeout: a chain that does not settle within the wait answers 504 timeout.
func TestProcessNextTimeout(t *testing.T) {
	e := newProcEnv(t, procOpts{waitTimeout: 300 * time.Millisecond})
	guid, el := e.instantiate()
	e.fill(guid, el, dataJa)
	_, release := e.drv.pauseAt("", "CommitProcessState")
	w := e.next(guid, "")
	release()
	p := problemOf(t, w)
	if w.Code != http.StatusGatewayTimeout || p["detail"] != "Timeout while waiting for workflows to complete." {
		t.Errorf("%d %v", w.Code, p)
	}
	sameJSON(t, "workflowFailure", p["workflowFailure"], map[string]any{"kind": "timeout"})
	if _, ok := p["processStateChanged"]; ok {
		t.Errorf("the commit had not run: %v", p)
	}
}

// TestProcessNextForbidden: a denied action answers 403 with .NET's text; an action that no task declares is
// refused before the PDP is asked (design Q10).
func TestProcessNextForbidden(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, el := e.instantiate()
	e.fill(guid, el, dataNei)

	e.authz.Denied["write"] = true
	w := e.next(guid, "")
	p := problemOf(t, w)
	if w.Code != http.StatusForbidden || p["title"] != "Unauthorized" ||
		p["detail"] != "User is not authorized to perform process next. Task ID: Task_1. Task type: data. Action: none." {
		t.Errorf("%d %v", w.Code, p)
	}
	delete(e.authz.Denied, "write")

	asked := len(e.authz.Requests)
	w = e.next(guid, `{"action":"foo"}`)
	p = problemOf(t, w)
	if w.Code != http.StatusForbidden || p["detail"] != "User is not authorized to perform process next. Task ID: Task_1. Task type: data. Action: foo." {
		t.Errorf("unknown action: %d %v", w.Code, p)
	}
	if len(e.authz.Requests) != asked {
		t.Errorf("the PDP was asked about an unknown action: %+v", e.authz.Requests[asked:])
	}
	if len(e.eng.Enqueues) != 0 {
		t.Errorf("%d enqueues", len(e.eng.Enqueues))
	}
}

// TestGetProcessAndHistory: GET process at Task_1 as C-02; GET process/history passes Storage's body on.
func TestGetProcessAndHistory(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, el := e.instantiate()
	w := e.do(http.MethodGet, "/instances/530001/"+guid+"/process", "")
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	sameJSON(t, "GET process", decode(t, w.Body.Bytes()), captured(t, "get-process-task1.json"))

	e.fill(guid, el, dataJa)
	e.mustNext(guid, "")
	w = e.do(http.MethodGet, "/instances/530001/"+guid+"/process/history", "")
	want, err := e.store.ProcessHistory(e.ctx(), "530001/"+guid)
	if err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || w.Body.String() != string(want) || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Errorf("history %d %s, want %s", w.Code, w.Body, want)
	}
	if h := decode(t, want)["processHistory"].([]any); len(h) != 2 {
		t.Errorf("history %v", h)
	}
}

// TestProcessNextLanguage (review PA-1): a language that is not a short language code is 400 before anything is
// read or enqueued, so it cannot reach the callback token; a code with a region is accepted.
func TestProcessNextLanguage(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, el := e.instantiate()
	e.fill(guid, el, dataJa)
	before := len(enqueues(e))
	for _, q := range []string{
		"language=" + strings.Repeat("%3C", 1300), // the reproduction: an actor over the token's size limit
		"lang=" + strings.Repeat("%3C", 1300),
		"language=n",
		"language=nb%20NO",
		"language=" + strings.Repeat("a", 17),
		"language=&lang=%22nb%22",
	} {
		w := e.do(http.MethodPut, "/instances/530001/"+guid+"/process/next?"+q, "")
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `"language"`) {
			t.Errorf("%.40s: %d %s", q, w.Code, w.Body)
		}
	}
	if n := len(enqueues(e)); n != before {
		t.Fatalf("%d workflows enqueued for refused languages", n-before)
	}
	if in, _ := e.instance(guid); in.Process.CurrentTask.ElementID != "Task_1" || in.Process.Status != "idle" {
		t.Fatalf("process after the refused requests %+v", in.Process)
	}
	w := e.do(http.MethodPut, "/instances/530001/"+guid+"/process/next?language=nb-NO&returnInstance=true", "")
	if w.Code != http.StatusOK {
		t.Fatalf("language=nb-NO: %d %s", w.Code, w.Body)
	}
	fes := enqueues(e)
	if got := tokenClaims(t, fes[before].Request.Context.CallbackToken)["actor"]; !strings.Contains(got.(string), `"language":"nb-NO"`) {
		t.Errorf("actor of the token %v", got)
	}
}

// TestProcessRoutesNeedAuthorizer (review PA-2): without a PDP, process/next and process/resume answer 501 instead
// of permitting every action; the process can still be read.
func TestProcessRoutesNeedAuthorizer(t *testing.T) {
	e := newProcEnv(t, procOpts{noAuthorizer: true})
	guid, el := e.instantiate()
	e.fill(guid, el, dataJa)
	before := len(enqueues(e))
	for _, c := range []struct{ method, path, body string }{
		{http.MethodPut, "/process/next?language=nb", ""},
		{http.MethodPut, "/process/next?language=nb", `{"action":"reject"}`},
		{http.MethodPost, "/process/resume", ""},
	} {
		w := e.do(c.method, "/instances/530001/"+guid+c.path, c.body)
		if w.Code != http.StatusNotImplemented || !strings.Contains(w.Body.String(), "authoriz") {
			t.Errorf("%s %s %s: %d %s", c.method, c.path, c.body, w.Code, w.Body)
		}
	}
	if n := len(enqueues(e)); n != before {
		t.Errorf("%d workflows enqueued without a PDP", n-before)
	}
	if in, _ := e.instance(guid); in.Process.CurrentTask.ElementID != "Task_1" {
		t.Errorf("process moved without a PDP: %+v", in.Process)
	}
	if w := e.do(http.MethodGet, "/instances/530001/"+guid+"/process", ""); w.Code != http.StatusOK {
		t.Errorf("GET process without a PDP: %d %s", w.Code, w.Body)
	}
}

// TestProcessNextStepOverride: the test-only Deps.StepOverride sets the retryStrategy of a step and replaces the
// maxExecutionTime of its command, in every workflow of the transition, and only for the steps it names.
func TestProcessNextStepOverride(t *testing.T) {
	var mu sync.Mutex
	asked := map[string]bool{}
	strategy := json.RawMessage(`{"backoffType":"Exponential","baseInterval":"00:00:01","maxRetries":3}`)
	var guid string
	e := newProcEnv(t, procOpts{stepOverride: func(g, key string) (json.RawMessage, time.Duration) {
		mu.Lock()
		defer mu.Unlock()
		asked[key] = true
		if g != guid {
			t.Errorf("override asked for instance %q, want %q", g, guid)
		}
		switch key {
		case "AcquireProcessingStatus":
			return nil, 7 * time.Second
		case "ExecuteServiceTask":
			return strategy, 5 * time.Second
		case "CommitProcessState":
			return strategy, 0
		}
		return nil, 0
	}})
	var el string
	guid, el = e.instantiate()
	e.fill(guid, el, dataNei)
	e.mustNext(guid, "")

	runs := e.drv.workflows()
	if len(runs) != 3 {
		t.Fatalf("%d workflows", len(runs))
	}
	for _, r := range runs {
		for _, s := range r.wf.Steps {
			key := s.Command.Data.CommandKey
			wantRetry, wantMax := "", ""
			switch key {
			case "AcquireProcessingStatus":
				wantMax = "00:00:07"
			case "ExecuteServiceTask":
				wantRetry, wantMax = string(strategy), "00:00:05"
			case "CommitProcessState":
				wantRetry = string(strategy)
			}
			gotMax := ""
			if s.Command.MaxExecutionTime != nil {
				gotMax = *s.Command.MaxExecutionTime
			}
			if string(s.RetryStrategy) != wantRetry || gotMax != wantMax {
				t.Errorf("%s / %s: retryStrategy %s, maxExecutionTime %q; want %s, %q", r.wf.OperationID, key, s.RetryStrategy, gotMax, wantRetry, wantMax)
			}
		}
	}
	// The engine receives the strategy as JSON, not as a string.
	raw, err := json.Marshal(stepOf(t, runs[1].wf, "CommitProcessState"))
	if err != nil || !strings.Contains(string(raw), `"retryStrategy":{"backoffType":"Exponential"`) {
		t.Errorf("CommitProcessState on the wire: %s %v", raw, err)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, k := range []string{"AcquireProcessingStatus", "CommitProcessState", "ExecuteServiceTask", "ReleaseProcessingStatus"} {
		if !asked[k] {
			t.Errorf("override never asked for %s", k)
		}
	}
}
