//go:build integration

package profile

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"testing"
)

// Run with: go test -tags integration ./internal/platform/profile (needs the localtest-v2 stack, see docs/m0-localtest-runbook.md).

func stack() string {
	if v := os.Getenv("LOCALTEST_URL"); v != "" {
		return v
	}
	return "http://local.altinn.cloud:8000"
}

func TestIntegrationGetUserProfile(t *testing.T) {
	resp, err := http.Get(stack() + "/Home/GetTestUserToken/30001?authenticationLevel=3")
	if err != nil {
		t.Skipf("localtest stack not reachable: %v", err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Skipf("no test user 30001: %d", resp.StatusCode)
	}
	c, _ := New(Config{BaseURL: stack() + "/profile/api/v1/"})
	p, err := c.GetUserProfile(context.Background(), string(b), 30001)
	if err != nil {
		t.Fatal(err)
	}
	if p.UserID != 30001 || p.PartyID != 530001 || p.Party == nil || p.UserType != UserTypeSSNIdentified || p.Language() == "" {
		t.Errorf("profile = %+v", p)
	}
	if _, err := c.GetUserProfile(context.Background(), string(b), 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown user: %v", err)
	}
}
