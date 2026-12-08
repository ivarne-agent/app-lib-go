package api_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/config"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/storage/storagetest"
)

// m1Env is the app under test with fakes for every platform client and a fake identity provider.
type m1Env struct {
	t       *testing.T
	handler http.Handler
	key     *rsa.PrivateKey
	store   *storagetest.Fake
	reg     *register.Fake
	prof    *profile.Fake
	parties *accessmanagement.Fake
	hooks   *recordingHooks
	owner   *register.Party
}

type m1Opts struct {
	noStorage, noRegister, noProfile, noParties bool
	hooks                                       api.DataHooks
	environ                                     []string
	// metadata changes the application metadata of the fixture before the app is loaded.
	metadata func(map[string]any)
}

// metadataOverlay serves the fixture app with a changed applicationmetadata.json.
type metadataOverlay struct {
	fs.FS
	data []byte
}

const metadataPath = "App/config/applicationmetadata.json"

func (o metadataOverlay) Open(name string) (fs.File, error) {
	if name == metadataPath {
		return fstest.MapFS{name: {Data: o.data}}.Open(name)
	}
	return o.FS.Open(name)
}

func fixtureFS(t *testing.T, patch func(map[string]any)) fs.FS {
	t.Helper()
	base := os.DirFS("testdata/m1")
	if patch == nil {
		return base
	}
	raw, err := fs.ReadFile(base, metadataPath)
	if err != nil {
		t.Fatal(err)
	}
	var meta map[string]any
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatal(err)
	}
	patch(meta)
	raw, _ = json.Marshal(meta)
	return metadataOverlay{FS: base, data: raw}
}

// recordingHooks records the work it is given and runs optional functions on it.
type recordingHooks struct {
	instantiated, written []api.DataWork
	onInstantiated        func(api.DataWork) error
	onWritten             func(api.DataWork) error
	// outcome is returned by both methods; set it from onInstantiated/onWritten or the test body.
	outcome api.DataOutcome
}

func (h *recordingHooks) Instantiated(_ context.Context, w api.DataWork) (api.DataOutcome, error) {
	h.instantiated = append(h.instantiated, w)
	if h.onInstantiated != nil {
		if err := h.onInstantiated(w); err != nil {
			return api.DataOutcome{}, err
		}
	}
	return h.outcome, nil
}

func (h *recordingHooks) DataWritten(_ context.Context, w api.DataWork) (api.DataOutcome, error) {
	h.written = append(h.written, w)
	if h.onWritten != nil {
		if err := h.onWritten(w); err != nil {
			return api.DataOutcome{}, err
		}
	}
	return h.outcome, nil
}

func sp(s string) *string { return &s }

func newM1Env(t *testing.T, o m1Opts) *m1Env {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	e := &m1Env{t: t, key: key, store: storagetest.New(), hooks: &recordingHooks{}}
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

	cfg, err := config.FromEnv(append([]string{
		"ASPNETCORE_ENVIRONMENT=Development",
		"AppSettings__OpenIdWellKnownEndpoint=" + idp.URL + "/openid/",
		"PlatformSettings__ApiAuthenticationEndpoint=http://platform.test/authentication/api/v1/",
		"GeneralSettings__HostName=local.altinn.cloud",
	}, o.environ...))
	if err != nil {
		t.Fatal(err)
	}
	files, err := appfiles.Load(fixtureFS(t, o.metadata), "App")
	if err != nil {
		t.Fatal(err)
	}

	// The test user of the capture: Gunnar Skjema, user 30001, party 530001.
	e.owner = &register.Party{PartyID: 530001, PartyUUID: sp("00000000-0000-0000-0000-000000530001"), PartyTypeName: register.PartyTypePerson,
		SSN: sp("01019050188"), Name: "Gunnar Skjema", ChildParties: []register.Party{}}
	e.reg = register.NewFake(e.owner)
	e.prof = profile.NewFake(&profile.UserProfile{UserID: 30001, PartyID: 530001, Party: e.owner,
		ProfileSettingPreference: &profile.ProfileSettingPreference{Language: sp("nb")}})
	e.parties = accessmanagement.NewFake(*e.owner)

	var hooks api.DataHooks = e.hooks
	if o.hooks != nil {
		hooks = o.hooks
	}
	d := api.Deps{Config: cfg, Files: files, Validator: auth.NewValidator(cfg.OpenIDWellKnownEndpoint),
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Hooks: hooks}
	if !o.noStorage {
		d.Storage = e.store
	}
	if !o.noRegister {
		d.Register = e.reg
	}
	if !o.noProfile {
		d.Profile = e.prof
	}
	if !o.noParties {
		d.Parties = e.parties
	}
	h, err := api.New(d)
	if err != nil {
		t.Fatal(err)
	}
	e.handler = h
	return e
}

