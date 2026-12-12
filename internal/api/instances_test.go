package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/register"
)

func storageErr(status int) error { return &httpx.Error{Method: "GET", URL: "x", Status: status} }

func TestInstantiate(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	w := e.do(call{method: "POST", path: "/instances?instanceOwnerPartyId=530001&language=nb"})
	if w.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("content type %q", ct)
	}
	got := decode(t, w.Body.Bytes())
	sameJSON(t, "POST /instances", got, capture(t, "post-instances.response.json"))

	guid := strings.TrimPrefix(got["id"].(string), "530001/")
	if loc, want := w.Header().Get("Location"), "https://local.altinn.cloud:8000/ttd/go-form-app/instances/530001/"+guid; loc != want {
		t.Errorf("Location %q, want %q", loc, want)
	}
	content, ct := e.stored(guid, dataElementID(t, got))
	if ct != "application/json" {
		t.Errorf("stored as %q", ct)
	}
	if want := `{"navn":null,"etternavn":null,"alder":null,"harKommentar":null,"kommentar":null,"varer":null}`; content != want {
		t.Errorf("initial document %s, want %s", content, want)
	}
	if len(content) != 93 { // the size .NET stored for the same model (exchange 04)
		t.Errorf("initial document is %d bytes, .NET stored 93", len(content))
	}
	// The instance was created in the first task of process.bpmn by a template that carries the process.
	in, _ := e.store.GetInstance(e.ctx(), "530001/"+guid)
	if in.Process == nil || in.Process.CurrentTask == nil || in.Process.CurrentTask.ElementID != "Task_1" || in.Process.CurrentTask.Name != "Utfylling" ||
		in.Process.CurrentTask.AltinnTaskType != "data" || *in.Process.CurrentTask.Flow != 2 || in.Process.StartEvent != "StartEvent_1" {
		t.Errorf("process %+v %+v", in.Process, in.Process.CurrentTask)
	}
	if in.Status.ReadStatus != instance.ReadStatusRead {
		t.Errorf("read status %q", in.Status.ReadStatus)
	}
	// The Instantiated hook saw the document before it was saved.
	if len(e.hooks.instantiated) != 1 || len(e.hooks.instantiated[0].Changed) != 1 || e.hooks.instantiated[0].TaskID != "Task_1" ||
		e.hooks.instantiated[0].Changed[0].Previous != nil || e.hooks.instantiated[0].Language != "nb" {
		t.Errorf("hook work: %+v", e.hooks.instantiated)
	}
}

func TestInstantiateHookChangesAreSaved(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	e.hooks.onInstantiated = func(ctx context.Context, w api.DataWork) error {
		return w.Changed[0].Current.Set("navn", "Fra hook")
	}
	guid, resp := e.instantiate()
	content, _ := e.stored(guid, dataElementID(t, resp))
	if !strings.Contains(content, `"navn":"Fra hook"`) {
		t.Errorf("stored %s", content)
	}
}

func TestInstantiateErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   platformOpts
		call   call
		setup  func(*platformEnv)
		status int
		body   string // substring of the body
	}{
		{name: "no party", call: call{method: "POST", path: "/instances"}, status: 400, body: "Cannot create an instance without an instanceOwner.partyId"},
		{name: "party in query and body", call: call{method: "POST", path: "/instances?instanceOwnerPartyId=530001", body: `{"instanceOwner":{"partyId":"530001"}}`}, status: 400, body: "You cannot provide an instanceOwnerPartyId"},
		{name: "party is not a number", call: call{method: "POST", path: "/instances?instanceOwnerPartyId=x"}, status: 400},
		{name: "unknown party", call: call{method: "POST", path: "/instances?instanceOwnerPartyId=999"}, status: 404, body: "Cannot lookup party"},
		{name: "party type not allowed", call: call{method: "POST", path: "/instances?instanceOwnerPartyId=530002"}, status: 403, body: "Party 530002 is not allowed to instantiate this application ttd/go-form-app",
			setup: func(e *platformEnv) {
				e.reg.Parties[530002] = &register.Party{PartyID: 530002, PartyTypeName: register.PartyTypeOrganisation, UnitType: new("BEDR"), Name: "Underenhet", OrgNumber: new("910000001")}
			}},
		{name: "storage refuses", call: call{method: "POST", path: "/instances?instanceOwnerPartyId=530001"}, status: 403,
			setup: func(e *platformEnv) {
				e.store.Fail = func(op string) error {
					if op == "CreateInstance" {
						return storageErr(403)
					}
					return nil
				}
			}},
		{name: "anonymous", call: call{method: "POST", path: "/instances?instanceOwnerPartyId=530001", anonymous: true}, status: 401},
		{name: "no xsrf header", call: call{method: "POST", path: "/instances?instanceOwnerPartyId=530001", noXSRF: true}, status: 400, body: "antiforgery"},
		{name: "storage client missing", opts: platformOpts{noStorage: true}, call: call{method: "POST", path: "/instances?instanceOwnerPartyId=530001"}, status: 501},
		{name: "register client missing", opts: platformOpts{noRegister: true}, call: call{method: "POST", path: "/instances?instanceOwnerPartyId=530001"}, status: 501},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := newPlatformEnv(t, tc.opts)
			if tc.setup != nil {
				tc.setup(e)
			}
			w := e.do(tc.call)
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d: %s", w.Code, tc.status, w.Body)
			}
			if tc.body != "" && !strings.Contains(w.Body.String(), tc.body) {
				t.Errorf("body %q lacks %q", w.Body, tc.body)
			}
			if tc.status == 501 && !strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") {
				t.Errorf("501 is not problem json")
			}
		})
	}
}

func TestInstantiateBearerNeedsNoXSRF(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	w := e.do(call{method: "POST", path: "/instances?instanceOwnerPartyId=530001", bearer: true})
	if w.Code != http.StatusCreated {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestInstantiateRollsBack(t *testing.T) {
	tests := []struct {
		name string
		fail func(*platformEnv) func(string) error
		want int
	}{
		{"hook fails", func(e *platformEnv) func(string) error {
			e.hooks.onInstantiated = func(context.Context, api.DataWork) error { return errors.New("boom") }
			return nil
		}, 500},
		{"data creation fails", func(e *platformEnv) func(string) error {
			return func(op string) error {
				if op == "CreateData" {
					return storageErr(403)
				}
				return nil
			}
		}, 403},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := newPlatformEnv(t, platformOpts{})
			e.store.Fail = tc.fail(e)
			w := e.do(call{method: "POST", path: "/instances?instanceOwnerPartyId=530001"})
			if w.Code != tc.want {
				t.Fatalf("status %d: %s", w.Code, w.Body)
			}
			deleted := false
			for _, c := range e.store.Calls {
				deleted = deleted || c == "DeleteInstance"
			}
			if !deleted {
				t.Errorf("the half-created instance was not deleted: %v", e.store.Calls)
			}
		})
	}
}

func TestEnriched(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, _ := e.instantiate()
	w := e.do(call{path: "/instances/530001/" + guid + "/enriched"})
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("%d %s %s", w.Code, w.Header().Get("Content-Type"), w.Body)
	}
	sameJSON(t, "GET enriched", decode(t, w.Body.Bytes()), capture(t, "enriched.response.json"))

	t.Run("without workflow status", func(t *testing.T) {
		w := e.do(call{path: "/instances/530001/" + guid + "/enriched?includeWorkflowStatus=false"})
		p := decode(t, w.Body.Bytes())["process"].(map[string]any)
		if _, has := p["workflow"]; has {
			t.Errorf("workflow present: %v", p)
		}
	})
}

