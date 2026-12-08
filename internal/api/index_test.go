package api_test

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestIndexRoutes(t *testing.T) {
	e := newEnv(t, envOpts{})
	for _, path := range []string{
		"/ttd/testapp", "/ttd/testapp/", "/ttd/testapp/instance-selection", "/ttd/testapp/party-selection",
		"/ttd/testapp/party-selection/403", "/ttd/testapp/12", "/ttd/testapp/instance/50002/0a1b2c3d",
		"/ttd/testapp/instance/50002/0a1b2c3d/Task_1/form", "/ttd/testapp/?lang=en",
	} {
		t.Run(path, func(t *testing.T) {
			w := e.authedGet(path)
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d", w.Code)
			}
			if ct := w.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
				t.Fatalf("content-type = %q", ct)
			}
		})
	}

	t.Run("not an index route", func(t *testing.T) {
		if w := e.authedGet("/ttd/testapp/nothing-here"); w.Code != http.StatusNotFound {
			t.Fatalf("status = %d", w.Code)
		}
	})
}

func TestIndexAnonymousRedirectsToLogin(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		path    string
		want    string
	}{
		{
			"development uses http",
			nil, "/ttd/testapp",
			"http://platform.test/authentication/api/v1/authentication?goto=" + url.QueryEscape("http://local.altinn.cloud:8000/ttd/testapp"),
		},
		{
			"production uses https",
			[]string{"ASPNETCORE_ENVIRONMENT=Production"}, "/ttd/testapp",
			"http://platform.test/authentication/api/v1/authentication?goto=" + url.QueryEscape("https://local.altinn.cloud:8000/ttd/testapp"),
		},
		{
			"oidc provider and dontChooseReportee",
			[]string{"AppSettings__AppOidcProvider=idporten"}, "/ttd/testapp?dontChooseReportee=true",
			"http://platform.test/authentication/api/v1/authentication?goto=" + url.QueryEscape("http://local.altinn.cloud:8000/ttd/testapp") + "&iss=idporten&DontChooseReportee=true",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newEnv(t, envOpts{environ: tt.environ}).get(tt.path)
			if w.Code != http.StatusFound {
				t.Fatalf("status = %d, want 302", w.Code)
			}
			if got := w.Header().Get("Location"); got != tt.want {
				t.Fatalf("Location = %q\nwant       %q", got, tt.want)
			}
		})
	}
}

func TestIndexInvalidTokenIsAnonymous(t *testing.T) {
	e := newEnv(t, envOpts{})
	w := e.do(request{path: "/ttd/testapp", cookies: []*http.Cookie{{Name: "AltinnStudioRuntime", Value: "garbage"}}})
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", w.Code)
	}
}

func TestIndexIssuesXSRFCookies(t *testing.T) {
	e := newEnv(t, envOpts{})
	for _, name := range []string{"authenticated", "redirect"} {
		var w = e.get("/ttd/testapp")
		if name == "authenticated" {
			w = e.authedGet("/ttd/testapp")
		}
		cookies := map[string]*http.Cookie{}
		for _, c := range w.Result().Cookies() {
			cookies[c.Name] = c
		}
		if c := cookies["XSRF-TOKEN"]; c == nil || c.Value == "" || c.HttpOnly {
			t.Fatalf("%s: XSRF-TOKEN cookie = %+v, want a value readable by JavaScript", name, c)
		}
		if c := cookies["AS-XSRF-TOKEN"]; c == nil || !c.HttpOnly {
			t.Fatalf("%s: AS-XSRF-TOKEN cookie = %+v, want HttpOnly", name, c)
		}
	}
}

