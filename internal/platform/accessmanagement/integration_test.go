//go:build integration

package accessmanagement

import (
	"context"
	"io"
	"net/http"
	"os"
	"testing"

	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
)

// Run with: go test -tags integration ./internal/platform/accessmanagement (needs the localtest-v2 stack, see
// docs/m0-localtest-runbook.md). The stack's authorized parties come from the test data of the registered app.

func stack() string {
	if v := os.Getenv("LOCALTEST_URL"); v != "" {
		return v
	}
	return "http://local.altinn.cloud:8000"
}

func userToken(t *testing.T) string {
	t.Helper()
	resp, err := http.Get(stack() + "/Home/GetTestUserToken/30001?authenticationLevel=3")
	if err != nil {
		t.Skipf("localtest stack not reachable: %v", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Skipf("no test user 30001: %d", resp.StatusCode)
	}
	return string(b)
}

func TestIntegrationAuthorizedParties(t *testing.T) {
	token := userToken(t)
	c, _ := New(Config{BaseURL: stack() + "/accessmanagement/api/v1/"})
	parties, err := c.GetAuthorizedParties(context.Background(), token)
	if err != nil {
		t.Fatal(err)
	}
	if len(parties) == 0 || parties[0].PartyID != 530001 || parties[0].PartyTypeName != register.PartyTypePerson {
		t.Fatalf("parties = %+v", parties)
	}
	if _, err := c.GetAuthorizedParties(context.Background(), ""); err == nil {
		t.Error("the emulation answers 401 without a user token")
	}
}

func TestIntegrationLoadUserDetails(t *testing.T) {
	token := userToken(t)
	reg, _ := register.New(register.Config{BaseURL: stack() + "/register/api/v1/"})
	prof, _ := profile.New(profile.Config{BaseURL: stack() + "/profile/api/v1/"})
	am, _ := New(Config{BaseURL: stack() + "/accessmanagement/api/v1/"})
	d, err := LoadUserDetails(context.Background(), Deps{Profile: prof, Register: reg, Parties: am},
		UserInput{Token: token, UserID: 30001, TokenPartyID: 530001, SelectedPartyID: 530001,
			PartyTypesAllowed: &PartyTypesAllowed{Person: true, Organisation: true}}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !d.RepresentsSelf || d.CanRepresent == nil || !*d.CanRepresent || d.UserParty.PartyID != 530001 ||
		len(d.PartiesAllowedToInstantiate) == 0 || !d.CanInstantiateAsParty(530001) || d.Profile.Language() == "" {
		t.Errorf("details = %+v", d)
	}
	if v := d.ValidateInstantiation(530001); !v.Valid {
		t.Errorf("validation = %+v", v)
	}
}
