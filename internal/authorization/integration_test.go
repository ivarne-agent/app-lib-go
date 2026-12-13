//go:build integration

package authorization

import (
	"context"
	"io"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/auth"
)

// Integration tests against the running localtest-v2 stack (see docs/m0-localtest-runbook.md), in either mode. The
// minimal stack's emulated PDP permits everything, so there they only prove the wire contract: path, JSON accepted,
// response parsed and the echoed action ids read back. The full stack's real PDP evaluates the example policy
// (examples/form-app/App/config/authorization/policy.xml): "sign" is in no rule, and both rules carry a level 3
// obligation. The test tells the two apart by whether "sign" is permitted.
// Run with: go test -tags integration ./internal/authorization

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
	realPDP := !got["sign"]
	t.Logf("real PDP: %v (actions %v)", realPDP, got)
	for _, a := range []string{"read", "write"} {
		if !got[a] {
			t.Errorf("action %s not permitted: %v", a, got)
		}
	}
	if !realPDP {
		return
	}

	// Real PDP only: the level 3 obligation reaches the Decision, which is what the instantiate step-up answers with.
	p2 := &auth.Principal{Kind: auth.KindUser, UserID: 30001, PartyID: 530001, AuthLevel: 2, Token: testUserTokenLevel(t, "30001", 2)}
	d, err = svc.Authorize(ctx, p2, Request{Org: "ttd", App: "go-form-app", Action: "instantiate", PartyID: 530001})
	if err != nil || d.Authorized || d.RequiredAuthenticationLevel != "3" {
		t.Errorf("instantiate at level 2: %+v, %v; want denied with RequiredAuthenticationLevel 3", d, err)
	}
	// Another person's party: a plain deny, no obligation.
	d, err = svc.Authorize(ctx, p, Request{Org: "ttd", App: "go-form-app", Action: "instantiate", PartyID: 530002})
	if err != nil || d.Authorized || d.RequiredAuthenticationLevel != "" {
		t.Errorf("instantiate on 530002: %+v, %v; want a plain deny", d, err)
	}
}

func testUserTokenLevel(t *testing.T, userID string, level int) string {
	t.Helper()
	resp, err := http.Get(stackURL() + "/Home/GetTestUserToken/" + userID + "?authenticationLevel=" + strconv.Itoa(level))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Fatalf("no test user %s at level %d: status %d", userID, level, resp.StatusCode)
	}
	return string(b)
}

func TestIntegrationPDPWrongPath(t *testing.T) {
	testUserToken(t, "30001") // skips when the stack is down
	c, _ := NewClient(Config{BaseURL: stackURL() + "/authorization/api/v1/nonexistent/"})
	if _, err := c.Decide(context.Background(), RequestRoot{}); err == nil {
		t.Error("want an error for an unknown path")
	}
}
