package app

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
	"altinn.studio/app-lib-go/internal/platform/storage/storagetest"
)

// withPlatform replaces the platform clients, so a test can run the real handler over fakes.
func withPlatform(f func(*platformClients)) Option { return func(o *options) { o.platform = f } }

const e2eBase = "/ttd/go-form-app"

// e2e is an app over the platform fakes with a signed-in user, driven through its HTTP handler.
type e2e struct {
	t     *testing.T
	a     *App
	key   *rsa.PrivateKey
	store *storagetest.Fake
}

func newE2E(t *testing.T) *e2e {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var idp *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openid/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"jwks_uri": idp.URL + "/openid/jwks"})
	})
	mux.HandleFunc("GET /openid/jwks", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	})
	idp = httptest.NewServer(mux)
	t.Cleanup(idp.Close)
	for k, v := range map[string]string{
		"ASPNETCORE_ENVIRONMENT":                      "Development",
		"AppSettings__OpenIdWellKnownEndpoint":        idp.URL + "/openid/",
		"PlatformSettings__ApiAuthenticationEndpoint": "http://platform.test/authentication/api/v1/",
		"GeneralSettings__HostName":                   "local.altinn.cloud",
	} {
		t.Setenv(k, v)
	}
	e := &e2e{t: t, key: key, store: storagetest.New()}
	s := func(v string) *string { return &v }
	owner := &register.Party{PartyID: 530001, PartyUUID: s("00000000-0000-0000-0000-000000530001"), PartyTypeName: register.PartyTypePerson,
		SSN: s("01019050188"), Name: "Gunnar Skjema", ChildParties: []register.Party{}}
	a, err := New(WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))), WithFiles(os.DirFS("../internal/api/testdata/m1"), "App"),
		withPlatform(func(pc *platformClients) {
			pc.storage = e.store
			pc.register = register.NewFake(owner)
			pc.profile = profile.NewFake(&profile.UserProfile{UserID: 30001, PartyID: 530001, Party: owner,
				ProfileSettingPreference: &profile.ProfileSettingPreference{Language: s("nb")}})
			pc.parties = accessmanagement.NewFake(*owner)
		}))
	if err != nil {
		t.Fatal(err)
	}
	e.a = a
	return e
}

func (e *e2e) token() string {
	sg, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: e.key}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", "k1"))
	if err != nil {
		e.t.Fatal(err)
	}
	tok, err := jwt.Signed(sg).Claims(map[string]any{"urn:altinn:userid": "30001", "urn:altinn:partyid": "530001", "urn:altinn:authlevel": "3",
		"urn:altinn:username": "gunnar", "exp": time.Now().Add(time.Hour).Unix()}).Serialize()
	if err != nil {
		e.t.Fatal(err)
	}
	return tok
}

func (e *e2e) do(method, path, body string) *httptest.ResponseRecorder {
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, e2eBase+path, rd)
	r.Host = "local.altinn.cloud:8000"
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: e.token()})
	if method != http.MethodGet {
		xr := httptest.NewRequest(http.MethodGet, e2eBase+"/", nil)
		xr.Host = "local.altinn.cloud:8000"
		xr.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: e.token()})
		xw := httptest.NewRecorder()
		e.a.Handler().ServeHTTP(xw, xr)
		for _, ck := range xw.Result().Cookies() {
			if ck.Name == "AS-XSRF-TOKEN" || ck.Name == "XSRF-TOKEN" {
				r.AddCookie(ck)
			}
			if ck.Name == "XSRF-TOKEN" {
				r.Header.Set("X-XSRF-TOKEN", ck.Value)
			}
		}
	}
	w := httptest.NewRecorder()
	e.a.Handler().ServeHTTP(w, r)
	return w
}