func TestInstanceReadErrors(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, _ := e.instantiate()
	otherApp, err := e.store.CreateInstance(e.ctx(), "ttd", "other", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "530001"}})
	if err != nil {
		t.Fatal(err)
	}
	elID := dataElementID(t, decode(t, e.do(call{path: "/instances/530001/" + guid + "/enriched"}).Body.Bytes()))
	paths := map[string]string{
		"enriched": "/enriched", "bootstrap": "/bootstrap-form/Task_1", "get data": "/data/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb",
	}
	for name, suffix := range paths {
		for _, tc := range []struct {
			what   string
			party  string
			guid   string
			fail   error
			status int
		}{
			{"unknown instance", "530001", "5ace6c3b-e76c-4ccf-a6da-de1e9957fddb", nil, 404},
			{"instance of another app", "530001", strings.TrimPrefix(otherApp.ID, "530001/"), nil, 404},
			{"guid is not a guid", "530001", "abc", nil, 404},
			{"party is not a number", "x", guid, nil, 404},
			{"storage 403", "530001", guid, storageErr(403), 403},
			{"storage 401", "530001", guid, storageErr(401), 401},
			{"storage 404", "530001", guid, storageErr(404), 404},
			{"storage 500", "530001", guid, storageErr(500), 502},
		} {
			t.Run(name+"/"+tc.what, func(t *testing.T) {
				e.store.Fail = func(op string) error {
					if op == "GetInstance" {
						return tc.fail
					}
					return nil
				}
				defer func() { e.store.Fail = nil }()
				s := suffix
				if name == "get data" && tc.guid == guid {
					s = "/data/" + elID
				}
				w := e.do(call{path: "/instances/" + tc.party + "/" + tc.guid + s})
				if w.Code != tc.status {
					t.Fatalf("status %d, want %d: %s", w.Code, tc.status, w.Body)
				}
			})
		}
	}
	if w := e.do(call{path: "/instances/530001/" + guid + "/enriched", anonymous: true}); w.Code != 401 {
		t.Errorf("anonymous: %d", w.Code)
	}
}

func TestActiveInstances(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	e.reg.Parties[991825827] = &register.Party{PartyID: 1, PartyTypeName: register.PartyTypeOrganisation, OrgNumber: new("991825827"), Name: "Tjenesteeier"}
	g1, _ := e.instantiate()
	time.Sleep(2 * time.Millisecond)
	g2, _ := e.instantiate()
	// Make the first instance as the workflow engine leaves it: last changed by the organisation.
	in, _ := e.store.GetInstance(e.ctx(), "530001/"+g1)
	if _, err := e.store.CreateData(e.ctx(), in.ID, "skjema", "application/json", []byte("{}"), storageOpts()); err != nil {
		t.Fatal(err)
	}
	w := e.do(call{path: "/instances/530001/active"})
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var list []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0]["id"] != "530001/"+g1 && list[0]["id"] != "530001/"+g2 {
		t.Fatalf("list %v", list)
	}
	for _, it := range list {
		for _, k := range []string{"id", "presentationTexts", "dueBefore", "lastChanged", "lastChangedBy"} {
			if _, ok := it[k]; !ok {
				t.Errorf("missing %s in %v", k, it)
			}
		}
		// The fake Storage says "fake" as the last changing user: not a user id, not an organisation number.
		if it["lastChangedBy"] != "" {
			t.Errorf("lastChangedBy %v", it["lastChangedBy"])
		}
	}
	if !(list[0]["lastChanged"].(string) >= list[1]["lastChanged"].(string)) {
		t.Errorf("not newest first: %v", list)
	}
	want := capture(t, "active.response.json").([]any)[0].(map[string]any)
	got := list[0]
	for k := range want {
		if _, ok := got[k]; !ok {
			t.Errorf("capture has %q, response does not", k)
		}
	}

	t.Run("storage 403", func(t *testing.T) {
		e.store.Fail = func(string) error { return storageErr(403) }
		defer func() { e.store.Fail = nil }()
		if w := e.do(call{path: "/instances/530001/active"}); w.Code != 403 {
			t.Errorf("%d", w.Code)
		}
	})
	t.Run("no storage client", func(t *testing.T) {
		if w := newPlatformEnv(t, platformOpts{noStorage: true}).do(call{path: "/instances/530001/active"}); w.Code != 501 {
			t.Errorf("%d", w.Code)
		}
	})
}

