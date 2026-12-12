//go:build integration

// Against the localtest-v2 stack: go test -tags integration ./internal/platform/orgtoken/
// LOCALTEST_URL defaults to http://local.altinn.cloud:8000.
package orgtoken_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/platform/orgtoken"
)

func TestIntegrationLocaltestToken(t *testing.T) {
	base := os.Getenv("LOCALTEST_URL")
	if base == "" {
		base = "http://local.altinn.cloud:8000"
	}
	src, err := orgtoken.NewLocaltest(base, "ttd", nil)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := src.Token(context.Background())
	if err != nil {
		t.Fatalf("token: %v (is the localtest stack running?)", err)
	}
	parts := strings.Split(tok, ".")
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var claims struct {
		Org       string `json:"urn:altinn:org"`
		OrgNumber string `json:"urn:altinn:orgNumber"`
		Method    string `json:"urn:altinn:authenticatemethod"`
		Scope     string `json:"scope"`
		Exp       int64  `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatal(err)
	}
	life := time.Until(time.Unix(claims.Exp, 0))
	if claims.Org != "ttd" || claims.OrgNumber != "991825827" || claims.Method != "maskinporten" ||
		claims.Scope != strings.Join(orgtoken.DefaultScopes, " ") || life < 25*time.Minute || life > 31*time.Minute {
		t.Errorf("claims = %+v, lifetime %v", claims, life)
	}
	again, err := src.Token(context.Background())
	if err != nil || again != tok {
		t.Errorf("second call did not use the cache: %v", err)
	}
}