func TestIndexPage(t *testing.T) {
	e := newEnv(t, envOpts{environ: []string{
		"FeatureManagement__ExampleFlag=true",
		"FrontEndSettings__SomeSetting=hello",
		"PlatformFrontendSettings__LogoutUrl=http://local.altinn.cloud:8000/authentication/api/v1/logout",
	}})
	w := e.authedGet("/ttd/testapp/")
	body := w.Body.String()

	for _, want := range []string{
		`<!DOCTYPE html>`,
		`<title>ttd - testapp</title>`,
		`<link rel="stylesheet" type="text/css" href="/ttd/testapp/altinn-app-frontend/altinn-app-frontend.css">`,
		`<link rel="stylesheet" type="text/css" href="/ttd/testapp/custom-css/extra.css">`,
		`window.org = 'ttd';`,
		`window.app = 'testapp';`,
		`window.featureToggles = {"exampleFlag":true};`,
		`<script src="/ttd/testapp/altinn-app-frontend/altinn-app-frontend.js" crossorigin></script>`,
		`<script src="/ttd/testapp/custom-js/extra.js"></script>`,
		`<div id="root"></div>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}

	g := globalData(t, body)
	for _, k := range []string{"applicationMetadata", "footer", "ui", "frontendSettings", "platformFrontendSettings", "availableLanguages", "textResources", "userProfile", "selectedParty"} {
		if _, ok := g[k]; !ok {
			t.Errorf("global data lacks %q", k)
		}
	}
	for _, k := range []string{"returnUrl", "orgName", "orgLogoUrl"} {
		if _, ok := g[k]; ok {
			t.Errorf("global data has %q, want it omitted", k)
		}
	}

	meta := g["applicationMetadata"].(map[string]any)
	if meta["id"] != "ttd/testapp" || meta["autoDeleteOnProcessEnd"] != false || meta["altinnNugetVersion"] == nil {
		t.Errorf("applicationMetadata = %v", meta)
	}
	if got := meta["onEntry"].(map[string]any)["show"]; got != "new-instance" {
		t.Errorf("onEntry.show = %v, want the new-instance default", got)
	}
	if _, ok := meta["versionId"]; ok {
		t.Errorf("global data metadata has null property versionId")
	}
	if got := meta["features"].(map[string]any)["exampleFlag"]; got != true {
		t.Errorf("metadata features = %v", meta["features"])
	}

	ui := g["ui"].(map[string]any)
	form := ui["folders"].(map[string]any)["form"].(map[string]any)
	if order := form["pages"].(map[string]any)["order"].([]any); len(order) != 1 || order[0] != "Side1" {
		t.Errorf("ui.folders.form.pages.order = %v", order)
	}
	settings := ui["settings"].(map[string]any)
	if settings["showProgress"] != true || settings["autoSaveBehavior"] != "onChangePage" || settings["hideCloseButton"] != false {
		t.Errorf("ui.settings = %v", settings)
	}

	if got := g["frontendSettings"].(map[string]any)["SomeSetting"]; got != "hello" {
		t.Errorf("frontendSettings = %v", g["frontendSettings"])
	}
	pfs := g["platformFrontendSettings"].(map[string]any)
	if pfs["logoutUrl"] != "http://local.altinn.cloud:8000/authentication/api/v1/logout" || pfs["altinnLogoUrl"] == "" || pfs["postalCodesUrl"] == "" {
		t.Errorf("platformFrontendSettings = %v", pfs)
	}
	if _, ok := pfs["loginUrl"]; ok {
		t.Errorf("unset platform frontend settings must be omitted: %v", pfs)
	}

	langs := g["availableLanguages"].([]any)
	if len(langs) != 2 || langs[0].(map[string]any)["language"] != "en" || langs[1].(map[string]any)["language"] != "nb" {
		t.Errorf("availableLanguages = %v", langs)
	}
	if got := g["textResources"].(map[string]any); got["language"] != "nb" || got["id"] != "ttd-testapp-nb" {
		t.Errorf("textResources = %v", got)
	}

	profile := g["userProfile"].(map[string]any)
	if profile["userId"] != float64(1337) || profile["partyId"] != float64(50002) {
		t.Errorf("userProfile = %v", profile)
	}
	party := g["selectedParty"].(map[string]any)
	if party["partyId"] != float64(50002) {
		t.Errorf("selectedParty = %v", party)
	}
}

func TestIndexTextLanguageChoice(t *testing.T) {
	e := newEnv(t, envOpts{})
	tests := []struct {
		name string
		path string
		ck   []*http.Cookie
		want string
	}{
		{"default is nb", "/ttd/testapp", nil, "nb"},
		{"lang query", "/ttd/testapp?lang=en", nil, "en"},
		{"unknown lang query falls back", "/ttd/testapp?lang=xx", nil, "nb"},
		{"cookie, as the frontend writes it", "/ttd/testapp", []*http.Cookie{{Name: "lang_50002", Value: "%22en%22"}}, "en"},
		{"cookie of another party is ignored", "/ttd/testapp", []*http.Cookie{{Name: "lang_1", Value: "%22en%22"}}, "nb"},
		{"query wins over cookie", "/ttd/testapp?lang=nb", []*http.Cookie{{Name: "lang_50002", Value: "%22en%22"}}, "nb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ck := append([]*http.Cookie{{Name: "AltinnStudioRuntime", Value: e.token(nil)}}, tt.ck...)
			g := globalData(t, e.do(request{path: tt.path, cookies: ck}).Body.String())
			if got := g["textResources"].(map[string]any)["language"]; got != tt.want {
				t.Fatalf("language = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIndexSelectedPartyCookie(t *testing.T) {
	e := newEnv(t, envOpts{})
	w := e.do(request{path: "/ttd/testapp", cookies: []*http.Cookie{
		{Name: "AltinnStudioRuntime", Value: e.token(nil)}, {Name: "AltinnPartyId", Value: "777"},
	}})
	g := globalData(t, w.Body.String())
	if got := g["selectedParty"].(map[string]any)["partyId"]; got != float64(777) {
		t.Fatalf("selectedParty.partyId = %v, want the cookie's party", got)
	}
}

func TestIndexReturnUrl(t *testing.T) {
	e := newEnv(t, envOpts{})
	enc := func(s string) string { return url.QueryEscape(base64.StdEncoding.EncodeToString([]byte(s))) }
	tests := []struct {
		name  string
		query string
		want  any
	}{
		{"same host", "returnUrl=" + enc("http://local.altinn.cloud:8000/ttd/other"), "http://local.altinn.cloud:8000/ttd/other"},
		{"subdomain of the host", "returnUrl=" + enc("https://af.local.altinn.cloud/inbox"), "https://af.local.altinn.cloud/inbox"},
		{"other host", "returnUrl=" + enc("https://evil.example/"), nil},
		{"suffix trick", "returnUrl=" + enc("https://notlocal.altinn.cloud/"), nil},
		{"javascript scheme", "returnUrl=" + enc("javascript://local.altinn.cloud/%0aalert(document.domain)"), nil},
		{"data scheme", "returnUrl=" + enc("data://local.altinn.cloud/x"), nil},
		{"ftp scheme", "returnUrl=" + enc("ftp://local.altinn.cloud/x"), nil},
		{"scheme-relative", "returnUrl=" + enc("//local.altinn.cloud/x"), nil},
		{"no scheme", "returnUrl=" + enc("local.altinn.cloud/x"), nil},
		{"backslash in the authority", "returnUrl=" + enc(`https://evil.example\@local.altinn.cloud/`), nil},
		{"backslash after the scheme", "returnUrl=" + enc(`https:\\local.altinn.cloud\x`), nil},
		{"upper case scheme", "returnUrl=" + enc("HTTPS://local.altinn.cloud/x"), "HTTPS://local.altinn.cloud/x"},
		{"not base64", "returnUrl=%%%", nil},
		{"empty", "returnUrl=", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := globalData(t, e.authedGet("/ttd/testapp?"+tt.query).Body.String())
			if got := g["returnUrl"]; got != tt.want {
				t.Fatalf("returnUrl = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIndexAssetBase(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		query   string
		want    string
	}{
		{"default", nil, "", "/ttd/testapp/altinn-app-frontend/altinn-app-frontend.css"},
		{"configured base url", []string{"AppSettings__AppFrontendAssetBaseUrl=http://local.altinn.cloud:8000/app-frontend/"}, "", "http://local.altinn.cloud:8000/app-frontend/altinn-app-frontend.css"},
		{"frontendVersion in development", nil, "?frontendVersion=v4.1.0", "https://altinn.studio/designer/app-dist/v4.1.0/altinn-app-frontend.css"},
		{"frontendVersion in staging", []string{"ASPNETCORE_ENVIRONMENT=Staging"}, "?frontendVersion=v4.1.0", "https://altinn.studio/designer/app-dist/v4.1.0/altinn-app-frontend.css"},
		{"frontendVersion ignored in production", []string{"ASPNETCORE_ENVIRONMENT=Production"}, "?frontendVersion=v4.1.0", "/ttd/testapp/altinn-app-frontend/altinn-app-frontend.css"},
		{"invalid frontendVersion", nil, "?frontendVersion=../x", "/ttd/testapp/altinn-app-frontend/altinn-app-frontend.css"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t, envOpts{environ: tt.environ})
			body := e.authedGet("/ttd/testapp" + tt.query).Body.String()
			if !strings.Contains(body, `href="`+tt.want+`"`) {
				t.Fatalf("page lacks stylesheet %q:\n%s", tt.want, body)
			}
		})
	}
}

// A text resource containing </script> must not break out of the inline script.
func TestIndexEscapesScriptBreakout(t *testing.T) {
	evil := `</script><script>alert(1)</script><!-- \u2028 `
	app := mapApp(map[string]string{
		"config/texts/resource.nb.json": `{"language":"nb","resources":[{"id":"a","value":` + jsonString(evil) + `}]}`,
	})
	e := newEnv(t, envOpts{fsys: app})
	body := e.authedGet("/ttd/small").Body.String()
	if strings.Count(body, "</script>") != 2 || strings.Contains(body, "<script>alert") {
		t.Fatalf("script element can be broken out of:\n%s", body)
	}
	g := globalData(t, body)
	res := g["textResources"].(map[string]any)["resources"].([]any)[0].(map[string]any)
	if res["value"] != evil {
		t.Fatalf("text value did not round trip: %q", res["value"])
	}
}

func TestIndexExtraAssets(t *testing.T) {
	app := mapApp(map[string]string{"config/assets.json": `{
		"stylesheets": [{"url": "https://cdn.example/a.css", "media": "print", "integrity": "sha384-x", "crossorigin": true}],
		"scripts": [{"url": "https://cdn.example/b.js", "type": "module", "async": true, "defer": true, "crossorigin": true},
		            {"url": "javascript:alert(1)"}]
	}`})
	body := newEnv(t, envOpts{fsys: app}).authedGet("/ttd/small").Body.String()
	for _, want := range []string{
		`<link rel="stylesheet" type="text/css" href="https://cdn.example/a.css" media="print" integrity="sha384-x" crossorigin="anonymous">`,
		`<script src="https://cdn.example/b.js" type="module" async defer crossorigin="anonymous"></script>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q\n%s", want, body)
		}
	}
	if strings.Contains(body, `src="javascript:`) {
		t.Errorf("javascript: URL was emitted")
	}
}

func TestIndexStatelessAnonymous(t *testing.T) {
	meta := func(allow string) string {
		return `{"id":"ttd/stateless","org":"ttd","onEntry":{"show":"form"},"dataTypes":[
			{"id":"model","taskIds":["Task_1"],"appLogic":{"classRef":"X","allowAnonymousOnStateless":` + allow + `}}]}`
	}
	tests := []struct {
		name string
		meta string
		want int
	}{
		{"anonymous allowed", meta("true"), http.StatusOK},
		{"anonymous not allowed", meta("false"), http.StatusFound},
		// One rule for form data everywhere: an empty classRef is not a form data type, so it is never the entry type.
		{"empty classRef is not the entry type", `{"id":"ttd/stateless","org":"ttd","onEntry":{"show":"form"},"dataTypes":[
			{"id":"model","taskIds":["Task_1"],"appLogic":{"classRef":"","allowAnonymousOnStateless":true}}]}`, http.StatusFound},
		{"stateful app", `{"id":"ttd/stateless","org":"ttd","onEntry":{"show":"select-instance"}}`, http.StatusFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := mapApp(map[string]string{"config/applicationmetadata.json": tt.meta})
			if w := newEnv(t, envOpts{fsys: app}).get("/ttd/stateless"); w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}

func TestIndexFailsWithoutUIConfiguration(t *testing.T) {
	app := mapApp(map[string]string{"ui/form/Settings.json": ""})
	w := newEnv(t, envOpts{fsys: app}).authedGet("/ttd/small")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Fatalf("content-type = %q", ct)
	}
}
