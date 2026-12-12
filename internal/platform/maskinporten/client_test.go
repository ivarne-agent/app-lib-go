package maskinporten_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"altinn.studio/app-lib-go/internal/platform/maskinporten"
	"altinn.studio/app-lib-go/internal/platform/maskinporten/maskinportentest"
)

var scopes = []string{"altinn:serviceowner/instances.write", "altinn:serviceowner", "altinn:serviceowner/instances.read"}

const wantScope = "altinn:serviceowner altinn:serviceowner/instances.read altinn:serviceowner/instances.write"

type clock struct{ t atomic.Int64 }

func newClock() *clock {
	c := &clock{}
	c.t.Store(time.Now().Unix())
	return c
}
func (c *clock) now() time.Time          { return time.Unix(c.t.Load(), 0) }
func (c *clock) add(d time.Duration)     { c.t.Add(int64(d / time.Second)) }
func (c *clock) set(t time.Time)         { c.t.Store(t.Unix()) }
func (c *clock) since(t time.Time) int64 { return c.t.Load() - t.Unix() }

type setup struct {
	fake   *maskinportentest.Fake
	key    jose.JSONWebKey
	clock  *clock
	client *maskinporten.Client
}

func newSetup(t *testing.T, opts ...maskinporten.Option) *setup {
	t.Helper()
	key := maskinportentest.NewClientKey(t, "app-key-1")
	f := maskinportentest.New(t, "client-1", key)
	c := newClock()
	f.Now = c.now
	settings := maskinporten.Static{Authority: f.Authority, ClientID: "client-1", Key: key}
	all := append([]maskinporten.Option{maskinporten.WithClock(c.now), maskinporten.WithBackoff(time.Millisecond)}, opts...)
	client, err := maskinporten.New(settings, all...)
	if err != nil {
		t.Fatal(err)
	}
	return &setup{fake: f, key: key, clock: c, client: client}
}

// The assertion is what .NET's JsonWebTokenHandler emits for MaskinportenClient.GenerateJwtGrant: the same header
// members, the same claim names and types, the well-known issuer as aud. The fake verifies the signature with the
// registered public key and every claim; this test also checks the values it saw.
func TestGrantMatchesDotNetAssertion(t *testing.T) {
	s := newSetup(t)
	tok, err := s.client.Token(context.Background(), scopes)
	if err != nil {
		t.Fatal(err)
	}
	if tok.Value == "" || tok.Expires.Sub(s.clock.now()) != 120*time.Second {
		t.Errorf("token exp %v", tok.Expires)
	}
	g := s.fake.Grants()
	if len(g) != 1 || g[0].Error != "" {
		t.Fatalf("grants %+v", g)
	}
	h, c := g[0].Header, g[0].Claims
	if h["alg"] != "RS256" || h["kid"] != "app-key-1" || h["typ"] != "JWT" || len(h) != 3 {
		t.Errorf("header %v", h)
	}
	iat, _ := c["iat"].(json.Number).Int64()
	exp, _ := c["exp"].(json.Number).Int64()
	nbf, _ := c["nbf"].(json.Number).Int64()
	if c["aud"] != s.fake.Issuer || c["iss"] != "client-1" || c["scope"] != wantScope ||
		iat != s.clock.now().Unix() || exp != iat+120 || nbf != iat || len(c) != 7 {
		t.Errorf("claims %v", c)
	}
	if !strings.Contains(tok.String(), "<masked>") || strings.Contains(tok.String(), tok.Value) {
		t.Errorf("String() = %s", tok)
	}
}

func TestFormatScopes(t *testing.T) {
	got, err := maskinporten.FormatScopes([]string{" b  a", "a", "c\tb"})
	if err != nil || got != "a b c" {
		t.Errorf("%q, %v", got, err)
	}
	if _, err := maskinporten.FormatScopes([]string{" ", ""}); err == nil {
		t.Error("no scopes accepted")
	}
}

