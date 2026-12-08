package accessmanagement

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"

	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
)

func sp(s string) *string { return &s }

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func ids(parties []register.Party) []int {
	out := []int{}
	for _, p := range parties {
		out = append(out, p.PartyID)
	}
	return out
}

func TestGetAuthorizedParties(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		_, _ = w.Write(fixture(t, "authorizedparties-org.json"))
	}))
	defer srv.Close()
	c, err := New(Config{BaseURL: srv.URL + "/accessmanagement/api/v1/", SubscriptionKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	parties, err := c.GetAuthorizedParties(context.Background(), "jwt")
	if err != nil {
		t.Fatal(err)
	}

	if got.Method != "GET" || got.URL.Path != "/accessmanagement/api/v1/enduser/authorizedparties" {
		t.Errorf("request = %s %s", got.Method, got.URL.Path)
	}
	wantQuery := "includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true" +
		"&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true"
	if got.URL.RawQuery != wantQuery {
		t.Errorf("query = %s", got.URL.RawQuery)
	}
	for k, want := range map[string]string{"Authorization": "Bearer jwt", "Accept": "application/json", "Ocp-Apim-Subscription-Key": "k"} {
		if v := got.Header.Get(k); v != want {
			t.Errorf("header %s = %q, want %q", k, v, want)
		}
	}
	if v := got.Header.Get("PlatformAccessToken"); v != "" {
		t.Errorf("PlatformAccessToken = %q, .NET sends none to Access Management", v)
	}

	// Ola, Hovedenhet (with child 3 only: 4 has no access), Kun hierarki (kept for its child), Kun instans dropped,
	// SystemUser dropped, SelfIdentified kept.
	if want := []int{1, 2, 5, 9}; !reflect.DeepEqual(ids(parties), want) {
		t.Fatalf("parties = %v, want %v", ids(parties), want)
	}
	if kids := ids(parties[1].ChildParties); !reflect.DeepEqual(kids, []int{3}) {
		t.Errorf("children of 2 = %v", kids)
	}
	if parties[1].OnlyHierarchyElementWithNoAccess || !parties[2].OnlyHierarchyElementWithNoAccess {
		t.Errorf("hierarchy flags = %v, %v", parties[1].OnlyHierarchyElementWithNoAccess, parties[2].OnlyHierarchyElementWithNoAccess)
	}
	if parties[0].ChildParties != nil {
		t.Error("a party without subunits has null child parties")
	}
	p := parties[0]
	if p.PartyTypeName != register.PartyTypePerson || *p.SSN != "01019050188" || p.Name != "Ola" || *p.PartyUUID != "00000000-0000-0000-0000-000000000001" {
		t.Errorf("party = %+v", p)
	}
	if parties[3].PartyTypeName != register.PartyTypeSelfIdentified || *parties[1].OrgNumber != "910000001" {
		t.Errorf("mapped types wrong: %+v %+v", parties[3], parties[1])
	}
}

func TestGetAuthorizedPartiesLocaltestSample(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture(t, "authorizedparties-30001.json"))
	}))
	defer srv.Close()
	c, _ := New(Config{BaseURL: srv.URL})
	parties, err := c.GetAuthorizedParties(context.Background(), "")
	if err != nil || len(parties) != 1 || parties[0].PartyID != 530001 {
		t.Errorf("parties = %+v, %v", parties, err)
	}
}

func TestGetAuthorizedPartiesFailures(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{{"500", 500, "boom", true}, {"401", 401, "", true}, {"bad json", 200, "<", true}, {"empty data", 200, `{"data":[]}`, false}, {"no data", 200, `{}`, false}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = io.WriteString(w, tc.body)
		}))
		c, _ := New(Config{BaseURL: srv.URL})
		parties, err := c.GetAuthorizedParties(context.Background(), "t")
		if (err != nil) != tc.wantErr || (err == nil && len(parties) != 0) {
			t.Errorf("%s: %v, %v", tc.name, parties, err)
		}
		srv.Close()
	}
	if _, err := New(Config{}); err == nil {
		t.Error("missing BaseURL: want error")
	}
}

