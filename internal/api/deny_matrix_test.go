package api_test

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/auth/authtest"
	"altinn.studio/app-lib-go/internal/authorization"
	"altinn.studio/app-lib-go/internal/workflow"
)

// Handler tests for design/m4.md 4.2 "Deny matrix", expressed with the fakes. The undeclared action row
// (process/next {"action":"foo"} -> 403 before the PDP) is TestProcessNextForbidden in process_test.go.

// newDenyEnv is a procEnv whose test user signs in at the given authentication level, with tokens from an IDP the
// test holds.
func newDenyEnv(t *testing.T, level int, o procOpts) *procEnv {
	t.Helper()
	e, _ := newDenyEnvIDP(t, level, o)
	return e
}

// newDenyEnvIDP is newDenyEnv that also returns the IDP, to sign tokens of other principals.
func newDenyEnvIDP(t *testing.T, level int, o procOpts) (*procEnv, *authtest.IDP) {
	t.Helper()
	idp := authtest.New(t)
	o.environ = append([]string{"AppSettings__OpenIdWellKnownEndpoint=" + idp.WellKnown()}, o.environ...)
	e := newProcEnv(t, o)
	e.userTok = idp.Token(t, authtest.UserClaims(time.Now().Add(time.Hour), map[string]any{
		"urn:altinn:userid": "30001", "urn:altinn:partyid": "530001", "urn:altinn:username": "gunnar",
		"urn:altinn:authlevel": strconv.Itoa(level)}))
	return e, idp
}

// orgTokenOf signs a level 3 token with the claims of a service owner or an organisation. Such principals use
// bearer tokens in these tests, because the XSRF pair is bound to the user.
func orgTokenOf(t *testing.T, idp *authtest.IDP, claims map[string]any) string {
	t.Helper()
	c := map[string]any{"urn:altinn:authlevel": "3"}
	maps.Copy(c, claims)
	return idp.Token(t, authtest.UserClaims(time.Now().Add(time.Hour), c))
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

// doBearer sends a request with the token as a bearer token (no cookie, no XSRF).
func (e *procEnv) doBearer(tok, method, path, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, procBase+path, rd)
	r.Host = "local.altinn.cloud:8000"
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	r.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	e.handler.ServeHTTP(w, r)
	return w
}

// pdpDown is what the PDP client returns when the PDP cannot be reached: an error wrapping ErrPDPUnavailable.
var pdpDown = fmt.Errorf("%w: dial tcp 127.0.0.1:1: connection refused", authorization.ErrPDPUnavailable)

// TestDenyMatrixInstantiateLeftToStorage: a plain deny, a PDP outage and no PDP at all do not stop instantiation in
// the app (O13 asks the PDP only for the level shortfall); Storage's own PEP decides. When Storage refuses, its 403
// is the answer; when it permits (the fake), the instance is created. User 30003 (may act for 530001 without a role; every person has priv on their own party in Access Management) is the plain-deny
// row of 4.2.
func TestDenyMatrixInstantiateLeftToStorage(t *testing.T) {
	for _, tc := range []struct {
		name         string
		noAuthorizer bool
		setup        func(*authorization.Fake)
		asked        bool
	}{
		{"plain deny", false, func(f *authorization.Fake) { f.Denied["instantiate"] = true }, true},
		{"PDP down", false, func(f *authorization.Fake) { f.Err = pdpDown }, true},
		{"PDP error not wrapped", false, func(f *authorization.Fake) { f.Err = errors.New("boom") }, true},
		{"no Authorizer", true, nil, false},
	} {
		for _, storage403 := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, Storage 403 %v", tc.name, storage403), func(t *testing.T) {
				e := newDenyEnv(t, 3, procOpts{noAuthorizer: tc.noAuthorizer})
				if tc.setup != nil {
					tc.setup(e.authz)
				}
				if storage403 {
					e.store.Fail = func(op string) error {
						if op == "CreateInstance" {
							return storageErr(403)
						}
						return nil
					}
				}
				w := e.do(http.MethodPost, "/instances?instanceOwnerPartyId=530001&language=nb", "")
				if got := len(e.authz.Requests) > 0; got != tc.asked {
					t.Errorf("PDP asked %v, want %v: %+v", got, tc.asked, e.authz.Requests)
				}
				if !slices.Contains(storageOps(e), "CreateInstance") {
					t.Fatalf("Storage was not asked to create: %v (%d %s)", storageOps(e), w.Code, w.Body)
				}
				if storage403 {
					if p := problemOf(t, w); w.Code != http.StatusForbidden || p["status"] != float64(403) {
						t.Errorf("%d %v", w.Code, p)
					}
					if strings.Contains(w.Body.String(), "RequiredAuthenticationLevel") {
						t.Errorf("a plain deny got the step-up body: %s", w.Body)
					}
					return
				}
				if w.Code != http.StatusCreated {
					t.Errorf("%d %s", w.Code, w.Body)
				}
			})
		}
	}
}

