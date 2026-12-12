package main

// Test-only fault injection for the workflow engine callbacks (design/m4.md 1.2, WP F2). It exists so that
// scripts/smoke-m4-process.sh can make a step fail, retry, replay, defer or hang against the real workflow engine.
//
// It is off unless FORMAPP_TEST_FAULTS=1, and the app refuses to start with FORMAPP_TEST_FAULTS=1 unless
// ASPNETCORE_ENVIRONMENT is Development. When on, it wraps the app's handler:
//
//   - PUT    /{org}/{app}/_test/faults   body [{fault}, ...]: replaces the faults of every instance named in the body
//   - GET    /{org}/{app}/_test/faults[?instance=guid]: the faults with their hit counts
//   - DELETE /{org}/{app}/_test/faults[?instance=guid]: clears the faults of the instance, or all
//
// and intercepts POST /{org}/{app}/instances/{party}/{guid}/workflow-engine-callbacks/{commandKey} when a fault
// names that instance and command. A fault is counted per step (the callback's Idempotency-Key, the engine's step
// id): with count 3, the first three attempts of each matching step are affected and later attempts pass. Count 0
// affects every attempt. The control route has no authentication: this is a localhost test app.
//
// Modes:
//
//   - transient: answer status (default 500) without running the command; the engine retries
//   - permanent: answer status (default 422) with "nonRetryable": true without running the command; the step fails
//   - replay:    run the command, throw its answer away and answer 500; the engine sends the step again
//   - defer:     answer 200 {"state": <the request's state>, "defer": {"delay", "reason"}} without running the command
//   - sleep:     wait sleep (a Go duration) before running the command; stops waiting when the engine hangs up
//   - override:  no callback change; the steps the app enqueues for the instance and command get retryStrategy
//                and maxExecutionTime (app.WithTestStepOverride)

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"altinn.studio/app-lib-go/app"
)

// testFaultsEnv turns the fault injection on.
const testFaultsEnv = "FORMAPP_TEST_FAULTS"

// testFaultOptions returns the app options of the fault injection: none unless FORMAPP_TEST_FAULTS=1, an error when
// it is set outside Development.
func testFaultOptions(getenv func(string) string) ([]app.Option, error) {
	switch v := getenv(testFaultsEnv); v {
	case "", "0", "false":
		return nil, nil
	case "1", "true":
	default:
		return nil, fmt.Errorf("%s must be 1 or unset, got %q", testFaultsEnv, v)
	}
	if env := getenv("ASPNETCORE_ENVIRONMENT"); !strings.EqualFold(env, "Development") {
		return nil, fmt.Errorf("%s=1 is for local tests only, and ASPNETCORE_ENVIRONMENT is %q, not Development", testFaultsEnv, env)
	}
	f := newFaults(slog.Default())
	f.log.Warn("test fault injection is on: " + testFaultsEnv + "=1")
	return []app.Option{app.WithMiddleware(f.middleware), app.WithTestStepOverride(f.override)}, nil
}

// fault is one entry of the control route.
type fault struct {
	Instance string `json:"instance"`
	Command  string `json:"command"`
	Mode     string `json:"mode"`
	Count    int    `json:"count"`
	// Status is the answer of transient (default 500) and permanent (default 422).
	Status int `json:"status,omitempty"`
	// Sleep is the wait of sleep, a Go duration.
	Sleep string `json:"sleep,omitempty"`
	// Delay and Reason are the deferral of defer; Delay is a TimeSpan such as "00:00:10".
	Delay  string `json:"delay,omitempty"`
	Reason string `json:"reason,omitempty"`
	// RetryStrategy and MaxExecutionTime (a Go duration) are the step override of override.
	RetryStrategy    json.RawMessage `json:"retryStrategy,omitempty"`
	MaxExecutionTime string          `json:"maxExecutionTime,omitempty"`

	// Hits is how often the fault was applied; Steps the hits by step id. Only in GET's answer.
	Hits  int            `json:"hits"`
	Steps map[string]int `json:"steps,omitempty"`

	sleep, maxExec time.Duration
}

var (
	guidPattern     = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	timeSpanPattern = regexp.MustCompile(`^(\d+\.)?\d{2}:\d{2}:\d{2}(\.\d{1,7})?$`)
)

