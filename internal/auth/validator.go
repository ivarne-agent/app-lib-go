package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	clockSkew = 10 * time.Second
	// Keys are refetched at most this often when a token names an unknown kid, so a flood of bogus tokens cannot turn
	// the app into a request amplifier against the identity provider.
	minRefreshInterval = 10 * time.Second
	// A key set older than this is refetched even if every kid is known, to pick up revocations.
	maxKeyAge = time.Hour
	maxBody   = 1 << 20
	// fetchTimeout bounds one refetch of discovery document and key set.
	fetchTimeout = 10 * time.Second
)

// ErrInvalidToken is wrapped by every validation failure.
var ErrInvalidToken = errors.New("invalid token")

// Validator checks token signatures against the JWKS of an OIDC issuer.
type Validator struct {
	wellKnownURL string
	client       *http.Client
	now          func() time.Time

	mu          sync.Mutex // guards the fields below; never held during a network call
	jwksURI     string
	keys        jose.JSONWebKeySet
	fetchedAt   time.Time // last successful fetch
	lastAttempt time.Time // last started fetch, successful or not
	lastErr     error     // outcome of the last fetch, nil on success
	flight      *flight   // the fetch in progress, if any
}

// Option configures a Validator.
type Option func(*Validator)

// WithHTTPClient sets the client used for discovery and key fetches.
func WithHTTPClient(c *http.Client) Option { return func(v *Validator) { v.client = c } }

// WithClock replaces time.Now, for tests.
func WithClock(now func() time.Time) Option { return func(v *Validator) { v.now = now } }

// NewValidator returns a Validator for the issuer whose OIDC configuration is under wellKnownEndpoint
// (the AppSettings:OpenIdWellKnownEndpoint value, which ends with "/").
func NewValidator(wellKnownEndpoint string, opts ...Option) *Validator {
	v := &Validator{
		wellKnownURL: strings.TrimRight(wellKnownEndpoint, "/") + "/.well-known/openid-configuration",
		client:       &http.Client{Timeout: 10 * time.Second},
		now:          time.Now,
	}
	for _, o := range opts {
		o(v)
	}
	return v
}

// Only asymmetric algorithms: accepting HMAC here would let anyone sign with the public key.
var allowedAlgs = []jose.SignatureAlgorithm{
	jose.RS256, jose.RS384, jose.RS512, jose.PS256, jose.PS384, jose.PS512, jose.ES256, jose.ES384, jose.ES512,
}

// Validate verifies the token and returns its principal.
func (v *Validator) Validate(ctx context.Context, token string) (*Principal, error) {
	tok, err := jwt.ParseSigned(token, allowedAlgs)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if len(tok.Headers) != 1 {
		return nil, fmt.Errorf("%w: expected one signature", ErrInvalidToken)
	}
	kid := tok.Headers[0].KeyID

	key, err := v.key(ctx, kid)
	if err != nil {
		return nil, err
	}

	var std jwt.Claims
	var all map[string]any
	if err := tok.Claims(key.Key, &std, &all); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	// exp is required: the library only checks it when present.
	if std.Expiry == nil {
		return nil, fmt.Errorf("%w: missing exp", ErrInvalidToken)
	}
	// Issuer and audience are deliberately not validated, as in the .NET handler.
	if err := std.ValidateWithLeeway(jwt.Expected{Time: v.now()}, clockSkew); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	return principalFromClaims(all, token)
}