// TestDenyMatrixInstantiateOtherParty: 30001 instantiating for party 530002. The party is read from Register's
// unchecked party list, as .NET's GetPartyUnchecked does (GET parties/{id} answers 401 for someone else's party in a
// real Register, which made this a 404 "Cannot lookup party." on the full localtest stack before the fix). The PDP's
// plain deny leaves the answer to Storage: its 403, without the step-up body. A party Register does not know at all
// is still the 404.
func TestDenyMatrixInstantiateOtherParty(t *testing.T) {
	t.Run("someone else's party", func(t *testing.T) {
		e := newDenyEnv(t, 3, procOpts{})
		e.authz.Denied["instantiate"] = true
		e.store.Fail = func(op string) error {
			if op == "CreateInstance" {
				return storageErr(403)
			}
			return nil
		}
		w := e.do(http.MethodPost, "/instances?instanceOwnerPartyId=530002&language=nb", "")
		if p := problemOf(t, w); w.Code != http.StatusForbidden || p["status"] != float64(403) {
			t.Errorf("%d %s", w.Code, w.Body)
		}
		if strings.Contains(w.Body.String(), "RequiredAuthenticationLevel") {
			t.Errorf("a plain deny got the step-up body: %s", w.Body)
		}
		want := authorization.Request{Org: "ttd", App: "go-process-app", Action: "instantiate", PartyID: 530002}
		if len(e.authz.Requests) != 1 || e.authz.Requests[0] != want {
			t.Errorf("PDP requests %+v", e.authz.Requests)
		}
		if !slices.Contains(storageOps(e), "CreateInstance") {
			t.Errorf("Storage %v", storageOps(e))
		}
		if len(e.reg.GetCalls) != 0 || !slices.Equal(e.reg.UncheckedCalls, []int{530002}) {
			t.Errorf("Register: checked %v, unchecked %v", e.reg.GetCalls, e.reg.UncheckedCalls)
		}
	})
	t.Run("unknown party", func(t *testing.T) {
		e := newDenyEnv(t, 3, procOpts{})
		w := e.do(http.MethodPost, "/instances?instanceOwnerPartyId=599999&language=nb", "")
		if w.Code != http.StatusNotFound || w.Body.String() != "Cannot lookup party." {
			t.Errorf("%d %s", w.Code, w.Body)
		}
		if len(e.authz.Requests) != 0 || slices.Contains(storageOps(e), "CreateInstance") {
			t.Errorf("PDP %+v, Storage %v", e.authz.Requests, storageOps(e))
		}
	})
}

// TestDenyMatrixProcessNextLevel2: 30001 at level 2 on Task_1: the PDP's level obligation fails for write, and
// process/next answers .NET's 403 "User is not authorized…" without the step-up body (ProcessController.cs), with no
// workflow enqueued. The PDP-down row is the same 403 (permits treats ErrPDPUnavailable as a deny, O14); any other
// PDP error is the process controllers' 500.
func TestDenyMatrixProcessNextLevel2(t *testing.T) {
	const detail = "User is not authorized to perform process next. Task ID: Task_1. Task type: data. Action: none."
	for _, tc := range []struct {
		name   string
		level  int
		setup  func(*authorization.Fake)
		status int
	}{
		{"level 2", 2, func(f *authorization.Fake) { f.RequiredLevel["write"] = 3 }, http.StatusForbidden},
		{"PDP down", 3, func(f *authorization.Fake) { f.Err = pdpDown }, http.StatusForbidden},
		{"PDP error not wrapped", 3, func(f *authorization.Fake) { f.Err = errors.New("boom") }, http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newDenyEnv(t, tc.level, procOpts{})
			guid, el := e.instantiate()
			e.fill(guid, el, dataNei)
			tc.setup(e.authz)
			w := e.next(guid, "")
			p := problemOf(t, w)
			if w.Code != tc.status {
				t.Fatalf("%d %v", w.Code, p)
			}
			if tc.status == http.StatusForbidden && (p["title"] != "Unauthorized" || p["detail"] != detail) {
				t.Errorf("%v", p)
			}
			if strings.Contains(w.Body.String(), "RequiredAuthenticationLevel") {
				t.Errorf("process/next answered the step-up body: %s", w.Body)
			}
			if len(e.eng.Enqueues) != 0 {
				t.Errorf("%d enqueues", len(e.eng.Enqueues))
			}
			last := e.authz.Requests[len(e.authz.Requests)-1]
			want := authorization.Request{Org: "ttd", App: "go-process-app", Action: "write", PartyID: 530001, InstanceGUID: guid, Task: "Task_1"}
			if last != want {
				t.Errorf("PDP request %+v, want %+v", last, want)
			}
		})
	}
}

