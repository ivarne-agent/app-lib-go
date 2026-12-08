//go:build integration

package authorization

import (
	"context"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/auth"
)

// Integration tests against the running localtest-v2 stack (see docs/m0-localtest-runbook.md). The emulated PDP
// permits everything, so these only prove the wire contract: path, JSON accepted, response parsed and the echoed
// action ids read back. Run with: go test -tags integration ./internal/authorization

func stackURL() string {
	if v := os.Getenv("LOCALTEST_URL"); v != "" {
		return v
	}
	return "http://local.altinn.cloud:8000"
}

func testUserToken(t *testing.T, userID string) string {
	t.Helper()
	resp, err := http.Get(stackURL() + "/Home/GetTestUserToken/" + userID + "?authenticationLevel=3")
	if err != nil {
		t.Skipf("localtest stack not reachable: %v", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Skipf("no test user %s: status %d", userID, resp.StatusCode)
	}
	return string(b)
}

func TestIntegrationPDP(t *testing.T) {
	token := testUserToken(t, "30001")
	c, err := NewClient(Config{BaseURL: stackURL() + "/authorization/api/v1/"})
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(c)
	p := &auth.Principal{Kind: auth.KindUser, UserID: 30001, PartyID: 530001, AuthLevel: 3, Token: token}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	d, err := svc.Authorize(ctx, p, Request{Org: "ttd", App: "go-form-app", Action: "instantiate", PartyID: 530001})
	if err != nil || !d.Authorized {
		t.Fatalf("instantiate: %+v, %v", d, err)
	}

	inst := InstanceRef{ID: "530001/1dd16477-187b-463c-8adf-592c7fa78459", AppID: "ttd/go-form-app", OwnerPartyID: "530001", Task: "Task_1"}
	got, err := svc.AuthorizeActions(ctx, p, inst, []string{"read", "write", "sign"})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"read", "write", "sign"} {
		if !got[a] {
			t.Errorf("action %s not permitted (permit-all PDP): %v", a, got)
		}
	}
}

func TestIntegrationPDPWrongPath(t *testing.T) {
	testUserToken(t, "30001") // skips when the stack is down
	c, _ := NewClient(Config{BaseURL: stackURL() + "/authorization/api/v1/nonexistent/"})
	if _, err := c.Decide(context.Background(), RequestRoot{}); err == nil {
		t.Error("want an error for an unknown path")
	}
}