func (e *m1Env) token() string {
	e.t.Helper()
	c := map[string]any{"urn:altinn:userid": "30001", "urn:altinn:partyid": "530001", "urn:altinn:authlevel": "3",
		"urn:altinn:username": "gunnar", "exp": time.Now().Add(time.Hour).Unix()}
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: e.key}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", "k1"))
	if err != nil {
		e.t.Fatal(err)
	}
	tok, err := jwt.Signed(s).Claims(c).Serialize()
	if err != nil {
		e.t.Fatal(err)
	}
	return tok
}

// call describes one request. By default it is a browser: the runtime cookie and the XSRF pair of the index page.
type call struct {
	method, path string
	body         string
	bearer       bool // authenticate with a bearer header instead of the cookie
	anonymous    bool
	noXSRF       bool
	cookies      []*http.Cookie
}

const base = "/ttd/go-form-app"

func (e *m1Env) do(c call) *httptest.ResponseRecorder {
	e.t.Helper()
	method := c.method
	if method == "" {
		method = http.MethodGet
	}
	var body io.Reader
	if c.body != "" {
		body = strings.NewReader(c.body)
	}
	r := httptest.NewRequest(method, base+c.path, body)
	r.Host = "local.altinn.cloud:8000"
	if c.body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	switch {
	case c.anonymous:
	case c.bearer:
		r.Header.Set("Authorization", "Bearer "+e.token())
	default:
		r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: e.token()})
		if !c.noXSRF && method != http.MethodGet {
			cookies, header := e.xsrf()
			for _, ck := range cookies {
				r.AddCookie(ck)
			}
			r.Header.Set("X-XSRF-TOKEN", header)
		}
	}
	for _, ck := range c.cookies {
		r.AddCookie(ck)
	}
	w := httptest.NewRecorder()
	e.handler.ServeHTTP(w, r)
	noUpstreamText(e.t, method+" "+base+c.path, w)
	return w
}

// upstreamMarker is in the text of every error the fake platform clients return in the leak tests. No response may
// contain it: what a platform service said belongs in the log, not in the answer to the browser.
const upstreamMarker = "UPSTREAM-TEXT-MUST-NOT-LEAK"

// upstreamStatus is a platform answer with a status and a body that carries the marker.
func upstreamStatus(status int) error {
	return &httpx.Error{Method: "GET", URL: "http://internal-" + upstreamMarker + "/x", Status: status, BodyExcerpt: upstreamMarker}
}

// upstreamDown is a connection failure whose text carries the marker.
func upstreamDown() error {
	return &httpx.TransportError{Method: "GET", URL: "http://internal/x", Err: errors.New("dial " + upstreamMarker)}
}

// noUpstreamText fails the test when a response, any status, contains the marker. m1Env.do calls it for every request,
// so a handler test that makes a fake fail with upstreamStatus or upstreamDown also checks the answer.
func noUpstreamText(t *testing.T, what string, w *httptest.ResponseRecorder) {
	t.Helper()
	all := w.Body.String()
	for k, v := range w.Header() {
		all += k + ": " + strings.Join(v, ",") + "\n"
	}
	if strings.Contains(all, upstreamMarker) {
		t.Errorf("%s: the response contains upstream text:\n%s", what, all)
	}
}

// xsrf loads the index page as the browser does and returns the cookies it set and the header value.
func (e *m1Env) xsrf() ([]*http.Cookie, string) {
	e.t.Helper()
	r := httptest.NewRequest(http.MethodGet, base+"/", nil)
	r.Host = "local.altinn.cloud:8000"
	r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: e.token()})
	w := httptest.NewRecorder()
	e.handler.ServeHTTP(w, r)
	var cookies []*http.Cookie
	header := ""
	for _, ck := range w.Result().Cookies() {
		if ck.Name == "AS-XSRF-TOKEN" || ck.Name == "XSRF-TOKEN" {
			cookies = append(cookies, ck)
		}
		if ck.Name == "XSRF-TOKEN" {
			header = ck.Value
		}
	}
	if header == "" {
		e.t.Fatalf("the index page set no XSRF cookies: %d %s", w.Code, w.Body.String())
	}
	return cookies, header
}

