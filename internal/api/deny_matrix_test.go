package api_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/auth/authtest"
	"altinn.studio/app-lib-go/internal/authorization"
)

// Handler tests for design/m4.md 4.2 "Deny matrix", expressed with the fakes. The undeclared action row
// (process/next {"action":"foo"} -> 403 before the PDP) is TestProcessNextForbidden in process_test.go.

// newDenyEnv is a procEnv whose test user signs in at the given authentication level, with tokens from an IDP the
// test holds.
func newDenyEnv(t *testing.T, level int, o procOpts) *procEnv {
	t.Helper()
	idp := authtest.New(t)
	o.environ = append([]string{"AppSettings__OpenIdWellKnownEndpoint=" + idp.WellKnown()}, o.environ...)
	e := newProcEnv(t, o)
	e.userTok = idp.Token(t, authtest.UserClaims(time.Now().Add(time.Hour), map[string]any{
		"urn:altinn:userid": "30001", "urn:altinn:partyid": "530001", "urn:altinn:username": "gunnar",
		"urn:altinn:authlevel": strconv.Itoa(level)}))
	return e
}

func storageOps(e *procEnv) []string {
	var ops []string
	for _, c := range e.store.Record() {
		ops = append(ops, c.Op)
	}
	return ops
}

// TestDenyMatrixInstantiateLevel2StepUp: 30001 at level 2, instantiate -> 403 {"RequiredAuthenticationLevel":"3"}
// (O13), Storage not called; at level 3 -> 201. The PDP request is instantiate on the party.
func TestDenyMatrixInstantiateLevel2StepUp(t *testing.T) {
	for _, level := range []int{2, 3} {
		t.Run("level "+strconv.Itoa(level), func(t *testing.T) {
			e := newDenyEnv(t, level, procOpts{})
			e.authz.RequiredLevel["instantiate"] = 3
			w := e.do(http.MethodPost, "/instances?instanceOwnerPartyId=530001&language=nb", "")
			want := authorization.Request{Org: "ttd", App: "go-process-app", Action: "instantiate", PartyID: 530001}
			if len(e.authz.Requests) == 0 || e.authz.Requests[0] != want {
				t.Errorf("PDP requests %+v, want first %+v", e.authz.Requests, want)
			}
			created := slices.Contains(storageOps(e), "CreateInstance")
			if level == 2 {
				if w.Code != http.StatusForbidden || w.Body.String() != `{"RequiredAuthenticationLevel":"3"}` ||
					w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
					t.Errorf("%d %q %s", w.Code, w.Header().Get("Content-Type"), w.Body)
				}
				if created {
					t.Errorf("Storage was asked to create: %v", storageOps(e))
				}
				return
			}
			if w.Code != http.StatusCreated || !created {
				t.Errorf("%d %s, created %v", w.Code, w.Body, created)
			}
		})
	}
}

// TestDenyMatrixStorage403OnInstanceRead: another party's or org's instance, Storage refuses the read -> 403 on
// every instance route, and the PDP is not consulted.
func TestDenyMatrixStorage403OnInstanceRead(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, el := e.instantiate()
	asked, multi := len(e.authz.Requests), len(e.authz.Multi)
	e.store.Fail = func(op string) error {
		if op == "GetInstance" || op == "GetInstanceVersioned" {
			return storageErr(403)
		}
		return nil
	}
	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, "/instances/530001/" + guid + "/process", ""},
		{http.MethodGet, "/instances/530001/" + guid + "/enriched", ""},
		{http.MethodPatch, "/instances/530001/" + guid + "/data?language=nb", patchBody(el, `[{"op":"replace","path":"/navn","value":"Ola"}]`)},
		{http.MethodPut, "/instances/530001/" + guid + "/process/next?language=nb", ""},
	} {
		w := e.do(c.method, c.path, c.body)
		if p := problemOf(t, w); w.Code != http.StatusForbidden || p["status"] != float64(403) {
			t.Errorf("%s %s: %d %v", c.method, c.path, w.Code, p)
		}
	}
	if len(e.authz.Requests) != asked || len(e.authz.Multi) != multi {
		t.Errorf("the PDP was consulted after Storage refused the read")
	}
}

// Rows not yet written here (usage limit): instantiate plain deny / PDP down / no Authorizer, process/next level 2,
// enriched flags false and 500 on PDP down, org principal confirm on Task_2.
func TestDenyMatrixRemainingRows(t *testing.T) {
	t.Skip("not written yet: see the comment above")
}
