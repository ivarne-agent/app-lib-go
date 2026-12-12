package api_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/internal/platform/register"
)

// serviceOwnerClaims are the claims of localtest's GetTestOrgToken?org=ttd&orgNumber=991825827 (and of the token
// the PDF service task hands the PDF generator): no user, no party.
var serviceOwnerClaims = map[string]any{
	"urn:altinn:userid": nil, "urn:altinn:partyid": nil, "urn:altinn:username": nil,
	"urn:altinn:org": "ttd", "urn:altinn:orgNumber": "991825827",
	"scope": "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write",
}

// organisationClaims are those of an organisation (Maskinporten without urn:altinn:org).
var organisationClaims = map[string]any{"urn:altinn:userid": nil, "urn:altinn:partyid": nil, "urn:altinn:username": nil,
	"urn:altinn:orgNumber": "910000001"}

// digdirParty is the party of org number 991825827 as examples/form-app/App/wwwroot/testData.json defines it.
func digdirParty() register.Party {
	return register.Party{PartyID: 500006, PartyUUID: new("00000000-0000-0000-0000-000000500006"), PartyTypeName: register.PartyTypeOrganisation,
		OrgNumber: new("991825827"), UnitType: new("STAT"), Name: "Digitaliseringsdirektoratet"}
}

func orgEnv(t *testing.T, parties ...register.Party) *env {
	t.Helper()
	ptrs := make([]*register.Party, len(parties))
	for i := range parties {
		ptrs[i] = &parties[i]
	}
	return newEnv(t, envOpts{register: register.NewFake(ptrs...)})
}

func (e *env) as(claims map[string]any, method, path string) *httptest.ResponseRecorder {
	e.t.Helper()
	return e.do(request{method: method, path: path, cookies: []*http.Cookie{{Name: "AltinnStudioRuntime", Value: e.token(claims)}}})
}

// PartiesController.Get: an organisation and a service owner get their own party, masked, with or without the
// filter. The frontend in PDF mode asks parties?allowedtoinstantiatefilter=true as the service owner.
func TestPartiesForOrgCallers(t *testing.T) {
	e := orgEnv(t, digdirParty(), orgParty())
	for _, tc := range []struct {
		name   string
		claims map[string]any
		want   string
	}{
		{"service owner", serviceOwnerClaims, `"partyId":500006`},
		{"organisation", organisationClaims, `"partyId":777`},
	} {
		for _, q := range []string{"", "?allowedtoinstantiatefilter=true"} {
			t.Run(tc.name+q, func(t *testing.T) {
				w := e.as(tc.claims, "GET", "/ttd/testapp/api/v1/parties"+q)
				if w.Code != 200 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
					t.Fatalf("%d %s %s", w.Code, w.Header().Get("Content-Type"), w.Body)
				}
				body := w.Body.String()
				if !strings.HasPrefix(body, "[{") || strings.Count(body, `"partyId"`) != 1 || !strings.Contains(body, tc.want) {
					t.Errorf("body = %s, want one party with %s", body, tc.want)
				}
			})
		}
	}
}

func TestPartiesForOrgCallersFailures(t *testing.T) {
	t.Run("register does not know the org", func(t *testing.T) {
		e := orgEnv(t, orgParty())
		w := e.as(serviceOwnerClaims, "GET", "/ttd/testapp/api/v1/parties")
		if w.Code != 500 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		if strings.Contains(w.Body.String(), "991825827") {
			t.Errorf("the problem names the lookup: %s", w.Body)
		}
	})
	t.Run("register down", func(t *testing.T) {
		reg := register.NewFake()
		reg.Err = errors.New("down")
		e := newEnv(t, envOpts{register: reg})
		if w := e.as(serviceOwnerClaims, "GET", "/ttd/testapp/api/v1/parties"); w.Code != 500 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	})
	t.Run("no register client", func(t *testing.T) {
		e := newEnv(t, envOpts{bare: true})
		if w := e.as(serviceOwnerClaims, "GET", "/ttd/testapp/api/v1/parties"); w.Code != 501 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	})
}

// PartiesController.UpdateSelectedParty for an organisation and a service owner: only its own party.
func TestSelectPartyForOrgCallers(t *testing.T) {
	e := orgEnv(t, digdirParty(), orgParty())
	w := e.as(serviceOwnerClaims, "PUT", "/ttd/testapp/api/v1/parties/500006")
	if w.Code != 200 || w.Body.String() != "Party successfully updated" {
		t.Fatalf("%d %q", w.Code, w.Body)
	}
	var set bool
	for _, c := range w.Result().Cookies() {
		set = set || c.Name == "AltinnPartyId" && c.Value == "500006"
	}
	if !set {
		t.Errorf("party cookie not set: %v", w.Result().Cookies())
	}
	if w := e.as(serviceOwnerClaims, "PUT", "/ttd/testapp/api/v1/parties/777"); w.Code != 400 || w.Body.String() != "Service owner ttd cannot represent party 777." {
		t.Errorf("%d %q", w.Code, w.Body)
	}
	if w := e.as(organisationClaims, "PUT", "/ttd/testapp/api/v1/parties/500006"); w.Code != 400 || w.Body.String() != "Org 910000001 cannot represent party 500006." {
		t.Errorf("%d %q", w.Code, w.Body)
	}
}

// The obsolete PartiesController.ValidateInstantiation: a service owner is always valid (nothing is looked up), an
// organisation only for its own party, when the app's partyTypesAllowed admit it.
func TestValidateInstantiationForOrgCallers(t *testing.T) {
	e := orgEnv(t, orgParty())
	post := func(claims map[string]any, party string) string {
		t.Helper()
		w := e.as(claims, "POST", "/ttd/testapp/api/v1/parties/validateInstantiation?partyId="+party)
		if w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		return w.Body.String()
	}
	if b := post(serviceOwnerClaims, "1"); !strings.Contains(b, `"valid":true`) {
		t.Errorf("service owner: %s", b)
	}
	if b := post(organisationClaims, "777"); !strings.Contains(b, `"valid":true`) {
		t.Errorf("organisation, own party: %s", b)
	}
	if b := post(organisationClaims, "1"); !strings.Contains(b, `"valid":false`) || !strings.Contains(b, "The user does not represent the supplied party") || !strings.Contains(b, `"partyId":777`) {
		t.Errorf("organisation, other party: %s", b)
	}
}

func TestValidateInstantiationOrgNotAllowedType(t *testing.T) {
	app := mapApp(map[string]string{"config/applicationmetadata.json": `{"id":"ttd/small","org":"ttd","partyTypesAllowed":{"person":true}}`})
	org := orgParty()
	e := newEnv(t, envOpts{fsys: app, register: register.NewFake(&org)})
	w := e.as(organisationClaims, "POST", "/ttd/small/api/v1/parties/validateInstantiation?partyId=777")
	if b := w.Body.String(); w.Code != 200 || !strings.Contains(b, `"valid":false`) || !strings.Contains(b, "The supplied party is not allowed to instantiate the application") {
		t.Errorf("%d %s", w.Code, b)
	}
}