// Storage finds an instance by its guid and ignores the party in the path, and the runtime has no PDP, so the runtime
// must compare the path party with the instance owner itself. A mismatch answers exactly as an unknown instance does
// (404 with the same body), so it neither serves the instance nor tells that it exists. Every route that names an
// instance is checked, the list derived from the route table. The stubs answer 501 without reading Storage, so they
// serve nothing yet; a stub that gets a real handler leaves that exception.
func TestInstanceRoutesDoNotServeAnInstanceUnderAnotherParty(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)
	repl := strings.NewReplacer("{instanceGuid}", guid, "{dataGuid}", el, "{uiFolder}", "Task_1", "{dataType}", "skjema")
	missing := e.do(call{path: "/instances/530001/" + "00000000-0000-0000-0000-00000000dead" + "/enriched"})
	if missing.Code != http.StatusNotFound {
		t.Fatalf("unknown instance: %d", missing.Code)
	}

	n := 0
	for _, pattern := range api.RoutePatterns() {
		method, path, _ := strings.Cut(pattern, " ")
		if !strings.Contains(path, "/instances/{partyId}/{instanceGuid}") { // not the SPA shell routes under /instance/
			continue
		}
		if strings.Contains(path, "/workflow-engine-callbacks/") {
			continue // the engine's callbacks: the token and the state name the instance (callbacks_test.go)
		}
		n++
		path = strings.TrimPrefix(repl.Replace(path), "/{org}/{app}")
		t.Run(pattern, func(t *testing.T) {
			right := e.do(call{method: method, path: strings.Replace(path, "{partyId}", "530001", 1), body: `{"patches":[]}`})
			wrong := e.do(call{method: method, path: strings.Replace(path, "{partyId}", "530002", 1), body: `{"patches":[]}`})
			if right.Code == http.StatusNotFound {
				t.Fatalf("the right party got 404: %s", right.Body)
			}
			if wrong.Code == http.StatusNotImplemented {
				return // a stub: no Storage read, nothing served
			}
			if wrong.Code != http.StatusNotFound {
				t.Fatalf("another party: status %d, want 404: %s", wrong.Code, wrong.Body)
			}
			if strings.Contains(wrong.Body.String(), "530001") || strings.Contains(wrong.Body.String(), "Gunnar") {
				t.Errorf("the 404 names the owner: %s", wrong.Body)
			}
		})
	}
	if n < 5 {
		t.Fatalf("only %d instance routes found", n)
	}
	// Same answer as for an instance that does not exist (the guid differs, so compare the shape).
	wrong := e.do(call{path: "/instances/530002/" + guid + "/enriched"})
	if want := strings.ReplaceAll(missing.Body.String(), "530001/00000000-0000-0000-0000-00000000dead", "530002/"+guid); wrong.Body.String() != want {
		t.Errorf("wrong party body %s, unknown instance body %s", wrong.Body, missing.Body)
	}
}

// .NET's IsProduction() ignores case, so disallowUserInstantiation must hold for "production" as for "Production".
func TestInstantiateByUserIsRefusedInProductionWhateverTheCase(t *testing.T) {
	for _, env := range []string{"Production", "production", "PRODUCTION"} {
		t.Run(env, func(t *testing.T) {
			e := newPlatformEnv(t, platformOpts{environ: []string{"ASPNETCORE_ENVIRONMENT=" + env},
				metadata: func(m map[string]any) { m["disallowUserInstantiation"] = true }})
			if w := e.do(call{method: "POST", path: "/instances?instanceOwnerPartyId=530001"}); w.Code != http.StatusForbidden {
				t.Fatalf("status %d, want 403: %s", w.Code, w.Body)
			}
		})
	}
	e := newPlatformEnv(t, platformOpts{metadata: func(m map[string]any) { m["disallowUserInstantiation"] = true }})
	if w := e.do(call{method: "POST", path: "/instances?instanceOwnerPartyId=530001"}); w.Code != http.StatusCreated {
		t.Fatalf("Development: status %d, want 201", w.Code)
	}
}

