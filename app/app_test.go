package app_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/internal/auth/authtest"
	"altinn.studio/app-lib-go/validation"
)

func quiet() app.Option { return app.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))) }

func TestNewRequiresFiles(t *testing.T) {
	if _, err := app.New(quiet()); err == nil {
		t.Fatal("expected an error without WithFiles")
	}
}

func TestNewFailsOnBrokenApp(t *testing.T) {
	_, err := app.New(quiet(), app.WithFiles(fstest.MapFS{}, "."))
	if err == nil {
		t.Fatal("expected an error for an empty app directory")
	}
}

func TestNewFailsOnBadConfig(t *testing.T) {
	t.Setenv("AppSettings__DisableCsrfCheck", "perhaps")
	if _, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App")); err == nil {
		t.Fatal("expected a configuration error")
	}
}

func TestHandler(t *testing.T) {
	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"),
		app.WithFrontend(fstest.MapFS{"dist/altinn-app-frontend.js": {Data: []byte("//js")}}, "dist"))
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int{
		"/health": 200,
		"/ttd/testapp/api/v1/applicationmetadata":                 200,
		"/ttd/testapp/altinn-app-frontend/altinn-app-frontend.js": 200,
		"/ttd/testapp": 302, // anonymous
	} {
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("%s: status = %d, want %d", path, w.Code, want)
		}
	}
}

func TestFrontendFromEnvDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/altinn-app-frontend.js", []byte("//js"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_FRONTEND_DIST", dir)
	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/ttd/testapp/altinn-app-frontend/altinn-app-frontend.js", nil))
	if w.Code != 200 {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestRunServesAndShutsDownOnCancel(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	t.Setenv("Kestrel__EndPoints__Http__Url", "http://"+addr)

	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()

	var resp *http.Response
	for range 50 {
		resp, err = http.Get("http://" + addr + "/health")
		if err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("server did not come up: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("health status = %d", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
	if _, err := http.Get("http://" + addr + "/health"); err == nil {
		t.Fatal("server still accepting after shutdown")
	}
}

func noop(context.Context, *app.DataWrite) error { return nil }

func TestRunReturnsRegistrationErrors(t *testing.T) {
	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}
	a.OnDataWrite("model", noop)      // fine
	a.OnDataWrite("typo", noop)       // unknown data type
	a.OnDataWrite("attachment", noop) // no appLogic
	a.Task("Task_9").OnDataWrite(func(context.Context, app.DataMutator, app.Changes) error { return nil })
	err = a.Run(context.Background()) // returns before it listens
	if err == nil {
		t.Fatal("Run returned nil with bad registrations")
	}
	for _, want := range []string{"hook registrations", `OnDataWrite("typo")`, `OnDataWrite("attachment")`, `Task("Task_9")`, "app_test.go:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q:\n%v", want, err)
		}
	}
	if err := a.CheckRegistrations(); err == nil {
		t.Error("CheckRegistrations returned nil")
	}

	ok, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}
	ok.OnDataWrite("model", noop)
	ok.Task("Task_1").OnDataWrite(func(context.Context, app.DataMutator, app.Changes) error { return nil })
	if err := ok.CheckRegistrations(); err != nil {
		t.Errorf("CheckRegistrations = %v", err)
	}
}

// A registration after Run started is ignored with a warning. Run with -race: registering while requests are served
// must not race with the readers.
func TestRegistrationAfterRunIsIgnored(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	t.Setenv("Kestrel__EndPoints__Http__Url", "http://"+addr)

	var logs syncBuffer
	a, err := app.New(app.WithLogger(slog.New(slog.NewTextHandler(&logs, nil))), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	for range 50 {
		if resp, err := http.Get("http://" + addr + "/health"); err == nil {
			resp.Body.Close()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				w := httptest.NewRecorder()
				a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
			}
		}()
	}
	a.OnDataWrite("model", noop)
	a.OnInstantiate(func(context.Context, *app.Instantiation) error { return nil })
	a.Validate("model", func(context.Context, *app.DataValidation) ([]validation.Issue, error) { return nil, nil })
	late := a.Task("Task_1")
	late.OnDataWrite(func(context.Context, app.DataMutator, app.Changes) error { return nil })
	late.Validate(func(context.Context, app.DataAccessor) ([]validation.Issue, error) { return nil, nil })
	wg.Wait()
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(logs.String(), "hook registration ignored"); n != 5 {
		t.Errorf("%d warnings, want 5:\n%s", n, logs.String())
	}
	if err := a.CheckRegistrations(); err != nil {
		t.Errorf("ignored registrations must not be checked: %v", err)
	}
}

type syncBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}
func (s *syncBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

func TestRunFailsWhenPortTaken(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	t.Setenv("Kestrel__EndPoints__Http__Url", "http://"+ln.Addr().String())
	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Run(context.Background()); err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want a listen error", err)
	}
}

