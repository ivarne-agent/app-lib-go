package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
)

const refDir = "testdata/dotnet-reference/"

func readRef(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(refDir + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

// members returns the raw JSON of the top-level members of the global data, in the order they appear.
func members(t *testing.T, html string) (map[string]string, []string) {
	t.Helper()
	m := globalDataRe.FindStringSubmatch(html)
	if m == nil {
		t.Fatalf("no altinnAppGlobalData in page:\n%s", html)
	}
	dec := json.NewDecoder(strings.NewReader(m[1]))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	var order []string
	for dec.More() {
		k, _ := dec.Token()
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			t.Fatal(err)
		}
		out[k.(string)] = string(raw)
		order = append(order, k.(string))
	}
	return out, order
}

// platformServer serves what the localtest platform answered for user 30001 (testdata/dotnet-reference).
func platformServer(t *testing.T) *httptest.Server {
	t.Helper()
	serve := func(file string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(readRef(t, file)))
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /profile/api/v1/users/30001", serve("platform-profile.json"))
	mux.HandleFunc("GET /register/api/v1/parties/530001", serve("platform-register-party.json"))
	mux.HandleFunc("GET /accessmanagement/api/v1/enduser/authorizedparties", serve("platform-authorizedparties.json"))
	mux.HandleFunc("GET /cdn/orgs.json", serve("platform-altinn-orgs.json"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// The user-specific parts of the global data equal what the .NET app wrote for the same platform answers.
func TestGlobalDataMatchesDotNet(t *testing.T) {
	srv := platformServer(t)
	prof, err := profile.New(profile.Config{BaseURL: srv.URL + "/profile/api/v1/"})
	if err != nil {
		t.Fatal(err)
	}
	reg, err := register.New(register.Config{BaseURL: srv.URL + "/register/api/v1/"})
	if err != nil {
		t.Fatal(err)
	}
	am, err := accessmanagement.New(accessmanagement.Config{BaseURL: srv.URL + "/accessmanagement/api/v1/"})
	if err != nil {
		t.Fatal(err)
	}
	e := newEnv(t, envOpts{profile: prof, register: reg, parties: am, orgs: api.NewCDNOrgs("ttd", srv.URL+"/cdn/orgs.json")})
	tok := e.token(map[string]any{"urn:altinn:userid": "30001", "urn:altinn:partyid": 530001})
	w := e.do(request{path: "/ttd/testapp", cookies: []*http.Cookie{{Name: "AltinnStudioRuntime", Value: tok}, {Name: "AltinnPartyId", Value: "530001"}}})
	if w.Code != 200 {
		t.Fatalf("status = %d\n%s", w.Code, w.Body)
	}
	got, order := members(t, w.Body.String())

	// .NET escapes "+" as \u002B, which is the same string for JavaScript.
	for member, file := range map[string]string{
		"userProfile": "expected-userprofile.json", "selectedParty": "expected-selectedparty.json", "orgName": "expected-orgname.json",
	} {
		want := strings.ReplaceAll(readRef(t, file), `\u002B`, "+")
		if got[member] != want {
			t.Errorf("%s:\n got  %s\n want %s", member, got[member], want)
		}
	}
	if want := `"https://altinncdn.no/orgs/ttd/ttd.png"`; got["orgLogoUrl"] != want {
		t.Errorf("orgLogoUrl = %s, want %s", got["orgLogoUrl"], want)
	}

	// BootstrapGlobalResponse declaration order.
	wantOrder := []string{"applicationMetadata", "footer", "ui", "frontendSettings", "availableLanguages", "userProfile",
		"selectedParty", "textResources", "orgName", "orgLogoUrl", "platformFrontendSettings"}
	if strings.Join(order, ",") != strings.Join(wantOrder, ",") {
		t.Errorf("members = %v, want %v", order, wantOrder)
	}
}

func TestGlobalDataWithoutLogin(t *testing.T) {
	app := mapApp(map[string]string{"config/applicationmetadata.json": `{"id":"ttd/small","org":"ttd","onEntry":{"show":"form"},
		"dataTypes":[{"id":"m","appLogic":{"classRef":"X","allowAnonymousOnStateless":true}}]}`})
	e := newEnv(t, envOpts{fsys: app, profile: profile.NewFake(), orgs: staticOrgs{}})
	got, _ := members(t, e.get("/ttd/small").Body.String())
	for _, k := range []string{"userProfile", "selectedParty", "orgName", "orgLogoUrl"} {
		if v, ok := got[k]; ok {
			t.Errorf("%s = %s, want it left out", k, v)
		}
	}
}

type staticOrgs struct{ d *api.OrgDetails }

func (s staticOrgs) OrgDetails(context.Context) (*api.OrgDetails, error) { return s.d, nil }

func TestGlobalDataOrganisationParty(t *testing.T) {
	org := orgParty()
	e := newEnv(t, envOpts{register: register.NewFake(&org)})
	tok := e.token(map[string]any{"urn:altinn:userid": nil, "urn:altinn:partyid": nil, "urn:altinn:orgNumber": "910000001"})
	w := e.do(request{path: "/ttd/testapp", cookies: []*http.Cookie{{Name: "AltinnStudioRuntime", Value: tok}}})
	if w.Code != 200 {
		t.Fatalf("status = %d\n%s", w.Code, w.Body)
	}
	got, _ := members(t, w.Body.String())
	if want := `{"partyId":777,"partyTypeName":2,"orgNumber":"910000001","name":"Firma AS","isDeleted":false,"onlyHierarchyElementWithNoAccess":false}`; got["selectedParty"] != want {
		t.Errorf("selectedParty = %s, want %s", got["selectedParty"], want)
	}
	if _, ok := got["userProfile"]; ok {
		t.Error("an organisation has no userProfile")
	}
}

func TestGlobalDataTextUsesProfileLanguage(t *testing.T) {
	prof := fixtureProfile()
	prof.ProfileSettingPreference.Language = strPtr("en")
	e := newEnv(t, envOpts{profile: profile.NewFake(prof)})
	got, _ := members(t, e.authedGet("/ttd/testapp").Body.String())
	if !strings.Contains(got["textResources"], `"language":"en"`) {
		t.Errorf("textResources = %.120s, want the user's language en", got["textResources"])
	}
}

func twoParties() (*profile.Fake, *accessmanagement.Fake) {
	prof := fixtureProfile()
	prof.ProfileSettingPreference.DoNotPromptForParty = false
	return profile.NewFake(prof), accessmanagement.NewFake(fixtureParty(), orgParty())
}

// HomeController.GetPartySelectionRedirect and what the global data does when the platform fails.
func TestIndexPartySelection(t *testing.T) {
	twoProf, twoParties_ := twoParties()
	failing := func() *accessmanagement.Fake { f := accessmanagement.NewFake(); f.Err = errors.New("down"); return f }
	brokenProfile := profile.NewFake()
	withMeta := func(extra string) map[string]string {
		return map[string]string{"config/applicationmetadata.json": `{"id":"ttd/small","org":"ttd","partyTypesAllowed":{"person":true,"organisation":true}` + extra + `}`}
	}
	cookie777 := &http.Cookie{Name: "AltinnPartyId", Value: "777"}
	cookie999 := &http.Cookie{Name: "AltinnPartyId", Value: "999"}
	tests := []struct {
		name     string
		files    map[string]string
		env      envOpts
		path     string
		cookie   *http.Cookie
		status   int
		location string
	}{
		{"one party: straight in", nil, envOpts{parties: accessmanagement.NewFake(fixtureParty())}, "/ttd/small", nil, 200, ""},
		{"two parties: asked", nil, envOpts{profile: twoProf, parties: twoParties_}, "/ttd/small", nil, 302, "/ttd/small/party-selection/explained"},
		{"two parties, user does not want to be asked", nil, envOpts{}, "/ttd/small", nil, 200, ""},
		{"two parties, app says always", withMeta(`,"promptForParty":"Always"`), envOpts{}, "/ttd/small", nil, 302, "/ttd/small/party-selection/explained"},
		{"two parties, app says never", withMeta(`,"promptForParty":"never"`), envOpts{profile: twoProf, parties: twoParties_}, "/ttd/small", nil, 200, ""},
		{"already on the party selection page", nil, envOpts{profile: twoProf, parties: twoParties_}, "/ttd/small/party-selection/explained", nil, 200, ""},
		{"already on an instance page", nil, envOpts{profile: twoProf, parties: twoParties_}, "/ttd/small/instance/50002/0a1b", nil, 200, ""},
		{"selected party the user may not represent", nil, envOpts{}, "/ttd/small", cookie999, 302, "/ttd/small/party-selection/403"},
		{"selected party the Register does not know", nil, envOpts{register: register.NewFake()}, "/ttd/small", cookie777, 302, "/ttd/small/party-selection/403"},
		{"profile cannot be loaded", nil, envOpts{profile: brokenProfile}, "/ttd/small", nil, 302, "/ttd/small/party-selection/403"},
		{"authorized parties unreadable, own party", nil, envOpts{parties: failing()}, "/ttd/small", nil, 200, ""},
		{"authorized parties unreadable, other party", nil, envOpts{parties: failing()}, "/ttd/small", cookie777, 302, "/ttd/small/party-selection/403"},
		{"authorized parties unreadable, no redirect on an instance page: global data fails", nil, envOpts{parties: failing()}, "/ttd/small/instance/50002/0a1b", cookie777, 500, ""},
		{"profile cannot be loaded, no redirect on the party selection page: global data fails", nil, envOpts{profile: brokenProfile}, "/ttd/small/party-selection/403", nil, 500, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.env.fsys = mapApp(tt.files)
			e := newEnv(t, tt.env)
			cookies := []*http.Cookie{{Name: "AltinnStudioRuntime", Value: e.token(nil)}}
			if tt.cookie != nil {
				cookies = append(cookies, tt.cookie)
			}
			w := e.do(request{path: tt.path, cookies: cookies})
			if w.Code != tt.status || w.Header().Get("Location") != tt.location {
				t.Fatalf("got %d Location %q, want %d %q\n%s", w.Code, w.Header().Get("Location"), tt.status, tt.location, w.Body)
			}
			if tt.status == 302 && w.Body.Len() != 0 {
				t.Errorf("a redirect has a body: %q", w.Body)
			}
		})
	}

	t.Run("no party may instantiate", func(t *testing.T) {
		app := mapApp(withMeta(""))
		app["config/applicationmetadata.json"].Data = []byte(`{"id":"ttd/small","org":"ttd","partyTypesAllowed":{"organisation":true}}`)
		w := newEnv(t, envOpts{fsys: app, parties: accessmanagement.NewFake(fixtureParty())}).authedGet("/ttd/small")
		if w.Code != 302 || w.Header().Get("Location") != "/ttd/small/party-selection/403" {
			t.Fatalf("got %d %q", w.Code, w.Header().Get("Location"))
		}
	})
}

func TestIndexWithoutPlatformClientsIsNotImplemented(t *testing.T) {
	e := newEnv(t, envOpts{bare: true})
	if w := e.authedGet("/ttd/testapp"); w.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want 501\n%s", w.Code, w.Body)
	}
}

func TestIndexAddsPragmaAndCookies(t *testing.T) {
	w := newEnv(t, envOpts{}).authedGet("/ttd/testapp")
	if got := w.Header().Get("Pragma"); got != "no-cache" {
		t.Errorf("Pragma = %q", got)
	}
	cookies := w.Header().Values("Set-Cookie")
	if len(cookies) != 2 {
		t.Fatalf("cookies = %q", cookies)
	}
	// Captured from .NET: "AS-XSRF-TOKEN=..; path=/; samesite=strict; httponly" and "XSRF-TOKEN=..; path=/".
	if !strings.HasPrefix(cookies[0], "AS-XSRF-TOKEN=") || !strings.HasSuffix(cookies[0], "; Path=/; HttpOnly; SameSite=Strict") {
		t.Errorf("AS-XSRF-TOKEN cookie = %q", cookies[0])
	}
	if !strings.HasPrefix(cookies[1], "XSRF-TOKEN=") || !strings.HasSuffix(cookies[1], "; Path=/") {
		t.Errorf("XSRF-TOKEN cookie = %q", cookies[1])
	}
}

func TestCDNOrgs(t *testing.T) {
	var calls atomic.Int32
	fail := atomic.Bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if fail.Load() {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(readRef(t, "platform-altinn-orgs.json")))
	}))
	defer srv.Close()

	d, err := api.NewCDNOrgs("ttd", srv.URL).OrgDetails(t.Context())
	if err != nil || d == nil || d.Name.En != "Test Ministry" || d.Logo != "https://altinncdn.no/orgs/ttd/ttd.png" {
		t.Fatalf("details = %+v, %v", d, err)
	}

	orgs := api.NewCDNOrgs("ttd", srv.URL)
	for range 3 {
		if _, err := orgs.OrgDetails(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if got := calls.Load(); got != 2 { // one for each directory above: the second one is cached
		t.Errorf("fetches = %d, want 1 per directory", got)
	}

	if d, err := api.NewCDNOrgs("unlisted", srv.URL).OrgDetails(t.Context()); d != nil || err != nil {
		t.Errorf("unlisted org = %+v, %v; want nil, nil", d, err)
	}

	fail.Store(true)
	if d, err := api.NewCDNOrgs("ttd", srv.URL).OrgDetails(t.Context()); d != nil || err == nil {
		t.Errorf("down with nothing cached = %+v, %v; want an error", d, err)
	}
}
