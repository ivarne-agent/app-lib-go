package ssb

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeSSB answers like KLASS: codes per classification and language; a language it lacks gives 404, one it does
// not know 400. status, when set, overrides the answer.
type fakeSSB struct {
	mu       sync.Mutex
	requests []*url.URL
	accept   []string
	status   int
	codes    map[string]string // "131/nb" -> JSON codes array
}

func (f *fakeSSB) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.requests = append(f.requests, r.URL)
	f.accept = append(f.accept, r.Header.Get("Accept"))
	status := f.status
	f.mu.Unlock()
	if status != 0 {
		http.Error(w, "fake failure", status)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/classifications/"), "/")
	lang := r.URL.Query().Get("language")
	if lang != "nb" && lang != "nn" && lang != "en" {
		http.Error(w, `{"status":400,"detail":"No enum constant"}`, 400)
		return
	}
	body, ok := f.codes[parts[0]+"/"+lang]
	if !ok {
		http.Error(w, `{"status":404}`, 404)
		return
	}
	w.Header().Set("Content-Type", "application/json;charset=utf-8")
	fmt.Fprintf(w, `{"codes":%s}`, body)
}

func (f *fakeSSB) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func (f *fakeSSB) last() *url.URL {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests[len(f.requests)-1]
}

const kommunerNB = `[{"code":"0301","parentCode":null,"level":"1","name":"Oslo - Oslove","shortName":"","presentationName":"","validFrom":null,"validTo":null,"notes":"Hovedstad"},
{"code":"1103","parentCode":"11","level":"2","name":"Stavanger","shortName":"","presentationName":"","validFrom":null,"validTo":null,"notes":""},
{"code":"1101","parentCode":"11","level":"2","name":"Eigersund","shortName":"","presentationName":"","validFrom":null,"validTo":null,"notes":""}]`

