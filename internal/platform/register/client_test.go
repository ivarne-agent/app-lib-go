package register

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/httpx"
)

type seen struct {
	method, path, rawQuery string
	header                 http.Header
	body                   string
}

func server(t *testing.T, status int, response string) (*httptest.Server, *seen) {
	t.Helper()
	s := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*s = seen{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Clone(), string(b)}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, response)
	}))
	t.Cleanup(srv.Close)
	return srv, s
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGetParty(t *testing.T) {
	srv, s := server(t, 200, fixture(t, "party-person.json"))
	c, err := New(Config{BaseURL: srv.URL + "/register/api/v1/", SubscriptionKey: "k",
		PlatformAccessToken: func(context.Context) (string, error) { return "pat-1", nil }})
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.GetParty(context.Background(), "user-jwt", 530001)
	if err != nil {
		t.Fatal(err)
	}
	if s.method != "GET" || s.path != "/register/api/v1/parties/530001" || s.rawQuery != "" || s.body != "" {
		t.Errorf("request = %+v", s)
	}
	for k, want := range map[string]string{"Authorization": "Bearer user-jwt", "Accept": "application/json",
		"Ocp-Apim-Subscription-Key": "k", "PlatformAccessToken": "pat-1"} {
		if got := s.header.Get(k); got != want {
			t.Errorf("header %s = %q, want %q", k, got, want)
		}
	}
	if p.PartyID != 530001 || p.PartyTypeName != PartyTypePerson || *p.SSN != "01019050188" || p.Name != "Gunnar Skjema" ||
		p.Person == nil || p.Person.LastName != "Skjema" || p.Organization != nil || p.ChildParties != nil {
		t.Errorf("party = %+v", p)
	}
}

func TestGetPartyOmitsOptionalHeaders(t *testing.T) {
	srv, s := server(t, 200, fixture(t, "party-person.json"))
	c, _ := New(Config{BaseURL: srv.URL})
	if _, err := c.GetParty(context.Background(), "", 1); err != nil {
		t.Fatal(err)
	}
	if s.path != "/parties/1" {
		t.Errorf("path = %s", s.path)
	}
	for _, k := range []string{"Authorization", "Ocp-Apim-Subscription-Key", "PlatformAccessToken"} {
		if v := s.header.Get(k); v != "" {
			t.Errorf("header %s = %q", k, v)
		}
	}
}

func TestGetPartyStatuses(t *testing.T) {
	for _, tc := range []struct {
		status   int
		notFound bool
	}{{401, true}, {404, true}, {400, true}, {403, false}, {500, false}, {503, false}} {
		srv, _ := server(t, tc.status, "nope")
		c, _ := New(Config{BaseURL: srv.URL})
		_, err := c.GetParty(context.Background(), "t", 5)
		var se *StatusError
		switch {
		case tc.notFound && !errors.Is(err, ErrPartyNotFound):
			t.Errorf("%d: err = %v, want ErrPartyNotFound", tc.status, err)
		case !tc.notFound && (!errors.As(err, &se) || se.Status != tc.status):
			t.Errorf("%d: err = %v, want *StatusError", tc.status, err)
		}
	}
}

// TestGetPartyUnchecked: .NET's RegisterClient.GetPartyListUnchecked request (POST parties/partylist?fetchSubUnits=true
// with [id], user token and PlatformAccessToken). A real Register serves someone else's party here and refuses it on
// GET parties/{id} (probed on the full localtest stack).
func TestGetPartyUnchecked(t *testing.T) {
	srv, s := server(t, 200, "["+fixture(t, "party-person.json")+"]")
	c, _ := New(Config{BaseURL: srv.URL + "/register/api/v1/", PlatformAccessToken: func(context.Context) (string, error) { return "pat-1", nil }})
	p, err := c.GetPartyUnchecked(context.Background(), "user-jwt", 530001)
	if err != nil {
		t.Fatal(err)
	}
	if s.method != "POST" || s.path != "/register/api/v1/parties/partylist" || s.rawQuery != "fetchSubUnits=true" || s.body != "[530001]" {
		t.Errorf("request = %+v", s)
	}
	if s.header.Get("Authorization") != "Bearer user-jwt" || s.header.Get("PlatformAccessToken") != "pat-1" ||
		s.header.Get("Content-Type") != "application/json" {
		t.Errorf("headers = %v", s.header)
	}
	if p.PartyID != 530001 || p.Name != "Gunnar Skjema" {
		t.Errorf("party = %+v", p)
	}

	for _, tc := range []struct {
		status   int
		body     string
		notFound bool
	}{{200, "[]", true}, {200, "[" + fixture(t, "party-person.json") + "]", true}, {404, "nope", true}, {401, "nope", false}, {400, "nope", false}, {500, "nope", false}} {
		srv, _ := server(t, tc.status, tc.body)
		c, _ := New(Config{BaseURL: srv.URL})
		_, err := c.GetPartyUnchecked(context.Background(), "t", 5) // the fixture is 530001, not 5
		var se *StatusError
		switch {
		case tc.notFound && !errors.Is(err, ErrPartyNotFound):
			t.Errorf("%d %s: err = %v, want ErrPartyNotFound", tc.status, tc.body[:2], err)
		case !tc.notFound && (!errors.As(err, &se) || se.Status != tc.status):
			t.Errorf("%d: err = %v, want *StatusError", tc.status, err)
		}
	}
}