func TestInstantiatePartyLookupFailures(t *testing.T) {
	tests := []struct {
		name   string
		fail   error
		status int
	}{
		{"register has no such party", register.ErrPartyNotFound, http.StatusNotFound},
		{"register refuses the lookup", &register.StatusError{Status: 400, Body: upstreamMarker}, http.StatusNotFound},
		{"register fails", &register.StatusError{Status: 503, Body: upstreamMarker}, http.StatusBadGateway},
		{"register is unreachable", upstreamDown(), http.StatusBadGateway},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := newPlatformEnv(t, platformOpts{})
			e.reg.Err = tc.fail
			w := e.do(call{method: "POST", path: "/instances?instanceOwnerPartyId=530001"})
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d: %s", w.Code, tc.status, w.Body)
			}
		})
	}
}

// Whichever platform service fails, with a body or without a connection, no route repeats what it said. The check is
// in platformEnv.do, so this test only has to make every service fail and send every route.
func TestNoRouteAnswersWithUpstreamText(t *testing.T) {
	failures := map[string]func(*platformEnv, error){
		"register":          func(e *platformEnv, err error) { e.reg.Err = err },
		"profile":           func(e *platformEnv, err error) { e.prof.Err = err },
		"access management": func(e *platformEnv, err error) { e.parties.Err = err },
		"storage":           func(e *platformEnv, err error) { e.store.Fail = func(string) error { return err } },
	}
	causes := map[string]error{"500 with a body": upstreamStatus(500), "409 with a body": upstreamStatus(409),
		"400 with a body": upstreamStatus(400), "no connection": upstreamDown(), "a bare error": errors.New(upstreamMarker)}
	for svc, fail := range failures {
		for name, cause := range causes {
			t.Run(svc+" "+name, func(t *testing.T) {
				e := newPlatformEnv(t, platformOpts{})
				guid, resp := e.instantiate()
				fail(e, cause)
				repl := strings.NewReplacer("{instanceGuid}", guid, "{dataGuid}", dataElementID(t, resp), "{uiFolder}", "Task_1",
					"{dataType}", "skjema", "{partyId}", "530001", "{org}", "ttd", "{app}", "go-form-app", "{language}", "nb",
					"{pageName}", "x", "{errorCode}", "x", "{id}", "skjema", "{dataTypeId}", "skjema")
				for _, pattern := range api.RoutePatterns() {
					method, path, _ := strings.Cut(pattern, " ")
					if strings.Contains(path, "...") {
						continue
					}
					body := ""
					if method == http.MethodPatch {
						body = `{"patches":[]}`
					}
					e.do(call{method: method, path: strings.TrimPrefix(repl.Replace(path), base), body: body})
					e.do(call{method: method, path: strings.TrimPrefix(repl.Replace(path), base), body: body, bearer: true})
				}
				e.do(call{method: "POST", path: "/instances?instanceOwnerPartyId=530001"})
				e.do(call{method: "POST", path: "/instances", body: `{"instanceOwner":{"personNumber":"01019050188"}}`})
			})
		}
	}
}

// Gateways are a later milestone: a gateway straight after the start event is an explicit error, not a guess.
func TestInstantiateFailsWhenProcessStartsWithGateway(t *testing.T) {
	const bpmn = `<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"><process id="P"><startEvent id="s"/>
<exclusiveGateway id="G"/><task id="A"/><task id="B"/>
<sequenceFlow id="f1" sourceRef="s" targetRef="G"/><sequenceFlow id="f2" sourceRef="G" targetRef="A"/><sequenceFlow id="f3" sourceRef="G" targetRef="B"/>
</process></definitions>`
	e := newPlatformEnv(t, platformOpts{files: map[string]string{"config/process/process.bpmn": bpmn}})
	w := e.do(call{method: "POST", path: "/instances?instanceOwnerPartyId=530001"})
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if n := len(e.store.Record()); n != 0 {
		t.Errorf("an instance was created despite the process error: %d Storage calls", n)
	}
}

func TestInstantiateInFirstTaskThatIsAUserTask(t *testing.T) {
	const bpmn = `<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"><process id="P"><startEvent id="s"/>
<userTask id="Task_1" name="Utfylling"/><sequenceFlow id="f1" sourceRef="s" targetRef="Task_1"/></process></definitions>`
	e := newPlatformEnv(t, platformOpts{files: map[string]string{"config/process/process.bpmn": bpmn}})
	w := e.do(call{method: "POST", path: "/instances?instanceOwnerPartyId=530001"})
	if w.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
}