// TestDenyMatrixEnriched: the action flags of enriched come from one multi decision request. Denied actions are
// false and the answer is still 200 (Storage permitted the read); a PDP outage is 500 (O14; .NET's enriched
// answers 403 there, because its own read check fails first).
func TestDenyMatrixEnriched(t *testing.T) {
	e := newDenyEnv(t, 2, procOpts{})
	guid, el := e.instantiate()
	e.fill(guid, el, dataJa)
	e.mustNext(guid, "") // Task_2: actions confirm and reject

	e.authz.Denied["write"], e.authz.Denied["confirm"], e.authz.Denied["reject"] = true, true, true
	w := e.do(http.MethodGet, "/instances/530001/"+guid+"/enriched", "")
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	ct := currentTaskOf(t, decode(t, w.Body.Bytes()))
	if ct["read"] != true || ct["write"] != false {
		t.Errorf("read %v write %v", ct["read"], ct["write"])
	}
	wantActions := map[string]any{"read": true, "write": false, "confirm": false, "reject": false}
	sameJSON(t, "actions", ct["actions"], wantActions)
	for _, ua := range ct["userActions"].([]any) {
		a := ua.(map[string]any)
		if a["authorized"] != wantActions[a["id"].(string)] {
			t.Errorf("userAction %v", a)
		}
	}
	last := e.authz.Multi[len(e.authz.Multi)-1]
	if !slices.Equal(last.Actions, []string{"read", "write", "confirm", "reject"}) || last.Instance.Task != "Task_2" {
		t.Errorf("multi request %+v", last)
	}

	e.authz.Err = pdpDown
	w = e.do(http.MethodGet, "/instances/530001/"+guid+"/enriched", "")
	if p := problemOf(t, w); w.Code != http.StatusInternalServerError || p["status"] != float64(500) {
		t.Errorf("PDP down: %d %v", w.Code, p)
	}
}

// TestDenyMatrixServiceOwnerConfirm: org ttd with PUT process/next {"action":"confirm"} on Task_2. A ttd service
// owner passes the actor check (workflow.ActorFrom), so the 403 is the PDP's: the example policy's rule 2 gives the
// org no confirm. The PDP is asked for confirm with the service owner principal; nothing is enqueued.
func TestDenyMatrixServiceOwnerConfirm(t *testing.T) {
	e, idp := newDenyEnvIDP(t, 3, procOpts{})
	orgTok := orgTokenOf(t, idp, serviceOwnerClaims)
	guid, el := e.instantiate()
	e.fill(guid, el, dataJa)
	e.mustNext(guid, "")
	enq := len(e.eng.Enqueues)

	e.authz.Denied["confirm"] = true
	w := e.doBearer(orgTok, http.MethodPut, "/instances/530001/"+guid+"/process/next?language=nb", `{"action":"confirm"}`)
	p := problemOf(t, w)
	if w.Code != http.StatusForbidden || p["title"] != "Unauthorized" ||
		p["detail"] != "User is not authorized to perform process next. Task ID: Task_2. Task type: confirmation. Action: confirm." {
		t.Errorf("%d %v", w.Code, p)
	}
	last := e.authz.Requests[len(e.authz.Requests)-1]
	if last.Action != "confirm" || last.Task != "Task_2" {
		t.Errorf("PDP request %+v", last)
	}
	if len(e.eng.Enqueues) != enq {
		t.Errorf("%d enqueues", len(e.eng.Enqueues)-enq)
	}

	// Permitted (a policy that gives the org confirm), the same request moves the process: the actor check passes.
	delete(e.authz.Denied, "confirm")
	w = e.doBearer(orgTok, http.MethodPut, "/instances/530001/"+guid+"/process/next?language=nb", `{"action":"confirm"}`)
	if w.Code != http.StatusOK {
		t.Errorf("permitted: %d %s", w.Code, w.Body)
	}
}

// TestDenyMatrixOrganisationProcessNext: an organisation token without urn:altinn:org (not a service owner) that the
// PDP permits is still refused by the actor check: 403 with ErrActorForbidden's text, nothing enqueued.
func TestDenyMatrixOrganisationProcessNext(t *testing.T) {
	e, idp := newDenyEnvIDP(t, 3, procOpts{})
	guid, el := e.instantiate()
	e.fill(guid, el, dataNei)
	tok := orgTokenOf(t, idp, organisationClaims)
	w := e.doBearer(tok, http.MethodPut, "/instances/530001/"+guid+"/process/next?language=nb", "")
	p := problemOf(t, w)
	if w.Code != http.StatusForbidden || p["detail"] != workflow.ErrActorForbidden.Error() {
		t.Errorf("%d %v", w.Code, p)
	}
	if len(e.eng.Enqueues) != 0 {
		t.Errorf("%d enqueues", len(e.eng.Enqueues))
	}
}