func TestLookupParty(t *testing.T) {
	srv, s := server(t, 200, fixture(t, "party-person.json"))
	c, _ := New(Config{BaseURL: srv.URL + "/register/api/v1"})
	if _, err := c.LookupParty(context.Background(), "tok", Lookup{OrgNo: "910000000"}); err != nil {
		t.Fatal(err)
	}
	if s.method != "POST" || s.path != "/register/api/v1/parties/lookup" {
		t.Errorf("request = %+v", s)
	}
	if got := s.header.Get("Content-Type"); got != "application/json" {
		t.Errorf("content type = %q", got)
	}
	if s.body != `{"ssn":null,"orgNo":"910000000"}` {
		t.Errorf("body = %s", s.body)
	}
	if _, err := c.LookupParty(context.Background(), "tok", Lookup{SSN: "01019050188"}); err != nil {
		t.Fatal(err)
	}
	if s.body != `{"ssn":"01019050188","orgNo":null}` {
		t.Errorf("body = %s", s.body)
	}
}

func TestLookupPartyFailure(t *testing.T) {
	for _, status := range []int{401, 404, 500} {
		srv, _ := server(t, status, "problem")
		c, _ := New(Config{BaseURL: srv.URL})
		_, err := c.LookupParty(context.Background(), "t", Lookup{OrgNo: "1"})
		var se *StatusError
		if !errors.As(err, &se) || se.Status != status || se.Body != "problem" {
			t.Errorf("%d: err = %v", status, err)
		}
	}
}

func TestBadBodyAndTransportErrors(t *testing.T) {
	srv, _ := server(t, 200, "<html>")
	c, _ := New(Config{BaseURL: srv.URL})
	if _, err := c.GetParty(context.Background(), "t", 1); err == nil {
		t.Error("undecodable body: want error")
	}
	srv.Close()
	if _, err := c.GetParty(context.Background(), "t", 1); err == nil {
		t.Error("closed server: want error")
	}
	if _, err := New(Config{}); err == nil {
		t.Error("missing BaseURL: want error")
	}
	c, _ = New(Config{BaseURL: "http://x", PlatformAccessToken: func(context.Context) (string, error) { return "", errors.New("no key") }})
	if _, err := c.GetParty(context.Background(), "t", 1); err == nil {
		t.Error("PAT error must surface")
	}
}

func TestPartyTypeJSON(t *testing.T) {
	var p struct{ T PartyType }
	for in, want := range map[string]PartyType{`{"T":1}`: PartyTypePerson, `{"T":"Organisation"}`: PartyTypeOrganisation,
		`{"T":"organization"}`: PartyTypeOrganisation, `{"T":"SelfIdentified"}`: PartyTypeSelfIdentified, `{"T":"3"}`: PartyTypeSelfIdentified,
		`{"T":"SubUnit"}`: PartyTypeSubUnit, `{"T":5}`: PartyTypeBankruptcyEstate} {
		if err := json.Unmarshal([]byte(in), &p); err != nil || p.T != want {
			t.Errorf("%s: %v, %v", in, p.T, err)
		}
	}
	if err := json.Unmarshal([]byte(`{"T":"Martian"}`), &p); err == nil {
		t.Error("unknown name: want error")
	}
	out, _ := json.Marshal(Party{PartyTypeName: PartyTypeOrganisation})
	if !json.Valid(out) || !reflect.DeepEqual(mustMap(out)["partyTypeName"], float64(2)) {
		t.Errorf("party type must marshal as a number: %s", out)
	}
}

func mustMap(b []byte) map[string]any {
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return m
}

