package app

import (
	"context"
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

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/auth/authtest"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/storage/storagetest"
)

// withPlatform replaces the platform clients, so a test can run the real handler over fakes.
func withPlatform(f func(*platformClients)) Option { return func(o *options) { o.platform = f } }

const e2eBase = "/ttd/go-form-app"

// e2e is an app over the platform fakes with a signed-in user, driven through its HTTP handler.
type e2e struct {
	t     *testing.T
	a     *App
	idp   *authtest.IDP
	store *storagetest.Fake
}

func newE2E(t *testing.T) *e2e {
	t.Helper()
	idp := authtest.New(t)
	for k, v := range map[string]string{
		"ASPNETCORE_ENVIRONMENT":                      "Development",
		"AppSettings__OpenIdWellKnownEndpoint":        idp.WellKnown(),
		"PlatformSettings__ApiAuthenticationEndpoint": "http://platform.test/authentication/api/v1/",
		"GeneralSettings__HostName":                   "local.altinn.cloud",
		"APP_STRICT_FORMDATA":                         "true", // the harness is strict, as scripts/run-example.sh is
	} {
		t.Setenv(k, v)
	}
	e := &e2e{t: t, idp: idp, store: storagetest.New()}
	// Storage refuses a call without the request's token, found as the real client finds it, and do checks the
	// token of every call a request made.
	e.store.RequireToken = true
	e.store.TokenFromContext = auth.TokenFromContext
	s := func(v string) *string { return &v }
	owner := &register.Party{PartyID: 530001, PartyUUID: s("00000000-0000-0000-0000-000000530001"), PartyTypeName: register.PartyTypePerson,
		SSN: s("01019050188"), Name: "Gunnar Skjema", ChildParties: []register.Party{}}
	a, err := New(WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))), WithFiles(os.DirFS("../internal/api/testdata/form-app"), "App"),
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
	return e.idp.Token(e.t, authtest.UserClaims(time.Now().Add(time.Hour), map[string]any{
		"urn:altinn:userid": "30001", "urn:altinn:partyid": "530001", "urn:altinn:username": "gunnar"}))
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
	tok := e.token()
	r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: tok})
	if method != http.MethodGet {
		xr := httptest.NewRequest(http.MethodGet, e2eBase+"/", nil)
		xr.Host = "local.altinn.cloud:8000"
		xr.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: tok})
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
	before := len(e.store.Record())
	e.a.Handler().ServeHTTP(w, r)
	for _, c := range e.store.Record()[before:] {
		if c.Token != tok {
			e.t.Errorf("%s %s: Storage call %s(%s) did not carry the token of the request", method, path, c.Op, c.InstanceID)
		}
	}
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
	c, err := e.store.GetData(storage.WithUserToken(context.Background(), e.token()), instanceID, elementID)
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

func TestHooksSeeStrictDocumentsAndAddFormDataGetsTheSchema(t *testing.T) {
	e := newE2E(t)
	var strictErr, addErr, newErr error
	var made *formdata.Document
	e.a.OnDataWrite("skjema", func(ctx context.Context, w *DataWrite) error {
		strictErr = w.Data.Get("navnn").Err() // misspelled: strict mode makes it an error
		return nil
	})
	e.a.Task("Task_1").OnDataWrite(func(ctx context.Context, d DataMutator, c Changes) error {
		if _, newErr = d.NewFormData("nope"); newErr == nil {
			t.Error("NewFormData of an unknown data type succeeded")
		}
		_, addErr = d.AddFormData("skjema", doc(t, `{"alder":"abc"}`))
		var err error
		if made, err = d.NewFormData("skjema"); err != nil {
			return err
		}
		if err := made.Set("alder", "7"); err != nil { // coerced by the schema
			return err
		}
		_, err = d.AddFormData("skjema", made)
		return err
	})
	if err := e.a.CheckRegistrations(); err != nil {
		t.Fatal(err)
	}
	id, el := e.instantiate()
	if w := e.patch(id, el, "navn", `"Ola"`); w.Code != http.StatusOK {
		t.Fatalf("PATCH %d %s", w.Code, w.Body)
	}
	if strictErr == nil {
		t.Error("a misspelled path was not an error in the strict harness")
	}
	if addErr == nil || !strings.Contains(addErr.Error(), `"skjema"`) || !strings.Contains(addErr.Error(), "alder") {
		t.Errorf("AddFormData of a document that does not fit: %v", addErr)
	}
	if made == nil || !strings.Contains(made.String(), `"alder":7`) || !strings.Contains(made.String(), `"navn":null`) {
		t.Errorf("NewFormData document = %v", made)
	}
}
