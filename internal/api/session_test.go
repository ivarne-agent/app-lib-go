package api_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

type fakeRefresher struct {
	token string
	err   error
	got   string
}

func (f *fakeRefresher) Refresh(_ context.Context, token string) (string, error) {
	f.got = token
	return f.token, f.err
}

func TestStubsAnswer501Problem(t *testing.T) {
	e := newEnv(t, envOpts{})
	tests := []struct{ method, path string }{
		{"GET", "/ttd/testapp/instances/50002/0a1b2c3d-0000-0000-0000-000000000000/enriched"},
		{"POST", "/ttd/testapp/instances?instanceOwnerPartyId=50002&language=nb"},
		{"POST", "/ttd/testapp/instances/create?language=nb"},
		{"GET", "/ttd/testapp/instances/50002/active"},
		{"GET", "/ttd/testapp/instances/50002/0a1b2c3d-0000-0000-0000-000000000000/bootstrap-form/form"},
		{"GET", "/ttd/testapp/instances/50002/0a1b2c3d-0000-0000-0000-000000000000/data/1d2c3b4a-0000-0000-0000-000000000000"},
		{"PATCH", "/ttd/testapp/instances/50002/0a1b2c3d-0000-0000-0000-000000000000/data"},
		{"GET", "/ttd/testapp/instances/50002/0a1b2c3d-0000-0000-0000-000000000000/validate"},
		{"PUT", "/ttd/testapp/instances/50002/0a1b2c3d-0000-0000-0000-000000000000/process/next"},
		{"POST", "/ttd/testapp/instances/50002/0a1b2c3d-0000-0000-0000-000000000000/process/resume"},
		{"GET", "/ttd/testapp/api/v1/parties?allowedtoinstantiatefilter=true"},
		{"PUT", "/ttd/testapp/api/v1/parties/50002"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			// Bearer: no CSRF check, so the unsafe methods reach the stub.
			w := e.do(request{method: tt.method, path: tt.path, headers: map[string]string{"Authorization": "Bearer " + e.token(nil)}})
			if w.Code != http.StatusNotImplemented {
				t.Fatalf("status = %d, want 501\n%s", w.Code, w.Body)
			}
			if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
				t.Fatalf("content-type = %q", ct)
			}
			var p map[string]any
			if err := jsonUnmarshal(w.Body.Bytes(), &p); err != nil {
				t.Fatal(err)
			}
			if p["status"] != float64(501) || p["title"] != "Not Implemented" || p["milestone"] != "M1" ||
				!strings.Contains(p["detail"].(string), "M1") || p["type"] == "" {
				t.Fatalf("problem = %v", p)
			}
		})
	}
}

func TestStubsRequireAuthentication(t *testing.T) {
	e := newEnv(t, envOpts{})
	w := e.do(request{method: "GET", path: "/ttd/testapp/api/v1/parties"})
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous: status = %d, want 401", w.Code)
	}
	w = e.do(request{method: "GET", path: "/ttd/testapp/api/v1/parties", headers: map[string]string{"Authorization": "Bearer abc.def.ghi"}})
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("garbage token: status = %d, want 401", w.Code)
	}
}

func TestKeepAlive(t *testing.T) {
	tests := []struct {
		name       string
		anonymous  bool
		refresher  *fakeRefresher
		wantStatus int
		wantCookie string
	}{
		{"refreshes the cookie", false, &fakeRefresher{token: "new.jwt.token"}, 200, "new.jwt.token"},
		{"platform failure", false, &fakeRefresher{err: errors.New("boom")}, 400, ""},
		{"empty token", false, &fakeRefresher{token: ""}, 400, ""},
		{"anonymous", true, &fakeRefresher{token: "x"}, 401, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t, envOpts{refresher: tt.refresher})
			rq := request{path: "/ttd/testapp/api/authentication/keepAlive"}
			var tok string
			if !tt.anonymous {
				tok = e.token(nil)
				rq.cookies = []*http.Cookie{{Name: "AltinnStudioRuntime", Value: tok}}
			}
			w := e.do(rq)
			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			var set *http.Cookie
			for _, c := range w.Result().Cookies() {
				if c.Name == "AltinnStudioRuntime" {
					set = c
				}
			}
			if (set != nil) != (tt.wantCookie != "") {
				t.Fatalf("cookie set = %v, want %q", set, tt.wantCookie)
			}
			if set != nil {
				if set.Value != tt.wantCookie || !set.HttpOnly || !set.Secure || set.Domain != "local.altinn.cloud" || set.SameSite != http.SameSiteLaxMode {
					t.Fatalf("cookie = %+v", set)
				}
				if tt.refresher.got != tok {
					t.Fatalf("refresher got a different token than the caller's")
				}
			}
		})
	}
}