func newFake(t *testing.T) (*fakeSSB, *Client, *time.Time) {
	t.Helper()
	f := &fakeSSB{codes: map[string]string{
		"131/nb": kommunerNB,
		"2/nb":   `[{"code":"1","level":"1","name":"Mann"},{"code":"2","level":"1","name":"Kvinne"}]`,
		"2/en":   `[{"code":"1","level":"1","name":"Male"},{"code":"2","level":"1","name":"Female"}]`,
	}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	c := NewClient(WithBaseURL(srv.URL+"/classifications"), WithLogger(slog.New(slog.DiscardHandler)))
	c.now = func() time.Time { return now }
	return f, c, &now
}

func TestCodesRequest(t *testing.T) {
	f, c, _ := newFake(t)
	codes, err := c.Codes(context.Background(), Municipalities, Query{})
	if err != nil || len(codes) != 3 || codes[0].Code != "0301" || codes[0].ParentCode != "" || codes[1].ParentCode != "11" || codes[0].Notes != "Hovedstad" {
		t.Fatalf("%+v %v", codes, err)
	}
	u := f.last()
	if u.Path != "/classifications/131/codesAt" || u.Query().Encode() != "date=2026-12-26&language=nb" || f.accept[0] != "application/json;charset=utf-8" {
		t.Errorf("request %s accept %q", u, f.accept[0])
	}

	// variantAt, every parameter, escaped.
	_, _ = c.Codes(context.Background(), Municipalities, Query{Language: "nb", Date: time.Date(2020, 1, 2, 0, 0, 0, 0, time.Local),
		Level: "2", Variant: "A & B", SelectCodes: "03*,11"})
	u = f.last()
	want := url.Values{"language": {"nb"}, "date": {"2020-01-02"}, "selectLevel": {"2"}, "variantName": {"A & B"}, "selectCodes": {"03*,11"}}
	if u.Path != "/classifications/131/variantAt" || u.Query().Encode() != want.Encode() {
		t.Errorf("variant request %s", u)
	}
}

func TestCodesCacheUntilMidnight(t *testing.T) {
	f, c, now := newFake(t)
	ctx := context.Background()
	for range 3 {
		if _, err := c.Codes(ctx, Sex, Query{}); err != nil {
			t.Fatal(err)
		}
	}
	if f.count() != 1 {
		t.Fatalf("%d requests", f.count())
	}
	// Another language or level is another entry.
	en, _ := c.Codes(ctx, Sex, Query{Language: "en"})
	_, _ = c.Codes(ctx, Sex, Query{Level: "1"})
	if f.count() != 3 || en[0].Name != "Male" {
		t.Fatalf("%d requests, %v", f.count(), en)
	}
	// A caller cannot change the cached list.
	got, _ := c.Codes(ctx, Sex, Query{})
	got[0].Name = "changed"
	if again, _ := c.Codes(ctx, Sex, Query{}); again[0].Name != "Mann" {
		t.Errorf("cache changed through a returned slice")
	}
	*now = now.Add(13*time.Hour + 59*time.Minute) // 23:59
	_, _ = c.Codes(ctx, Sex, Query{})
	if f.count() != 3 {
		t.Errorf("refetched before midnight")
	}
	*now = time.Date(2026, 12, 27, 0, 0, 1, 0, time.Local)
	_, _ = c.Codes(ctx, Sex, Query{})
	if f.count() != 4 || f.last().Query().Get("date") != "2026-12-27" {
		t.Errorf("after midnight: %d %s", f.count(), f.last())
	}
}

func TestCodesLanguageFallback(t *testing.T) {
	f, c, _ := newFake(t)
	ctx := context.Background()
	// nn is missing (404): nb. se is unknown to KLASS (400): nb as well; .NET falls back only on 404.
	for _, lang := range []string{"nn", "se"} {
		before := f.count()
		codes, err := c.Codes(ctx, Municipalities, Query{Language: lang})
		if err != nil || len(codes) != 3 || f.count() != before+2 || f.last().Query().Get("language") != "nb" {
			t.Errorf("%s: %v %v, %d requests", lang, codes, err, f.count()-before)
		}
	}
	// The fallback is cached under the language asked for.
	before := f.count()
	_, _ = c.Codes(ctx, Municipalities, Query{Language: "nn"})
	if f.count() != before {
		t.Errorf("fallback not cached")
	}
}

func TestCodesRefusedIsEmptyAndCached(t *testing.T) {
	f, c, _ := newFake(t)
	ctx := context.Background()
	for range 2 {
		codes, err := c.Codes(ctx, Classification(999999), Query{})
		if err != nil || codes == nil || len(codes) != 0 {
			t.Fatalf("%v %v", codes, err)
		}
	}
	if f.count() != 1 {
		t.Errorf("%d requests: nb has no fallback, and the empty answer is cached", f.count())
	}
}

func TestCodesFailureIsNotCachedAndServesTheLastList(t *testing.T) {
	f, c, now := newFake(t)
	ctx := context.Background()

	f.status = http.StatusServiceUnavailable
	if _, err := c.Codes(ctx, Sex, Query{}); err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("no error: %v", err)
	}
	f.status = 0
	if codes, err := c.Codes(ctx, Sex, Query{}); err != nil || len(codes) != 2 {
		t.Fatalf("after recovery: %v %v", codes, err)
	}

	// The next day SSB is down: yesterday's list, then SSB is left alone for a minute.
	*now = now.Add(24 * time.Hour)
	f.status = http.StatusTooManyRequests
	before := f.count()
	if codes, err := c.Codes(ctx, Sex, Query{}); err != nil || len(codes) != 2 {
		t.Fatalf("stale: %v %v", codes, err)
	}
	_, _ = c.Codes(ctx, Sex, Query{})
	if f.count() != before+1 {
		t.Errorf("%d requests within the minute", f.count()-before)
	}
	*now = now.Add(2 * time.Minute)
	_, _ = c.Codes(ctx, Sex, Query{})
	if f.count() != before+2 {
		t.Errorf("not retried after the minute")
	}
	// A query with a date gets no other day's list.
	if _, err := c.Codes(ctx, Sex, Query{Date: now.Add(-24 * time.Hour)}); err == nil {
		t.Errorf("a dated query got a stale list")
	}
}

func TestCodesTimeoutAndCancel(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(block)
	c := NewClient(WithBaseURL(srv.URL), WithHTTPClient(&http.Client{Timeout: 50 * time.Millisecond}))
	if _, err := c.Codes(context.Background(), Sex, Query{}); err == nil {
		t.Error("no timeout")
	}
	c = NewClient(WithBaseURL(srv.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := c.Codes(ctx, Sex, Query{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("context not honoured: %v", err)
	}
}

func TestCacheIsBounded(t *testing.T) {
	_, c, _ := newFake(t)
	for i := range maxEntries + 50 {
		_, _ = c.Codes(context.Background(), Sex, Query{SelectCodes: fmt.Sprint(i)})
	}
	if len(c.cache) > maxEntries || len(c.lastGood) > maxEntries {
		t.Errorf("cache %d, last good %d", len(c.cache), len(c.lastGood))
	}
}
