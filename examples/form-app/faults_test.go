package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const (
	tGUID  = "0b8d7f8e-1d2c-4c5b-9a6e-3f2a1b0c9d8e"
	tOther = "11111111-2222-4333-8444-555555555555"
)

// faultEnv is the wrapper around a stub of the app: the stub answers every callback 200 {"state":"from-app"} and
// counts its calls.
type faultEnv struct {
	t     *testing.T
	f     *faults
	h     http.Handler
	calls atomic.Int32
}

func newFaultEnv(t *testing.T) *faultEnv {
	e := &faultEnv{t: t, f: newFaults(slog.New(slog.NewTextHandler(io.Discard, nil)))}
	e.h = e.f.middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e.calls.Add(1)
		if b, _ := io.ReadAll(r.Body); r.Method == http.MethodPost && !strings.Contains(string(b), `"stepId"`) {
			t.Errorf("the app got the body %q", b)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"state":"from-app"}`))
	}))
	return e
}

func (e *faultEnv) put(body string) *httptest.ResponseRecorder {
	e.t.Helper()
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/ttd/go-form-app/_test/faults", strings.NewReader(body)))
	return w
}

func (e *faultEnv) mustPut(body string) {
	e.t.Helper()
	if w := e.put(body); w.Code != http.StatusOK {
		e.t.Fatalf("PUT faults: %d %s", w.Code, w.Body)
	}
}

// callback posts one attempt of a step as the engine does.
func (e *faultEnv) callback(ctx context.Context, guid, key, step string) *httptest.ResponseRecorder {
	e.t.Helper()
	body := `{"commandKey":"` + key + `","stepId":"` + step + `","state":"sealed-state"}`
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/ttd/go-form-app/instances/530001/"+guid+"/workflow-engine-callbacks/"+key, strings.NewReader(body))
	r.Header.Set("Idempotency-Key", step)
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w
}

func (e *faultEnv) list(query string) []fault {
	e.t.Helper()
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ttd/go-form-app/_test/faults"+query, nil))
	var out []fault
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &out) != nil {
		e.t.Fatalf("GET faults: %d %s", w.Code, w.Body)
	}
	return out
}

func TestFaultTransientCountsPerStep(t *testing.T) {
	e := newFaultEnv(t)
	e.mustPut(`[{"instance":"` + strings.ToUpper(tGUID) + `","command":"ExecuteServiceTask","mode":"transient","count":3}]`)
	for i := 1; i <= 4; i++ {
		w := e.callback(context.Background(), tGUID, "ExecuteServiceTask", "step-1")
		want := http.StatusInternalServerError
		if i == 4 {
			want = http.StatusOK
		}
		if w.Code != want {
			t.Errorf("attempt %d: %d, want %d", i, w.Code, want)
		}
		if i < 4 && strings.Contains(w.Body.String(), "nonRetryable") {
			t.Errorf("transient answer carries the marker: %s", w.Body)
		}
	}
	if e.calls.Load() != 1 {
		t.Errorf("the app ran %d times, want 1 (only the attempt that passed)", e.calls.Load())
	}
	// Another step of the same command has its own count; another command and another instance are untouched.
	if w := e.callback(context.Background(), tGUID, "ExecuteServiceTask", "step-2"); w.Code != http.StatusInternalServerError {
		t.Errorf("a new step: %d", w.Code)
	}
	if w := e.callback(context.Background(), tGUID, "CommitProcessState", "step-3"); w.Code != http.StatusOK {
		t.Errorf("another command: %d", w.Code)
	}
	if w := e.callback(context.Background(), tOther, "ExecuteServiceTask", "step-4"); w.Code != http.StatusOK {
		t.Errorf("another instance: %d", w.Code)
	}
	got := e.list("")
	if len(got) != 1 || got[0].Hits != 4 || got[0].Steps["step-1"] != 3 || got[0].Steps["step-2"] != 1 || got[0].Instance != tGUID {
		t.Errorf("list %+v", got)
	}
}

func TestFaultTransientForeverAndStatus(t *testing.T) {
	e := newFaultEnv(t)
	e.mustPut(`[{"instance":"` + tGUID + `","command":"CommitProcessState","mode":"transient","status":503}]`)
	for i := range 10 {
		if w := e.callback(context.Background(), tGUID, "CommitProcessState", "s"); w.Code != http.StatusServiceUnavailable {
			t.Fatalf("attempt %d: %d", i+1, w.Code)
		}
	}
	if e.calls.Load() != 0 {
		t.Errorf("the app ran %d times", e.calls.Load())
	}
}

func TestFaultPermanentHasTheMarker(t *testing.T) {
	e := newFaultEnv(t)
	e.mustPut(`[{"instance":"` + tGUID + `","command":"AcquireProcessingStatus","mode":"permanent","count":1}]`)
	w := e.callback(context.Background(), tGUID, "AcquireProcessingStatus", "s")
	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if w.Code != http.StatusUnprocessableEntity || body["nonRetryable"] != true || w.Header().Get("Content-Type") != "application/problem+json; charset=utf-8" {
		t.Errorf("permanent: %d %v %s", w.Code, w.Header(), w.Body)
	}
	if w := e.callback(context.Background(), tGUID, "AcquireProcessingStatus", "s"); w.Code != http.StatusOK || e.calls.Load() != 1 {
		t.Errorf("the resumed step: %d, app calls %d", w.Code, e.calls.Load())
	}
}

func TestFaultReplayRunsTheCommand(t *testing.T) {
	e := newFaultEnv(t)
	e.mustPut(`[{"instance":"` + tGUID + `","command":"CommitProcessState","mode":"replay","count":1}]`)
	if w := e.callback(context.Background(), tGUID, "CommitProcessState", "s"); w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "from-app") {
		t.Errorf("replay: %d %s", w.Code, w.Body)
	}
	if e.calls.Load() != 1 {
		t.Errorf("the app ran %d times, want 1", e.calls.Load())
	}
	if w := e.callback(context.Background(), tGUID, "CommitProcessState", "s"); w.Code != http.StatusOK || w.Body.String() != `{"state":"from-app"}` || e.calls.Load() != 2 {
		t.Errorf("second attempt: %d %s, app calls %d", w.Code, w.Body, e.calls.Load())
	}
}

func TestFaultDeferEchoesTheState(t *testing.T) {
	e := newFaultEnv(t)
	e.mustPut(`[{"instance":"` + tGUID + `","command":"ExecuteServiceTask","mode":"defer","count":1,"delay":"00:00:10"}]`)
	w := e.callback(context.Background(), tGUID, "ExecuteServiceTask", "s")
	if w.Code != http.StatusOK || w.Body.String() != `{"defer":{"delay":"00:00:10","reason":"m4 test fault"},"state":"sealed-state"}` || e.calls.Load() != 0 {
		t.Errorf("defer: %d %s, app calls %d", w.Code, w.Body, e.calls.Load())
	}
	if w := e.callback(context.Background(), tGUID, "ExecuteServiceTask", "s"); w.Code != http.StatusOK || e.calls.Load() != 1 {
		t.Errorf("after the deferral: %d, app calls %d", w.Code, e.calls.Load())
	}
}

func TestFaultSleep(t *testing.T) {
	e := newFaultEnv(t)
	e.mustPut(`[{"instance":"` + tGUID + `","command":"ExecuteServiceTask","mode":"sleep","count":2,"sleep":"30ms"}]`)
	start := time.Now()
	if w := e.callback(context.Background(), tGUID, "ExecuteServiceTask", "s"); w.Code != http.StatusOK || time.Since(start) < 30*time.Millisecond || e.calls.Load() != 1 {
		t.Errorf("sleep: %d after %v, app calls %d", w.Code, time.Since(start), e.calls.Load())
	}
	// The engine hangs up (its step timeout): the wrapper stops waiting and the command does not run.
	e.mustPut(`[{"instance":"` + tGUID + `","command":"ExecuteServiceTask","mode":"sleep","count":1,"sleep":"1h"}]`)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start = time.Now()
	e.callback(ctx, tGUID, "ExecuteServiceTask", "s2")
	if time.Since(start) > 5*time.Second || e.calls.Load() != 1 {
		t.Errorf("cancelled sleep took %v, app calls %d", time.Since(start), e.calls.Load())
	}
}

func TestFaultOverride(t *testing.T) {
	e := newFaultEnv(t)
	e.mustPut(`[{"instance":"` + tGUID + `","command":"CommitProcessState","mode":"override","retryStrategy":{"backoffType":"Exponential","baseInterval":"00:00:01","maxRetries":3}},` +
		`{"instance":"` + tGUID + `","command":"ExecuteServiceTask","mode":"override","maxExecutionTime":"5s"}]`)
	if o := e.f.override(tGUID, "CommitProcessState"); string(o.RetryStrategy) != `{"backoffType":"Exponential","baseInterval":"00:00:01","maxRetries":3}` || o.MaxExecutionTime != 0 {
		t.Errorf("commit override %+v", o)
	}
	if o := e.f.override(strings.ToUpper(tGUID), "ExecuteServiceTask"); o.RetryStrategy != nil || o.MaxExecutionTime != 5*time.Second {
		t.Errorf("service task override %+v", o)
	}
	if o := e.f.override(tOther, "CommitProcessState"); o.RetryStrategy != nil || o.MaxExecutionTime != 0 {
		t.Errorf("another instance %+v", o)
	}
	// An override does not touch the callbacks.
	if w := e.callback(context.Background(), tGUID, "CommitProcessState", "s"); w.Code != http.StatusOK {
		t.Errorf("callback with an override: %d", w.Code)
	}
}

func TestFaultControl(t *testing.T) {
	e := newFaultEnv(t)
	for _, bad := range []string{
		`{}`, `[null]`, `[{"instance":"x","command":"C","mode":"transient"}]`,
		`[{"instance":"` + tGUID + `","mode":"transient"}]`,
		`[{"instance":"` + tGUID + `","command":"C","mode":"explode"}]`,
		`[{"instance":"` + tGUID + `","command":"C","mode":"transient","count":-1}]`,
		`[{"instance":"` + tGUID + `","command":"C","mode":"transient","status":200}]`,
		`[{"instance":"` + tGUID + `","command":"C","mode":"defer","delay":"10s"}]`,
		`[{"instance":"` + tGUID + `","command":"C","mode":"sleep","sleep":"00:00:10"}]`,
		`[{"instance":"` + tGUID + `","command":"C","mode":"override"}]`,
	} {
		if w := e.put(bad); w.Code != http.StatusBadRequest {
			t.Errorf("PUT %s: %d", bad, w.Code)
		}
	}
	e.mustPut(`[{"instance":"` + tGUID + `","command":"A","mode":"transient"},{"instance":"` + tGUID + `","command":"B","mode":"transient"}]`)
	e.mustPut(`[{"instance":"` + tOther + `","command":"A","mode":"transient"}]`)
	// A PUT replaces the faults of the instances it names only.
	e.mustPut(`[{"instance":"` + tGUID + `","command":"C","mode":"transient"}]`)
	if got := e.list(""); len(got) != 2 {
		t.Errorf("after replace: %+v", got)
	}
	if got := e.list("?instance=" + tOther); len(got) != 1 || got[0].Command != "A" {
		t.Errorf("filtered: %+v", got)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/ttd/go-form-app/_test/faults?instance="+tGUID, nil))
	if w.Code != http.StatusNoContent {
		t.Errorf("DELETE: %d", w.Code)
	}
	if got := e.list(""); len(got) != 1 || got[0].Instance != tOther {
		t.Errorf("after DELETE of one instance: %+v", got)
	}
	w = httptest.NewRecorder()
	e.h.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/ttd/go-form-app/_test/faults", nil))
	if got := e.list(""); w.Code != http.StatusNoContent || len(got) != 0 {
		t.Errorf("after DELETE of all: %d %+v", w.Code, got)
	}
	w = httptest.NewRecorder()
	e.h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/ttd/go-form-app/_test/faults", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: %d", w.Code)
	}
	// Every other request reaches the app unchanged.
	w = httptest.NewRecorder()
	e.h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ttd/go-form-app/instances/530001/"+tGUID+"/process", nil))
	if w.Code != http.StatusOK || e.calls.Load() != 1 {
		t.Errorf("other route: %d, app calls %d", w.Code, e.calls.Load())
	}
}

func TestFaultOptionsGate(t *testing.T) {
	env := func(kv ...string) func(string) string {
		m := map[string]string{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return func(k string) string { return m[k] }
	}
	if opts, err := testFaultOptions(env("ASPNETCORE_ENVIRONMENT", "Development")); opts != nil || err != nil {
		t.Errorf("unset: %v %v", opts, err)
	}
	if opts, err := testFaultOptions(env(testFaultsEnv, "0", "ASPNETCORE_ENVIRONMENT", "Development")); opts != nil || err != nil {
		t.Errorf("0: %v %v", opts, err)
	}
	for _, e := range []string{"", "Production", "Staging"} {
		if opts, err := testFaultOptions(env(testFaultsEnv, "1", "ASPNETCORE_ENVIRONMENT", e)); opts != nil || err == nil {
			t.Errorf("on in %q: %v %v", e, opts, err)
		}
	}
	if _, err := testFaultOptions(env(testFaultsEnv, "yes", "ASPNETCORE_ENVIRONMENT", "Development")); err == nil {
		t.Error("a value other than 1 was accepted")
	}
	if opts, err := testFaultOptions(env(testFaultsEnv, "1", "ASPNETCORE_ENVIRONMENT", "Development")); len(opts) != 2 || err != nil {
		t.Errorf("on in Development: %d options, %v", len(opts), err)
	}
}