func party(id int, typ register.PartyType, unit string, kids ...register.Party) register.Party {
	p := register.Party{PartyID: id, PartyTypeName: typ, ChildParties: kids}
	if unit != "" {
		p.UnitType = &unit
	}
	return p
}

func TestIsPartyAllowedToInstantiate(t *testing.T) {
	person := party(1, register.PartyTypePerson, "")
	self := party(2, register.PartyTypeSelfIdentified, "")
	org := party(3, register.PartyTypeOrganisation, "AS")
	orgNoUnit := party(4, register.PartyTypeOrganisation, "")
	sub := party(5, register.PartyTypeOrganisation, "BEDR")
	subPadded := party(6, register.PartyTypeOrganisation, " AAFY ")
	kbo := party(7, register.PartyTypeOrganisation, "KBO")
	unknownKind := party(8, register.PartyTypeSubUnit, "")

	all := &PartyTypesAllowed{BankruptcyEstate: true, Organisation: true, Person: true, SubUnit: true}
	tests := []struct {
		name    string
		p       *register.Party
		allowed *PartyTypesAllowed
		want    bool
	}{
		{"nil party", nil, all, false},
		{"nil allowed means all", &person, nil, true},
		{"all false means all", &unknownKind, &PartyTypesAllowed{}, true},
		{"person ok", &person, &PartyTypesAllowed{Person: true}, true},
		{"person not ok", &person, &PartyTypesAllowed{Organisation: true}, false},
		{"self-identified follows Person", &self, &PartyTypesAllowed{Person: true}, true},
		{"self-identified not ok", &self, &PartyTypesAllowed{Organisation: true}, false},
		{"org ok", &org, &PartyTypesAllowed{Organisation: true}, true},
		{"org without unit type is a main unit", &orgNoUnit, &PartyTypesAllowed{Organisation: true}, true},
		{"org not ok", &org, &PartyTypesAllowed{Person: true}, false},
		{"sub unit ok", &sub, &PartyTypesAllowed{SubUnit: true}, true},
		{"sub unit is not an organisation", &sub, &PartyTypesAllowed{Organisation: true}, false},
		{"trimmed AAFY is a sub unit", &subPadded, &PartyTypesAllowed{SubUnit: true}, true},
		{"kbo ok", &kbo, &PartyTypesAllowed{BankruptcyEstate: true}, true},
		{"kbo counts as main unit for Organisation", &kbo, &PartyTypesAllowed{Organisation: true}, true},
		{"kbo not ok", &kbo, &PartyTypesAllowed{SubUnit: true}, false},
		{"SubUnit type name is never allowed", &unknownKind, all, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsPartyAllowedToInstantiate(tc.p, tc.allowed); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFilterByAllowedPartyTypes(t *testing.T) {
	allowed := &PartyTypesAllowed{Organisation: true, SubUnit: false, Person: false}
	t.Run("allowed parent without allowed children gets an empty child list", func(t *testing.T) {
		in := []register.Party{party(1, register.PartyTypeOrganisation, "AS", party(2, register.PartyTypeOrganisation, "BEDR"))}
		out := FilterByAllowedPartyTypes(in, allowed)
		if !reflect.DeepEqual(ids(out), []int{1}) || out[0].ChildParties == nil || len(out[0].ChildParties) != 0 {
			t.Errorf("out = %+v", out)
		}
		// like .NET the input was changed in place
		if len(in[0].ChildParties) != 0 {
			t.Errorf("input children = %v, .NET empties them", in[0].ChildParties)
		}
	})
	t.Run("allowed parent keeps only allowed children", func(t *testing.T) {
		in := []register.Party{party(1, register.PartyTypeOrganisation, "AS",
			party(2, register.PartyTypeOrganisation, "BEDR"), party(3, register.PartyTypeOrganisation, "AS"))}
		out := FilterByAllowedPartyTypes(in, allowed)
		if !reflect.DeepEqual(ids(out[0].ChildParties), []int{3}) || out[0].OnlyHierarchyElementWithNoAccess {
			t.Errorf("out = %+v", out)
		}
	})
	t.Run("disallowed parent with allowed child is a hierarchy element", func(t *testing.T) {
		in := []register.Party{party(1, register.PartyTypePerson, "", party(2, register.PartyTypeOrganisation, "AS"))}
		out := FilterByAllowedPartyTypes(in, allowed)
		if len(out) != 1 || !out[0].OnlyHierarchyElementWithNoAccess || !reflect.DeepEqual(ids(out[0].ChildParties), []int{2}) {
			t.Errorf("out = %+v", out)
		}
		if !in[0].OnlyHierarchyElementWithNoAccess {
			t.Error(".NET sets the flag on the shared object")
		}
	})
	t.Run("dropped party is left untouched", func(t *testing.T) {
		in := []register.Party{party(1, register.PartyTypePerson, "", party(2, register.PartyTypePerson, ""))}
		out := FilterByAllowedPartyTypes(in, allowed)
		if len(out) != 0 || len(in[0].ChildParties) != 1 || in[0].OnlyHierarchyElementWithNoAccess {
			t.Errorf("out = %+v, in = %+v", out, in)
		}
	})
	t.Run("party without child list keeps nil children only when dropped", func(t *testing.T) {
		out := FilterByAllowedPartyTypes([]register.Party{party(1, register.PartyTypeOrganisation, "AS")}, allowed)
		if len(out) != 1 || out[0].ChildParties == nil {
			t.Errorf("out = %+v", out)
		}
	})
	t.Run("nil inputs give an empty, non-nil list", func(t *testing.T) {
		if out := FilterByAllowedPartyTypes(nil, allowed); out == nil || len(out) != 0 {
			t.Errorf("nil parties: %v", out)
		}
		in := []register.Party{party(1, register.PartyTypePerson, "")}
		if out := FilterByAllowedPartyTypes(in, nil); out == nil || len(out) != 0 {
			t.Errorf("nil allowed: %v (.NET returns an empty list)", out)
		}
	})
}

func TestContainsPartyWithAccessAndFind(t *testing.T) {
	hier := party(10, register.PartyTypeOrganisation, "AS", party(11, register.PartyTypeOrganisation, "BEDR", party(12, register.PartyTypeOrganisation, "BEDR")))
	hier.OnlyHierarchyElementWithNoAccess = true
	list := []register.Party{party(1, register.PartyTypePerson, ""), hier}
	for id, want := range map[int]bool{1: true, 10: false, 11: true, 12: true, 99: false} {
		if got := ContainsPartyWithAccess(list, id); got != want {
			t.Errorf("ContainsPartyWithAccess(%d) = %v, want %v", id, got, want)
		}
	}
	if p := FindParty(list, 11); p == nil || p.PartyID != 11 {
		t.Errorf("FindParty child = %v", p)
	}
	if FindParty(list, 12) != nil {
		t.Error("FindParty only looks one level down, like .NET")
	}
	if p := FindParty(list, 1); p == nil || p.PartyID != 1 || FindParty(nil, 1) != nil {
		t.Error("FindParty top level / nil")
	}
}

func TestResolveSelectedPartyID(t *testing.T) {
	tests := []struct {
		name       string
		cookies    []string
		wantID     int
		wantUnused bool
	}{
		{"no cookie", nil, 100, false},
		{"one cookie", []string{"200"}, 200, false},
		{"agreeing copies", []string{"200", "200"}, 200, false},
		{"conflicting copies", []string{"200", "300"}, 100, true},
		{"not a number", []string{"not-a-number"}, 100, true},
		{"decimal", []string{"1.5"}, 100, true},
		{"empty value", []string{""}, 100, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			id, unusable := ResolveSelectedPartyID(tc.cookies, 100)
			if id != tc.wantID || unusable != tc.wantUnused {
				t.Errorf("got %d, %v; want %d, %v", id, unusable, tc.wantID, tc.wantUnused)
			}
		})
	}
}

// --- LoadUserDetails, modelled on Altinn.App.Core.Tests Features/Auth/PartySelectionTests.cs ---

const (
	userPartyID = 100
	orgPartyID  = 200
	unknownID   = 999
)

func detailsFixture() (Deps, *register.Fake, *Fake, *profile.Fake) {
	user := register.Party{PartyID: userPartyID, PartyTypeName: register.PartyTypePerson, Name: "User"}
	org := register.Party{PartyID: orgPartyID, PartyTypeName: register.PartyTypeOrganisation, UnitType: sp("AS"), Name: "Org"}
	reg := register.NewFake(&user, &org)
	am := NewFake(user, org)
	prof := profile.NewFake(&profile.UserProfile{UserID: 1, PartyID: userPartyID, Party: &user})
	return Deps{Profile: prof, Register: reg, Parties: am}, reg, am, prof
}

func input(selected int, unusable bool) UserInput {
	return UserInput{Token: "tok", UserID: 1, TokenPartyID: userPartyID, SelectedPartyID: selected, SelectionUnusable: unusable,
		PartyTypesAllowed: &PartyTypesAllowed{Person: true, Organisation: true}}
}

func TestLoadUserDetails(t *testing.T) {
	ctx := context.Background()

	t.Run("own party", func(t *testing.T) {
		deps, reg, _, _ := detailsFixture()
		d, err := LoadUserDetails(ctx, deps, input(userPartyID, false), true)
		if err != nil {
			t.Fatal(err)
		}
		if !d.RepresentsSelf || d.CanRepresent == nil || !*d.CanRepresent || d.SelectedParty.PartyID != userPartyID {
			t.Errorf("details = %+v", d)
		}
		if len(reg.GetCalls) != 0 {
			t.Error("the user's own party comes from the profile, no Register call")
		}
		if !reflect.DeepEqual(ids(d.PartiesAllowedToInstantiate), []int{userPartyID, orgPartyID}) {
			t.Errorf("allowed = %v", ids(d.PartiesAllowedToInstantiate))
		}
	})

	t.Run("other party the user can act for", func(t *testing.T) {
		deps, reg, am, _ := detailsFixture()
		d, err := LoadUserDetails(ctx, deps, input(orgPartyID, false), true)
		if err != nil {
			t.Fatal(err)
		}
		if d.RepresentsSelf || d.CanRepresent == nil || !*d.CanRepresent || d.SelectedParty.PartyID != orgPartyID {
			t.Errorf("details = %+v", d)
		}
		if !reflect.DeepEqual(reg.GetCalls, []int{orgPartyID}) || !reflect.DeepEqual(am.Tokens, []string{"tok"}) {
			t.Errorf("calls = %v %v", reg.GetCalls, am.Tokens)
		}
	})

	t.Run("not validated unless asked", func(t *testing.T) {
		deps, _, _, _ := detailsFixture()
		d, _ := LoadUserDetails(ctx, deps, input(orgPartyID, false), false)
		if d.CanRepresent != nil {
			t.Errorf("CanRepresent = %v, want nil", *d.CanRepresent)
		}
	})

	t.Run("party not in the list", func(t *testing.T) {
		deps, reg, _, _ := detailsFixture()
		reg.Parties[777] = &register.Party{PartyID: 777, PartyTypeName: register.PartyTypeOrganisation}
		d, _ := LoadUserDetails(ctx, deps, input(777, false), true)
		if d.CanRepresent == nil || *d.CanRepresent || d.SelectedParty.PartyID != 777 {
			t.Errorf("details = %+v", d)
		}
	})

	t.Run("unresolvable selection falls back to the user's party", func(t *testing.T) {
		deps, reg, _, _ := detailsFixture()
		d, err := LoadUserDetails(ctx, deps, input(unknownID, false), true)
		if err != nil {
			t.Fatal(err)
		}
		if d.CanRepresent == nil || *d.CanRepresent || d.RepresentsSelf || d.SelectedParty.PartyID != userPartyID || len(reg.GetCalls) != 1 {
			t.Errorf("details = %+v", d)
		}
	})

	t.Run("unusable cookie, still the user's party", func(t *testing.T) {
		deps, _, _, _ := detailsFixture()
		d, _ := LoadUserDetails(ctx, deps, input(userPartyID, true), true)
		if d.CanRepresent == nil || *d.CanRepresent || d.RepresentsSelf || d.SelectedParty.PartyID != userPartyID {
			t.Errorf("details = %+v", d)
		}
	})

	t.Run("transient Register failure is an error", func(t *testing.T) {
		deps, reg, _, _ := detailsFixture()
		reg.Err = errors.New("connection reset")
		if _, err := LoadUserDetails(ctx, deps, input(orgPartyID, false), true); !errors.Is(err, ErrNoUserDetails) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("authorized parties unavailable", func(t *testing.T) {
		deps, _, am, _ := detailsFixture()
		am.Err = errors.New("503")
		d, err := LoadUserDetails(ctx, deps, input(orgPartyID, false), true)
		if err != nil {
			t.Fatal(err)
		}
		if d.CanRepresent != nil || !reflect.DeepEqual(ids(d.Parties), []int{userPartyID}) {
			t.Errorf("CanRepresent = %v, parties = %v: unvalidated and only the user's party expected", d.CanRepresent, ids(d.Parties))
		}
	})

	t.Run("profile problems", func(t *testing.T) {
		deps, _, _, prof := detailsFixture()
		prof.Profiles[1].Party = nil
		if _, err := LoadUserDetails(ctx, deps, input(userPartyID, false), true); !errors.Is(err, ErrNoUserDetails) {
			t.Errorf("profile without party: %v", err)
		}
		delete(prof.Profiles, 1)
		if _, err := LoadUserDetails(ctx, deps, input(userPartyID, false), true); !errors.Is(err, ErrNoUserDetails) {
			t.Errorf("no profile: %v", err)
		}
	})

	t.Run("cancelled", func(t *testing.T) {
		deps, _, _, _ := detailsFixture()
		c, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := LoadUserDetails(c, deps, input(orgPartyID, false), true); err == nil {
			t.Error("want error")
		}
	})
}

func TestValidateInstantiation(t *testing.T) {
	deps, reg, am, _ := detailsFixture()
	person := register.Party{PartyID: 300, PartyTypeName: register.PartyTypePerson}
	reg.Parties[300] = &person
	am.Parties = append(am.Parties, person)

	// Only organisations may instantiate: the user's own person party can be represented but is not allowed.
	in := input(userPartyID, false)
	in.PartyTypesAllowed = &PartyTypesAllowed{Organisation: true}
	d, err := LoadUserDetails(context.Background(), deps, in, false)
	if err != nil {
		t.Fatal(err)
	}

	if v := d.ValidateInstantiation(orgPartyID); !v.Valid || v.Message != "" {
		t.Errorf("org: %+v", v)
	}
	v := d.ValidateInstantiation(300)
	if v.Valid || v.Message != "The supplied party is not allowed to instantiate the application" || !reflect.DeepEqual(ids(v.ValidParties), []int{orgPartyID}) {
		t.Errorf("person: %+v", v)
	}
	v = d.ValidateInstantiation(unknownID)
	if v.Valid || v.Message != "The user does not represent the supplied party" {
		t.Errorf("unknown: %+v", v)
	}
	if !d.CanRepresentParty(userPartyID) || d.CanInstantiateAsParty(userPartyID) {
		t.Error("the user's own party is always representable, here not allowed to instantiate")
	}
}

func TestFakeReturnsIndependentCopies(t *testing.T) {
	f := NewFake(party(1, register.PartyTypeOrganisation, "AS", party(2, register.PartyTypeOrganisation, "BEDR")))
	a, _ := f.GetAuthorizedParties(context.Background(), "t")
	a[0].ChildParties[0].PartyID = 42
	b, _ := f.GetAuthorizedParties(context.Background(), "t")
	if b[0].ChildParties[0].PartyID != 2 {
		t.Error("Fake must not share children between calls")
	}
	f.Err = errors.New("x")
	if _, err := f.GetAuthorizedParties(context.Background(), "t"); err == nil {
		t.Error("Err must be returned")
	}
}
