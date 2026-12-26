package app_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/app"
)

func newTestApp(t *testing.T) *app.App {
	t.Helper()
	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func get(a *app.App, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

func TestOptionsProviderServesTheEndpoint(t *testing.T) {
	a := newTestApp(t)
	var got *app.OptionsRequest
	a.OptionsProvider("Farger", func(_ context.Context, r *app.OptionsRequest) (*app.OptionList, error) {
		got = r
		return &app.OptionList{
			Options: []app.OptionItem{
				{Value: "r", Label: "Rød", HelpText: "som blod"},
				{Value: 2, Label: "To", Description: "tall"},
				{Value: true, Label: "Ja", Tags: map[string]string{"k": "v"}},
				{Value: nil, Label: "Ingen"},
			},
			Parameters: map[string]string{"språk": r.Language, "b": "x y/z", "a": "1"},
		}, nil
	})
	if err := a.CheckRegistrations(); err != nil {
		t.Fatal(err)
	}
	w := get(a, "/ttd/testapp/api/options/farger?language=en&level=2&level=3")
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	want := `[{"value":"r","label":"Rød","helpText":"som blod"},{"value":2,"label":"To","description":"tall"},{"value":true,"label":"Ja","tags":{"k":"v"}},{"value":null,"label":"Ingen"}]`
	if strings.TrimSpace(w.Body.String()) != want {
		t.Errorf("body\n%s\nwant\n%s", w.Body, want)
	}
	// Sorted by key, encoded as WebUtility.UrlEncode.
	if h := w.Header().Get("Altinn-DownstreamParameters"); h != "a=1,b=x+y%2Fz,spr%C3%A5k=en" {
		t.Errorf("header %q", h)
	}
	if got.ID != "farger" || got.Language != "en" || got.Query["language"] != "en" || got.Query["level"] != "2" || len(got.Query) != 2 {
		t.Errorf("request %+v", got)
	}
}

func TestOptionsProviderWinsOverTheFile(t *testing.T) {
	if w := get(newTestApp(t), "/ttd/testapp/api/options/fruits"); w.Code != 200 || !strings.Contains(w.Body.String(), "Eple") {
		t.Fatalf("file: %d %s", w.Code, w.Body)
	}
	a := newTestApp(t)
	a.OptionsProvider("fruits", func(context.Context, *app.OptionsRequest) (*app.OptionList, error) {
		return &app.OptionList{Options: []app.OptionItem{}}, nil
	})
	w := get(a, "/ttd/testapp/api/options/fruits")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Errorf("provider: %d %s", w.Code, w.Body)
	}
	if vals, ok := w.Header()["Altinn-Downstreamparameters"]; !ok || vals[0] != "" {
		t.Errorf("header %q %v", vals, ok)
	}
}

func TestOptionsProviderFailures(t *testing.T) {
	a := newTestApp(t)
	a.OptionsProvider("none", func(context.Context, *app.OptionsRequest) (*app.OptionList, error) { return nil, nil })
	a.OptionsProvider("down", func(context.Context, *app.OptionsRequest) (*app.OptionList, error) {
		return nil, errors.New("secret cause")
	})
	a.OptionsProvider("bad-value", func(context.Context, *app.OptionsRequest) (*app.OptionList, error) {
		return &app.OptionList{Options: []app.OptionItem{{Value: []string{"x"}, Label: "x"}}}, nil
	})
	if w := get(a, "/ttd/testapp/api/options/none"); w.Code != 404 {
		t.Errorf("nil list: %d", w.Code)
	}
	for _, id := range []string{"down", "bad-value"} {
		w := get(a, "/ttd/testapp/api/options/"+id)
		if w.Code != 500 || !strings.Contains(w.Body.String(), "Something went wrong while getting optionsIdOrLibraryRef: "+id) ||
			strings.Contains(w.Body.String(), "secret") {
			t.Errorf("%s: %d %s", id, w.Code, w.Body)
		}
	}
}

func TestOptionsProviderRegistrationMistakes(t *testing.T) {
	a := newTestApp(t)
	fn := func(context.Context, *app.OptionsRequest) (*app.OptionList, error) { return nil, nil }
	a.OptionsProvider("kommuner", fn)
	a.OptionsProvider("Kommuner", fn)
	a.OptionsProvider("", fn)
	a.OptionsProvider("x", nil)
	err := a.CheckRegistrations()
	for _, want := range []string{`OptionsProvider("Kommuner"): already registered at`, "OptionsProvider: the id is empty", `OptionsProvider("x"): fn is nil`} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %v", want, err)
		}
	}
}
