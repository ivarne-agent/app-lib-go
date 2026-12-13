package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/expr"
	"altinn.studio/app-lib-go/internal/platform/workflowengine"
	"altinn.studio/app-lib-go/internal/process"
	"altinn.studio/app-lib-go/internal/workflow"
)

// cb is a hand-built engine callback.
type cb struct {
	key       string // route command key
	bodyKey   string // commandKey of the body; "" is key
	appPath   string // "/{org}/{app}" of the route; "" is procBase
	guid      string // route instance guid
	bearer    string // Authorization header; "" sends none
	state     *string
	payload   *string
	stepID    string
	noCollKey bool
}

func (e *procEnv) callback(c cb) *httptest.ResponseRecorder {
	e.t.Helper()
	if c.bodyKey == "" {
		c.bodyKey = c.key
	}
	if c.appPath == "" {
		c.appPath = procBase
	}
	if c.stepID == "" {
		c.stepID = newGUID()
	}
	b, _ := json.Marshal(workflowengine.CallbackRequest{CommandKey: c.bodyKey, Payload: c.payload, WorkflowID: newGUID(), StepID: c.stepID,
		ExecutionReferenceTime: driverBase, State: c.state})
	r := httptest.NewRequest(http.MethodPost, c.appPath+"/instances/530001/"+c.guid+"/workflow-engine-callbacks/"+c.key, bytes.NewReader(b))
	r.Host = "local.altinn.cloud:8000"
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", c.stepID)
	if !c.noCollKey {
		r.Header.Set("Collection-Key", c.guid)
	}
	if c.bearer != "" {
		r.Header.Set("Authorization", c.bearer)
	}
	w := httptest.NewRecorder()
	e.handler.ServeHTTP(w, r)
	return w
}

// testActor is the actor of the test user as the request side puts it in the token.
func testActor() workflow.Actor {
	return workflow.Actor{UserID: new(30001), AuthenticationLevel: new(3), NationalIdentityNumber: new("01019050188"), Language: "nb"}
}

