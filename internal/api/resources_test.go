package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
)

func TestAppFileEndpoints(t *testing.T) {
	e := newEnv(t, envOpts{environ: []string{"FrontEndSettings__SomeSetting=x", "AppSettings__AppOidcProvider=idporten"}})
	tests := []struct {
		name        string
		path        string
		status      int
		contentType string
		contains    []string
		absent      []string
	}{
		{"metadata", "/ttd/testapp/api/v1/applicationmetadata", 200, "application/json", []string{`"id":"ttd/testapp"`, `"versionId":null`, `"autoDeleteOnProcessEnd":false`, `"altinnNugetVersion":`, `"show":"new-instance"`, `"features":{}`}, nil},
		{"metadata for another app is a conflict", "/ttd/other/api/v1/applicationmetadata", 409, "text/plain", []string{"This is ttd/testapp, and not the app you are looking for: ttd/other!"}, nil},
		{"metadata checkOrgApp=false", "/ttd/other/api/v1/applicationmetadata?checkOrgApp=false", 200, "application/json", []string{`"id":"ttd/testapp"`}, nil},
		{"metadata bad bool", "/ttd/testapp/api/v1/applicationmetadata?checkOrgApp=maybe", 400, "application/problem+json", nil, nil},
		{"policy", "/ttd/testapp/api/v1/meta/authorizationpolicy", 200, "text/xml", []string{"<xacml:Policy"}, []string{"\ufeff"}},
		{"policy for another app", "/ttd/other/api/v1/meta/authorizationpolicy", 409, "text/plain", nil, nil},
		{"process", "/ttd/testapp/api/v1/meta/process", 200, "text/xml", []string{"<bpmn:definitions"}, []string{"\ufeff"}},
		{"languages", "/ttd/testapp/api/v1/applicationlanguages", 200, "application/json", []string{`[{"language":"en"},{"language":"nb"}]`}, nil},
		{"texts nb", "/ttd/testapp/api/v1/texts/nb", 200, "application/json", []string{`"id":"ttd-testapp-nb"`, `"org":"ttd"`, `"language":"nb"`, `"id":"appName"`, `"variables":null`}, nil},
		{"texts en with variables", "/ttd/testapp/api/v1/texts/en", 200, "application/json", []string{`"language":"en"`, `"dataSource":"dataModel.x"`}, []string{`"variables":null`}},
		{"texts falls back to nb", "/ttd/testapp/api/v1/texts/sv", 200, "application/json", []string{`"language":"nb"`}, nil},
		{"texts bad language", "/ttd/testapp/api/v1/texts/nob", 400, "text/plain", []string{"Language code should consists of two characters"}, nil},
		{"settings", "/ttd/testapp/api/v1/applicationsettings", 200, "application/json", []string{`"someSetting":"x"`, `"appOidcProvider":"idporten"`}, nil},
		{"footer", "/ttd/testapp/api/v1/footer", 200, "application/json", []string{`"general.accessibility"`}, nil},
		{"jsonschema", "/ttd/testapp/api/jsonschema/model", 200, "application/json", []string{`"properties"`}, nil},
		{"jsonschema unknown", "/ttd/testapp/api/jsonschema/nope", 404, "application/problem+json", nil, nil},
		{"xsdschema", "/ttd/testapp/api/xsdschema/model", 200, "application/xml", []string{"<xsd:schema"}, nil},
		{"xsdschema unknown", "/ttd/testapp/api/xsdschema/nope", 404, "", nil, nil},
		{"validationconfig absent", "/ttd/testapp/api/validationconfig/model", 204, "", nil, nil},
		{"layouts", "/ttd/testapp/api/layouts/form", 200, "application/json", []string{`{"Side1":{`, `"type":"Header"`}, nil},
		{"layouts unknown folder", "/ttd/testapp/api/layouts/nope", 200, "application/json", []string{`{}`}, nil},
		{"layoutsettings", "/ttd/testapp/api/layoutsettings/form", 200, "application/json", []string{`"order"`}, nil},
		{"layoutsettings unknown", "/ttd/testapp/api/layoutsettings/nope", 204, "", nil, nil},
		{"layoutsets is obsolete", "/ttd/testapp/api/layoutsets", 400, "text/plain", []string{"Layout-sets no longer exist"}, nil},
		{"options", "/ttd/testapp/api/options/fruits", 200, "application/json", []string{`{"value":"apple","label":"Eple","description":"Rod frukt"}`, `{"value":2,"label":"Tall"}`, `{"value":true,"label":"Ja","helpText":"hjelp"}`}, nil},
		{"options unknown", "/ttd/testapp/api/options/nope", 404, "", nil, nil},
		{"options library ref", "/ttd/testapp/api/options/lib**ttd**colors**1", 501, "application/problem+json", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := e.get(tt.path)
			if w.Code != tt.status {
				t.Fatalf("status = %d, want %d\n%s", w.Code, tt.status, w.Body)
			}
			if ct := w.Header().Get("Content-Type"); tt.contentType != "" && !strings.HasPrefix(ct, tt.contentType) {
				t.Fatalf("content-type = %q, want %q", ct, tt.contentType)
			}
			body := w.Body.String()
			for _, s := range tt.contains {
				if !strings.Contains(body, s) {
					t.Errorf("body lacks %q:\n%s", s, body)
				}
			}
			for _, s := range tt.absent {
				if strings.Contains(body, s) {
					t.Errorf("body has %q:\n%s", s, body)
				}
			}
		})
	}
}