func (f *fault) check() error {
	f.Instance = strings.ToLower(strings.TrimSpace(f.Instance))
	if !guidPattern.MatchString(f.Instance) {
		return fmt.Errorf("instance %q is not a guid", f.Instance)
	}
	if f.Command == "" {
		return errors.New("command is required")
	}
	if f.Count < 0 {
		return errors.New("count must not be negative")
	}
	var err error
	switch f.Mode {
	case "transient", "permanent":
		if f.Status != 0 && (f.Status < 400 || f.Status > 599) {
			return fmt.Errorf("status %d is not an error status", f.Status)
		}
	case "replay":
	case "defer":
		if !timeSpanPattern.MatchString(f.Delay) {
			return fmt.Errorf("defer needs delay as a TimeSpan such as 00:00:10, got %q", f.Delay)
		}
	case "sleep":
		if f.sleep, err = time.ParseDuration(f.Sleep); err != nil || f.sleep <= 0 {
			return fmt.Errorf("sleep needs sleep as a positive Go duration such as 10s, got %q", f.Sleep)
		}
	case "override":
		if len(f.RetryStrategy) > 0 && !json.Valid(f.RetryStrategy) {
			return errors.New("retryStrategy is not JSON")
		}
		if f.MaxExecutionTime != "" {
			if f.maxExec, err = time.ParseDuration(f.MaxExecutionTime); err != nil || f.maxExec <= 0 {
				return fmt.Errorf("maxExecutionTime needs a positive Go duration, got %q", f.MaxExecutionTime)
			}
		}
		if len(f.RetryStrategy) == 0 && f.maxExec == 0 {
			return errors.New("override needs retryStrategy or maxExecutionTime")
		}
	default:
		return fmt.Errorf("mode %q is not one of transient, permanent, replay, defer, sleep, override", f.Mode)
	}
	f.Hits, f.Steps = 0, map[string]int{}
	return nil
}

// faults holds the faults of every instance.
type faults struct {
	log  *slog.Logger
	mu   sync.Mutex
	list []*fault
}

func newFaults(log *slog.Logger) *faults { return &faults{log: log} }

// override is the app.WithTestStepOverride function: the first override fault of the instance and command.
func (f *faults) override(instanceGUID, commandKey string) app.StepOverride {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, ft := range f.list {
		if ft.Mode == "override" && ft.Instance == strings.ToLower(instanceGUID) && ft.Command == commandKey {
			ft.Hits++
			return app.StepOverride{RetryStrategy: ft.RetryStrategy, MaxExecutionTime: ft.maxExec}
		}
	}
	return app.StepOverride{}
}

// take returns a copy of the callback fault to apply to this attempt of the step and the number of the attempt it
// affects, and counts it; nil when none applies.
func (f *faults) take(instanceGUID, commandKey, stepID string) (*fault, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, ft := range f.list {
		if ft.Mode == "override" || ft.Instance != instanceGUID || ft.Command != commandKey {
			continue
		}
		if ft.Count > 0 && ft.Steps[stepID] >= ft.Count {
			continue
		}
		ft.Steps[stepID]++
		ft.Hits++
		c := *ft
		c.Steps = nil
		return &c, ft.Steps[stepID]
	}
	return nil, 0
}

// matches reports whether any callback fault names the instance and command, so the body is read only then.
func (f *faults) matches(instanceGUID, commandKey string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, ft := range f.list {
		if ft.Mode != "override" && ft.Instance == instanceGUID && ft.Command == commandKey {
			return true
		}
	}
	return false
}

// middleware is the app.WithMiddleware function.
func (f *faults) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		switch {
		case len(parts) == 5 && parts[0] == "" && parts[3] == "_test" && parts[4] == "faults":
			f.control(w, r)
		case r.Method == http.MethodPost && len(parts) == 8 && parts[0] == "" && parts[3] == "instances" &&
			parts[6] == "workflow-engine-callbacks":
			f.callback(w, r, next, strings.ToLower(parts[5]), parts[7])
		default:
			next.ServeHTTP(w, r)
		}
	})
}

// maxFaultBody bounds the callback body the wrapper reads: the runtime's own limit is 33 MiB.
const maxFaultBody = 40 << 20