func mintToken(t *testing.T, guid string, commands ...string) string {
	t.Helper()
	tok, err := workflow.MintToken(testCodes, guid, testActor(), commands, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

// sealState seals the stored instance with its versions and every form data element, as the request side does.
func (e *procEnv) sealState(guid string) string {
	e.t.Helper()
	in, v := e.instance(guid)
	st := workflow.State{Instance: in, InstanceVersion: v.Instance, ProcessStateVersion: v.ProcessState, FormData: []workflow.FormData{}}
	for _, el := range in.Data {
		if el.DataType != "skjema" {
			continue
		}
		c, err := e.store.GetData(e.orgCtx(), in.ID, el.ID)
		if err != nil {
			e.t.Fatal(err)
		}
		st.FormData = append(st.FormData, workflow.FormData{ID: el.ID, DataType: el.DataType, Data: c.Bytes})
	}
	s, err := workflow.Seal(testCodes, st, time.Now())
	if err != nil {
		e.t.Fatal(err)
	}
	return s
}

// acquirePayload is the AcquireProcessingStatus payload of Task_1 -> Task_Pdf for the stored instance.
func (e *procEnv) acquirePayload(guid string) *string {
	e.t.Helper()
	m, err := api.NewProcessModel(e.files)
	if err != nil {
		e.t.Fatal(err)
	}
	target, err := m.Next(context.Background(), "Task_1", func(context.Context, process.Gateway, expr.Expr) (bool, error) { return false, nil })
	if err != nil {
		e.t.Fatal(err)
	}
	in, _ := e.instance(guid)
	tr, err := process.Compute(in, target, "")
	if err != nil {
		e.t.Fatal(err)
	}
	p := string(process.AcquireStep(tr).Payload)
	return &p
}

// TestCallbackRefusals: what the callback route refuses before it acts, without a Storage call and without the
// token or the state in the answer or the log.
func TestCallbackRefusals(t *testing.T) {
	var log bytes.Buffer
	e := newProcEnv(t, procOpts{log: &log})
	guid, _ := e.instantiate()
	other, _ := e.instantiate()
	state := e.sealState(guid)
	otherState := e.sealState(other)
	const key = "CommitProcessState"
	tok := mintToken(t, guid, key, "StartTask")
	bearer := "Bearer " + tok

	var env map[string]string
	if err := json.Unmarshal([]byte(state), &env); err != nil {
		t.Fatal(err)
	}
	env["payload"] = strings.Replace(env["payload"], "Task_1", "Task_X", 1)
	b, _ := json.Marshal(env)
	tampered := string(b)
	payload := `{"$type":"processStateChange"}`

	empty := func(t *testing.T, w *httptest.ResponseRecorder) {
		if w.Body.Len() != 0 {
			t.Errorf("body %s", w.Body)
		}
	}
	problem := func(title string, nonRetryable bool) func(*testing.T, *httptest.ResponseRecorder) {
		return func(t *testing.T, w *httptest.ResponseRecorder) {
			p := problemOf(t, w)
			if p["title"] != title || (p["nonRetryable"] == true) != nonRetryable {
				t.Errorf("problem %v", p)
			}
		}
	}
	tests := []struct {
		name   string
		c      cb
		status int
		check  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{"no bearer", cb{key: key, guid: guid, state: &state}, 401, empty},
		{"garbage bearer", cb{key: key, guid: guid, bearer: "Bearer not.a.token", state: &state}, 401, empty},
		{"token of another instance", cb{key: key, guid: guid, bearer: "Bearer " + mintToken(t, other, key), state: &state}, 401, empty},
		{"command not in the token", cb{key: "ReleaseProcessingStatus", guid: guid, bearer: bearer, state: &state}, 401, empty},
		{"another app", cb{key: key, appPath: "/ttd/other-app", guid: guid, bearer: bearer, state: &state}, 404, empty},
		{"state of another instance", cb{key: key, guid: guid, bearer: bearer, state: &otherState, payload: &payload}, 422,
			func(t *testing.T, w *httptest.ResponseRecorder) {
				sameJSON(t, "invalid state", problemOf(t, w), map[string]any{"title": "Invalid State",
					"detail": "Workflow callback state could not be restored for this instance.", "status": float64(422), "nonRetryable": true})
			}},
		{"tampered state", cb{key: key, guid: guid, bearer: bearer, state: &tampered, payload: &payload}, 422, problem("Invalid State", true)},
		{"no state", cb{key: key, guid: guid, bearer: bearer, payload: &payload}, 422, problem("Missing State", true)},
		{"body command key differs", cb{key: key, bodyKey: "ReleaseProcessingStatus", guid: guid, bearer: bearer, state: &state}, 400,
			problem("Invalid Body", true)},
		{"unknown command listed in the token", cb{key: "StartTask", guid: guid, bearer: bearer, state: &state}, 404, problem("Command Not Found", true)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := len(e.store.Record())
			w := e.callback(tc.c)
			if w.Code != tc.status {
				t.Fatalf("%d, want %d: %s", w.Code, tc.status, w.Body)
			}
			tc.check(t, w)
			if calls := e.store.Record()[before:]; len(calls) != 0 {
				t.Errorf("Storage calls %+v", calls)
			}
			for _, secret := range []string{tok, state, env["signature"], otherState, tampered} {
				if strings.Contains(w.Body.String(), secret) {
					t.Error("the answer contains the token or the state")
				}
			}
		})
	}
	if len(e.eng.Enqueues) != 0 {
		t.Errorf("%d enqueues", len(e.eng.Enqueues))
	}
	sig := env["signature"]
	for _, secret := range []string{tok, state, sig, strings.Split(tok, ".")[2], tampered} {
		if strings.Contains(log.String(), secret) {
			t.Errorf("the log contains the token or the state:\n%s", log.String())
			break
		}
	}
	if !strings.Contains(log.String(), "workflow callback refused") {
		t.Errorf("the refusals were not logged:\n%s", log.String())
	}
}

// TestCallbackAcquireSuperseded: an acquire that loses to a newer change (412) or to another transition (409
// process_status_conflict) answers 200 with the incoming state and enqueues nothing.
func TestCallbackAcquireSuperseded(t *testing.T) {
	t.Run("newer version", func(t *testing.T) {
		e := newProcEnv(t, procOpts{})
		guid, el := e.instantiate()
		e.fill(guid, el, dataNei)
		state, payload := e.sealState(guid), e.acquirePayload(guid)
		e.fill(guid, el, dataJa) // Storage moves on after the state was captured
		w := e.callback(cb{key: "AcquireProcessingStatus", guid: guid, bearer: "Bearer " + mintToken(t, guid, "AcquireProcessingStatus"),
			state: &state, payload: payload})
		superseded(t, e, w, guid, state, instance.ProcessStatusIdle)
	})
	t.Run("already processing", func(t *testing.T) {
		e := newProcEnv(t, procOpts{})
		guid, el := e.instantiate()
		e.fill(guid, el, dataNei)
		payload := e.acquirePayload(guid)
		in, _ := e.instance(guid)
		ps := *in.Process
		ps.Status = instance.ProcessStatusProcessing
		if _, err := e.store.UpdateProcess(e.ctx(), in.ID, ps); err != nil {
			t.Fatal(err)
		}
		state := e.sealState(guid) // current versions: the status check refuses, not the fences
		w := e.callback(cb{key: "AcquireProcessingStatus", guid: guid, bearer: "Bearer " + mintToken(t, guid, "AcquireProcessingStatus"),
			state: &state, payload: payload})
		superseded(t, e, w, guid, state, instance.ProcessStatusProcessing)
	})
}

func superseded(t *testing.T, e *procEnv, w *httptest.ResponseRecorder, guid, state string, status instance.ProcessStatus) {
	t.Helper()
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var resp workflowengine.CallbackResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.State == nil || *resp.State != state || resp.Defer != nil {
		t.Errorf("answer %s, want the incoming state", w.Body)
	}
	if len(e.eng.Enqueues) != 0 {
		t.Errorf("%d enqueues", len(e.eng.Enqueues))
	}
	if in, _ := e.instance(guid); in.Process.Status != status {
		t.Errorf("process status %s, want %s", in.Process.Status, status)
	}
	mutations := 0
	for _, c := range e.store.Record() {
		if c.Op == "Mutate" {
			mutations++
			if c.Token != orgToken {
				t.Error("the acquire did not act as the service owner")
			}
		}
	}
	if mutations != 1 {
		t.Errorf("%d mutations, want the refused acquire", mutations)
	}
}

// TestCallbackServiceOwnerRefusedNamesThePolicy: a Storage 403 on a callback's save is retried (500, as any Storage
// failure) and the log says that the policy must give the org read and write, as .NET's
// ServiceOwnerAuthorizationDiagnostics does. Seen on the full localtest stack with a policy variant without org write.
func TestCallbackServiceOwnerRefusedNamesThePolicy(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusBadGateway} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			var log bytes.Buffer
			e := newProcEnv(t, procOpts{log: &log})
			guid, el := e.instantiate()
			e.fill(guid, el, dataNei)
			state, payload := e.sealState(guid), e.acquirePayload(guid)
			e.store.Fail = func(op string) error {
				if op == "Mutate" {
					return storageErr(status)
				}
				return nil
			}
			w := e.callback(cb{key: "AcquireProcessingStatus", guid: guid, bearer: "Bearer " + mintToken(t, guid, "AcquireProcessingStatus"),
				state: &state, payload: payload})
			if p := problemOf(t, w); w.Code != http.StatusInternalServerError || p["title"] != "Callback Failed" || p["nonRetryable"] == true {
				t.Fatalf("%d %v", w.Code, p)
			}
			named := strings.Contains(log.String(), "policy.xml gives the org [org] read and write") && strings.Contains(log.String(), "org=ttd")
			if named != (status == http.StatusForbidden) {
				t.Errorf("policy hint in the log = %v for %d: %s", named, status, log.String())
			}
		})
	}
}