func TestMetadataEndpointHeaders(t *testing.T) {
	w := newEnv(t, envOpts{}).get("/ttd/testapp/api/v1/applicationmetadata")
	if got := w.Header().Get("Cache-Control"); got != "public,max-age=60" {
		t.Fatalf("Cache-Control = %q", got)
	}
}

func TestOptionsDownstreamParametersHeader(t *testing.T) {
	w := newEnv(t, envOpts{}).get("/ttd/testapp/api/options/fruits")
	if vals, ok := w.Header()["Altinn-Downstreamparameters"]; !ok || len(vals) != 1 || vals[0] != "" {
		t.Fatalf("Altinn-DownstreamParameters = %q (present: %v), want one empty value", vals, ok)
	}
}

func TestEmptyAndMalformedOptionFiles(t *testing.T) {
	tests := []struct {
		name string
		file string
		want int
	}{
		{"empty list", `[]`, 200},
		{"missing label", `[{"value":"a"}]`, 500},
		{"unknown property", `[{"value":"a","label":"A","extra":1}]`, 500},
		{"value of wrong type", `[{"value":[1],"label":"A"}]`, 500},
		{"comments and trailing comma are tolerated", "[ // c\n {\"value\":\"a\",\"label\":\"A\",}, ]", 200},
		{"tags", `[{"value":"a","label":"A","tags":{"k":"v"}}]`, 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := mapApp(map[string]string{"options/x.json": tt.file})
			if w := newEnv(t, envOpts{fsys: app}).get("/ttd/small/api/options/x"); w.Code != tt.want {
				t.Fatalf("status = %d, want %d\n%s", w.Code, tt.want, w.Body)
			}
		})
	}
}

func TestTextsWithoutNbIs404(t *testing.T) {
	app := mapApp(map[string]string{"config/texts/resource.nb.json": "", "config/texts/resource.en.json": `{"language":"en","resources":[]}`})
	e := newEnv(t, envOpts{fsys: app})
	if w := e.get("/ttd/small/api/v1/texts/en"); w.Code != 200 {
		t.Fatalf("en: status = %d", w.Code)
	}
	if w := e.get("/ttd/small/api/v1/texts/de"); w.Code != 404 {
		t.Fatalf("de: status = %d, want 404", w.Code)
	}
}

func TestLanguagesComeFromFileContent(t *testing.T) {
	app := mapApp(map[string]string{
		"config/texts/resource.nb.json":  `{"resources":[]}`, // no language property
		"config/texts/resource.eng.json": `{"language":"eng","resources":[]}`,
		"config/texts/resource.NB.json":  `{"language":"NB","resources":[]}`,
	})
	w := newEnv(t, envOpts{fsys: app}).get("/ttd/small/api/v1/applicationlanguages")
	if got := strings.TrimSpace(w.Body.String()); got != `[{"language":null}]` {
		t.Fatalf("languages = %s", got)
	}
}

