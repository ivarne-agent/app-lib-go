package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/internal/api"
)

// skjemaCalculations sets a default at instantiation, a full name from two fields, a field of every row, and one
// field that cannot be written (alder is an integer).
const skjemaCalculations = `{
  "calculations": [
    {"field": "harKommentar", "expression": ["if", ["equals", ["dataModel", "harKommentar"], null], "nei", "else", ["dataModel", "harKommentar"]]},
    {"field": "kommentar", "expression": ["concat", ["dataModel", "navn"], " ", ["dataModel", "etternavn"]]},
    {"field": "varer.navn", "expression": ["upperCase", ["dataModel", "varer.navn"]]},
    {"field": "alder", "expression": ["if", ["equals", ["dataModel", "navn"], "Feil"], "ikke et tall", "else", ["dataModel", "alder"]]}
  ]
}`

func TestCalculationsAtInstantiation(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{files: map[string]string{"models/skjema.calculation.json": skjemaCalculations}})
	var sawCalculated bool
	e.hooks.onInstantiated = func(_ context.Context, w api.DataWork) error {
		// The hooks run first: they see the created document before the calculations.
		sawCalculated = !w.Changed[0].Current.Get("harKommentar").IsNull()
		return w.Changed[0].Current.Set("etternavn", "Fra hook")
	}
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)
	if sawCalculated {
		t.Error("the hook saw calculated values")
	}
	content, _ := e.stored(guid, el)
	for _, want := range []string{`"harKommentar":"nei"`, `"kommentar":" Fra hook"`, `"etternavn":"Fra hook"`} {
		if !strings.Contains(content, want) {
			t.Errorf("stored %s, want %s", content, want)
		}
	}
}

func TestPatchCalculations(t *testing.T) {
	var logs bytes.Buffer
	e := newPlatformEnv(t, platformOpts{log: &logs, files: map[string]string{"models/skjema.calculation.json": skjemaCalculations}})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)

	for _, tc := range []struct {
		name    string
		patch   string
		written func(context.Context, api.DataWork) error
		want    []string // in the returned and in the stored document
		log     string
	}{
		{
			name:  "a field calculated from the patched one",
			patch: `[{"op":"replace","path":"/navn","value":"Ola"}]`,
			want:  []string{`"navn":"Ola"`, `"kommentar":"Ola "`, `"harKommentar":"nei"`},
		},
		{
			name:  "the calculations read what the hooks wrote",
			patch: `[{"op":"replace","path":"/navn","value":"Kari"}]`,
			written: func(_ context.Context, w api.DataWork) error {
				return w.Changed[0].Current.Set("etternavn", "Nordmann")
			},
			want: []string{`"kommentar":"Kari Nordmann"`},
		},
		{
			name:  "every row",
			patch: `[{"op":"add","path":"/varer","value":[{"navn":"epler","antall":1},{"navn":"pærer","antall":2}]}]`,
			want:  []string{`"navn":"EPLER"`, `"navn":"PÆRER"`},
		},
		{
			name:  "a value that cannot be written is logged and the field keeps its value",
			patch: `[{"op":"replace","path":"/alder","value":40},{"op":"replace","path":"/navn","value":"Feil"}]`,
			want:  []string{`"alder":40`, `"kommentar":"Feil Nordmann"`},
			log:   "Could not set calculated value for field alder in data element " + el,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e.hooks.onWritten = tc.written
			logs.Reset()
			w := e.patch(guid, patchBody(el, tc.patch))
			ms := models(t, w)
			if len(ms) != 1 {
				t.Fatalf("models %v", ms)
			}
			raw, _ := json.Marshal(ms[0].(map[string]any)["data"])
			got := string(raw)
			stored, _ := e.stored(guid, el)
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("returned %s, want %s", got, want)
				}
				if !strings.Contains(stored, want) {
					t.Errorf("stored %s, want %s", stored, want)
				}
			}
			if tc.log != "" && !strings.Contains(logs.String(), tc.log) {
				t.Errorf("log %s, want %s", logs.String(), tc.log)
			}
		})
	}
	e.hooks.onWritten = nil

	t.Run("another element of the task is calculated, saved and returned", func(t *testing.T) {
		second, err := e.store.CreateData(e.ctx(), "530001/"+guid, "skjema", "application/json", []byte(`{"navn":"Andre"}`), storageOpts())
		if err != nil {
			t.Fatal(err)
		}
		w := e.patch(guid, patchBody(el, `[{"op":"replace","path":"/navn","value":"Per"}]`))
		ms := models(t, w)
		if len(ms) != 2 || ms[1].(map[string]any)["dataElementId"] != second.ID {
			t.Fatalf("models %v", ms)
		}
		if k := ms[1].(map[string]any)["data"].(map[string]any)["kommentar"]; k != "Andre " {
			t.Errorf("returned kommentar %v", k)
		}
		if c, _ := e.stored(guid, second.ID); !strings.Contains(c, `"kommentar":"Andre "`) {
			t.Errorf("stored %s", c)
		}
		// Calculated once, the other element no longer changes and is neither written nor returned.
		before := len(e.store.Calls)
		w = e.patch(guid, patchBody(el, `[{"op":"replace","path":"/navn","value":"Pål"}]`))
		if ms := models(t, w); len(ms) != 1 {
			t.Errorf("models %v", ms)
		}
		if n := strings.Count(strings.Join(e.store.Calls[before:], " "), "ReplaceData"); n != 1 {
			t.Errorf("%d Storage writes, want 1 for the patched element: %v", n, e.store.Calls[before:])
		}
	})
}

func TestBrokenCalculationFileStopsStartup(t *testing.T) {
	for name, content := range map[string]string{
		"v8 format":           `{"calculations": {"navn": {"expression": "x"}}}`,
		"null expression":     `{"calculations": [{"field": "navn", "expression": null}]}`,
		"expression":          `{"calculations": [{"field": "navn", "expression": {}}]}`,
		"no calculations":     `{}`,
		"malformed field":     `{"calculations": [{"field": "varer[x].navn", "expression": "a"}]}`,
		"field is not a text": `{"calculations": [{"field": 1, "expression": "a"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			err := tryNew(t, map[string]string{"models/skjema.calculation.json": content})
			if err == nil || !strings.Contains(err.Error(), "models/skjema.calculation.json") {
				t.Errorf("got %v, want an error that names the file", err)
			}
		})
	}
}
