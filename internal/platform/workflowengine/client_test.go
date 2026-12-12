package workflowengine

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/httpx"
)

const (
	testGUID = "36d311dc-e87e-40bf-be5d-04977d3edb73"
	testWfID = "01a26c27-275a-7ced-a403-5f6c9ba8f245"
)

type seen struct {
	method, rawPath, query string
	header                 http.Header
	body                   []byte
}

// engine serves fn and records every request.
func engine(t *testing.T, fn http.HandlerFunc) (*Client, func() []seen) {
	t.Helper()
	var mu sync.Mutex
	var reqs []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		reqs = append(reqs, seen{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Clone(), b})
		mu.Unlock()
		fn(w, r)
	}))
	t.Cleanup(srv.Close)
	c, err := New(Options{BaseURL: srv.URL + "/api/v1/", HTTP: []httpx.Option{httpx.WithBackoff(time.Millisecond)}})
	if err != nil {
		t.Fatal(err)
	}
	return c, func() []seen {
		mu.Lock()
		defer mu.Unlock()
		return append([]seen(nil), reqs...)
	}
}

func reply(status int, contentType, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func acquireRequest() EnqueueRequest {
	payload, state := `{"$type":"acquireProcessingStatus"}`, `{"payload":"{}","signature":"x","secretId":"local-dev"}`
	return EnqueueRequest{
		Labels:  map[string]string{"processNextTargetTask": "Task_2"},
		Context: AppContext{Org: "ttd", App: "go-form-app", InstanceOwnerPartyID: 530001, InstanceGUID: testGUID, CallbackToken: "jwt"},
		Workflows: []Workflow{{
			OperationID:    "Process next: Mark instance as processing",
			Steps:          []Step{{OperationID: "AcquireProcessingStatus", Command: AppCommand("AcquireProcessingStatus", &payload)}},
			State:          &state,
			DependsOnHeads: true,
		}},
	}
}

const (
	problemJSON  = "application/problem+json"
	enqueuedBody = `{"workflows":[{"ref":null,"databaseId":"` + testWfID + `","namespace":"ttd/go-form-app"}]}`
)

func TestEnqueue(t *testing.T) {
	tests := []struct {
		name         string
		status       int
		ctype, body  string
		wantErr      error
		wantStatus   int
		wantReplayed bool
		wantCalls    int
	}{
		{name: "created", status: 201, ctype: "application/json", body: enqueuedBody, wantCalls: 1},
		{name: "replay of the same key", status: 200, ctype: "application/json", body: enqueuedBody, wantReplayed: true, wantCalls: 1},
		{name: "invalid", status: 400, ctype: problemJSON, body: `{"title":"Bad Request","status":400,"detail":"Workflow must have at least one step"}`, wantStatus: 400, wantCalls: 1},
		{name: "idempotency conflict", status: 409, ctype: problemJSON, body: `{"status":409,"detail":"Idempotency conflict: the key 'k' was already used with a different request body or collection key."}`, wantErr: ErrIdempotencyConflict, wantStatus: 409, wantCalls: 1},
		{name: "backpressure", status: 429, ctype: problemJSON, body: `{"status":429,"detail":"busy"}`, wantErr: ErrBackpressure, wantStatus: 429, wantCalls: 1},
		{name: "server error is not retried", status: 500, body: "boom", wantStatus: 500, wantCalls: 1},
		{name: "unavailable is retried with the same key", status: 503, body: "", wantStatus: 503, wantCalls: 3},
		{name: "fewer workflows than asked", status: 201, ctype: "application/json", body: `{"workflows":[]}`, wantErr: errAny, wantCalls: 1},
		{name: "workflow id not a guid", status: 201, ctype: "application/json", body: `{"workflows":[{"databaseId":"x","namespace":"n"}]}`, wantErr: errAny, wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, reqs := engine(t, reply(tt.status, tt.ctype, tt.body))
			got, err := c.Enqueue(context.Background(), "ttd", "go-form-app", "process-next-operation-abc-7", testGUID, acquireRequest())
			calls := reqs()
			if len(calls) != tt.wantCalls {
				t.Fatalf("calls = %d, want %d", len(calls), tt.wantCalls)
			}
			r := calls[0]
			if r.method != "POST" || r.rawPath != "/api/v1/ttd%2Fgo-form-app/workflows" || r.query != "" {
				t.Errorf("request %s %s?%s", r.method, r.rawPath, r.query)
			}
			if r.header.Get("Idempotency-Key") != "process-next-operation-abc-7" || r.header.Get("Collection-Key") != testGUID ||
				r.header.Get("Authorization") != "" || !strings.HasPrefix(r.header.Get("Content-Type"), "application/json") {
				t.Errorf("headers %v", r.header)
			}
			want, _ := json.Marshal(acquireRequest())
			if string(r.body) != string(want) {
				t.Errorf("body %s", r.body)
			}
			if tt.wantErr == nil && tt.wantStatus == 0 {
				if err != nil || got.Replayed != tt.wantReplayed || got.Workflows[0].DatabaseID != testWfID {
					t.Fatalf("got %+v, %v", got, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("got %+v, want an error", got)
			}
			if tt.wantErr != nil && tt.wantErr != errAny && !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if httpx.StatusOf(err) != tt.wantStatus {
				t.Errorf("status of %v = %d, want %d", err, httpx.StatusOf(err), tt.wantStatus)
			}
		})
	}
}

var errAny = errors.New("any error")

func TestEnqueueRefusesBadArguments(t *testing.T) {
	c, reqs := engine(t, reply(201, "application/json", enqueuedBody))
	ctx := context.Background()
	for name, call := range map[string]func() error{
		"no key":       func() error { _, err := c.Enqueue(ctx, "ttd", "app", "", testGUID, acquireRequest()); return err },
		"no workflows": func() error { _, err := c.Enqueue(ctx, "ttd", "app", "k", testGUID, EnqueueRequest{}); return err },
		"slash in org": func() error { _, err := c.Enqueue(ctx, "t/d", "app", "k", testGUID, acquireRequest()); return err },
		"empty app":    func() error { _, err := c.Enqueue(ctx, "ttd", "", "k", testGUID, acquireRequest()); return err },
		"percent":      func() error { _, err := c.Enqueue(ctx, "ttd", "a%2Fb", "k", testGUID, acquireRequest()); return err },
		"long key": func() error {
			_, err := c.Enqueue(ctx, "ttd", "app", "k", strings.Repeat("x", 201), acquireRequest())
			return err
		},
		"collection /":  func() error { _, err := c.Collection(ctx, "ttd", "app", "a/b"); return err },
		"collection ''": func() error { _, err := c.Collection(ctx, "ttd", "app", ""); return err },
		"workflow id":   func() error { _, err := c.Workflow(ctx, "ttd", "app", "../x"); return err },
		"resume id":     func() error { return c.Resume(ctx, "ttd", "app", "x", true) },
		"cancel id":     func() error { return c.Cancel(ctx, "ttd", "app", "") },
	} {
		if call() == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if n := len(reqs()); n != 0 {
		t.Errorf("%d requests sent", n)
	}
}

func TestCollection(t *testing.T) {
	const body = `{"key":"` + testGUID + `","namespace":"ttd/go-form-app","heads":[{"databaseId":"` + testWfID +
		`","status":"Processing","labels":{"processNextTargetTask":"Task_2"},"stepsCompleted":0,"stepsTotal":1,` +
		`"createdAt":"2026-12-12T21:27:15.033906+00:00","failedAttempts":0}],"currentTime":"2026-12-12T21:27:15.0405549+00:00",` +
		`"createdAt":"2026-12-12T21:27:04.439336+00:00","updatedAt":"2026-12-12T21:27:15.036168+00:00"}`
	tests := []struct {
		name    string
		status  int
		body    string
		wantNil bool
		wantErr bool
	}{
		{name: "found", status: 200, body: body},
		{name: "no such collection", status: 404, wantNil: true},
		{name: "server error", status: 500, wantErr: true},
		{name: "not JSON", status: 200, body: "<html>", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, reqs := engine(t, reply(tt.status, "application/json", tt.body))
			got, err := c.Collection(context.Background(), "ttd", "go-form-app", testGUID)
			if r := reqs()[0]; r.method != "GET" || r.rawPath != "/api/v1/ttd%2Fgo-form-app/collections/"+testGUID {
				t.Errorf("request %s %s", r.method, r.rawPath)
			}
			switch {
			case tt.wantErr:
				if err == nil {
					t.Fatalf("got %+v, want error", got)
				}
			case tt.wantNil:
				if err != nil || got != nil {
					t.Fatalf("got %+v, %v", got, err)
				}
			default:
				if err != nil || len(got.Heads) != 1 || got.Heads[0].Status != StatusProcessing || !Active(got.Heads[0].Status) ||
					*got.Heads[0].StepsTotal != 1 || got.Heads[0].Labels["processNextTargetTask"] != "Task_2" ||
					got.CurrentTime.Nanosecond() != 40554900 {
					t.Fatalf("got %+v, %v", got, err)
				}
			}
		})
	}
}

func TestWorkflow(t *testing.T) {
	c, reqs := engine(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, testWfID) {
			_, _ = io.WriteString(w, `{"databaseId":"`+testWfID+`","operationId":"op","idempotencyKey":"k","namespace":"ttd/app",`+
				`"createdAt":"2026-12-12T21:27:15Z","overallStatus":"Failed","role":"Primary","steps":[{"databaseId":"`+testWfID+
				`","operationId":"ExecuteServiceTask: 0","processingOrder":4,"command":{"type":"app"},"status":"Failed","retryCount":3,`+
				`"deferCount":0,"errorHistory":[{"timestamp":"2026-12-12T21:27:16Z","message":"500","httpStatusCode":500,"wasRetryable":true}]}]}`)
			return
		}
		w.WriteHeader(404)
	})
	got, err := c.Workflow(context.Background(), "ttd", "app", testWfID)
	if err != nil || got.OverallStatus != StatusFailed || got.Steps[0].RetryCount != 3 || *got.Steps[0].ErrorHistory[0].HTTPStatusCode != 500 {
		t.Fatalf("got %+v, %v", got, err)
	}
	if r := reqs()[0]; r.rawPath != "/api/v1/ttd%2Fapp/workflows/"+testWfID || r.query != "includeState=false" {
		t.Errorf("request %s?%s", r.rawPath, r.query)
	}
	got, err = c.Workflow(context.Background(), "ttd", "app", testGUID)
	if got != nil || err != nil {
		t.Errorf("404: got %+v, %v", got, err)
	}
}