// instantiate creates an instance through the API and returns its id parts and the response.
func (e *m1Env) instantiate() (guid string, resp map[string]any) {
	e.t.Helper()
	w := e.do(call{method: "POST", path: "/instances?instanceOwnerPartyId=530001&language=nb"})
	if w.Code != http.StatusCreated {
		e.t.Fatalf("instantiate: %d %s", w.Code, w.Body.String())
	}
	resp = decode(e.t, w.Body.Bytes())
	return strings.TrimPrefix(resp["id"].(string), "530001/"), resp
}

func decode(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("not a JSON object: %v\n%s", err, b)
	}
	return m
}

func dataElementID(t *testing.T, inst map[string]any) string {
	t.Helper()
	d, _ := inst["data"].([]any)
	if len(d) == 0 {
		t.Fatalf("instance has no data elements: %v", inst)
	}
	return d[0].(map[string]any)["id"].(string)
}

// stored returns the content and content type Storage holds for an element.
func (e *m1Env) stored(guid, id string) (string, string) {
	e.t.Helper()
	c, err := e.store.GetData(context.Background(), "530001/"+guid, id)
	if err != nil {
		e.t.Fatal(err)
	}
	return string(c.Bytes), c.ContentType
}

// seed replaces the stored content of an element.
func (e *m1Env) seed(guid, id, content string) {
	e.t.Helper()
	if _, err := e.store.ReplaceData(context.Background(), "530001/"+guid, id, "application/json", []byte(content), storage.DataOptions{}); err != nil {
		e.t.Fatal(err)
	}
}

var (
	guidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	timeRe = regexp.MustCompile(`^\d{4}-\d\d-\d\dT[\d:.]+Z$`)
)

// instanceSpecific are properties whose value differs between runs or between the .NET app and the fakes.
var instanceSpecific = map[string]bool{"blobStoragePath": true, "blobVersionId": true, "createdBy": true, "lastChangedBy": true,
	"apps": true, "readStatus": true, "size": true, "isRead": true}

// normalize replaces instance-specific values so that a captured .NET body and ours compare equal.
func normalize(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			if k == "platform" { // the fake Storage gives no platform links for data elements
				continue
			}
			if instanceSpecific[k] {
				out[k] = "<" + k + ">"
				continue
			}
			out[k] = normalize(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i := range x {
			out[i] = normalize(x[i])
		}
		return out
	case string:
		switch {
		case guidRe.MatchString(x):
			return "<guid>"
		case timeRe.MatchString(x):
			return "<time>"
		case strings.Contains(x, "/"+"530001"+"/<") || guidRe.MatchString(strings.TrimPrefix(x, "530001/")):
			return "<id>"
		}
		return x
	}
	return v
}

// capture loads a captured body, renaming the .NET app to the Go app (only the app id differs).
func capture(t *testing.T, name string) any {
	t.Helper()
	b, err := os.ReadFile("testdata/m1/captured/" + name)
	if err != nil {
		t.Fatal(err)
	}
	b = bytes.ReplaceAll(b, []byte("dotnet-form-app"), []byte("go-form-app"))
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// sameJSON compares two JSON values after normalisation and prints a readable diff on failure.
func sameJSON(t *testing.T, what string, got, want any) {
	t.Helper()
	g, _ := json.MarshalIndent(normalize(got), "", " ")
	w, _ := json.MarshalIndent(normalize(want), "", " ")
	if !bytes.Equal(g, w) {
		t.Errorf("%s differs from the capture.\n--- diff (got -> want)\n%s", what, lineDiff(string(g), string(w)))
	}
}

func problemOf(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Fatalf("content type %q, want problem+json: %s", ct, w.Body.String())
	}
	return decode(t, w.Body.Bytes())
}

func storageOpts() storage.DataOptions { return storage.DataOptions{} }

// lineDiff lists the lines that are in only one of the two texts (the texts are indented JSON with sorted keys).
func lineDiff(a, b string) string {
	count := func(s string) map[string]int {
		m := map[string]int{}
		for _, l := range strings.Split(s, "\n") {
			m[l]++
		}
		return m
	}
	ca, cb := count(a), count(b)
	var out []string
	for _, l := range strings.Split(a, "\n") {
		if ca[l] > cb[l] {
			out = append(out, "- got:  "+strings.TrimSpace(l))
			ca[l]--
		}
	}
	for _, l := range strings.Split(b, "\n") {
		if cb[l] > ca[l] {
			out = append(out, "+ want: "+strings.TrimSpace(l))
			cb[l]--
		}
	}
	return strings.Join(out, "\n")
}