// Every grant has a new jti; the well-known document is read once and reused.
func TestEveryGrantHasANewJTIAndWellKnownIsCached(t *testing.T) {
	s := newSetup(t)
	for range 3 {
		if _, err := s.client.Token(context.Background(), scopes); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[any]bool{}
	for _, g := range s.fake.Grants() {
		if g.Error != "" || seen[g.Claims["jti"]] {
			t.Errorf("grant %+v", g)
		}
		seen[g.Claims["jti"]] = true
	}
	if n := s.fake.WellKnownCalls(); n != 1 {
		t.Errorf("well-known read %d times", n)
	}
	// After 12 hours the issuer is read again.
	s.clock.add(12*time.Hour + time.Second)
	if _, err := s.client.Token(context.Background(), scopes); err != nil {
		t.Fatal(err)
	}
	if n := s.fake.WellKnownCalls(); n != 2 {
		t.Errorf("well-known read %d times after 12 h", n)
	}
}

// Without a well-known document the audience is the authority with a trailing slash, and the fetch is not
// repeated for 30 s (MaskinportenClient.cs:523-625).
func TestAudienceFallsBackToAuthority(t *testing.T) {
	s := newSetup(t)
	s.fake.WellKnownStatus = 500
	s.fake.Audiences = []string{s.fake.Authority}
	for range 2 {
		if _, err := s.client.Token(context.Background(), scopes); err != nil {
			t.Fatal(err)
		}
	}
	if n := s.fake.WellKnownCalls(); n != 1 {
		t.Errorf("well-known read %d times within 30 s", n)
	}
	for _, g := range s.fake.Grants() {
		if g.Claims["aud"] != s.fake.Authority {
			t.Errorf("aud %v", g.Claims["aud"])
		}
	}
	// After 30 s the document is tried again and, now readable, its issuer is used.
	s.clock.add(31 * time.Second)
	s.fake.WellKnownStatus = 0
	s.fake.Audiences = nil
	if _, err := s.client.Token(context.Background(), scopes); err != nil {
		t.Fatal(err)
	}
	if g := s.fake.Grants(); g[len(g)-1].Claims["aud"] != s.fake.Issuer {
		t.Errorf("aud after recovery %v", g[len(g)-1].Claims["aud"])
	}
}

// An authority without a trailing slash: .NET resolves the well-known URL relative to it, so the last path
// segment is lost and the document is not found; the fallback adds the slash. The token URL is still
// {authority}/token. Go does the same.
func TestAuthorityWithoutTrailingSlash(t *testing.T) {
	s := newSetup(t)
	s.fake.Audiences = []string{s.fake.Authority}
	c, err := maskinporten.New(maskinporten.Static{Authority: strings.TrimSuffix(s.fake.Authority, "/"), ClientID: "client-1", Key: s.key},
		maskinporten.WithClock(s.clock.now))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Token(context.Background(), scopes); err != nil {
		t.Fatal(err)
	}
	if n := s.fake.WellKnownCalls(); n != 0 {
		t.Errorf("the fake's well-known was found (%d), expected the .NET resolution quirk", n)
	}
}

func TestInvalidGrantIsNotRetried(t *testing.T) {
	s := newSetup(t)
	s.fake.ClientID = "someone-else"
	_, err := s.client.Token(context.Background(), scopes)
	var ge *maskinporten.GrantError
	if !errors.As(err, &ge) || ge.Status != 400 || ge.Code != "invalid_grant" || !strings.Contains(ge.Description, "iss") {
		t.Fatalf("err = %v", err)
	}
	if n := len(s.fake.Grants()); n != 1 {
		t.Errorf("%d grants", n)
	}
}

// 502, 503 and 504 and transport errors are retried twice, each time with a new assertion; 500 and 4xx are not.
func TestRetryPolicy(t *testing.T) {
	t.Run("503 then success", func(t *testing.T) {
		s := newSetup(t)
		s.fake.GrantFailures = []maskinportentest.Failure{{Status: 503}, {Status: 502}}
		if _, err := s.client.Token(context.Background(), scopes); err != nil {
			t.Fatal(err)
		}
		if n := len(s.fake.Grants()); n != 3 {
			t.Errorf("%d grants", n)
		}
	})
	t.Run("504 three times", func(t *testing.T) {
		s := newSetup(t)
		s.fake.GrantFailures = []maskinportentest.Failure{{Status: 504}, {Status: 504}, {Status: 504}, {Status: 504}}
		_, err := s.client.Token(context.Background(), scopes)
		var ge *maskinporten.GrantError
		if !errors.As(err, &ge) || ge.Status != 504 {
			t.Fatalf("err = %v", err)
		}
		if n := len(s.fake.Grants()); n != 3 {
			t.Errorf("%d grants", n)
		}
	})
	t.Run("500 not retried", func(t *testing.T) {
		s := newSetup(t)
		s.fake.GrantFailures = []maskinportentest.Failure{{Status: 500, ContentType: "application/json", Body: `{"error":"server_error","error_description":"boom"}`}}
		_, err := s.client.Token(context.Background(), scopes)
		var ge *maskinporten.GrantError
		if !errors.As(err, &ge) || ge.Status != 500 || ge.Code != "server_error" {
			t.Fatalf("err = %v", err)
		}
		if n := len(s.fake.Grants()); n != 1 {
			t.Errorf("%d grants", n)
		}
	})
	t.Run("retries disabled", func(t *testing.T) {
		s := newSetup(t, maskinporten.WithRetries(0))
		s.fake.GrantFailures = []maskinportentest.Failure{{Status: 503}}
		if _, err := s.client.Token(context.Background(), scopes); err == nil {
			t.Fatal("no error")
		}
		if n := len(s.fake.Grants()); n != 1 {
			t.Errorf("%d grants", n)
		}
	})
	t.Run("connection refused", func(t *testing.T) {
		s := newSetup(t)
		s.fake.Server.Close()
		_, err := s.client.Token(context.Background(), scopes)
		if err == nil || strings.Contains(err.Error(), "eyJ") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("cancelled while backing off", func(t *testing.T) {
		s := newSetup(t, maskinporten.WithBackoff(time.Hour))
		s.fake.GrantFailures = []maskinportentest.Failure{{Status: 503}}
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		if _, err := s.client.Token(ctx, scopes); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v", err)
		}
	})
}

// Keys: a key Maskinporten does not know (rotated out), a registered key that has expired, a key that is not
// the registered one under the registered kid. All are invalid_grant and none is retried.
func TestKeyErrors(t *testing.T) {
	t.Run("unknown kid", func(t *testing.T) {
		s := newSetup(t)
		other := maskinportentest.NewClientKey(t, "app-key-2")
		c, _ := maskinporten.New(maskinporten.Static{Authority: s.fake.Authority, ClientID: "client-1", Key: other}, maskinporten.WithClock(s.clock.now))
		assertGrantError(t, s, c, "unknown kid")
	})
	t.Run("expired key", func(t *testing.T) {
		s := newSetup(t)
		k := s.fake.Keys["app-key-1"]
		k.Expires = s.clock.now().Add(-time.Second)
		s.fake.Keys["app-key-1"] = k
		assertGrantError(t, s, s.client, "expired")
	})
	t.Run("wrong key under the kid", func(t *testing.T) {
		s := newSetup(t)
		impostor := maskinportentest.NewClientKey(t, "app-key-1")
		c, _ := maskinporten.New(maskinporten.Static{Authority: s.fake.Authority, ClientID: "client-1", Key: impostor}, maskinporten.WithClock(s.clock.now))
		assertGrantError(t, s, c, "invalid signature")
	})
	t.Run("clock skew", func(t *testing.T) {
		s := newSetup(t)
		skewed := newClock()
		skewed.set(s.clock.now().Add(-5 * time.Minute))
		c, _ := maskinporten.New(maskinporten.Static{Authority: s.fake.Authority, ClientID: "client-1", Key: s.key}, maskinporten.WithClock(skewed.now))
		assertGrantError(t, s, c, "iat")
	})
}

func assertGrantError(t *testing.T, s *setup, c *maskinporten.Client, reason string) {
	t.Helper()
	_, err := c.Token(context.Background(), scopes)
	var ge *maskinporten.GrantError
	if !errors.As(err, &ge) || ge.Code != "invalid_grant" || !strings.Contains(ge.Description, reason) {
		t.Fatalf("err = %v, want invalid_grant with %q", err, reason)
	}
	if n := len(s.fake.Grants()); n != 1 {
		t.Errorf("%d grants", n)
	}
}

// A 2xx that is not a usable token response, and error bodies that echo secrets: the error says what is wrong
// without repeating the body.
func TestBadResponsesDoNotLeak(t *testing.T) {
	jwtNoExp := "eyJhbGciOiJSUzI1NiJ9." + base64.RawURLEncoding.EncodeToString([]byte(`{"scope":"x"}`)) + ".SECRET"
	tests := []struct {
		name string
		fail maskinportentest.Failure
		want error
	}{
		{"not JSON", maskinportentest.Failure{Status: 200, Body: "SECRET"}, maskinporten.ErrInvalidTokenResponse},
		{"missing members", maskinportentest.Failure{Status: 200, Body: `{"access_token":"SECRET"}`}, maskinporten.ErrInvalidTokenResponse},
		{"opaque token", maskinportentest.Failure{Status: 200, Body: `{"access_token":"SECRET","token_type":"Bearer","expires_in":120,"scope":"a"}`}, maskinporten.ErrInvalidTokenResponse},
		{"JWT without exp", maskinportentest.Failure{Status: 200, Body: `{"access_token":"` + jwtNoExp + `","token_type":"Bearer","expires_in":120,"scope":"a"}`}, maskinporten.ErrInvalidTokenResponse},
		{"400 echoing", maskinportentest.Failure{Status: 400, Body: "assertion=SECRET"}, nil},
		{"401 OAuth", maskinportentest.Failure{Status: 401, ContentType: "application/json", Body: `{"error":"invalid_client","x":"SECRET"}`}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSetup(t)
			s.fake.GrantFailures = []maskinportentest.Failure{tt.fail}
			_, err := s.client.Token(context.Background(), scopes)
			if err == nil {
				t.Fatal("no error")
			}
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if strings.Contains(err.Error(), "SECRET") || strings.Contains(err.Error(), "eyJ") {
				t.Errorf("error leaks: %v", err)
			}
		})
	}
}

// A rotated settings file is used for the next grant without a restart.
func TestRotatedKeyIsUsed(t *testing.T) {
	s := newSetup(t)
	next := maskinportentest.NewClientKey(t, "app-key-2")
	s.fake.Keys["app-key-2"] = maskinportentest.RegisteredKey{Key: &next.Key.(*rsa.PrivateKey).PublicKey}
	src := &switchable{s: maskinporten.Settings{Authority: s.fake.Authority, ClientID: "client-1", Key: s.key}}
	c, _ := maskinporten.New(src, maskinporten.WithClock(s.clock.now))
	if _, err := c.Token(context.Background(), scopes); err != nil {
		t.Fatal(err)
	}
	src.set(maskinporten.Settings{Authority: s.fake.Authority, ClientID: "client-1", Key: next})
	if _, err := c.Token(context.Background(), scopes); err != nil {
		t.Fatal(err)
	}
	g := s.fake.Grants()
	if g[0].Header["kid"] != "app-key-1" || g[1].Header["kid"] != "app-key-2" {
		t.Errorf("kids %v, %v", g[0].Header["kid"], g[1].Header["kid"])
	}
}

type switchable struct {
	mu sync.Mutex
	s  maskinporten.Settings
}

func (w *switchable) Settings() (maskinporten.Settings, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.s, nil
}
func (w *switchable) set(s maskinporten.Settings) { w.mu.Lock(); w.s = s; w.mu.Unlock() }

// The fake itself is strict: hand-made requests that deviate from what .NET sends in one point are refused.
func TestFakeIsStrict(t *testing.T) {
	s := newSetup(t)
	priv := s.key.Key.(*rsa.PrivateKey)
	now := s.clock.now().Unix()
	good := func() map[string]any {
		return map[string]any{"aud": s.fake.Issuer, "iss": "client-1", "iat": now, "nbf": now, "exp": now + 120,
			"scope": "a b", "jti": "6f1c1a3e-6a0c-4c39-9a44-0f1f3f7d2b11"}
	}
	signWith := func(key any, alg jose.SignatureAlgorithm, hdr map[jose.HeaderKey]any, claims map[string]any) string {
		opts := &jose.SignerOptions{}
		for k, v := range hdr {
			opts = opts.WithHeader(k, v)
		}
		sg, err := jose.NewSigner(jose.SigningKey{Algorithm: alg, Key: key}, opts)
		if err != nil {
			t.Fatal(err)
		}
		out, err := jwt.Signed(sg).Claims(claims).Serialize()
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	stdHdr := map[jose.HeaderKey]any{"kid": "app-key-1", "typ": "JWT"}
	with := func(k string, v any) map[string]any { c := good(); c[k] = v; return c }
	without := func(k string) map[string]any { c := good(); delete(c, k); return c }
	newJTI := func(c map[string]any) map[string]any {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		b[6] = b[6]&0x0f | 0x40
		b[8] = b[8]&0x3f | 0x80
		c["jti"] = strings.Join([]string{
			base16(b[0:4]), base16(b[4:6]), base16(b[6:8]), base16(b[8:10]), base16(b[10:16])}, "-")
		return c
	}
	cases := []struct {
		name, ct, assertion string
		extraForm           url.Values
		want                string
	}{
		{"accepted as baseline", "", signWith(priv, jose.RS256, stdHdr, newJTI(good())), nil, ""},
		{"replayed jti", "", signWith(priv, jose.RS256, stdHdr, good()), nil, ""},
		{"replayed jti again", "", signWith(priv, jose.RS256, stdHdr, good()), nil, "jti already used"},
		{"RS512", "", signWith(priv, jose.RS512, stdHdr, newJTI(good())), nil, "RS256"},
		{"no typ", "", signWith(priv, jose.RS256, map[jose.HeaderKey]any{"kid": "app-key-1"}, newJTI(good())), nil, "header members"},
		{"aud array", "", signWith(priv, jose.RS256, stdHdr, newJTI(with("aud", []string{s.fake.Issuer}))), nil, "aud"},
		{"aud authority", "", signWith(priv, jose.RS256, stdHdr, newJTI(with("aud", s.fake.Authority))), nil, "aud"},
		{"exp 121 s", "", signWith(priv, jose.RS256, stdHdr, newJTI(with("exp", now+121))), nil, "exp - iat"},
		{"no nbf", "", signWith(priv, jose.RS256, stdHdr, newJTI(without("nbf"))), nil, "claims must be exactly"},
		{"extra claim", "", signWith(priv, jose.RS256, stdHdr, newJTI(with("sub", "x"))), nil, "claims must be exactly"},
		{"unsorted scope", "", signWith(priv, jose.RS256, stdHdr, newJTI(with("scope", "b a"))), nil, "scope"},
		{"duplicate scope", "", signWith(priv, jose.RS256, stdHdr, newJTI(with("scope", "a a"))), nil, "scope"},
		{"jti not a GUID", "", signWith(priv, jose.RS256, stdHdr, with("jti", "1")), nil, "jti"},
		{"charset in content type", "application/x-www-form-urlencoded; charset=utf-8", signWith(priv, jose.RS256, stdHdr, newJTI(good())), nil, "Content-Type"},
		{"extra form field", "", signWith(priv, jose.RS256, stdHdr, newJTI(good())), url.Values{"client_id": {"client-1"}}, "form fields"},
	}
	for i, c := range cases {
		form := url.Values{"grant_type": {maskinporten.GrantType}, "assertion": {c.assertion}}
		for k, v := range c.extraForm {
			form[k] = v
		}
		ct := c.ct
		if ct == "" {
			ct = "application/x-www-form-urlencoded"
		}
		res, err := http.Post(s.fake.Authority+"token", ct, strings.NewReader(form.Encode()))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		g := s.fake.Grants()[i]
		switch {
		case c.want == "" && (res.StatusCode != 200 || g.Error != "") && c.name != "replayed jti":
			t.Errorf("%s: %d %s", c.name, res.StatusCode, g.Reason)
		case c.want != "" && (res.StatusCode != 400 || !strings.Contains(g.Reason, c.want)):
			t.Errorf("%s: %d %q, want 400 with %q", c.name, res.StatusCode, g.Reason, c.want)
		}
	}
}

func base16(b []byte) string {
	const hex = "0123456789abcdef"
	out := make([]byte, 0, len(b)*2)
	for _, x := range b {
		out = append(out, hex[x>>4], hex[x&0xf])
	}
	return string(out)
}