func TestListWorkflows(t *testing.T) {
	const (
		cursor = "01a26c27-0000-7000-8000-000000000001"
		wf     = `{"databaseId":"%s","operationId":"op","idempotencyKey":"k","namespace":"ttd/app","overallStatus":"Completed","role":"Primary","steps":[]}`
	)
	page := func(id, next string) string {
		n := "null"
		if next != "" {
			n = `"` + next + `"`
		}
		return `{"data":[` + strings.Replace(wf, "%s", id, 1) + `],"pageSize":1,"totalCount":2,"nextCursor":` + n + `}`
	}
	t.Run("pages", func(t *testing.T) {
		c, reqs := engine(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("cursor") == cursor {
				_, _ = io.WriteString(w, page(testGUID, ""))
				return
			}
			_, _ = io.WriteString(w, page(testWfID, cursor))
		})
		got, err := c.ListWorkflows(context.Background(), "ttd", "app", ListQuery{CollectionKey: testGUID,
			Labels: map[string]string{"processNextTargetTask": "Task_2"}, Statuses: []string{"Failed", "Completed"}, Role: "primary", PageSize: 1})
		if err != nil || len(got) != 2 || got[0].DatabaseID != testWfID || got[1].DatabaseID != testGUID {
			t.Fatalf("got %+v, %v", got, err)
		}
		calls := reqs()
		if len(calls) != 2 || calls[0].rawPath != "/api/v1/ttd%2Fapp/workflows" {
			t.Fatalf("calls %+v", calls)
		}
		const q = "collectionKey=" + testGUID + "&includeState=false&label=processNextTargetTask%3ATask_2&pageSize=1&role=primary&status=Failed&status=Completed"
		if calls[0].query != q || calls[1].query != "collectionKey="+testGUID+"&cursor="+cursor+"&includeState=false&label=processNextTargetTask%3ATask_2&pageSize=1&role=primary&status=Failed&status=Completed" {
			t.Errorf("queries\n%s\n%s", calls[0].query, calls[1].query)
		}
	})
	t.Run("no match is 204", func(t *testing.T) {
		c, _ := engine(t, reply(204, "", ""))
		got, err := c.ListWorkflows(context.Background(), "ttd", "app", ListQuery{CollectionKey: testGUID, IncludeState: true})
		if err != nil || len(got) != 0 {
			t.Fatalf("got %+v, %v", got, err)
		}
	})
	t.Run("cursor loop", func(t *testing.T) {
		c, _ := engine(t, reply(200, "application/json", page(testWfID, cursor)))
		if _, err := c.ListWorkflows(context.Background(), "ttd", "app", ListQuery{}); err == nil {
			t.Fatal("a cursor that repeats must end the listing")
		}
	})
	t.Run("bad cursor", func(t *testing.T) {
		c, _ := engine(t, reply(200, "application/json", page(testWfID, "../x")))
		if _, err := c.ListWorkflows(context.Background(), "ttd", "app", ListQuery{}); err == nil {
			t.Fatal("want error")
		}
	})
	t.Run("bad request", func(t *testing.T) {
		c, _ := engine(t, reply(400, problemJSON, `{"detail":"'x' is not a valid workflow status."}`))
		if _, err := c.ListWorkflows(context.Background(), "ttd", "app", ListQuery{Statuses: []string{"x"}}); httpx.StatusOf(err) != 400 {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestResumeAndCancel(t *testing.T) {
	tests := []struct {
		name       string
		call       func(c *Client) error
		status     int
		wantPath   string
		wantQuery  string
		wantStatus int
		wantCalls  int
	}{
		{"resume cascade", func(c *Client) error { return c.Resume(context.Background(), "ttd", "app", testWfID, true) },
			202, "/api/v1/ttd%2Fapp/workflows/" + testWfID + "/resume", "cascade=true", 0, 1},
		{"resume not resumable", func(c *Client) error { return c.Resume(context.Background(), "ttd", "app", testWfID, false) },
			409, "/api/v1/ttd%2Fapp/workflows/" + testWfID + "/resume", "cascade=false", 409, 1},
		{"resume is not retried", func(c *Client) error { return c.Resume(context.Background(), "ttd", "app", testWfID, false) },
			503, "/api/v1/ttd%2Fapp/workflows/" + testWfID + "/resume", "cascade=false", 503, 1},
		{"cancel", func(c *Client) error { return c.Cancel(context.Background(), "ttd", "app", testWfID) },
			202, "/api/v1/ttd%2Fapp/workflows/" + testWfID + "/cancel", "", 0, 1},
		{"cancel unknown", func(c *Client) error { return c.Cancel(context.Background(), "ttd", "app", testWfID) },
			404, "/api/v1/ttd%2Fapp/workflows/" + testWfID + "/cancel", "", 404, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, reqs := engine(t, reply(tt.status, "application/json", `{}`))
			err := tt.call(c)
			if httpx.StatusOf(err) != tt.wantStatus || (tt.wantStatus == 0) != (err == nil) {
				t.Errorf("err = %v", err)
			}
			calls := reqs()
			if len(calls) != tt.wantCalls || calls[0].method != "POST" || calls[0].rawPath != tt.wantPath || calls[0].query != tt.wantQuery {
				t.Errorf("calls %+v", calls)
			}
		})
	}
}

func TestResponseBodyIsBounded(t *testing.T) {
	big := `{"key":"` + strings.Repeat("x", maxBodySize) + `"}`
	c, _ := engine(t, reply(200, "application/json", big))
	if _, err := c.Collection(context.Background(), "ttd", "app", testGUID); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("err = %v", err)
	}
}

func TestNewRefusesBadBase(t *testing.T) {
	for _, base := range []string{"", "not a url", "/relative/"} {
		if _, err := New(Options{BaseURL: base}); err == nil {
			t.Errorf("%q: no error", base)
		}
	}
}

func TestTimeSpan(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "00:00:00"},
		{10 * time.Minute, "00:10:00"},
		{30 * time.Second, "00:00:30"},
		{2 * time.Hour, "02:00:00"},
		{24 * time.Hour, "1.00:00:00"},
		{14*24*time.Hour + 90*time.Minute, "14.01:30:00"},
		{1500 * time.Millisecond, "00:00:01.5000000"},
		{-time.Second, "00:00:00"},
	}
	for _, tt := range tests {
		if got := TimeSpan(tt.d); got != tt.want {
			t.Errorf("TimeSpan(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}

func TestCommandKeys(t *testing.T) {
	r := EnqueueRequest{Workflows: []Workflow{
		{Steps: []Step{{Command: AppCommand("ReleaseProcessingStatus", nil)}, {Command: AppCommand("CommitProcessState", nil)}}},
		{Steps: []Step{{Command: AppCommand("CommitProcessState", nil)}, {Command: Command{Type: "other", Data: CommandData{CommandKey: "X"}}}}},
	}}
	if got := r.CommandKeys(); strings.Join(got, ",") != "CommitProcessState,ReleaseProcessingStatus" {
		t.Errorf("CommandKeys = %v", got)
	}
}

func TestFakeIdempotency(t *testing.T) {
	f := NewFake()
	ctx := context.Background()
	var hooked []string
	f.OnEnqueue = func(f *Fake, _, _, key string, _ EnqueueRequest, ids []string) {
		hooked = append(hooked, ids...)
		f.Collections[key] = &Collection{Key: key, Heads: []Head{{DatabaseID: ids[0], Status: StatusEnqueued}}}
	}
	first, err := f.Enqueue(ctx, "ttd", "app", "k", testGUID, acquireRequest())
	if err != nil || first.Replayed || len(hooked) != 1 || hooked[0] != first.Workflows[0].DatabaseID {
		t.Fatalf("first %+v %v %v", first, err, hooked)
	}
	// A new token and state do not change the fingerprint.
	r := acquireRequest()
	r.Context.CallbackToken = "other"
	s := "other state"
	r.Workflows[0].State = &s
	again, err := f.Enqueue(ctx, "ttd", "app", "k", testGUID, r)
	if err != nil || !again.Replayed || again.Workflows[0].DatabaseID != first.Workflows[0].DatabaseID || len(hooked) != 1 {
		t.Fatalf("replay %+v %v", again, err)
	}
	r.Workflows[0].DependsOnHeads = false
	if _, err := f.Enqueue(ctx, "ttd", "app", "k", testGUID, r); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("conflict: %v", err)
	}
	col, _ := f.Collection(ctx, "ttd", "app", testGUID)
	list, _ := f.ListWorkflows(ctx, "ttd", "app", ListQuery{CollectionKey: testGUID})
	if col == nil || len(list) != 1 || list[0].OperationID != "Process next: Mark instance as processing" {
		t.Fatalf("collection %+v list %+v", col, list)
	}
	if err := f.Cancel(ctx, "ttd", "app", list[0].DatabaseID); err != nil {
		t.Fatal(err)
	}
	if w, _ := f.Workflow(ctx, "ttd", "app", list[0].DatabaseID); w.OverallStatus != StatusCanceled {
		t.Fatalf("after cancel: %+v", w)
	}
}
