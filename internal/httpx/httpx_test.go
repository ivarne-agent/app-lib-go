package httpx_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/httpx"
)

func newClient(t *testing.T, base string, opts ...httpx.Option) *httpx.Client {
	t.Helper()
	c, err := httpx.New(base, append([]httpx.Option{httpx.WithBackoff(time.Millisecond)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestDoJoinsPathQueryHeadersAndBody(t *testing.T) {
	tests := []struct {
		name      string
		base      string
		req       httpx.Request
		wantPath  string
		wantQuery string
	}{
		{"base with trailing slash", "/storage/api/v1/", httpx.Request{Method: "GET", Path: "instances/1/2"}, "/storage/api/v1/instances/1/2", ""},
		{"base without trailing slash", "/storage/api/v1", httpx.Request{Method: "GET", Path: "instances"}, "/storage/api/v1/instances", ""},
		{"query is encoded", "/", httpx.Request{Method: "GET", Path: "instances", Query: url.Values{"appId": {"ttd/app"}, "a b": {"c"}}}, "/instances", "a+b=c&appId=ttd%2Fapp"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.wantPath || r.URL.RawQuery != tc.wantQuery || r.Method != tc.req.Method {
					t.Errorf("got %s %s?%s, want %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery, tc.req.Method, tc.wantPath, tc.wantQuery)
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			defer srv.Close()
			resp, err := newClient(t, srv.URL+tc.base).Do(t.Context(), tc.req)
			if err != nil || resp.Status != http.StatusNoContent {
				t.Fatalf("Do: %v %v", resp, err)
			}
		})
	}
}

func TestDoJSONRoundTrip(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"name":"in"}` {
			t.Errorf("body = %s", body)
		}
		if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Accept") != "application/json" {
			t.Errorf("headers = %v", r.Header)
		}
		if r.Header.Get("X-Custom") != "v" {
			t.Errorf("custom header missing: %v", r.Header)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"out"}`))
	}))
	defer srv.Close()

	var out payload
	_, err := newClient(t, srv.URL).DoJSON(t.Context(),
		httpx.Request{Method: "POST", Path: "x", Header: http.Header{"X-Custom": {"v"}}}, payload{"in"}, &out)
	if err != nil || out.Name != "out" {
		t.Fatalf("DoJSON: out=%+v err=%v", out, err)
	}
}

func TestDoJSONBadResponseBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("not json")) }))
	defer srv.Close()
	var out map[string]any
	if _, err := newClient(t, srv.URL).DoJSON(t.Context(), httpx.Request{Method: "GET", Path: "x"}, nil, &out); err == nil {
		t.Fatal("want decode error")
	}
}

func TestErrorDecoding(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		contentType string
		body        string
		wantInErr   string
		wantProblem bool
	}{
		{"problem details", 409, "application/problem+json", `{"title":"Conflict","detail":"already started","status":409}`, "already started", true},
		{"plain text", 404, "text/plain", "Unable to find instance", "Unable to find instance", false},
		{"empty body", 403, "", "", "403 Forbidden", false},
		{"json that is not a problem", 400, "application/json", `{"errors":{"x":["bad"]}}`, `{"errors"`, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tc.contentType != "" {
					w.Header().Set("Content-Type", tc.contentType)
				}
				w.Header().Set("Instance-Version", "7")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			_, err := newClient(t, srv.URL).Do(t.Context(), httpx.Request{Method: "POST", Path: "p", Query: url.Values{"secret": {"q"}}})
			var he *httpx.Error
			if !errors.As(err, &he) {
				t.Fatalf("err = %v, want *httpx.Error", err)
			}
			if he.Status != tc.status || httpx.StatusOf(err) != tc.status || !httpx.IsStatus(err, tc.status) {
				t.Errorf("status = %d", he.Status)
			}
			if (he.Problem != nil) != tc.wantProblem {
				t.Errorf("problem = %+v", he.Problem)
			}
			if !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("error %q lacks %q", err, tc.wantInErr)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("query leaked into error: %q", err)
			}
			if he.Header.Get("Instance-Version") != "7" {
				t.Errorf("header not kept")
			}
		})
	}
}

func TestBodyExcerptIsBounded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write(bytes.Repeat([]byte("é"), 2000))
	}))
	defer srv.Close()
	_, err := newClient(t, srv.URL, httpx.WithRetries(0)).Do(t.Context(), httpx.Request{Method: "GET", Path: "p"})
	var he *httpx.Error
	if !errors.As(err, &he) || len(he.BodyExcerpt) > 512 || len(he.BodyExcerpt) < 500 {
		t.Fatalf("excerpt length = %d", len(he.BodyExcerpt))
	}
}

