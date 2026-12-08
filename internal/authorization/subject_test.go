package authorization

import (
	"encoding/base64"
	"reflect"
	"testing"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

func TestClaimsFromToken(t *testing.T) {
	tok := testToken(`{"iss":"I","a":"x","n":3,"f":1.5,"b":true,"nul":null,"arr":["p","q"],"o":{"k":"v"}}`)
	got, err := ClaimsFromToken(tok)
	if err != nil {
		t.Fatal(err)
	}
	want := []Claim{
		{"iss", "I", "I"}, {"a", "x", "I"}, {"n", "3", "I"}, {"f", "1.5", "I"}, {"b", "true", "I"},
		{"arr", "p", "I"}, {"arr", "q", "I"}, {"o", `{"k":"v"}`, "I"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}

	got, _ = ClaimsFromToken(testToken(`{"x":"y"}`))
	if got[0].Issuer != "LOCAL AUTHORITY" {
		t.Errorf("issuer = %q", got[0].Issuer)
	}
}

func TestClaimsFromTokenErrors(t *testing.T) {
	for _, tok := range []string{"", "abc", "a.!!!.c", testToken(`[1]`), testToken(`{`), "a." + b64("not json") + ".c"} {
		if _, err := ClaimsFromToken(tok); err == nil {
			t.Errorf("%q: want error", tok)
		}
	}
}

func TestSubjectAttributesPriority(t *testing.T) {
	c := func(typ, val string) Claim { return Claim{typ, val, "i"} }
	ids := func(claims ...Claim) []string {
		var out []string
		for _, a := range SubjectAttributes(claims) {
			out = append(out, a.AttributeID)
		}
		return out
	}
	tests := []struct {
		name   string
		claims []Claim
		want   []string
	}{
		{"person uuid wins", []Claim{c(attrUserID, "1"), c(attrPersonUUID, "u"), c(attrPartyID, "2")}, []string{attrPersonUUID}},
		{"user id before party id", []Claim{c(attrPartyID, "2"), c(attrUserID, "1")}, []string{attrUserID}},
		{"party id alone", []Claim{c(attrPartyID, "2")}, []string{attrPartyID}},
		{"urn passthrough keeps order, identity last", []Claim{c(attrUserID, "1"), c("urn:x:a", "1"), c("urn:x:b", "2"), c("notaurn", "3")},
			[]string{"urn:x:a", "urn:x:b", attrUserID}},
		{"legacy org number gives both", []Claim{c(claimOrgNumberCamel, "9")}, []string{attrOrgNumberLegacy, attrOrgNumber}},
		{"new org format cancels legacy", []Claim{c(claimOrgNumberCamel, "9"), c(attrOrgNumber, "9")}, []string{attrOrgNumber}},
		{"scope each", []Claim{c("scope", "a b"), c("scope", "c")}, []string{attrScope, attrScope}},
		{"sid once", []Claim{c("jti", "j"), c("sid", "s")}, []string{attrSessionID}},
		{"resource claim lands in the party id slot", []Claim{c(attrResource, "r")}, []string{attrResource}},
		{"nothing", nil, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ids(tc.claims...); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSystemUserDiscardsEverythingElse(t *testing.T) {
	details := `{"type":"urn:altinn:systemuser","systemuser_id":["sys-1","sys-2"]}`
	claims := []Claim{{"scope", "s", "i"}, {"authorization_details", details, "i"}, {attrUserID, "1", "i"}}
	// userid ranks above the system user, so the system user is NOT used when both exist (.NET order of the else-if chain)
	if got := SubjectAttributes(claims); len(got) != 2 || got[1].AttributeID != attrUserID {
		t.Errorf("with user id: %+v", got)
	}
	got := SubjectAttributes(claims[:2])
	if len(got) != 1 || got[0].AttributeID != attrSystemUserUUID || *got[0].Value != "sys-1" {
		t.Errorf("system user: %+v", got)
	}
	if !IsSystemUser(claims) {
		t.Error("IsSystemUser")
	}
	for _, bad := range []string{`{"type":"other","systemuser_id":["x"]}`, `{"type":"urn:altinn:systemuser"}`, `{"type":"urn:altinn:systemuser","systemuser_id":[]}`, `nope`} {
		if IsSystemUser([]Claim{{"authorization_details", bad, "i"}}) {
			t.Errorf("%s must not be a system user", bad)
		}
	}
}

func TestConsumerOrgNumber(t *testing.T) {
	tests := []struct {
		in   string
		want string // "" = nil
	}{
		{`{"authority":"iso6523-actorid-upis","ID":"0192:991825827"}`, "991825827"},
		{`{"authority":"other","ID":"0192:991825827"}`, ""},
		{`{"authority":"iso6523-actorid-upis","ID":"991825827"}`, ""},
		{`{"authority":"iso6523-actorid-upis","ID":"a:b:c"}`, ""},
		{`{"authority":"iso6523-actorid-upis","ID":"0192: "}`, ""},
		{`{"authority":"iso6523-actorid-upis"}`, ""},
		{`{"authority":"iso6523-actorid-upis","ID":"0192:1"} trailing`, ""},
		{``, ""},
		{`not json`, ""},
	}
	for _, tc := range tests {
		got := consumerOrgNumber(tc.in)
		if (tc.want == "") != (got == nil) || (got != nil && *got != tc.want) {
			t.Errorf("%q: got %v, want %q", tc.in, got, tc.want)
		}
	}
}

func TestBuildRequestValidation(t *testing.T) {
	if _, err := BuildRequest(nil, Request{}); err == nil {
		t.Error("empty action: want error")
	}
	for _, id := range []string{"", "noslash", "/app", "org/", "a/b/c"} {
		if _, err := BuildMultiRequest(nil, InstanceRef{AppID: id}, []string{"read"}); err == nil {
			t.Errorf("app id %q: want error", id)
		}
	}
}

func TestResourceBlankValuesAreLeftOut(t *testing.T) {
	root, _ := BuildRequest(nil, Request{Action: "read", PartyID: 7, Org: "ttd"})
	var ids []string
	for _, a := range root.Request.Resource[0].Attribute {
		ids = append(ids, a.AttributeID)
	}
	if want := []string{attrPartyID, attrOrg}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
}

func TestMarshalEscapesLikeDotNet(t *testing.T) {
	// a-ring (U+00E5) and a grinning face (U+1F600) written as UTF-8 bytes
	in := "a\"b\\c/d<e>&'+`" + "\xc3\xa5" + "\xf0\x9f\x98\x80" + "\t\n\x01\x7f"
	got, err := Marshal(map[string]string{"k": in})
	if err != nil {
		t.Fatal(err)
	}
	u := func(hex string) string { return "\\" + "u" + hex }
	want := `{"k":"a` + u("0022") + `b\\c/d` + u("003C") + `e` + u("003E") + u("0026") + u("0027") + u("002B") + u("0060") +
		u("00E5") + u("D83D") + u("DE00") + `\t\n` + u("0001") + u("007F") + `"}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
