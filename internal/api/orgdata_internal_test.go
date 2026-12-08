package api

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// AltinnCdnClient: a 24 hour cache, and the last good answer when a refresh fails.
func TestCDNOrgsRefreshAndLastKnownGood(t *testing.T) {
	const list = `{"orgs":{"ttd":{"name":{"nb":"A","nn":"B","en":"C"},"logo":"https://x/ttd.png","environments":[]}}}`
	var fail bool
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if fail {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(list))
	}))
	defer srv.Close()

	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	c := NewCDNOrgs("ttd", srv.URL).(*cdnOrgs)
	c.now = func() time.Time { return now }

	if d, err := c.OrgDetails(t.Context()); err != nil || d == nil || d.Name.Nb != "A" {
		t.Fatalf("first = %+v, %v", d, err)
	}
	fail = true
	now = now.Add(orgsCacheTTL - time.Minute)
	if _, err := c.OrgDetails(t.Context()); err != nil || calls != 1 {
		t.Fatalf("within the TTL: err = %v, fetches = %d, want a cached answer", err, calls)
	}
	now = now.Add(2 * time.Minute)
	d, err := c.OrgDetails(t.Context())
	if err != nil || d == nil || d.Logo != "https://x/ttd.png" || calls != 2 {
		t.Fatalf("after the TTL with Storage down = %+v, %v (fetches %d), want the last good answer", d, err, calls)
	}
}

// While the CDN fails, the requests after the TTL share one fetch per retry interval and get the last good list.
func TestCDNOrgsDoesNotRefetchOnEveryRequestWhileTheSourceFails(t *testing.T) {
	const list = `{"orgs":{"ttd":{"name":{"nb":"A","nn":"B","en":"C"},"logo":"l","environments":[]}}}`
	var fail atomic.Bool
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if fail.Load() {
			time.Sleep(50 * time.Millisecond)
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(list))
	}))
	defer srv.Close()

	var mu sync.Mutex
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	c := NewCDNOrgs("ttd", srv.URL).(*cdnOrgs)
	c.now = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	advance := func(d time.Duration) { mu.Lock(); now = now.Add(d); mu.Unlock() }
	if _, err := c.OrgDetails(t.Context()); err != nil {
		t.Fatal(err)
	}

	fail.Store(true)
	advance(orgsCacheTTL + time.Second)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if d, err := c.OrgDetails(t.Context()); err != nil || d == nil || d.Name.Nb != "A" {
				t.Errorf("concurrent call = %+v, %v, want the last good list", d, err)
			}
		})
	}
	wg.Wait()
	for range 20 {
		if d, err := c.OrgDetails(t.Context()); err != nil || d == nil {
			t.Fatalf("call during the retry interval = %+v, %v", d, err)
		}
	}
	if got := calls.Load(); got != 2 { // the first fetch and one failed refresh
		t.Fatalf("%d fetches while the source fails, want 2", got)
	}
	advance(orgsRetryInterval + time.Second)
	if _, err := c.OrgDetails(t.Context()); err != nil || calls.Load() != 3 {
		t.Fatalf("after the retry interval: err = %v, fetches = %d, want one more fetch", err, calls.Load())
	}
}

// With no good value to serve, the failure itself is remembered for the retry interval.
func TestCDNOrgsRemembersAFailureWithoutAGoodValue(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	c := NewCDNOrgs("ttd", srv.URL)
	for range 5 {
		if _, err := c.OrgDetails(t.Context()); err == nil {
			t.Fatal("want the fetch error")
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("%d fetches, want 1", got)
	}
}