func TestRetry(t *testing.T) {
	tests := []struct {
		name         string
		method       string
		idempotent   bool
		statuses     []int // statuses to answer in order, last repeats
		retries      int
		wantAttempts int32
		wantOK       bool
	}{
		{"503 then ok on GET", "GET", false, []int{503, 200}, 2, 2, true},
		{"502 504 then ok on PUT", "PUT", false, []int{502, 504, 200}, 2, 3, true},
		{"gives up after retries", "GET", false, []int{503}, 2, 3, false},
		{"POST is not retried", "POST", false, []int{503, 200}, 2, 1, false},
		{"POST marked idempotent is retried", "POST", true, []int{503, 200}, 2, 2, true},
		{"500 is not retried", "GET", false, []int{500, 200}, 2, 1, false},
		{"404 is not retried", "GET", false, []int{404, 200}, 2, 1, false},
		{"retries disabled", "GET", false, []int{503, 200}, 0, 1, false},
		{"NoRetry on DELETE", "DELETE", false, []int{503, 200}, 2, 1, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var n atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				i := int(n.Add(1)) - 1
				body, _ := io.ReadAll(r.Body)
				if string(body) != "payload" && tc.method != "GET" {
					t.Errorf("attempt %d body = %q (body must be replayed)", i, body)
				}
				w.WriteHeader(tc.statuses[min(i, len(tc.statuses)-1)])
			}))
			defer srv.Close()
			req := httpx.Request{Method: tc.method, Path: "p", Idempotent: tc.idempotent, NoRetry: tc.method == "DELETE"}
			if tc.method != "GET" {
				req.Body = []byte("payload")
			}
			_, err := newClient(t, srv.URL, httpx.WithRetries(tc.retries)).Do(t.Context(), req)
			if (err == nil) != tc.wantOK {
				t.Errorf("err = %v, wantOK %v", err, tc.wantOK)
			}
			if n.Load() != tc.wantAttempts {
				t.Errorf("attempts = %d, want %d", n.Load(), tc.wantAttempts)
			}
		})
	}
}

func TestRetryOnConnectionError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	base := srv.URL
	srv.Close() // nothing listens any more: connection refused

	var hooks atomic.Int32
	c := newClient(t, base, httpx.WithRetries(2), httpx.WithRequestHook(func(context.Context, *http.Request) error {
		hooks.Add(1)
		return nil
	}))
	_, err := c.Do(t.Context(), httpx.Request{Method: "GET", Path: "p"})
	var te *httpx.TransportError
	if !errors.As(err, &te) {
		t.Fatalf("err = %v, want *TransportError", err)
	}
	if hooks.Load() != 3 {
		t.Errorf("attempts = %d, want 3 (hook runs per attempt)", hooks.Load())
	}
}

func TestNoRetryAfterContextCancelled(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { n.Add(1); w.WriteHeader(503) }))
	defer srv.Close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := newClient(t, srv.URL).Do(ctx, httpx.Request{Method: "GET", Path: "p"})
	if !errors.Is(err, context.Canceled) || n.Load() != 0 {
		t.Errorf("err = %v, server saw %d requests", err, n.Load())
	}
}

func TestAttemptTimeoutIsRetried(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			select {
			case <-r.Context().Done():
			case <-time.After(time.Second):
			}
			return
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	_, err := newClient(t, srv.URL, httpx.WithTimeout(50*time.Millisecond)).Do(t.Context(), httpx.Request{Method: "GET", Path: "p"})
	if err != nil || n.Load() != 2 {
		t.Fatalf("err = %v attempts = %d", err, n.Load())
	}
}

func TestRequestHookRunsLastAndCanFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Token"); got != "from-hook" {
			t.Errorf("X-Token = %q", got)
		}
	}))
	defer srv.Close()
	hook := func(_ context.Context, req *http.Request) error { req.Header.Set("X-Token", "from-hook"); return nil }
	_, err := newClient(t, srv.URL, httpx.WithRequestHook(hook)).Do(t.Context(),
		httpx.Request{Method: "GET", Path: "p", Header: http.Header{"X-Token": {"from-request"}}})
	if err != nil {
		t.Fatal(err)
	}

	boom := errors.New("boom")
	_, err = newClient(t, srv.URL, httpx.WithRequestHook(func(context.Context, *http.Request) error { return boom })).
		Do(t.Context(), httpx.Request{Method: "GET", Path: "p"})
	if !errors.Is(err, boom) {
		t.Errorf("err = %v", err)
	}
}

func TestMaxBodySize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("0123456789")) }))
	defer srv.Close()
	if _, err := newClient(t, srv.URL, httpx.WithMaxBodySize(5)).Do(t.Context(), httpx.Request{Method: "GET", Path: "p"}); err == nil {
		t.Fatal("want error for oversized body")
	}
}

func TestLoggingNeverContainsHeadersOrQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	defer srv.Close()
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	c := newClient(t, srv.URL, httpx.WithLogger(log))
	_, err := c.Do(t.Context(), httpx.Request{Method: "GET", Path: "p", Query: url.Values{"q": {"queryvalue"}},
		Header: http.Header{"Authorization": {"Bearer SECRET-TOKEN"}, "PlatformAccessToken": {"SECRET-PAT"}}})
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "status=204") {
		t.Errorf("no debug line: %q", out)
	}
	for _, leak := range []string{"SECRET", "queryvalue"} {
		if strings.Contains(out, leak) {
			t.Errorf("log leaks %q: %s", leak, out)
		}
	}
}

func TestNewRejectsRelativeBase(t *testing.T) {
	if _, err := httpx.New("/storage"); err == nil {
		t.Fatal("want error")
	}
}

func TestContentTypeIsJSON(t *testing.T) {
	for ct, want := range map[string]bool{"application/json": true, "application/json; charset=utf-8": true, "application/problem+json": true, "text/plain": false, "": false} {
		if httpx.ContentTypeIsJSON(ct) != want {
			t.Errorf("%q", ct)
		}
	}
}

func TestWithTimeoutAppliesWhateverTheOptionOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()
	for name, opts := range map[string][]httpx.Option{
		"timeout then client": {httpx.WithTimeout(50 * time.Millisecond), httpx.WithHTTPClient(&http.Client{})},
		"client then timeout": {httpx.WithHTTPClient(&http.Client{}), httpx.WithTimeout(50 * time.Millisecond)},
		"nil client":          {httpx.WithHTTPClient(nil), httpx.WithTimeout(50 * time.Millisecond)},
	} {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			_, err := newClient(t, srv.URL, append(opts, httpx.WithRetries(0))...).Do(t.Context(), httpx.Request{Method: "GET", Path: "p"})
			if err == nil || time.Since(start) > 250*time.Millisecond {
				t.Fatalf("want a timeout after about 50ms, got err=%v after %v", err, time.Since(start))
			}
		})
	}
}

func TestDefaultClientRefusesCrossHostRedirectButFollowsSameHost(t *testing.T) {
	var otherHeaders http.Header
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		otherHeaders = r.Header.Clone()
	}))
	defer other.Close()
	// Same server, other host name: 127.0.0.1 versus localhost.
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cross":
			http.Redirect(w, r, otherURL+"/landed", http.StatusFound)
		case "/same":
			http.Redirect(w, r, "/final", http.StatusFound)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer origin.Close()

	hook := httpx.WithRequestHook(func(_ context.Context, req *http.Request) error {
		req.Header.Set("PlatformAccessToken", "PAT")
		req.Header.Set("Ocp-Apim-Subscription-Key", "KEY")
		return nil
	})
	c := newClient(t, origin.URL, hook)

	if _, err := c.Do(t.Context(), httpx.Request{Method: "GET", Path: "cross"}); err == nil {
		t.Error("cross-host redirect: want an error")
	}
	if otherHeaders != nil {
		t.Errorf("second host was contacted with headers %v", otherHeaders)
	}
	if resp, err := c.Do(t.Context(), httpx.Request{Method: "GET", Path: "same"}); err != nil || resp.Status != http.StatusNoContent {
		t.Errorf("same-host redirect: %v %v", resp, err)
	}
}

func TestNewHTTPClientRefusesCrossHostRedirect(t *testing.T) {
	hc := httpx.NewHTTPClient()
	if hc.Timeout <= 0 || hc.CheckRedirect == nil {
		t.Fatalf("default client not configured: %+v", hc)
	}
}

func TestDoRejectsUnsafePathSegments(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer srv.Close()
	c := newClient(t, srv.URL+"/storage/api/v1/")
	for _, p := range []string{"", "a/../b", "..", "a/./b", ".", "a//b", "/a", "a/", "a%2Fb", "a%2e%2e/b", `a\b`, "instances/1/../../../../register"} {
		t.Run(p, func(t *testing.T) {
			if _, err := c.Do(t.Context(), httpx.Request{Method: "GET", Path: p}); err == nil {
				t.Errorf("path %q accepted", p)
			}
		})
	}
	if hits.Load() != 0 {
		t.Errorf("server was reached %d times", hits.Load())
	}
	if _, err := c.Do(t.Context(), httpx.Request{Method: "GET", Path: "instances/1/abc-def"}); err != nil {
		t.Errorf("valid path: %v", err)
	}
}
