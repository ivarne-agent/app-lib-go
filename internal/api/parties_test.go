package api_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/internal/platform/register"
)

func TestParties(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	w := e.do(call{path: "/api/v1/parties?allowedtoinstantiatefilter=true"})
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("%d %s %s", w.Code, w.Header().Get("Content-Type"), w.Body)
	}
	var got any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	sameJSON(t, "GET parties", got, capture(t, "parties.response.json"))
	if !strings.Contains(w.Body.String(), `"ssn":"010190*****"`) {
		t.Errorf("SSN not masked: %s", w.Body)
	}

	t.Run("without the filter every party the user represents", func(t *testing.T) {
		e.parties.Parties = append(e.parties.Parties, register.Party{PartyID: 530002, PartyTypeName: register.PartyTypeOrganisation, UnitType: new("BEDR"), OrgNumber: new("910000001"), Name: "Underenhet"})
		all := e.do(call{path: "/api/v1/parties"})
		filtered := e.do(call{path: "/api/v1/parties?allowedToInstantiateFilter=true"})
		if strings.Count(all.Body.String(), `"partyId"`) != 2 || strings.Count(filtered.Body.String(), `"partyId"`) != 1 {
			t.Errorf("all %s\nfiltered %s", all.Body, filtered.Body)
		}
	})
}

// The frontend's parties query refetches an errored query in a loop (see docs/m1-handlers-notes.md), so the endpoint
// must answer 200 whenever it can: a failing Access Management gives the user's own party, as in .NET.
func TestPartiesDegradeInsteadOfFailing(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	e.parties.Err = errors.New("access management is down")
	w := e.do(call{path: "/api/v1/parties?allowedtoinstantiatefilter=true"})
	if w.Code != 200 || strings.Count(w.Body.String(), `"partyId"`) != 1 {
		t.Errorf("%d %s", w.Code, w.Body)
	}
}

func TestPartiesErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   platformOpts
		call   call
		setup  func(*platformEnv)
		status int
	}{
		{"anonymous", platformOpts{}, call{path: "/api/v1/parties", anonymous: true}, nil, 401},
		{"profile missing", platformOpts{}, call{path: "/api/v1/parties"}, func(e *platformEnv) { delete(e.prof.Profiles, 30001) }, 500},
		{"no profile client", platformOpts{noProfile: true}, call{path: "/api/v1/parties"}, nil, 501},
		{"no register client", platformOpts{noRegister: true}, call{path: "/api/v1/parties"}, nil, 501},
		{"no access management client", platformOpts{noParties: true}, call{path: "/api/v1/parties"}, nil, 501},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := newPlatformEnv(t, tc.opts)
			if tc.setup != nil {
				tc.setup(e)
			}
			w := e.do(tc.call)
			if w.Code != tc.status {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
			if tc.status != 401 {
				problemOf(t, w)
			}
		})
	}
}

func TestSelectParty(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	// No XSRF header: PUT parties is exempt, as in .NET.
	w := e.do(call{method: "PUT", path: "/api/v1/parties/530001", noXSRF: true})
	if w.Code != 200 || w.Body.String() != "Party successfully updated" || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
		t.Fatalf("%d %q %s", w.Code, w.Body, w.Header().Get("Content-Type"))
	}
	var set *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "AltinnPartyId" && c.MaxAge >= 0 {
			set = c
		}
	}
	if set == nil || set.Value != "530001" || set.Domain != "local.altinn.cloud" {
		t.Errorf("cookie %v", set)
	}

	w = e.do(call{method: "PUT", path: "/api/v1/parties/777"})
	if w.Code != 400 || w.Body.String() != "User 30001 cannot represent party 777." {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	if w := e.do(call{method: "PUT", path: "/api/v1/parties/abc"}); w.Code != 400 {
		t.Errorf("not a number: %d", w.Code)
	}
	if w := e.do(call{method: "PUT", path: "/api/v1/parties/530001", anonymous: true}); w.Code != 401 {
		t.Errorf("anonymous: %d", w.Code)
	}
}

func TestValidateInstantiation(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	w := e.do(call{method: "POST", path: "/api/v1/parties/validateInstantiation?partyId=530001", noXSRF: true})
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"valid":true`) || !strings.Contains(w.Body.String(), `"message":null`) {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	w = e.do(call{method: "POST", path: "/api/v1/parties/validateInstantiation?partyId=1", noXSRF: true})
	if !strings.Contains(w.Body.String(), `"valid":false`) || !strings.Contains(w.Body.String(), "The user does not represent the supplied party") {
		t.Errorf("%s", w.Body)
	}
}

// TestProcessRoutesWithoutEngine: without a workflow engine the process routes answer 501.
func TestProcessRoutesWithoutEngine(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{})
	guid, _ := e.instantiate()
	for _, c := range []call{
		{method: "PUT", path: "/instances/530001/" + guid + "/process/next"},
		{method: "POST", path: "/instances/530001/" + guid + "/process/resume"},
	} {
		if w := e.do(c); w.Code != 501 {
			t.Errorf("%s %s: %d", c.method, c.path, w.Code)
		}
	}
}