func (f *faults) callback(w http.ResponseWriter, r *http.Request, next http.Handler, instanceGUID, commandKey string) {
	if !f.matches(instanceGUID, commandKey) {
		next.ServeHTTP(w, r)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxFaultBody))
	if err != nil {
		http.Error(w, "reading the callback body: "+err.Error(), http.StatusBadRequest)
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	var body struct {
		StepID string          `json:"stepId"`
		State  json.RawMessage `json:"state"`
	}
	_ = json.Unmarshal(raw, &body)
	stepID := r.Header.Get("Idempotency-Key")
	if stepID == "" {
		stepID = body.StepID
	}
	ft, attempt := f.take(instanceGUID, commandKey, stepID)
	if ft == nil {
		next.ServeHTTP(w, r)
		return
	}
	log := f.log.With("instance", instanceGUID, "command", commandKey, "step", stepID, "mode", ft.Mode, "attempt", attempt)
	switch ft.Mode {
	case "transient":
		log.Warn("test fault: transient failure")
		writeFault(w, cmpStatus(ft.Status, http.StatusInternalServerError), false)
	case "permanent":
		log.Warn("test fault: permanent failure")
		writeFault(w, cmpStatus(ft.Status, http.StatusUnprocessableEntity), true)
	case "replay":
		rec := &discardWriter{header: http.Header{}}
		next.ServeHTTP(rec, r)
		log.Warn("test fault: the command ran, its answer is replaced by 500", "commandStatus", rec.status())
		writeFault(w, http.StatusInternalServerError, false)
	case "defer":
		state := body.State
		if len(state) == 0 {
			state = json.RawMessage("null")
		}
		reason := ft.Reason
		if reason == "" {
			reason = "m4 test fault"
		}
		out, _ := json.Marshal(map[string]any{"state": state, "defer": map[string]string{"delay": ft.Delay, "reason": reason}})
		log.Warn("test fault: deferred", "delay", ft.Delay)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write(out)
	case "sleep":
		log.Warn("test fault: sleeping before the command", "sleep", ft.sleep)
		t := time.NewTimer(ft.sleep)
		defer t.Stop()
		select {
		case <-t.C:
			next.ServeHTTP(w, r)
		case <-r.Context().Done():
			log.Warn("test fault: the engine hung up during the sleep; the command did not run")
		}
	}
}

func cmpStatus(s, def int) int {
	if s == 0 {
		return def
	}
	return s
}

func writeFault(w http.ResponseWriter, status int, nonRetryable bool) {
	body := map[string]any{"title": "Injected test fault", "status": status, "detail": "FORMAPP_TEST_FAULTS"}
	if nonRetryable {
		body["nonRetryable"] = true
	}
	out, _ := json.Marshal(body)
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(out)
}

// discardWriter is a ResponseWriter that keeps only the status.
type discardWriter struct {
	header http.Header
	code   int
}

func (d *discardWriter) Header() http.Header         { return d.header }
func (d *discardWriter) Write(b []byte) (int, error) { return len(b), nil }
func (d *discardWriter) WriteHeader(code int) {
	if d.code == 0 {
		d.code = code
	}
}
func (d *discardWriter) status() int { return cmpStatus(d.code, http.StatusOK) }

func (f *faults) control(w http.ResponseWriter, r *http.Request) {
	only := strings.ToLower(r.URL.Query().Get("instance"))
	switch r.Method {
	case http.MethodGet:
		f.mu.Lock()
		out := []fault{}
		for _, ft := range f.list {
			if only == "" || ft.Instance == only {
				c := *ft
				c.Steps = map[string]int{}
				for k, v := range ft.Steps {
					c.Steps[k] = v
				}
				out = append(out, c)
			}
		}
		f.mu.Unlock()
		writeJSON(w, http.StatusOK, out)
	case http.MethodPut:
		var in []*fault
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
			http.Error(w, "the body must be a JSON array of faults: "+err.Error(), http.StatusBadRequest)
			return
		}
		named := map[string]bool{}
		for i, ft := range in {
			if ft == nil {
				http.Error(w, fmt.Sprintf("fault %d is null", i), http.StatusBadRequest)
				return
			}
			if err := ft.check(); err != nil {
				http.Error(w, fmt.Sprintf("fault %d: %v", i, err), http.StatusBadRequest)
				return
			}
			named[ft.Instance] = true
		}
		f.mu.Lock()
		kept := f.list[:0:0]
		for _, ft := range f.list {
			if !named[ft.Instance] {
				kept = append(kept, ft)
			}
		}
		f.list = append(kept, in...)
		f.mu.Unlock()
		f.log.Warn("test faults set", "faults", len(in), "instances", len(named))
		writeJSON(w, http.StatusOK, in)
	case http.MethodDelete:
		f.mu.Lock()
		kept := f.list[:0:0]
		for _, ft := range f.list {
			if only != "" && ft.Instance != only {
				kept = append(kept, ft)
			}
		}
		removed := len(f.list) - len(kept)
		f.list = kept
		f.mu.Unlock()
		f.log.Warn("test faults cleared", "instance", only, "removed", removed)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	out, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(out)
}
