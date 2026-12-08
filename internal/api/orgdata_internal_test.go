package api

import (
	"net/http"
	"net/http/httptest"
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