// New wires the platform clients from the configuration: the page of a logged-in user shows the profile and party the
// Profile, Register and Access Management answered, and the org of the Altinn CDN list. The user's token is the one
// each platform call carries, and the profile is cached.
func TestNewWiresPlatformClients(t *testing.T) {
	idp := authtest.New(t)
	var profileCalls int
	var tokens []string
	const party = `{"partyId":7,"partyTypeName":1,"ssn":"01019050188","name":"Kari Nordmann","isDeleted":false,"onlyHierarchyElementWithNoAccess":false}`
	mux := http.NewServeMux()
	mux.HandleFunc("GET /profile/api/v1/users/42", func(w http.ResponseWriter, r *http.Request) {
		profileCalls++
		tokens = append(tokens, r.Header.Get("Authorization"))
		if r.Header.Get("Ocp-Apim-Subscription-Key") != "key" {
			t.Errorf("subscription key = %q", r.Header.Get("Ocp-Apim-Subscription-Key"))
		}
		_, _ = w.Write([]byte(`{"userId":42,"userName":"kari","partyId":7,"party":` + party + `,"userType":1,"profileSettingPreference":{"language":"nb","doNotPromptForParty":true}}`))
	})
	mux.HandleFunc("GET /accessmanagement/api/v1/enduser/authorizedparties", func(w http.ResponseWriter, r *http.Request) {
		tokens = append(tokens, r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`{"data":[{"partyId":7,"name":"Kari Nordmann","personId":"01019050188","type":"Person","isDeleted":false}]}`))
	})
	mux.HandleFunc("GET /cdn/orgs.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"orgs":{"ttd":{"name":{"nb":"A","nn":"B","en":"C"},"logo":"https://x/ttd.png","environments":[]}}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	for k, v := range map[string]string{
		"AppSettings__OpenIdWellKnownEndpoint":              idp.WellKnown(),
		"PlatformSettings__ApiProfileEndpoint":              srv.URL + "/profile/api/v1/",
		"PlatformSettings__ApiRegisterEndpoint":             srv.URL + "/register/api/v1/",
		"PlatformSettings__ApiAccessManagementEndpoint":     srv.URL + "/accessmanagement/api/v1/",
		"PlatformSettings__SubscriptionKey":                 "key",
		"AccessTokenSettings__AccessTokenSigningKeysFolder": "/nonexistent/",
		"APP_ORG_LIST_URL":                                  srv.URL + "/cdn/orgs.json",
	} {
		t.Setenv(k, v)
	}
	a, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
	if err != nil {
		t.Fatal(err)
	}

	tok := idp.Token(t, authtest.UserClaims(time.Now().Add(time.Hour), map[string]any{"urn:altinn:userid": "42", "urn:altinn:partyid": "7"}))

	var body string
	for range 2 {
		r := httptest.NewRequest("GET", "/ttd/testapp", nil)
		r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: tok})
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("status = %d\n%s", w.Code, w.Body)
		}
		body = w.Body.String()
	}
	for _, want := range []string{`"userProfile":{"userId":42,"userName":"kari","isReserved":false,"partyId":7,"party":{"partyId":7,`, `"selectedParty":{"partyId":7,`,
		`"name":"Kari Nordmann"`, `"orgName":{"nb":"A","nn":"B","en":"C"},"orgLogoUrl":"https://x/ttd.png"`} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	if profileCalls != 1 {
		t.Errorf("profile calls = %d, want 1 (cached)", profileCalls)
	}
	for _, got := range tokens {
		if got != "Bearer "+tok {
			t.Errorf("platform call authorization = %.30q, want the user's token", got)
		}
	}
}

func TestNewFailsOnBadAccessTokenSettings(t *testing.T) {
	t.Setenv("AccessTokenSettings__TokenLifetimeInSeconds", "soon")
	if _, err := app.New(quiet(), app.WithFiles(os.DirFS("../internal/testdata"), "App")); err == nil {
		t.Fatal("expected a configuration error")
	}
}

// TestNewWarnsWithoutAuthorizer (review PA-2): an app with the workflow engine but no PDP says at startup that the
// process routes are disabled; with a PDP it does not.
func TestNewWarnsWithoutAuthorizer(t *testing.T) {
	t.Setenv("PlatformSettings__ApiWorkflowEngineEndpoint", "http://workflow-engine.test/api/v1/")
	const warning = "PlatformSettings__ApiAuthorizationEndpoint"
	for _, pdp := range []string{"", "http://platform.test/authorization/api/v1/"} {
		t.Setenv("PlatformSettings__ApiAuthorizationEndpoint", pdp)
		var logs strings.Builder
		if _, err := app.New(app.WithLogger(slog.New(slog.NewTextHandler(&logs, nil))), app.WithFiles(os.DirFS("../internal/testdata"), "App")); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(logs.String(), warning); got != (pdp == "") {
			t.Errorf("PDP %q: warning logged = %v\n%s", pdp, got, logs.String())
		}
	}
}