func TestOwnerOf(t *testing.T) {
	tests := []struct {
		name string
		p    Party
		ext  *string
		want instance.InstanceOwner
	}{
		{"person", Party{PartyID: 1, SSN: new("01019050188"), PartyTypeName: PartyTypePerson}, nil, instance.InstanceOwner{PartyID: "1", PersonNumber: "01019050188"}},
		{"organisation", Party{PartyID: 2, OrgNumber: new("910000000")}, nil, instance.InstanceOwner{PartyID: "2", OrganisationNumber: "910000000"}},
		{"ssn wins over org number", Party{PartyID: 3, SSN: new("1"), OrgNumber: new("2")}, nil, instance.InstanceOwner{PartyID: "3", PersonNumber: "1"}},
		{"self-identified from profile", Party{PartyID: 4, PartyTypeName: PartyTypeSelfIdentified, Name: "ola"}, new("urn:x:ola"),
			instance.InstanceOwner{PartyID: "4", Username: "ola", ExternalIdentifier: "urn:x:ola"}},
		{"self-identified, empty profile identity stays empty", Party{PartyID: 4, PartyTypeName: PartyTypeSelfIdentified, Name: "ola"}, new(""),
			instance.InstanceOwner{PartyID: "4", Username: "ola"}},
		{"self-identified legacy name", Party{PartyID: 5, PartyTypeName: PartyTypeSelfIdentified, Name: "ola"}, nil,
			instance.InstanceOwner{PartyID: "5", Username: "ola", ExternalIdentifier: "urn:altinn:person:legacy-selfidentified:ola"}},
		{"self-identified email name", Party{PartyID: 6, PartyTypeName: PartyTypeSelfIdentified, Name: "epost:a@b.no"}, nil,
			instance.InstanceOwner{PartyID: "6", Username: "epost:a@b.no", ExternalIdentifier: "urn:altinn:person:idporten-email:a@b.no"}},
		{"unknown kind", Party{PartyID: 7, Name: "x"}, nil, instance.InstanceOwner{PartyID: "7"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := OwnerOf(&tc.p, tc.ext); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestMasking(t *testing.T) {
	for in, want := range map[string]string{"": "", "123": "***", "123456": "******", "01019050188": "010190*****"} {
		if got := MaskSSN(in); got != want {
			t.Errorf("MaskSSN(%q) = %q, want %q", in, got, want)
		}
	}
	orig := Party{SSN: new("01019050188"), Person: &Person{SSN: "01019050188"},
		ChildParties: []Party{{SSN: new("02029050188")}}}
	m := MaskParty(orig)
	if *m.SSN != "010190*****" || m.Person.SSN != "010190*****" || *m.ChildParties[0].SSN != "020290*****" {
		t.Errorf("masked = %+v", m)
	}
	if *orig.SSN != "01019050188" || orig.Person.SSN != "01019050188" || *orig.ChildParties[0].SSN != "02029050188" {
		t.Error("MaskParty must not change its input")
	}
}

func TestFake(t *testing.T) {
	f := NewFake(&Party{PartyID: 1, SSN: new("11")}, &Party{PartyID: 2, OrgNumber: new("22")})
	ctx := context.Background()
	if p, err := f.GetParty(ctx, "t", 1); err != nil || p.PartyID != 1 {
		t.Errorf("GetParty: %v, %v", p, err)
	}
	if _, err := f.GetParty(ctx, "t", 9); !errors.Is(err, ErrPartyNotFound) {
		t.Errorf("unknown: %v", err)
	}
	if p, err := f.LookupParty(ctx, "t", Lookup{OrgNo: "22"}); err != nil || p.PartyID != 2 {
		t.Errorf("lookup org: %v, %v", p, err)
	}
	if p, err := f.LookupParty(ctx, "t", Lookup{SSN: "11"}); err != nil || p.PartyID != 1 {
		t.Errorf("lookup ssn: %v, %v", p, err)
	}
	var se *StatusError
	if _, err := f.LookupParty(ctx, "t", Lookup{OrgNo: "0"}); !errors.As(err, &se) || se.Status != 404 {
		t.Errorf("lookup unknown: %v", err)
	}
	f.Err = errors.New("down")
	if _, err := f.GetParty(ctx, "t", 1); err == nil {
		t.Error("Err must be returned")
	}
	if len(f.GetCalls) != 3 || len(f.LookupCalls) != 3 {
		t.Errorf("calls = %v %v", f.GetCalls, f.LookupCalls)
	}
}

func TestFakeReturnsCopiesSoCallerMutationDoesNotLeak(t *testing.T) {
	f := NewFake(&Party{PartyID: 1, Name: "orig", SSN: new("11"), Person: &Person{Name: "orig"}})
	ctx := context.Background()
	for _, get := range []func() (*Party, error){
		func() (*Party, error) { return f.GetParty(ctx, "t", 1) },
		func() (*Party, error) { return f.LookupParty(ctx, "t", Lookup{SSN: "11"}) },
	} {
		p, err := get()
		if err != nil {
			t.Fatal(err)
		}
		p.Name = "mutated"
		p.Person.Name = "mutated"
		*p.SSN = "mutated"
		q, _ := get()
		if q.Name != "orig" || q.Person.Name != "orig" || *q.SSN != "11" {
			t.Fatalf("second read saw the caller's change: %+v", q)
		}
	}
}

func TestStatusErrorUnwrapsToHTTPXError(t *testing.T) {
	srv, _ := server(t, 403, "no")
	c, _ := New(Config{BaseURL: srv.URL})
	_, err := c.LookupParty(context.Background(), "t", Lookup{OrgNo: "1"})
	var he *httpx.Error
	if !errors.As(err, &he) || he.Status != 403 {
		t.Fatalf("err = %v, want it to unwrap to *httpx.Error", err)
	}
}
