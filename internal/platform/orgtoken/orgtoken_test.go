package orgtoken

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/httpx"
)

func jwt(exp int64) string {
	h := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	p, _ := json.Marshal(map[string]any{"urn:altinn:org": "ttd", "exp": exp})
	return h + "." + base64.RawURLEncoding.EncodeToString(p) + ".c2ln"
}

type server struct {
	*httptest.Server
	calls atomic.Int32
	last  atomic.Pointer[http.Request]
}

func newServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) *server {
	t.Helper()
	s := &server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.calls.Add(1)
		s.last.Store(r.Clone(context.Background()))
		handler(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func newSource(t *testing.T, base string, now *time.Time) *localtest {
	t.Helper()
	src, err := NewLocaltest(base, "ttd", nil, httpx.WithRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	s := src.(*localtest)
	if now != nil {
		s.now = func() time.Time { return *now }
	}
	return s
}

// The request is the one .NET's localtest path makes (captured A-12 seq 608) without orgNumber, which the
// c2519eb667 source does not send either: localtest knows ttd's number.
func TestRequestMatchesCapture(t *testing.T) {
	var captured struct {
		URL     string `json:"url"`
		ResBody string `json:"resBody"`
	}
	b, err := os.ReadFile("testdata/m3-capture/get-test-org-token.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &captured); err != nil {
		t.Fatal(err)
	}
	want, _ := url.Parse(captured.URL)

	now := time.Unix(1797110835, 0)
	s := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(captured.ResBody))
	})
	src := newSource(t, s.URL, &now)
	tok, err := src.Token(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tok != captured.ResBody || !src.exp.Equal(time.Unix(1797112635, 0)) {
		t.Errorf("token %q exp %v", tok, src.exp)
	}
	r := s.last.Load()
	if r.Method != "GET" || r.URL.Path != want.Path || r.Header.Get("Authorization") != "" {
		t.Errorf("request %s %s auth %q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
	}
	got := r.URL.Query()
	for _, k := range []string{"org", "authenticationLevel", "scopes"} {
		if got.Get(k) != want.Query().Get(k) {
			t.Errorf("%s = %q, captured %q", k, got.Get(k), want.Query().Get(k))
		}
	}
	if got.Has("orgNumber") {
		t.Error("orgNumber sent")
	}
}

func TestCachesUntilShortlyBeforeExp(t *testing.T) {
	var clock atomic.Int64
	clock.Store(1_000_000)
	now := func() time.Time { return time.Unix(clock.Load(), 0) }
	// Each token lives 30 minutes from when it is issued.
	s := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(jwt(now().Add(30 * time.Minute).Unix())))
	})
	src, err := NewLocaltest(s.URL, "ttd", nil)
	if err != nil {
		t.Fatal(err)
	}
	src.(*localtest).now = now
	start := now()
	exp := start.Add(30 * time.Minute)
	steps := []struct {
		at        time.Time
		wantCalls int32
	}{
		{start, 1},
		{start.Add(10 * time.Minute), 1},
		{exp.Add(-RefreshBefore - time.Second), 1},
		{exp.Add(-RefreshBefore), 2},
		{exp.Add(10 * time.Minute), 2},
		{exp.Add(30*time.Minute - RefreshBefore), 3},
	}
	var last string
	for i, st := range steps {
		clock.Store(st.at.Unix())
		tok, err := src.Token(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if s.calls.Load() != st.wantCalls {
			t.Errorf("step %d: %d calls, want %d", i, s.calls.Load(), st.wantCalls)
		}
		if i > 0 && (tok != last) != (st.wantCalls != steps[i-1].wantCalls) {
			t.Errorf("step %d: token changed = %v", i, tok != last)
		}
		last = tok
	}
}

// Many callers at once share one request; a caller that gives up does not cancel it for the others.
func TestConcurrentCallersShareOneFetch(t *testing.T) {
	release := make(chan struct{})
	s := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		<-release
		_, _ = w.Write([]byte(jwt(time.Now().Add(time.Hour).Unix())))
	})
	src := newSource(t, s.URL, nil)

	impatient, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	errs := make([]error, 20)
	toks := make([]string, 20)
	for i := range 20 {
		ctx := context.Background()
		if i == 0 {
			ctx = impatient
		}
		wg.Go(func() { toks[i], errs[i] = src.Token(ctx) })
	}
	for s.calls.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	cancel()
	time.Sleep(10 * time.Millisecond)
	close(release)
	wg.Wait()
	if s.calls.Load() != 1 {
		t.Errorf("%d requests", s.calls.Load())
	}
	if !errors.Is(errs[0], context.Canceled) {
		t.Errorf("cancelled caller: %v", errs[0])
	}
	for i := 1; i < 20; i++ {
		if errs[i] != nil || toks[i] != toks[1] || toks[i] == "" {
			t.Errorf("caller %d: %q, %v", i, toks[i], errs[i])
		}
	}
}

// Errors never repeat what the server sent on a 200, which could be a token.
func TestErrorsDoNotContainTheBody(t *testing.T) {
	noExp := "eyJhbGciOiJSUzI1NiJ9." + base64.RawURLEncoding.EncodeToString([]byte(`{"urn:altinn:org":"ttd"}`)) + ".SECRET"
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"not a JWT", 200, "SECRET-not-a-jwt"},
		{"no exp", 200, noExp},
		{"payload not base64", 200, "a.SECRET!.c"},
		{"too large", 200, strings.Repeat("SECRET", 20000)},
		{"server error", 500, "boom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			})
			tok, err := newSource(t, s.URL, nil).Token(context.Background())
			if err == nil || tok != "" {
				t.Fatalf("token %q, err %v", tok, err)
			}
			if strings.Contains(err.Error(), "SECRET") {
				t.Errorf("error repeats the body: %v", err)
			}
		})
	}
}

// A failed fetch is not cached: the next call tries again.
func TestFailureIsNotCached(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)
	s := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			w.WriteHeader(503)
			return
		}
		_, _ = w.Write([]byte(jwt(time.Now().Add(time.Hour).Unix())))
	})
	src := newSource(t, s.URL, nil)
	if _, err := src.Token(context.Background()); !httpx.IsStatus(err, 503) {
		t.Fatalf("err = %v", err)
	}
	fail.Store(false)
	if tok, err := src.Token(context.Background()); err != nil || tok == "" {
		t.Errorf("second call: %v", err)
	}
}

func TestNewLocaltestValidates(t *testing.T) {
	if _, err := NewLocaltest("http://x/", "", nil); err == nil {
		t.Error("empty org accepted")
	}
	if _, err := NewLocaltest("not a url", "ttd", nil); err == nil {
		t.Error("relative base accepted")
	}
	src, err := NewLocaltest("http://x", "ttd", []string{"a", "b"})
	if err != nil || src.(*localtest).query.Get("scopes") != "a b" {
		t.Errorf("scopes: %v", err)
	}
}