func TestLayoutsAreStandardizedAndSorted(t *testing.T) {
	app := mapApp(map[string]string{
		"ui/form/layouts/b.json": "\ufeff{ /* c */ \"data\": { \"layout\": [ {\"id\":\"x\",}, ], } }",
		"ui/form/layouts/a.json": `{"data":{"layout":[]}}`,
	})
	w := newEnv(t, envOpts{fsys: app}).get("/ttd/small/api/layouts/form")
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, w.Body)
	}
	if !strings.HasPrefix(w.Body.String(), `{"a":`) || !strings.Contains(w.Body.String(), `,"b":`) {
		t.Fatalf("pages not sorted: %s", w.Body)
	}
}

func TestStaticFiles(t *testing.T) {
	frontend := fstest.MapFS{
		"altinn-app-frontend.js":  {Data: []byte("// bundle")},
		"altinn-app-frontend.css": {Data: []byte("/* css */")},
		"chunks/a.js":             {Data: []byte("// chunk")},
	}
	e := newEnv(t, envOpts{frontend: frontend})
	tests := []struct {
		name   string
		path   string
		status int
		body   string
	}{
		{"wwwroot file", "/ttd/testapp/testData.json", 200, `"persons"`},
		{"custom css", "/ttd/testapp/custom-css/extra.css", 200, "color: red"},
		{"frontend js", "/ttd/testapp/altinn-app-frontend/altinn-app-frontend.js", 200, "// bundle"},
		{"frontend nested", "/ttd/testapp/altinn-app-frontend/chunks/a.js", 200, "// chunk"},
		{"frontend missing", "/ttd/testapp/altinn-app-frontend/nope.js", 404, ""},
		{"frontend directory", "/ttd/testapp/altinn-app-frontend/chunks/", 404, ""},
		{"wwwroot directory", "/ttd/testapp/custom-css/", 404, ""},
		{"wwwroot missing", "/ttd/testapp/nope.txt", 404, ""},
		{"app files are not served", "/ttd/testapp/config/applicationmetadata.json", 404, ""},
		// ServeMux cleans the path and redirects to it; the target names another app, so nothing is served.
		{"traversal", "/ttd/testapp/custom-css/../../config/applicationmetadata.json", 307, ""},
		{"encoded traversal", "/ttd/testapp/custom-css/%2e%2e/%2e%2e/config/applicationmetadata.json", 404, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := e.get(tt.path)
			if w.Code != tt.status {
				t.Fatalf("status = %d, want %d\n%s", w.Code, tt.status, w.Body)
			}
			if !strings.Contains(w.Body.String(), tt.body) {
				t.Fatalf("body = %q, want it to contain %q", w.Body, tt.body)
			}
		})
	}
}

func TestFrontendWithoutBundle(t *testing.T) {
	w := newEnv(t, envOpts{}).get("/ttd/testapp/altinn-app-frontend/altinn-app-frontend.js")
	if w.Code != 404 || !strings.Contains(w.Body.String(), "AppFrontendAssetBaseUrl") {
		t.Fatalf("status = %d body = %s", w.Code, w.Body)
	}
}

func TestHealthAndSecurityHeaders(t *testing.T) {
	e := newEnv(t, envOpts{})
	for _, path := range []string{"/health", "/ttd/testapp/api/v1/footer", "/ttd/testapp/nope"} {
		w := e.get(path)
		for k, want := range map[string]string{
			"X-Frame-Options": "deny", "X-Content-Type-Options": "nosniff", "X-XSS-Protection": "0",
			"Referrer-Policy": "no-referrer", "Cache-Control": "no-store,no-cache",
		} {
			if got := w.Header().Get(k); got != want {
				t.Errorf("%s: %s = %q, want %q", path, k, got, want)
			}
		}
	}
	w := e.get("/health")
	if w.Code != 200 || w.Body.String() != "Healthy" {
		t.Fatalf("health = %d %q", w.Code, w.Body)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	w := newEnv(t, envOpts{}).do(request{method: http.MethodPost, path: "/ttd/testapp/api/v1/footer"})
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", w.Code)
	}
}
