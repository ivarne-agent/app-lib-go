package appfiles

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestStandardize(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain", `{"a":1}`, `{"a":1}`},
		{"bom", "\ufeff{\"a\":1}", `{"a":1}`},
		{"line comment", "{\"a\":1 // c\n}", "{\"a\":1 \n}"},
		{"block comment", `{"a":/* c */1}`, `{"a": 1}`},
		{"trailing comma object", `{"a":1,}`, `{"a":1}`},
		{"trailing comma array", `[1,2, ]`, `[1,2 ]`},
		{"trailing comma before comment", "[1,\n// x\n]", "[1\n\n]"},
		{"slashes in strings are kept", `{"u":"http://x/*y*/,}"}`, `{"u":"http://x/*y*/,}"}`},
		{"escaped quote in string", `{"a":"q\" // not a comment"}`, `{"a":"q\" // not a comment"}`},
		{"comma between values is kept", `[1,2]`, `[1,2]`},
		{"unterminated string does not panic", `{"a":"x`, `{"a":"x`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(standardize([]byte(tt.in)))
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadFixture(t *testing.T) {
	f, err := Load(os.DirFS("../testdata"), "App")
	if err != nil {
		t.Fatal(err)
	}
	if f.Org() != "ttd" || f.App() != "testapp" {
		t.Fatalf("org/app = %s/%s", f.Org(), f.App())
	}
	if f.Policy() == nil || f.Process() == nil || f.Footer() == nil || f.Wwwroot() == nil {
		t.Fatal("expected policy, process, footer and wwwroot")
	}
	if got := f.CustomCSS(); len(got) != 1 || got[0] != "extra.css" {
		t.Fatalf("custom css = %v", got)
	}
	if m := f.Model("model"); m == nil || m.JSONSchema == nil || m.XSD == nil || m.Prefill != nil {
		t.Fatalf("model files = %+v", m)
	}
	if strings.HasPrefix(string(f.Policy()), "\ufeff") {
		t.Fatal("BOM not stripped")
	}
}

func TestLoadAcceptsRootDot(t *testing.T) {
	if _, err := Load(minimal(nil), "."); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(minimal(nil), ""); err != nil {
		t.Fatal(err)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name    string
		extra   map[string]string
		wantErr string
	}{
		{"missing metadata", map[string]string{"config/applicationmetadata.json": ""}, "application metadata file is missing"},
		{"broken metadata", map[string]string{"config/applicationmetadata.json": `{`}, "config/applicationmetadata.json"},
		{"metadata not an object", map[string]string{"config/applicationmetadata.json": `[]`}, "must be a JSON object"},
		{"id without slash", map[string]string{"config/applicationmetadata.json": `{"id":"nope"}`}, `"id" must be "org/app"`},
		{"id missing", map[string]string{"config/applicationmetadata.json": `{}`}, `"id" must be a string`},
		{"broken layout", map[string]string{"ui/form/layouts/a.json": `{"x":`}, "ui/form/layouts/a.json"},
		{"broken text", map[string]string{"config/texts/resource.nb.json": `nope`}, "config/texts/resource.nb.json"},
		{"broken assets", map[string]string{"config/assets.json": `{"scripts":"x"}`}, "config/assets.json"},
		{"all problems are reported", map[string]string{"ui/form/layouts/a.json": `{`, "options/o.json": `[`}, "options/o.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(minimal(tt.extra), ".")
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestApplicationMetadata(t *testing.T) {
	f, err := Load(minimal(map[string]string{"config/applicationmetadata.json": `{
		"ID": "ttd/x", "Title": {"nb": "T"}, "unknownKey": {"a": 1}, "versionId": null,
		"onEntry": {"instanceSelection": {"sortDirection": "asc"}}, "autoDeleteOnProcessEnd": true}`}), ".")
	if err != nil {
		t.Fatal(err)
	}
	toMap := func(includeNulls bool) map[string]json.RawMessage {
		b, err := json.Marshal(f.ApplicationMetadata(map[string]bool{"x": true}, includeNulls))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}

	g := toMap(false)
	for k, want := range map[string]string{
		"id": `"ttd/x"`, "title": `{"nb":"T"}`, "unknownKey": `{"a":1}`, "autoDeleteOnProcessEnd": `true`,
		"disallowUserInstantiation": `false`, "features": `{"x":true}`,
		"onEntry": `{"instanceSelection":{"sortDirection":"asc"},"show":"new-instance"}`,
	} {
		if got := string(g[k]); got != want {
			t.Errorf("%s = %s, want %s", k, got, want)
		}
	}
	if _, ok := g["versionId"]; ok {
		t.Error("null property present without includeNulls")
	}
	if _, ok := g["ID"]; ok {
		t.Error("key case was not repaired")
	}
	if got := string(toMap(true)["versionId"]); got != "null" {
		t.Errorf("includeNulls: versionId = %s", got)
	}
}

func TestUIConfiguration(t *testing.T) {
	f, err := Load(minimal(map[string]string{
		"ui/Settings.json":        `{"ShowProgress": true, "unknown": 1, "navigationTitle": null}`,
		"ui/form/Settings.json":   `{"$schema":"s","pages":{"order":["a"],"hideCloseButton":null,"bogus":1},"junk":true}`,
		"ui/empty/layouts/a.json": `{}`,
	}), ".")
	if err != nil {
		t.Fatal(err)
	}
	ui, err := f.UIConfiguration()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ui)
	got := string(b)
	for _, want := range []string{
		`"folders":{"form":{"$schema":"s","pages":{"order":["a"]}}}`, // folder without Settings.json is left out, unknown keys and nulls dropped
		`"showProgress":true`, `"hideCloseButton":false`, `"autoSaveBehavior":"onChangeFormData"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("ui lacks %s:\n%s", want, got)
		}
	}
	for _, bad := range []string{"unknown", "navigationTitle", "bogus", "junk", `"empty"`} {
		if strings.Contains(got, bad) {
			t.Errorf("ui has %s:\n%s", bad, got)
		}
	}

	g, _ := Load(minimal(map[string]string{"ui/form/Settings.json": ""}), ".")
	if _, err := g.UIConfiguration(); err == nil {
		t.Error("expected an error without any folder settings")
	}
}

func TestTextAndLanguages(t *testing.T) {
	f, err := Load(minimal(map[string]string{
		"config/texts/resource.en.json": `{"language":"en","org":"ignored","id":"ignored","resources":[{"id":"a","value":"A","variables":[{"key":"k"}]},{"ID":"b"}]}`,
	}), ".")
	if err != nil {
		t.Fatal(err)
	}
	txt, err := f.Text("ttd", "x", "en", true)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(txt)
	want := `{"id":"ttd-x-en","org":"ttd","language":"en","resources":[{"id":"a","value":"A","variables":[{"key":"k"}]},{"id":"b","value":null,"variables":null}]}`
	if string(b) != want {
		t.Fatalf("with nulls:\n got %s\nwant %s", b, want)
	}
	txt, _ = f.Text("ttd", "x", "en", false)
	b, _ = json.Marshal(txt)
	if strings.Contains(string(b), "null") {
		t.Fatalf("without nulls: %s", b)
	}
	if txt, _ := f.Text("ttd", "x", "zz", false); txt != nil {
		t.Fatalf("unknown language gave %v", txt)
	}
	if !f.HasText("en") || f.HasText("zz") {
		t.Fatal("HasText")
	}
}

func TestModelClassification(t *testing.T) {
	f, err := Load(minimal(map[string]string{
		"models/m.schema.json":      `{}`,
		"models/m.prefill.json":     `{}`,
		"models/m.validation.json":  `{}`,
		"models/m.calculation.json": `{}`,
		"models/m.xsd":              `<x/>`,
		"models/Model.cs":           `class X {}`,
		"models/other.json":         `{}`,
	}), ".")
	if err != nil {
		t.Fatal(err)
	}
	m := f.Model("m")
	if m == nil || m.JSONSchema == nil || m.Prefill == nil || m.Validation == nil || m.Calculation == nil || m.XSD == nil {
		t.Fatalf("model = %+v", m)
	}
	if f.Model("Model") != nil || f.Model("other") != nil {
		t.Fatal("unrelated files became models")
	}
}

func minimal(extra map[string]string) fstest.MapFS {
	m := fstest.MapFS{
		"config/applicationmetadata.json": {Data: []byte(`{"id":"ttd/x"}`)},
		"ui/form/Settings.json":           {Data: []byte(`{"pages":{"order":["a"]}}`)},
		"ui/form/layouts/a.json":          {Data: []byte(`{"data":{"layout":[]}}`)},
	}
	for k, v := range extra {
		if v == "" {
			delete(m, k)
			continue
		}
		m[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return m
}

// TestApplicationMetadataMatchesDotNet compares both serialisations with what the .NET reference app wrote for the
// same applicationmetadata.json (testdata/dotnet-reference/README.md), byte for byte.
func TestApplicationMetadataMatchesDotNet(t *testing.T) {
	const dir = "testdata/dotnet-reference/"
	read := func(name string) string {
		b, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(b))
	}
	f, err := Load(minimal(map[string]string{"config/applicationmetadata.json": read("applicationmetadata.input.json")}), ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name         string
		includeNulls bool
		want         string
	}{
		{"REST endpoint writes nulls", true, read("applicationmetadata.rest.json")},
		{"global data omits nulls", false, read("applicationmetadata.global.json")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(f.ApplicationMetadata(nil, tt.includeNulls))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestApplicationMetadataDefaults(t *testing.T) {
	f, err := Load(minimal(map[string]string{"config/applicationmetadata.json": `{
		"id": "ttd/x", "externalApiIds": ["a"],
		"dataTypes": [{"id": "d", "enablePdfCreation": false, "unknown": 1, "appLogic": {"disallowUserCreate": true}}]}`}), ".")
	if err != nil {
		t.Fatal(err)
	}
	m := f.ApplicationMetadata(nil, false)
	for key, want := range map[string]string{
		"externalApiIds": `[]`, // set by the runtime, not read from the file
		"dataTypes": `[{"id":"d","appLogic":{"allowAnonymousOnStateless":false,"autoDeleteOnProcessEnd":false,` +
			`"disallowUserCreate":true,"disallowUserDelete":false},"maxCount":0,"minCount":0,"enablePdfCreation":false,` +
			`"enableFileScan":false,"validationErrorOnPendingFileScan":false,"enabledFileAnalysers":[],"enabledFileValidators":[]}]`,
		"altinnNugetVersion": `"9.0.0.0"`,
	} {
		got, ok := m.Get(key)
		if !ok || string(got) != want {
			t.Errorf("%s = %s (%v), want %s", key, got, ok, want)
		}
	}
}
