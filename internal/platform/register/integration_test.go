//go:build integration

package register

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"testing"
)

// Run with: go test -tags integration ./internal/platform/register (needs the localtest-v2 stack, see docs/m0-localtest-runbook.md).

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
		t.Skipf("no test user 30001 (register an app with testData first): %d", resp.StatusCode)
	}
	return string(b)
}

func TestIntegrationGetParty(t *testing.T) {
	token := userToken(t)
	c, _ := New(Config{BaseURL: stack() + "/register/api/v1/"})
	p, err := c.GetParty(context.Background(), token, 530001)
	if err != nil {
		t.Fatal(err)
	}
	if p.PartyID != 530001 || p.PartyTypeName != PartyTypePerson || p.Name == "" || p.SSN == nil || p.Person == nil {
		t.Errorf("party = %+v", p)
	}
	if _, err := c.GetParty(context.Background(), token, 999); !errors.Is(err, ErrPartyNotFound) {
		t.Errorf("unknown party: %v", err)
	}
}

func TestIntegrationLookupParty(t *testing.T) {
	token := userToken(t)
	c, _ := New(Config{BaseURL: stack() + "/register/api/v1/"})
	own, err := c.GetParty(context.Background(), token, 530001)
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.LookupParty(context.Background(), token, Lookup{SSN: *own.SSN})
	if err != nil || p.PartyID != 530001 {
		t.Errorf("lookup by ssn: %+v, %v", p, err)
	}
	var se *StatusError
	if _, err := c.LookupParty(context.Background(), token, Lookup{OrgNo: "910000000"}); !errors.As(err, &se) || se.Status != 404 {
		t.Errorf("unknown org: %v", err)
	}
}
