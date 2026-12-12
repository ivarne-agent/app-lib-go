// Package maskinportentest is a strict, in-process fake of Maskinporten's JWT-bearer token endpoint and of Altinn
// Authentication's exchange/maskinporten, for tests. It is the only thing the Go Maskinporten source has been run
// against: NEVER RUN THAT SOURCE AGAINST REAL MASKINPORTEN.
//
// Unlike localtest's fake Maskinporten (which reads the assertion's payload and does not verify its signature,
// localtest/Maskinporten/MaskinportenApi.cs:113), this fake refuses anything a careful authorization server would:
// it verifies the RS256 signature with the registered public key named by kid, the header members, every claim
// and the exact form, and answers Maskinporten-style OAuth errors (400 {"error":"invalid_grant",...}).
package maskinportentest

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"altinn.studio/app-lib-go/internal/guid"
)

const (
	// AuthorityPath is where the fake Maskinporten is mounted; Authority is the server URL plus this path.
	AuthorityPath = "/maskinporten/"
	// ExchangePath is Authentication's exchange endpoint; AuthenticationEndpoint is the server URL plus
	// /authentication/api/v1/.
	ExchangePath = "/authentication/api/v1/exchange/maskinporten"

	grantType = "urn:ietf:params:oauth:grant-type:jwt-bearer"
)

// RegisteredKey is a client's public key as registered with Maskinporten. Maskinporten keys expire.
type RegisteredKey struct {
	Key     *rsa.PublicKey
	Expires time.Time // zero: never
}

// Failure is a canned answer that replaces the next request's normal handling.
type Failure struct {
	Status      int
	Body        string
	ContentType string
}

// Grant is one request to the token endpoint as the fake saw it.
type Grant struct {
	Header map[string]any
	Claims map[string]any
	// Error is the OAuth error the fake answered, empty when it issued a token (or answered a Failure).
	Error, Reason string
}

// Exchange is one request to the exchange endpoint.
type Exchange struct {
	Query  url.Values
	Header http.Header
	Status int
	Reason string
}

// Fake is the server. Change its fields before the first request; the slices of failures may be appended to
// between requests under no concurrency.
type Fake struct {
	Server *httptest.Server
	// Authority is the value for MaskinportenSettings.authority, with a trailing slash.
	Authority string
	// AuthenticationEndpoint is the value for PlatformSettings__ApiAuthenticationEndpoint.
	AuthenticationEndpoint string
	// Issuer is what the well-known document names, deliberately not the authority, so a test sees that aud
	// comes from the document.
	Issuer string
	// Audiences are the aud values accepted; default [Issuer].
	Audiences []string
	ClientID  string
	Keys      map[string]RegisteredKey
	Now       func() time.Time
	// TokenLifetime is the Maskinporten token's lifetime (default 120 s, Maskinporten's default).
	TokenLifetime time.Duration
	// WellKnownStatus, when not 0, is the well-known endpoint's status, with no body.
	WellKnownStatus int

	// SubscriptionKey is the Ocp-Apim-Subscription-Key the exchange requires; empty means the header must be absent.
	SubscriptionKey string
	// ExpectTest is whether the exchange must be called with ?test=true (the app's org is ttd).
	ExpectTest bool
	// Org and OrgNumber go into the Altinn token.
	Org, OrgNumber string
	// AltinnLifetime is the exchanged token's lifetime (default 30 min).
	AltinnLifetime time.Duration
	// ExchangeClockSkew is added to Now at the exchange, to emulate an Authentication whose clock is ahead.
	ExchangeClockSkew time.Duration

	GrantFailures    []Failure
	ExchangeFailures []Failure

	mpKey, altinnKey *rsa.PrivateKey

	mu        sync.Mutex
	grants    []Grant
	exchanges []Exchange
	wellKnown int
	jtis      map[string]bool
}

// New starts a fake for clientID with key registered under its kid; it is closed when the test ends.
func New(t testing.TB, clientID string, key jose.JSONWebKey) *Fake {
	t.Helper()
	pub, ok := key.Public().Key.(*rsa.PublicKey)
	if !ok {
		t.Fatal("maskinportentest: the client key must be RSA")
	}
	f := &Fake{
		ClientID:       clientID,
		Keys:           map[string]RegisteredKey{key.KeyID: {Key: pub}},
		Now:            time.Now,
		TokenLifetime:  120 * time.Second,
		Org:            "ttd",
		OrgNumber:      "991825827",
		ExpectTest:     true,
		AltinnLifetime: 30 * time.Minute,
		Issuer:         "https://fake-maskinporten.test/",
		mpKey:          rsaKey(t),
		altinnKey:      rsaKey(t),
		jtis:           map[string]bool{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc(AuthorityPath+".well-known/oauth-authorization-server", f.handleWellKnown)
	mux.HandleFunc(AuthorityPath+"token", f.handleToken)
	mux.HandleFunc(ExchangePath, f.handleExchange)
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Server.Close)
	f.Authority = f.Server.URL + AuthorityPath
	f.AuthenticationEndpoint = f.Server.URL + "/authentication/api/v1/"
	return f
}

// Grants returns the token requests so far.
func (f *Fake) Grants() []Grant {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.grants)
}

// Exchanges returns the exchange requests so far.
func (f *Fake) Exchanges() []Exchange {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.exchanges)
}

// WellKnownCalls is how often the well-known document was asked for.
func (f *Fake) WellKnownCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.wellKnown
}

func (f *Fake) handleWellKnown(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.wellKnown++
	status := f.WellKnownStatus
	f.mu.Unlock()
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if status != 0 {
		w.WriteHeader(status)
		return
	}
	writeJSON(w, 200, map[string]any{
		"issuer":                                f.Issuer,
		"token_endpoint":                        f.Issuer + "token",
		"jwks_uri":                              f.Issuer + "jwks",
		"grant_types_supported":                 []string{grantType},
		"token_endpoint_auth_methods_supported": []string{"private_key_jwt"},
		"token_endpoint_auth_signing_alg_values_supported": []string{"RS256", "RS384", "RS512"},
	})
}

func (f *Fake) handleToken(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	if len(f.GrantFailures) > 0 {
		fail := f.GrantFailures[0]
		f.GrantFailures = f.GrantFailures[1:]
		f.grants = append(f.grants, Grant{Reason: fmt.Sprintf("canned %d", fail.Status)})
		f.mu.Unlock()
		writeFailure(w, fail)
		return
	}
	f.mu.Unlock()

	g := Grant{}
	code, reason, scope := f.checkGrant(r, &g)
	g.Error, g.Reason = code, reason
	f.mu.Lock()
	f.grants = append(f.grants, g)
	f.mu.Unlock()
	if code != "" {
		status := 400
		if code == "method_not_allowed" {
			status = 405
		}
		writeJSON(w, status, map[string]string{"error": code, "error_description": reason})
		return
	}
	now := f.Now()
	tok := sign(f.mpKey, "fake-mp", map[string]any{
		"iss":        f.Issuer,
		"client_id":  f.ClientID,
		"scope":      scope,
		"consumer":   map[string]string{"authority": "iso6523-actorid-upis", "ID": "0192:" + f.OrgNumber},
		"iat":        now.Unix(),
		"exp":        now.Add(f.TokenLifetime).Unix(),
		"jti":        guid.New(),
		"token_type": "Bearer",
	})
	writeJSON(w, 200, map[string]any{
		"access_token": tok,
		"token_type":   "Bearer",
		"expires_in":   int(f.TokenLifetime.Seconds()),
		"scope":        scope,
	})
}

// checkGrant returns the OAuth error code and reason, or "" and the granted scope.
func (f *Fake) checkGrant(r *http.Request, g *Grant) (code, reason, scope string) {
	if r.Method != http.MethodPost {
		return "method_not_allowed", "POST only", ""
	}
	if r.URL.RawQuery != "" {
		return "invalid_request", "the token endpoint takes no query", ""
	}
	if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
		mt, _, _ := mime.ParseMediaType(ct)
		return "invalid_request", fmt.Sprintf("Content-Type must be exactly application/x-www-form-urlencoded, got %q (%s)", ct, mt), ""
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return "invalid_request", "unreadable body", ""
	}
	form, err := url.ParseQuery(string(body))
	if err != nil {
		return "invalid_request", "body is not form encoded", ""
	}
	keys := sortedKeys(form)
	if !slices.Equal(keys, []string{"assertion", "grant_type"}) {
		return "invalid_request", fmt.Sprintf("form fields must be exactly assertion and grant_type, got %v", keys), ""
	}
	if len(form["grant_type"]) != 1 || len(form["assertion"]) != 1 {
		return "invalid_request", "repeated form field", ""
	}
	if form.Get("grant_type") != grantType {
		return "unsupported_grant_type", "grant_type must be " + grantType, ""
	}
	assertion := form.Get("assertion")

	parts := strings.Split(assertion, ".")
	if len(parts) != 3 {
		return "invalid_request", "assertion is not a compact JWS", ""
	}
	var header map[string]any
	if err := decodeSegment(parts[0], &header); err != nil {
		return "invalid_request", "assertion header is not base64url JSON", ""
	}
	g.Header = header
	if keys := sortedKeys(header); !slices.Equal(keys, []string{"alg", "kid", "typ"}) {
		return "invalid_grant", fmt.Sprintf("header members must be exactly alg, kid, typ, got %v", keys), ""
	}
	if header["alg"] != "RS256" || header["typ"] != "JWT" {
		return "invalid_grant", fmt.Sprintf("alg must be RS256 and typ JWT, got %v and %v", header["alg"], header["typ"]), ""
	}
	kid, _ := header["kid"].(string)
	reg, ok := f.Keys[kid]
	if !ok {
		return "invalid_grant", fmt.Sprintf("unknown kid %q for client %s", kid, f.ClientID), ""
	}
	now := f.Now()
	if !reg.Expires.IsZero() && !now.Before(reg.Expires) {
		return "invalid_grant", fmt.Sprintf("the key %q expired at %s", kid, reg.Expires.UTC().Format(time.RFC3339)), ""
	}
	jws, err := jose.ParseSigned(assertion, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		return "invalid_grant", "assertion does not parse as RS256 JWS", ""
	}
	payload, err := jws.Verify(reg.Key)
	if err != nil {
		return "invalid_grant", "invalid signature", ""
	}
	var claims map[string]any
	dec := json.NewDecoder(strings.NewReader(string(payload)))
	dec.UseNumber()
	if err := dec.Decode(&claims); err != nil {
		return "invalid_grant", "payload is not a JSON object", ""
	}
	g.Claims = claims
	if keys := sortedKeys(claims); !slices.Equal(keys, []string{"aud", "exp", "iat", "iss", "jti", "nbf", "scope"}) {
		return "invalid_grant", fmt.Sprintf("claims must be exactly aud, exp, iat, iss, jti, nbf, scope, got %v", keys), ""
	}
	aud, ok := claims["aud"].(string)
	audiences := f.Audiences
	if len(audiences) == 0 {
		audiences = []string{f.Issuer}
	}
	if !ok || !slices.Contains(audiences, aud) {
		return "invalid_grant", fmt.Sprintf("aud must be one string of %v, got %v", audiences, claims["aud"]), ""
	}
	if claims["iss"] != f.ClientID {
		return "invalid_grant", fmt.Sprintf("iss must be the client id %s", f.ClientID), ""
	}
	iat, ok1 := intClaim(claims["iat"])
	exp, ok2 := intClaim(claims["exp"])
	nbf, ok3 := intClaim(claims["nbf"])
	if !ok1 || !ok2 || !ok3 {
		return "invalid_grant", "iat, exp and nbf must be whole numbers", ""
	}
	if d := now.Unix() - iat; d > 10 || d < -10 {
		return "invalid_grant", fmt.Sprintf("iat is %d s away from now", d), ""
	}
	if nbf != iat {
		return "invalid_grant", "nbf must equal iat", ""
	}
	if exp-iat <= 0 || exp-iat > 120 {
		return "invalid_grant", fmt.Sprintf("exp - iat must be in (0, 120] s, got %d", exp-iat), ""
	}
	if exp <= now.Unix() {
		return "invalid_grant", "the assertion has expired", ""
	}
	jti, _ := claims["jti"].(string)
	if !guid.Valid(jti) {
		return "invalid_grant", "jti must be a GUID", ""
	}
	f.mu.Lock()
	seen := f.jtis[jti]
	f.jtis[jti] = true
	f.mu.Unlock()
	if seen {
		return "invalid_grant", "jti already used", ""
	}
	scope, _ = claims["scope"].(string)
	fields := strings.Fields(scope)
	sorted := slices.Clone(fields)
	sort.Strings(sorted)
	if len(fields) == 0 || strings.Join(fields, " ") != scope || !slices.Equal(fields, slices.Compact(sorted)) {
		return "invalid_grant", "scope must be non-empty, sorted, de-duplicated and single-space separated", ""
	}
	return "", "", scope
}

func (f *Fake) handleExchange(w http.ResponseWriter, r *http.Request) {
	ex := Exchange{Query: r.URL.Query(), Header: r.Header.Clone()}
	f.mu.Lock()
	if len(f.ExchangeFailures) > 0 {
		fail := f.ExchangeFailures[0]
		f.ExchangeFailures = f.ExchangeFailures[1:]
		ex.Status, ex.Reason = fail.Status, "canned"
		f.exchanges = append(f.exchanges, ex)
		f.mu.Unlock()
		writeFailure(w, fail)
		return
	}
	f.mu.Unlock()
	status, reason, scope := f.checkExchange(r)
	ex.Status, ex.Reason = status, reason
	f.mu.Lock()
	f.exchanges = append(f.exchanges, ex)
	f.mu.Unlock()
	if status != 200 {
		writeJSON(w, status, map[string]any{"title": http.StatusText(status), "status": status, "detail": reason})
		return
	}
	now := f.Now()
	tok := sign(f.altinnKey, "fake-altinn", map[string]any{
		"urn:altinn:org":                f.Org,
		"urn:altinn:orgNumber":          f.OrgNumber,
		"urn:altinn:authenticatemethod": "maskinporten",
		"urn:altinn:authlevel":          3,
		"client_id":                     f.ClientID,
		"scope":                         scope,
		"iss":                           f.AuthenticationEndpoint,
		"iat":                           now.Unix(),
		"nbf":                           now.Unix(),
		"exp":                           now.Add(f.AltinnLifetime).Unix(),
	})
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(tok))
}

func (f *Fake) checkExchange(r *http.Request) (status int, reason, scope string) {
	if r.Method != http.MethodGet {
		return 405, "GET only", ""
	}
	wantQuery := ""
	if f.ExpectTest {
		wantQuery = "test=true"
	}
	if r.URL.RawQuery != wantQuery {
		return 400, fmt.Sprintf("query must be %q, got %q", wantQuery, r.URL.RawQuery), ""
	}
	key := r.Header.Values("Ocp-Apim-Subscription-Key")
	if f.SubscriptionKey == "" && len(key) != 0 || f.SubscriptionKey != "" && (len(key) != 1 || key[0] != f.SubscriptionKey) {
		return 401, "wrong Ocp-Apim-Subscription-Key", ""
	}
	auth := r.Header.Get("Authorization")
	tok, ok := strings.CutPrefix(auth, "Bearer ")
	if !ok || len(r.Header.Values("Authorization")) != 1 {
		return 401, "one Authorization: Bearer header is required", ""
	}
	parsed, err := jwt.ParseSigned(tok, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		return 401, "the bearer is not a JWT", ""
	}
	var std jwt.Claims
	var extra struct {
		Scope string `json:"scope"`
	}
	if err := parsed.Claims(&f.mpKey.PublicKey, &std, &extra); err != nil {
		return 401, "the bearer is not signed by Maskinporten", ""
	}
	if err := std.ValidateWithLeeway(jwt.Expected{Issuer: f.Issuer, Time: f.Now().Add(f.ExchangeClockSkew)}, 0); err != nil {
		return 401, "the Maskinporten token is not valid: " + err.Error(), ""
	}
	if !slices.Contains(strings.Fields(extra.Scope), "altinn:serviceowner") {
		return 403, "the Maskinporten token lacks altinn:serviceowner", ""
	}
	return 200, "", extra.Scope
}

// NewClientKey makes a 2048-bit RSA JWK with all twelve members .NET requires (kty, use, kid, alg, n, e, d, p,
// q, qi, dp, dq).
func NewClientKey(t testing.TB, kid string) jose.JSONWebKey {
	t.Helper()
	return jose.JSONWebKey{Key: rsaKey(t), KeyID: kid, Algorithm: "RS256", Use: "sig"}
}

// JWKJSON is the key's JSON form.
func JWKJSON(t testing.TB, key jose.JSONWebKey) []byte {
	t.Helper()
	b, err := key.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// SettingsFile is the provisioned file's content for this fake: {"MaskinportenSettings":{authority, clientId, jwk}}.
func (f *Fake) SettingsFile(t testing.TB, key jose.JSONWebKey) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"MaskinportenSettings": map[string]any{
		"authority": f.Authority, "clientId": f.ClientID, "jwk": json.RawMessage(JWKJSON(t, key)),
	}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func rsaKey(t testing.TB) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	k.Precompute()
	return k
}

func sign(key *rsa.PrivateKey, kid string, claims map[string]any) string {
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", kid))
	if err != nil {
		panic(err)
	}
	out, err := jwt.Signed(s).Claims(claims).Serialize()
	if err != nil {
		panic(err)
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeFailure(w http.ResponseWriter, f Failure) {
	if f.ContentType != "" {
		w.Header().Set("Content-Type", f.ContentType)
	}
	w.WriteHeader(f.Status)
	_, _ = w.Write([]byte(f.Body))
}

func decodeSegment(seg string, v any) error {
	raw, err := base64.RawURLEncoding.DecodeString(seg)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

func intClaim(v any) (int64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	i, err := n.Int64()
	return i, err == nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
