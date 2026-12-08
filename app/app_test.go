package app_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"altinn.studio/app-lib-go/app"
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
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var profileCalls int
	var tokens []string
	const party = `{"partyId":7,"partyTypeName":1,"ssn":"01019050188","name":"Kari Nordmann","isDeleted":false,"onlyHierarchyElementWithNoAccess":false}`
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openid/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"jwks_uri":"http://` + r.Host + `/openid/jwks"}`))
	})
	mux.HandleFunc("GET /openid/jwks", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k", Algorithm: "RS256", Use: "sig"}}})
	})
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
		"AppSettings__OpenIdWellKnownEndpoint":              srv.URL + "/openid/",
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

	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", "k"))
	if err != nil {
		t.Fatal(err)
	}
	tok, err := jwt.Signed(signer).Claims(map[string]any{
		"urn:altinn:userid": "42", "urn:altinn:partyid": "7", "urn:altinn:authlevel": "3", "exp": time.Now().Add(time.Hour).Unix(),
	}).Serialize()
	if err != nil {
		t.Fatal(err)
	}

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