// key finds the signing key. A key that is cached is used even if the key set is stale and the issuer is failing.
// Refetches are single flight, never hold v.mu while on the network, and are started at most once per
// minRefreshInterval, counted from the previous attempt whether it succeeded or not.
func (v *Validator) key(ctx context.Context, kid string) (jose.JSONWebKey, error) {
	v.mu.Lock()
	k, known := v.lookup(kid)
	if known && v.now().Sub(v.fetchedAt) < maxKeyAge {
		v.mu.Unlock()
		return k, nil
	}
	f := v.flight
	if f == nil && (v.lastAttempt.IsZero() || v.now().Sub(v.lastAttempt) >= minRefreshInterval) {
		f = &flight{done: make(chan struct{})}
		v.flight = f
		v.lastAttempt = v.now()
		go v.fetch(f)
	}
	lastErr := v.lastErr
	v.mu.Unlock()

	if known {
		return k, nil // stale, but the issuer may be unreachable: keep using what we have
	}
	if f == nil { // rate limited
		if lastErr != nil {
			return jose.JSONWebKey{}, lastErr
		}
		return jose.JSONWebKey{}, fmt.Errorf("%w: unknown signing key %q", ErrInvalidToken, kid)
	}
	select {
	case <-f.done:
	case <-ctx.Done():
		return jose.JSONWebKey{}, ctx.Err()
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if k, ok := v.lookup(kid); ok {
		return k, nil
	}
	if f.err != nil {
		return jose.JSONWebKey{}, f.err
	}
	return jose.JSONWebKey{}, fmt.Errorf("%w: unknown signing key %q", ErrInvalidToken, kid)
}

// flight is one refetch of the key set that concurrent callers share.
type flight struct {
	done chan struct{}
	err  error
}

// fetch runs a refetch with its own deadline, so one caller giving up does not fail the others, and publishes the
// result. It must be started with v.flight set to f.
func (v *Validator) fetch(f *flight) {
	ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
	defer cancel()
	v.mu.Lock()
	uri := v.jwksURI
	v.mu.Unlock()
	uri, set, err := v.download(ctx, uri)

	v.mu.Lock()
	if uri != "" {
		v.jwksURI = uri
	}
	if err == nil {
		v.keys = set
		v.fetchedAt = v.now()
	}
	v.lastErr = err
	f.err = err
	v.flight = nil
	v.mu.Unlock()
	close(f.done)
}

func (v *Validator) lookup(kid string) (jose.JSONWebKey, bool) {
	if kid == "" {
		// Single-key issuers sometimes omit kid.
		if len(v.keys.Keys) == 1 {
			return v.keys.Keys[0], true
		}
		return jose.JSONWebKey{}, false
	}
	ks := v.keys.Key(kid)
	if len(ks) == 0 {
		return jose.JSONWebKey{}, false
	}
	return ks[0], true
}

// download discovers the JWKS URI when it is not yet known and fetches the key set. It returns the URI so the caller
// can remember it.
func (v *Validator) download(ctx context.Context, uri string) (string, jose.JSONWebKeySet, error) {
	var set jose.JSONWebKeySet
	if uri == "" {
		var meta struct {
			JWKSURI string `json:"jwks_uri"`
		}
		if err := v.getJSON(ctx, v.wellKnownURL, &meta); err != nil {
			return "", set, fmt.Errorf("fetching OIDC configuration: %w", err)
		}
		if meta.JWKSURI == "" {
			return "", set, fmt.Errorf("OIDC configuration at %s has no jwks_uri", v.wellKnownURL)
		}
		uri = meta.JWKSURI
	}
	var raw struct {
		Keys []map[string]any `json:"keys"`
	}
	if err := v.getJSON(ctx, uri, &raw); err != nil {
		return uri, set, fmt.Errorf("fetching JWKS: %w", err)
	}
	set, err := parseKeySet(raw.Keys)
	if err != nil {
		return uri, set, fmt.Errorf("fetching JWKS: %w", err)
	}
	return uri, set, nil
}

// base64Members are the JWK members that RFC 7518 encodes as base64url without padding.
var base64Members = []string{"n", "e", "x", "y"}

var toBase64URL = strings.NewReplacer("+", "-", "/", "_")

// parseKeySet parses the keys one by one. Altinn's Authentication serves "n" and "e" in standard base64 with padding
// (Convert.ToBase64String in its OpenIdController), which go-jose refuses while .NET's IdentityModel accepts it, so
// those members are rewritten to base64url first. A key that still does not parse is skipped; the set is an error
// only when no key parses.
func parseKeySet(keys []map[string]any) (jose.JSONWebKeySet, error) {
	var set jose.JSONWebKeySet
	var firstErr error
	for _, k := range keys {
		for _, m := range base64Members {
			if s, ok := k[m].(string); ok {
				k[m] = strings.TrimRight(toBase64URL.Replace(s), "=")
			}
		}
		b, err := json.Marshal(k)
		if err != nil {
			return set, err
		}
		var jk jose.JSONWebKey
		if err := json.Unmarshal(b, &jk); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("key %v: %w", k["kid"], err)
			}
			continue
		}
		set.Keys = append(set.Keys, jk)
	}
	if len(set.Keys) == 0 && firstErr != nil {
		return set, firstErr
	}
	return set, nil
}

func (v *Validator) getJSON(ctx context.Context, url string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := v.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: status %d", url, resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(into)
}
