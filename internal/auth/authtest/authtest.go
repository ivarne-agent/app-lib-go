// Package authtest is a fake OIDC provider and token signer for tests of code that validates Altinn JWTs.
package authtest

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

// IDP is a fake OIDC provider: a discovery document and a JWKS with keys that tests can add.
type IDP struct {
	// JWKSCalls counts the requests for the key set.
	JWKSCalls atomic.Int32

	srv   *httptest.Server
	mu    sync.Mutex
	first string
	keys  map[string]*rsa.PrivateKey
}

// New starts a provider that is stopped when the test ends. It has a key for each kid, or for "k1" when none is
// given; [IDP.Token] signs with the first one.
func New(t testing.TB, kids ...string) *IDP {
	t.Helper()
	if len(kids) == 0 {
		kids = []string{"k1"}
	}
	p := &IDP{keys: map[string]*rsa.PrivateKey{}, first: kids[0]}
	for _, kid := range kids {
		p.AddKey(t, kid)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openid/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"jwks_uri": p.srv.URL + "/openid/jwks"})
	})
	mux.HandleFunc("GET /openid/jwks", func(w http.ResponseWriter, r *http.Request) {
		p.JWKSCalls.Add(1)
		p.mu.Lock()
		defer p.mu.Unlock()
		var set jose.JSONWebKeySet
		for kid, k := range p.keys {
			set.Keys = append(set.Keys, jose.JSONWebKey{Key: &k.PublicKey, KeyID: kid, Algorithm: "RS256", Use: "sig"})
		}
		_ = json.NewEncoder(w).Encode(set)
	})
	p.srv = httptest.NewServer(mux)
	t.Cleanup(p.srv.Close)
	return p
}

// AddKey adds a key to the key set the provider serves from now on.
func (p *IDP) AddKey(t testing.TB, kid string) {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p.mu.Lock()
	p.keys[kid] = k
	p.mu.Unlock()
}

// Close stops the provider before the test ends, to test an issuer that cannot be reached.
func (p *IDP) Close() { p.srv.Close() }

// RemoveKey removes a key from the key set the provider serves from now on; tokens signed with it stay valid
// as tokens but their kid is unknown to the issuer.
func (p *IDP) RemoveKey(kid string) {
	p.mu.Lock()
	delete(p.keys, kid)
	p.mu.Unlock()
}

// WellKnown is the value of AppSettings__OpenIdWellKnownEndpoint that points at the provider.
func (p *IDP) WellKnown() string { return p.srv.URL + "/openid/" }

// Sign issues a token with the key of kid.
func (p *IDP) Sign(t testing.TB, kid string, claims map[string]any) string {
	t.Helper()
	p.mu.Lock()
	key := p.keys[kid]
	p.mu.Unlock()
	return SignWith(t, key, kid, jose.RS256, claims)
}

// Token issues a token with the first key.
func (p *IDP) Token(t testing.TB, claims map[string]any) string {
	t.Helper()
	return p.Sign(t, p.first, claims)
}

// SignWith issues a token with any key and algorithm, for tests of tokens the provider would not issue.
func SignWith(t testing.TB, key any, kid string, alg jose.SignatureAlgorithm, claims map[string]any) string {
	t.Helper()
	opts := (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", kid)
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: alg, Key: key}, opts)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := jwt.Signed(s).Claims(claims).Serialize()
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

// UserClaims are the claims of a signed-in user (user 1337, party 50002, authentication level 3) that expires at exp.
// Each overrides map replaces claims of the result.
func UserClaims(exp time.Time, overrides ...map[string]any) map[string]any {
	c := map[string]any{
		"urn:altinn:userid":    "1337",
		"urn:altinn:partyid":   "50002",
		"urn:altinn:authlevel": "3",
		"urn:altinn:username":  "ola",
		"iss":                  "https://example.invalid/not-checked",
		"exp":                  exp.Unix(),
	}
	for _, o := range overrides {
		for k, v := range o {
			c[k] = v
		}
	}
	return c
}
