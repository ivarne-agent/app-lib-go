package api

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"os"
	"slices"
	"sync"
	"testing"

	"altinn.studio/app-lib-go/internal/appfiles"
)

func TestAnalyzeLayoutsStaticOptions(t *testing.T) {
	layouts := `{"p1":{"data":{"layout":[
		{"id":"a","optionsId":"plain"},
		{"id":"b","optionsId":"withQuery","queryParameters":{"level":"1"}},
		{"id":"c","optionsId":"withMapping","mapping":{"x":"y"}},
		{"id":"d","optionsId":"emptyQuery","queryParameters":{},"mapping":null},
		{"id":"e","optionsId":"mixed","mapping":{"x":"y"}},
		{"id":"f","optionsId":"mixed"},
		{"id":"g","optionsId":"oddMapping","mapping":[]},
		{"id":"h","textResourceBindings":{"title":["optionLabel","label",["dataModel","x"]]}}
	]}}}`
	_, opts, static := analyzeLayouts([]byte(layouts), "skjema")
	if want := []string{"emptyQuery", "label", "mixed", "oddMapping", "plain", "withMapping", "withQuery"}; !slices.Equal(opts, want) {
		t.Errorf("options %v", opts)
	}
	if got, want := slices.Sorted(maps.Keys(static)), []string{"emptyQuery", "label", "mixed", "plain"}; !slices.Equal(got, want) {
		t.Errorf("static %v, want %v", got, want)
	}
}

type fakeProviders struct {
	mu    sync.Mutex
	calls []string
	langs []string
}

func (f *fakeProviders) AppOptions(_ context.Context, id string, r OptionsRequest) (OptionsResult, bool, error) {
	f.mu.Lock()
	f.calls = append(f.calls, id)
	f.langs = append(f.langs, r.Language+"/"+r.Query["language"])
	f.mu.Unlock()
	switch id {
	case "fruits", "plain":
		return OptionsResult{Options: []appfiles.AppOption{{Value: "p", Label: "P"}}, Parameters: map[string]string{"id": "2", "language": r.Language}}, true, nil
	case "empty":
		return OptionsResult{Options: []appfiles.AppOption{}}, true, nil
	case "nil":
		return OptionsResult{}, true, nil
	case "down":
		return OptionsResult{}, true, errors.New("down")
	}
	return OptionsResult{}, false, nil
}

func TestLoadStaticOptions(t *testing.T) {
	files, err := appfiles.Load(os.DirFS("../testdata"), "App")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeProviders{}
	s := &Server{files: files, options: f, log: slog.New(slog.DiscardHandler)}
	ids := []string{"down", "empty", "fruits", "nil", "notStatic", "plain", "unknown"}
	static := map[string]bool{"down": true, "empty": true, "fruits": true, "nil": true, "plain": true, "unknown": true}
	got := s.loadStaticOptions(context.Background(), ids, static, "nn")

	if keys := slices.Sorted(maps.Keys(got)); !slices.Equal(keys, []string{"empty", "fruits", "plain"}) {
		t.Errorf("ids %v", keys)
	}
	// The file wins in the bootstrap, and the provider of the same id is not asked.
	if len(got["fruits"].Options) != 3 || got["fruits"].DownstreamParameters != "" {
		t.Errorf("fruits %+v", got["fruits"])
	}
	if got["plain"].DownstreamParameters != "id=2,language=nn" || got["empty"].Options == nil || got["empty"].DownstreamParameters != "" {
		t.Errorf("plain %+v empty %+v", got["plain"], got["empty"])
	}
	slices.Sort(f.calls)
	if !slices.Equal(f.calls, []string{"down", "empty", "nil", "plain", "unknown"}) {
		t.Errorf("providers asked for %v", f.calls)
	}
	for _, l := range f.langs {
		if l != "nn/" {
			t.Errorf("language/query language %q", l)
		}
	}
}

func TestWebURLEncode(t *testing.T) {
	for in, want := range map[string]string{
		"":            "",
		"aZ09-_.!*()": "aZ09-_.!*()",
		"a b":         "a+b",
		"~'/,=&+%":    "%7E%27%2F%2C%3D%26%2B%25",
		"kjønn":       "kj%C3%B8nn",
		"12/26/2026":  "12%2F26%2F2026",
	} {
		if got := webURLEncode(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
