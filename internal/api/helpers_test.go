package api_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/config"
)

// env is a running app under test with a fake identity provider.
type env struct {
	t       *testing.T
	handler http.Handler
	key     *rsa.PrivateKey
	idp     *httptest.Server
}

type envOpts struct {
	environ   []string
	fsys      fs.FS
	frontend  fs.FS
	refresher api.TokenRefresher
}

// newEnv builds the handler over the fixture app (or opts.fsys) with the fake IdP configured as OIDC issuer.
func newEnv(t *testing.T, o envOpts) *env {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, key: key}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openid/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"jwks_uri": e.idp.URL + "/openid/jwks"})
	})
	mux.HandleFunc("GET /openid/jwks", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	})
	e.idp = httptest.NewServer(mux)
	t.Cleanup(e.idp.Close)

	environ := append([]string{
		"ASPNETCORE_ENVIRONMENT=Development",
		"AppSettings__OpenIdWellKnownEndpoint=" + e.idp.URL + "/openid/",
		"PlatformSettings__ApiAuthenticationEndpoint=http://platform.test/authentication/api/v1/",
		"GeneralSettings__HostName=local.altinn.cloud",
	}, o.environ...)
	cfg, err := config.FromEnv(environ)
	if err != nil {
		t.Fatal(err)
	}

	fsys, root := o.fsys, "."
	if fsys == nil {
		fsys, root = os.DirFS("../testdata"), "App"
	}
	files, err := appfiles.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	h, err := api.New(api.Deps{
		Config:    cfg,
		Files:     files,
		Validator: auth.NewValidator(cfg.OpenIDWellKnownEndpoint),
		Log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		Frontend:  o.frontend,
		Refresher: o.refresher,
	})
	if err != nil {
		t.Fatal(err)
	}
	e.handler = h
	return e
}

// token issues a user token the validator accepts.
func (e *env) token(claims map[string]any) string {
	e.t.Helper()
	c := map[string]any{
		"urn:altinn:userid":    "1337",
		"urn:altinn:partyid":   "50002",
		"urn:altinn:authlevel": "3",
		"urn:altinn:username":  "ola",
		"exp":                  time.Now().Add(time.Hour).Unix(),
	}
	for k, v := range claims {
		c[k] = v
	}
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

type request struct {
	method, path string
	cookies      []*http.Cookie
	headers      map[string]string
}

func (e *env) do(rq request) *httptest.ResponseRecorder {
	e.t.Helper()
	if rq.method == "" {
		rq.method = http.MethodGet
	}
	r := httptest.NewRequest(rq.method, rq.path, nil)
	r.Host = "local.altinn.cloud:8000"
	for _, c := range rq.cookies {
		r.AddCookie(c)
	}
	for k, v := range rq.headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.handler.ServeHTTP(w, r)
	return w
}

func (e *env) get(path string) *httptest.ResponseRecorder { return e.do(request{path: path}) }

func (e *env) authedGet(path string) *httptest.ResponseRecorder {
	return e.do(request{path: path, cookies: []*http.Cookie{{Name: "AltinnStudioRuntime", Value: e.token(nil)}}})
}

var globalDataRe = regexp.MustCompile(`(?s)window\.altinnAppGlobalData = (\{.*?\});\n`)

// globalData extracts and decodes window.altinnAppGlobalData from the index page.
func globalData(t *testing.T, html string) map[string]any {
	t.Helper()
	m := globalDataRe.FindStringSubmatch(html)
	if m == nil {
		t.Fatalf("no altinnAppGlobalData in page:\n%s", html)
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(m[1]), &out); err != nil {
		t.Fatalf("global data is not valid JSON: %v\n%s", err, m[1])
	}
	return out
}

// mapApp is a minimal app directory for tests that need to vary a file.
func mapApp(extra map[string]string) fstest.MapFS {
	m := fstest.MapFS{
		"config/applicationmetadata.json": {Data: []byte(`{"id":"ttd/small","org":"ttd","title":{"nb":"S"},"dataTypes":[]}`)},
		"ui/form/Settings.json":           {Data: []byte(`{"pages":{"order":["a"]}}`)},
		"ui/form/layouts/a.json":          {Data: []byte(`{"data":{"layout":[]}}`)},
		"config/texts/resource.nb.json":   {Data: []byte(`{"language":"nb","resources":[{"id":"a","value":"A"}]}`)},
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

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }
