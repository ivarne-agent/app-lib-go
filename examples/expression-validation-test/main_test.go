package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/codelists/ssb"
)

// fakeSSB stands in for data.ssb.no, so the test runs offline: kjønn (2) and a slice of kommuner (131) in nb.
type fakeSSB struct {
	mu    sync.Mutex
	paths []string
}

func (f *fakeSSB) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.paths = append(f.paths, r.URL.Path+"?"+r.URL.RawQuery)
	f.mu.Unlock()
	switch r.URL.Path {
	case "/2/codesAt":
		fmt.Fprint(w, `{"codes":[{"code":"1","parentCode":null,"level":"1","name":"Mann","notes":""},{"code":"2","parentCode":null,"level":"1","name":"Kvinne","notes":""}]}`)
	case "/131/codesAt":
		fmt.Fprint(w, `{"codes":[{"code":"0301","parentCode":null,"level":"1","name":"Oslo - Oslove","notes":"I 1980 ble del av 0231 Skedsmo overført til 0301 Oslo."},{"code":"1101","parentCode":null,"level":"1","name":"Eigersund","notes":""}]}`)
	default:
		http.NotFound(w, r)
	}
}

func TestCodeListsComeFromSSB(t *testing.T) {
	f := &fakeSSB{}
	srv := httptest.NewServer(f)
	defer srv.Close()
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	a, err := newApp(os.DirFS("."), "App", ssb.NewClient(ssb.WithBaseURL(srv.URL), ssb.WithLogger(quiet)), app.WithLogger(quiet))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.CheckRegistrations(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("App/options/kjønn.json"); err == nil {
		t.Error("the frozen kjønn.json is back: it would be shadowed by the provider at api/options and win in the bootstrap")
	}

	get := func(id string) []map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/ttd/expression-validation-test/api/options/"+id+"?language=nb", nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", id, w.Code, w.Body)
		}
		var got []map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := get("kj%C3%B8nn"); len(got) != 2 || got[0]["value"] != "1" || got[0]["label"] != "Mann" || got[1]["label"] != "Kvinne" {
		t.Errorf("kjønn %v", got)
	}
	// The Cypress test picks the municipality matching /Oslo/. As in .NET, the notes are the help text.
	got := get("kommuner")
	if len(got) != 2 || got[0]["value"] != "0301" || !strings.Contains(got[0]["label"].(string), "Oslo") || got[0]["helpText"] == nil {
		t.Errorf("kommuner %v", got)
	}
	if len(f.paths) != 2 || !strings.HasPrefix(f.paths[0], "/2/codesAt?") || !strings.HasPrefix(f.paths[1], "/131/codesAt?") {
		t.Errorf("SSB asked for %v", f.paths)
	}
	// The other static lists are still files.
	if got := get("applicationdocs"); len(got) == 0 {
		t.Error("applicationdocs")
	}
}