// instantiate creates an instance and returns its id and the id of its form data element.
func (e *e2e) instantiate() (instanceID, elementID string) {
	e.t.Helper()
	w := e.do("POST", "/instances?instanceOwnerPartyId=530001&language=nb", "")
	if w.Code != http.StatusCreated {
		e.t.Fatalf("POST instances: %d %s", w.Code, w.Body)
	}
	var resp struct {
		ID   string
		Data []struct{ ID string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || len(resp.Data) == 0 {
		e.t.Fatalf("response %s: %v", w.Body, err)
	}
	return resp.ID, resp.Data[0].ID
}

func (e *e2e) patch(instanceID, elementID, field, value string) *httptest.ResponseRecorder {
	body := `{"patches":[{"dataElementId":"` + elementID + `","patch":[{"op":"replace","path":"/` + field + `","value":` + value + `}]}],"ignoredValidators":[]}`
	return e.do("PATCH", "/instances/"+instanceID+"/data?language=nb", body)
}

func (e *e2e) stored(instanceID, elementID string) string {
	e.t.Helper()
	c, err := e.store.GetData(context.Background(), instanceID, elementID)
	if err != nil {
		e.t.Fatal(err)
	}
	return string(c.Bytes)
}

func TestInstantiateHookRunsOnPostInstances(t *testing.T) {
	e := newE2E(t)
	var ran int
	e.a.OnInstantiate(func(ctx context.Context, in *Instantiation) error {
		ran++
		return in.Created[0].Data.Set("alder", 77)
	})
	if err := e.a.CheckRegistrations(); err != nil {
		t.Fatal(err)
	}
	id, el := e.instantiate()
	if ran != 1 || !strings.Contains(e.stored(id, el), `"alder":77`) {
		t.Errorf("hook ran %d times; stored %s", ran, e.stored(id, el))
	}
}

func TestDataTypeHookThenTaskHookRunOnPatchAndTheirWritesAreSaved(t *testing.T) {
	e := newE2E(t)
	var order []string
	e.a.OnDataWrite("skjema", func(ctx context.Context, w *DataWrite) error {
		order = append(order, "data")
		return w.Data.Set("etternavn", "FRAHOOK")
	})
	e.a.Task("Task_1").OnDataWrite(func(ctx context.Context, d DataMutator, c Changes) error {
		order = append(order, "task")
		doc, err := d.FormDataOfType(ctx, "skjema")
		if err != nil {
			return err
		}
		return doc.Set("navn", "sett av oppgaven: "+doc.Get("etternavn").Text())
	})
	if err := e.a.CheckRegistrations(); err != nil {
		t.Fatal(err)
	}
	id, el := e.instantiate()
	if w := e.patch(id, el, "alder", "5"); w.Code != http.StatusOK {
		t.Fatalf("PATCH %d %s", w.Code, w.Body)
	}
	if strings.Join(order, ",") != "data,task" {
		t.Errorf("order %v", order)
	}
	got := e.stored(id, el)
	for _, want := range []string{`"etternavn":"FRAHOOK"`, `"navn":"sett av oppgaven: FRAHOOK"`, `"alder":5`} {
		if !strings.Contains(got, want) {
			t.Errorf("stored data lacks %s: %s", want, got)
		}
	}
}

func TestHookErrorAbortsPatchWithoutSaving(t *testing.T) {
	e := newE2E(t)
	e.a.OnDataWrite("skjema", func(ctx context.Context, w *DataWrite) error { return errors.New("boom") })
	id, el := e.instantiate()
	before := e.stored(id, el)
	if w := e.patch(id, el, "alder", "5"); w.Code < 500 {
		t.Errorf("PATCH %d %s, want a server error", w.Code, w.Body)
	}
	if after := e.stored(id, el); after != before {
		t.Errorf("stored data changed:\n%s\n%s", before, after)
	}
}

func TestRunReportsBadRegistrationBeforeListening(t *testing.T) {
	e := newE2E(t)
	e.a.OnDataWrite("skjemaa", func(context.Context, *DataWrite) error { return nil })
	e.a.Task("Task_9")
	e.a.addr = "256.0.0.1:bad" // listening would fail with another message
	err := e.a.Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "hook registrations") || !strings.Contains(err.Error(), `OnDataWrite("skjemaa")`) ||
		!strings.Contains(err.Error(), `Task("Task_9")`) || strings.Contains(err.Error(), "listening") {
		t.Errorf("Run: %v", err)
	}
}