func TestInvalidateCookie(t *testing.T) {
	e := newEnv(t, envOpts{})
	tok := e.token(nil)
	// No XSRF header: this endpoint is exempt, as in .NET.
	w := e.do(request{method: http.MethodPut, path: "/ttd/testapp/api/authentication/invalidatecookie",
		cookies: []*http.Cookie{{Name: "AltinnStudioRuntime", Value: tok}}})
	if w.Code != 200 {
		t.Fatalf("status = %d", w.Code)
	}
	var deleted bool
	for _, c := range w.Result().Cookies() {
		if c.Name == "AltinnStudioRuntime" && c.MaxAge < 0 && c.Domain == "local.altinn.cloud" {
			deleted = true
		}
	}
	if !deleted {
		t.Fatalf("runtime cookie not expired: %v", w.Result().Cookies())
	}
	if w := e.do(request{method: http.MethodPut, path: "/ttd/testapp/api/authentication/invalidatecookie"}); w.Code != 401 {
		t.Fatalf("anonymous status = %d, want 401", w.Code)
	}
}

func TestCSRF(t *testing.T) {
	e := newEnv(t, envOpts{})
	tok := e.token(nil)
	runtime := &http.Cookie{Name: "AltinnStudioRuntime", Value: tok}

	// The browser's first step: load the index page, get the cookie pair.
	idx := e.do(request{path: "/ttd/testapp", cookies: []*http.Cookie{runtime}})
	var asToken, xsrf *http.Cookie
	for _, c := range idx.Result().Cookies() {
		switch c.Name {
		case "AS-XSRF-TOKEN":
			asToken = c
		case "XSRF-TOKEN":
			xsrf = c
		}
	}
	if asToken == nil || xsrf == nil {
		t.Fatal("index page did not issue the cookie pair")
	}

	post := func(cookies []*http.Cookie, hdr map[string]string) int {
		return e.do(request{method: http.MethodPost, path: "/ttd/testapp/instances/create", cookies: cookies, headers: hdr}).Code
	}
	pair := []*http.Cookie{runtime, asToken}

	if got := post(pair, map[string]string{"X-XSRF-TOKEN": xsrf.Value}); got != http.StatusNotImplemented {
		t.Errorf("valid token: status = %d, want 501 (past the check)", got)
	}
	if got := post(pair, nil); got != http.StatusBadRequest {
		t.Errorf("no header: status = %d, want 400", got)
	}
	if got := post(pair, map[string]string{"X-XSRF-TOKEN": "forged"}); got != http.StatusBadRequest {
		t.Errorf("forged header: status = %d, want 400", got)
	}
	if got := post([]*http.Cookie{runtime}, map[string]string{"X-XSRF-TOKEN": xsrf.Value}); got != http.StatusBadRequest {
		t.Errorf("header without cookie token: status = %d, want 400", got)
	}

	// A token issued to one user does not work for another.
	other := e.token(map[string]any{"urn:altinn:userid": "99"})
	if got := post([]*http.Cookie{{Name: "AltinnStudioRuntime", Value: other}, asToken}, map[string]string{"X-XSRF-TOKEN": xsrf.Value}); got != http.StatusBadRequest {
		t.Errorf("another user's token: status = %d, want 400", got)
	}

	// Bearer clients are exempt, and so are safe methods.
	if got := post(nil, map[string]string{"Authorization": "Bearer " + tok}); got != http.StatusNotImplemented {
		t.Errorf("bearer: status = %d, want 501", got)
	}
	if got := e.do(request{path: "/ttd/testapp/instances/50002/active", cookies: []*http.Cookie{runtime}}).Code; got != http.StatusNotImplemented {
		t.Errorf("GET with cookie: status = %d, want 501", got)
	}

	// The index page reuses the cookie token, so the request token stays stable across loads.
	again := e.do(request{path: "/ttd/testapp", cookies: []*http.Cookie{runtime, asToken}})
	for _, c := range again.Result().Cookies() {
		if c.Name == "AS-XSRF-TOKEN" {
			t.Errorf("cookie token was reissued although the browser had a valid one")
		}
		if c.Name == "XSRF-TOKEN" && c.Value != xsrf.Value {
			t.Errorf("request token changed for the same cookie token and user")
		}
	}
}

func TestCSRFCanBeDisabled(t *testing.T) {
	e := newEnv(t, envOpts{environ: []string{"AppSettings__DisableCsrfCheck=true"}})
	w := e.do(request{method: http.MethodPost, path: "/ttd/testapp/instances/create",
		cookies: []*http.Cookie{{Name: "AltinnStudioRuntime", Value: e.token(nil)}}})
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want 501", w.Code)
	}
}
