package ssb

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/app"
)

func run(t *testing.T, fn app.OptionsFunc, lang string, query map[string]string) *app.OptionList {
	t.Helper()
	if query == nil {
		query = map[string]string{}
	}
	l, err := fn(context.Background(), &app.OptionsRequest{ID: "x", Language: lang, Query: query})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func values(l *app.OptionList) string {
	var v []string
	for _, o := range l.Options {
		v = append(v, o.Value.(string))
	}
	return strings.Join(v, ",")
}

func TestProviderMapping(t *testing.T) {
	_, c, _ := newFake(t)
	l := run(t, c.Provider(Municipalities), "nb", map[string]string{"language": "nb"})
	if len(l.Options) != 3 {
		t.Fatalf("%+v", l)
	}
	if o := l.Options[0]; o.Value != "0301" || o.Label != "Oslo - Oslove" || o.HelpText != "Hovedstad" || o.Description != "" {
		t.Errorf("default mapping %+v", o)
	}
	l = run(t, c.Provider(Municipalities, WithDescription(Notes), WithHelpText(nil)), "nb", nil)
	if o := l.Options[0]; o.HelpText != "" || o.Description != "Hovedstad" {
		t.Errorf("notes to description %+v", o)
	}
	l = run(t, c.Provider(Municipalities, WithDescription(func(c Code) string { return c.Level })), "nb", nil)
	if o := l.Options[1]; o.Description != "2" {
		t.Errorf("custom description %+v", o)
	}
}

func TestProviderParameters(t *testing.T) {
	f, c, _ := newFake(t)
	p := c.Provider(Municipalities, WithDefaults(map[string]string{"level": "2", "extra": "x"}))

	l := run(t, p, "", nil)
	if q := f.last().Query(); q.Get("language") != "nb" || q.Get("selectLevel") != "2" || q.Get("date") != "2026-12-26" {
		t.Errorf("request %s", f.last())
	}
	want := map[string]string{"level": "2", "extra": "x", "id": "131", "variant": "", "date": "12/26/2026", "language": "", "parentCode": ""}
	if !equal(l.Parameters, want) {
		t.Errorf("parameters %v", l.Parameters)
	}

	// The query overrides the defaults and is echoed; parentCode filters after the fetch.
	l = run(t, p, "en", map[string]string{"language": "en", "level": "1", "date": "2025-01-31", "parentCode": "11"})
	if q := f.last().Query(); q.Get("selectLevel") != "1" || q.Get("date") != "2025-01-31" || q.Get("language") != "nb" {
		t.Errorf("request %s", f.last()) // en is missing in the fake: fallback to nb
	}
	if values(l) != "1103,1101" {
		t.Errorf("parentCode: %s", values(l))
	}
	want = map[string]string{"level": "1", "extra": "x", "id": "131", "variant": "", "date": "2025-01-31", "language": "en", "parentCode": "11"}
	if !equal(l.Parameters, want) {
		t.Errorf("parameters %v", l.Parameters)
	}

	if _, err := p(context.Background(), &app.OptionsRequest{Query: map[string]string{"date": "31.01.2025"}}); err == nil {
		t.Error("a bad date was accepted")
	}
}

func equal(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

func TestProviderOrder(t *testing.T) {
	_, c, _ := newFake(t)
	p := c.Provider(Municipalities)
	for _, tc := range []struct {
		q    map[string]string
		want string
	}{
		{nil, "0301,1103,1101"},
		{map[string]string{"orderBy": "name"}, "1101,0301,1103"},
		{map[string]string{"orderBy": "code"}, "0301,1101,1103"},
		{map[string]string{"orderByDesc": "code"}, "1103,1101,0301"},
		{map[string]string{"orderBy": "helpText"}, "1103,1101,0301"}, // empty notes first, stable
		{map[string]string{"orderBy": "nope", "orderByDesc": "name"}, "1103,0301,1101"},
		{map[string]string{"orderBy": "name", "orderByDesc": "name"}, "1101,0301,1103"},
		{map[string]string{"orderBy": "selectCodes", "selectCodes": "1101,0301,1103"}, "1101,0301,1103"},
		{map[string]string{"orderBy": "selectCodes"}, "0301,1103,1101"},
	} {
		if got := values(run(t, p, "nb", tc.q)); got != tc.want {
			t.Errorf("%v: %s, want %s", tc.q, got, tc.want)
		}
	}
}

func TestAddClassificationsServesTheEndpoint(t *testing.T) {
	f, c, _ := newFake(t)
	a, err := app.New(app.WithFiles(os.DirFS("../../internal/testdata"), "App"), app.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))))
	if err != nil {
		t.Fatal(err)
	}
	AddClassifications(a, c)
	if err := a.CheckRegistrations(); err != nil {
		t.Fatal(err)
	}
	for id, path := range map[string]string{
		"kjønn": "/2/", "næringsgruppering": "/6/", "yrker": "/7/", "sivilstand": "/19/", "grunnbeløpfolketrygden": "/20/",
		"fylker": "/104/", "kommuner": "/131/", "land": "/552/",
	} {
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/ttd/testapp/api/options/"+id+"?language=en", nil))
		if w.Code != 200 || !strings.Contains(f.last().Path, path) {
			t.Errorf("%s: %d %s, asked %s", id, w.Code, w.Body, f.last())
		}
		if id != "kjønn" {
			continue
		}
		var got []map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || len(got) != 2 || got[0]["value"] != "1" || got[0]["label"] != "Male" {
			t.Errorf("kjønn: %s", w.Body)
		}
		if h := w.Header().Get("Altinn-DownstreamParameters"); h != "date=12%2F26%2F2026,id=2,language=en,level=,parentCode=,variant=" {
			t.Errorf("header %q", h)
		}
	}
}
