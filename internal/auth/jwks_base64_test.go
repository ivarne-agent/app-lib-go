package auth_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/auth/authtest"
)

// altinnStyleIDP serves a key set the way Altinn's Authentication does (OpenIdController.GetJsonWebKeySetAsync):
// "n" and "e" in standard base64 with padding, kty from the OID friendly name, no alg. Seen on the full localtest
// stack (image localtest-authentication:sha-ed6d018), where the Go app could not validate any token before the fix.
func altinnStyleIDP(t *testing.T, keys map[string]any) string {
	t.Helper()
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("GET /openid/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"jwks_uri": srv.URL + "/openid/.well-known/openid-configuration/jwks"})
	})
	mux.HandleFunc("GET /openid/.well-known/openid-configuration/jwks", func(w http.ResponseWriter, r *http.Request) {
		var list []any
		for _, k := range keys {
			list = append(list, k)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": list})
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL + "/openid/"
}

func stdKey(kid string, k *rsa.PrivateKey) map[string]any {
	n := base64.StdEncoding.EncodeToString(k.N.Bytes())
	e := base64.StdEncoding.EncodeToString(big.NewInt(int64(k.E)).Bytes())
	return map[string]any{"kty": "RSA", "use": "sig", "kid": kid, "n": n, "e": e}
}

func TestValidateAcceptsStandardBase64KeySet(t *testing.T) {
	var k *rsa.PrivateKey
	// Keep generating until the modulus has a '+' or '/' and padding, so the test really exercises the rewrite.
	for {
		var err error
		k, err = rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
		n := stdKey("x", k)["n"].(string)
		if strings.ContainsAny(n, "+/") {
			break
		}
	}
	if n := stdKey("x", k)["n"].(string); !strings.HasSuffix(n, "=") {
		t.Fatalf("a 2048-bit modulus %q should carry padding in standard base64", n)
	}
	broken := map[string]any{"kty": "RSA", "kid": "broken", "n": "!!!", "e": "AQAB"}
	wk := altinnStyleIDP(t, map[string]any{"altinn": stdKey("ALTINN", k), "broken": broken})
	v := auth.NewValidator(wk, auth.WithClock(fixedClock))

	tok := authtest.SignWith(t, k, "ALTINN", "RS256", authtest.UserClaims(fixedNow.Add(time.Hour)))
	p, err := v.Validate(context.Background(), tok)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if p.UserID != 1337 {
		t.Fatalf("principal = %+v", p)
	}
	if _, err := v.Validate(context.Background(), authtest.SignWith(t, k, "broken", "RS256", authtest.UserClaims(fixedNow.Add(time.Hour)))); err == nil {
		t.Fatal("a token naming the unparsable key must not validate")
	}
}

func TestUnusableKeySetIsLoggedAsWarning(t *testing.T) {
	wk := altinnStyleIDP(t, map[string]any{"broken": map[string]any{"kty": "RSA", "kid": "broken", "n": "!!!", "e": "AQAB"}})
	v := auth.NewValidator(wk, auth.WithClock(fixedClock))
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	h := auth.Middleware(v, "AltinnStudioRuntime", log)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.FromContext(r.Context()); ok {
			t.Error("request must stay anonymous")
		}
	}))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+authtest.SignWith(t, k, "broken", "RS256", authtest.UserClaims(fixedNow.Add(time.Hour))))
	h.ServeHTTP(httptest.NewRecorder(), r)
	if !strings.Contains(buf.String(), "level=WARN") || !strings.Contains(buf.String(), "signing keys unavailable") {
		t.Fatalf("log = %q", buf.String())
	}

	// An expired token with a usable key set stays a debug line.
	buf.Reset()
	p := authtest.New(t, "k1")
	v2 := auth.NewValidator(p.WellKnown(), auth.WithClock(fixedClock))
	h2 := auth.Middleware(v2, "AltinnStudioRuntime", log)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	r2 := httptest.NewRequest(http.MethodGet, "/", nil)
	r2.Header.Set("Authorization", "Bearer "+p.Sign(t, "k1", authtest.UserClaims(fixedNow.Add(-time.Hour))))
	h2.ServeHTTP(httptest.NewRecorder(), r2)
	if buf.Len() != 0 {
		t.Fatalf("log = %q", buf.String())
	}
}
