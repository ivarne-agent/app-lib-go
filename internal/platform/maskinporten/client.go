// Package maskinporten gets access tokens from Maskinporten with the JWT-bearer grant (RFC 7523): an assertion
// signed RS256 with the app's JWK, posted to {authority}/token. It is the Go counterpart of the grant half of
// Altinn.App.Core/Features/Maskinporten/MaskinportenClient.cs at c2519eb667; the Altinn token exchange is in
// internal/platform/orgtoken.
//
// NEVER RUN AGAINST REAL MASKINPORTEN. This package has only been run against the strict fake in
// maskinportentest (httptest, on one machine). Nothing here was tried with test or production Maskinporten, a
// real client registration or a real key, and the owner has ruled that out for this research.
//
// What the assertion carries, matched against what .NET's JsonWebTokenHandler 8.17 emits for the same descriptor
// (captured, docs/m4-token-result.md): header {"alg":"RS256","kid":<jwk.kid>,"typ":"JWT"}; claims aud (the
// issuer of {authority}/.well-known/oauth-authorization-server, or the authority with a trailing slash when that
// cannot be read), iss (clientId), exp (iat+120 s), iat, scope (sorted, de-duplicated, space separated), jti (a
// random UUID), nbf (= iat).
//
// Neither the assertion, the key nor a token is ever logged or put in an error.
package maskinporten

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"altinn.studio/app-lib-go/internal/guid"
)

const (
	// GrantType is the RFC 7523 grant type.
	GrantType = "urn:ietf:params:oauth:grant-type:jwt-bearer"
	// AssertionLifetime is exp − iat of the assertion (MaskinportenClient.cs:396).
	AssertionLifetime = 2 * time.Minute

	wellKnownPath = ".well-known/oauth-authorization-server"
	// wellKnownRetryInterval is how long after a failed well-known fetch the fallback audience is used without
	// trying again (MaskinportenClient.cs:34).
	wellKnownRetryInterval = 30 * time.Second
	// wellKnownRefreshInterval is how old a resolved issuer may get before it is read again; .NET refreshes it
	// in the background at this interval (MaskinportenWellKnownRefreshService.cs:24).
	wellKnownRefreshInterval = 12 * time.Hour
	wellKnownTimeout         = 10 * time.Second // MaskinportenClient.cs:39
	requestTimeout           = 30 * time.Second // MaskinportenClient.cs:44
	maxResponseSize          = 1 << 20
	defaultRetries           = 2
	defaultBackoff           = 200 * time.Millisecond
	maxDescriptionLength     = 200
)

// Token is an access token and its exp.
type Token struct {
	Value   string
	Expires time.Time
}

// String masks the token, so that printing one by mistake does not leak it.
func (t Token) String() string {
	return "maskinporten.Token{<masked>, exp " + t.Expires.UTC().Format(time.RFC3339) + "}"
}

// GoString masks the token for %#v too.
func (t Token) GoString() string { return t.String() }

// GrantError is an error answer from the token endpoint. Code and Description are the OAuth error and
// error_description, empty when the body was not an OAuth error document; the body itself is never kept.
type GrantError struct {
	Status      int
	Code        string
	Description string
}

func (e *GrantError) Error() string {
	msg := fmt.Sprintf("maskinporten: token endpoint answered %d %s", e.Status, http.StatusText(e.Status))
	if e.Code != "" {
		msg += ": " + e.Code
		if e.Description != "" {
			msg += ": " + e.Description
		}
	}
	return msg
}

// ErrInvalidTokenResponse means the token endpoint answered 2xx with something that is not a usable token response.
var ErrInvalidTokenResponse = errors.New("maskinporten: invalid token response")

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient replaces the HTTP client (tests).
func WithHTTPClient(hc *http.Client) Option { return func(c *Client) { c.hc = hc } }

// WithClock replaces time.Now (tests).
func WithClock(now func() time.Time) Option { return func(c *Client) { c.now = now } }

// WithRetries sets how often a grant is repeated, each time with a new assertion, after a transport error or a
// 502, 503 or 504. Default 2; zero disables. .NET does not retry (MaskinportenClient.cs:247-252).
func WithRetries(n int) Option { return func(c *Client) { c.retries = max(n, 0) } }

// WithBackoff sets the delay before the first retry; each further retry doubles it.
func WithBackoff(d time.Duration) Option { return func(c *Client) { c.backoff = d } }

// WithLogger sets the logger. Only the authority, status and timing are logged.
func WithLogger(l *slog.Logger) Option { return func(c *Client) { c.log = l } }

// Client gets Maskinporten tokens for the client in its settings. It is safe for concurrent use and does not cache
// tokens: orgtoken's cache sits in front of it.
type Client struct {
	settings SettingsSource
	hc       *http.Client
	now      func() time.Time
	log      *slog.Logger
	retries  int
	backoff  time.Duration

	mu          sync.Mutex
	issuerFor   string // the authority issuer was resolved for
	issuer      string
	resolvedAt  time.Time
	lastFailure time.Time
}

// New makes a Client. The settings are read on every grant, so a rotated file takes effect without a restart.
func New(settings SettingsSource, opts ...Option) (*Client, error) {
	if settings == nil {
		return nil, errors.New("maskinporten: settings are required")
	}
	c := &Client{
		settings: settings,
		hc:       &http.Client{Timeout: requestTimeout},
		now:      time.Now,
		log:      slog.New(slog.DiscardHandler),
		retries:  defaultRetries,
		backoff:  defaultBackoff,
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// FormatScopes splits every entry on whitespace, drops duplicates and sorts them ordinally, joined by one space
// (MaskinportenTokenRequest.cs:35-60). At least one scope is required.
func FormatScopes(scopes []string) (string, error) {
	var all []string
	for _, s := range scopes {
		all = append(all, strings.Fields(s)...)
	}
	slices.Sort(all)
	all = slices.Compact(all)
	if len(all) == 0 {
		return "", errors.New("maskinporten: at least one scope must be supplied")
	}
	return strings.Join(all, " "), nil
}

// Token gets a new Maskinporten access token for scopes. The access token must be a JWT with an exp, as .NET
// requires (MaskinportenTokenResponse.cs: JwtTokenJsonConverter).
func (c *Client) Token(ctx context.Context, scopes []string) (Token, error) {
	scope, err := FormatScopes(scopes)
	if err != nil {
		return Token{}, err
	}
	s, err := c.settings.Settings()
	if err != nil {
		return Token{}, err
	}
	aud := c.audience(ctx, s.Authority)
	tokenURL := strings.Trim(s.Authority, "/") + "/token"

	for attempt := 0; ; attempt++ {
		// A new assertion, with a new jti, for every attempt: Maskinporten refuses a jti it has seen.
		assertion, err := c.assertion(s, aud, scope)
		if err != nil {
			return Token{}, err
		}
		tok, err := c.grant(ctx, tokenURL, assertion)
		if err == nil {
			return tok, nil
		}
		if attempt >= c.retries || ctx.Err() != nil || !transient(err) {
			return Token{}, err
		}
		delay := c.backoff << attempt
		c.log.DebugContext(ctx, "retrying maskinporten grant", "attempt", attempt+1, "delay", delay, "error", err)
		t := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			t.Stop()
			return Token{}, fmt.Errorf("%w (last error: %w)", ctx.Err(), err)
		case <-t.C:
		}
	}
}

// assertion builds and signs the grant JWT (MaskinportenClient.cs:388-408).
func (c *Client) assertion(s Settings, aud, scope string) (string, error) {
	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: s.Key.Key},
		(&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", s.Key.KeyID),
	)
	if err != nil {
		return "", errors.New("maskinporten: cannot sign with the configured key")
	}
	now := c.now().Truncate(time.Second)
	claims := struct {
		Aud   string `json:"aud"`
		Iss   string `json:"iss"`
		Exp   int64  `json:"exp"`
		Iat   int64  `json:"iat"`
		Scope string `json:"scope"`
		Jti   string `json:"jti"`
		Nbf   int64  `json:"nbf"`
	}{aud, s.ClientID, now.Add(AssertionLifetime).Unix(), now.Unix(), scope, guid.New(), now.Unix()}
	out, err := jwt.Signed(signer).Claims(claims).Serialize()
	if err != nil {
		return "", errors.New("maskinporten: cannot sign the assertion")
	}
	return out, nil
}

func (c *Client) grant(ctx context.Context, tokenURL, assertion string) (Token, error) {
	form := url.Values{"grant_type": {GrantType}, "assertion": {assertion}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return Token{}, fmt.Errorf("maskinporten: token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	start := c.now()
	res, err := c.hc.Do(req)
	if err != nil {
		return Token{}, &transportError{err: err}
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseSize+1))
	if err != nil {
		return Token{}, &transportError{err: err}
	}
	c.log.DebugContext(ctx, "maskinporten grant", "status", res.StatusCode, "duration", c.now().Sub(start))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		ge := &GrantError{Status: res.StatusCode}
		var oe struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
		}
		if json.Unmarshal(body, &oe) == nil {
			ge.Code, ge.Description = clip(oe.Error, 64), clip(oe.Description, maxDescriptionLength)
		}
		return Token{}, ge
	}
	if len(body) > maxResponseSize {
		return Token{}, fmt.Errorf("%w: larger than %d bytes", ErrInvalidTokenResponse, maxResponseSize)
	}
	// All four members are required, as in .NET (MaskinportenTokenResponse.cs).
	var tr struct {
		AccessToken *string `json:"access_token"`
		TokenType   *string `json:"token_type"`
		ExpiresIn   *int    `json:"expires_in"`
		Scope       *string `json:"scope"`
	}
	if err := json.Unmarshal(body, &tr); err != nil {
		return Token{}, fmt.Errorf("%w: not JSON of the expected shape", ErrInvalidTokenResponse)
	}
	if tr.AccessToken == nil || tr.TokenType == nil || tr.ExpiresIn == nil || tr.Scope == nil {
		return Token{}, fmt.Errorf("%w: access_token, token_type, expires_in and scope are required", ErrInvalidTokenResponse)
	}
	exp, err := Expiry(*tr.AccessToken)
	if err != nil {
		return Token{}, fmt.Errorf("%w: access_token: %w", ErrInvalidTokenResponse, err)
	}
	return Token{Value: *tr.AccessToken, Expires: exp}, nil
}

// audience is the assertion's aud: the issuer of the authority's well-known document, resolved once per
// authority and again after 12 hours, or the authority with a trailing slash while the document cannot be read
// (MaskinportenClient.cs:523-625). A failed fetch is not repeated for 30 s; a failed refresh keeps the last good
// issuer.
func (c *Client) audience(ctx context.Context, authority string) string {
	fallback := authority
	if !strings.HasSuffix(fallback, "/") {
		fallback += "/"
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	if c.issuerFor == authority && c.issuer != "" && now.Sub(c.resolvedAt) < wellKnownRefreshInterval {
		return c.issuer
	}
	if !c.lastFailure.IsZero() && now.Sub(c.lastFailure) < wellKnownRetryInterval {
		if c.issuerFor == authority && c.issuer != "" {
			return c.issuer
		}
		return fallback
	}
	issuer, err := c.fetchIssuer(ctx, authority)
	if err != nil {
		if ctx.Err() == nil {
			c.lastFailure = now
		}
		c.log.WarnContext(ctx, "maskinporten well-known metadata cannot be read, using the authority as audience",
			"authority", authority, "error", err)
		if c.issuerFor == authority && c.issuer != "" {
			return c.issuer
		}
		return fallback
	}
	c.issuerFor, c.issuer, c.resolvedAt, c.lastFailure = authority, issuer, now, time.Time{}
	return issuer
}

// fetchIssuer reads the issuer of {authority}.well-known/oauth-authorization-server, resolved as a relative URL
// against the authority, as .NET does with new Uri(new Uri(authority), ...): an authority without a trailing
// slash therefore loses its last path segment (MaskinportenClient.cs:635).
func (c *Client) fetchIssuer(ctx context.Context, authority string) (string, error) {
	base, err := url.Parse(authority)
	if err != nil || !base.IsAbs() {
		return "", errors.New("authority is not an absolute URL")
	}
	u := base.ResolveReference(&url.URL{Path: wellKnownPath})
	ctx, cancel := context.WithTimeout(ctx, wellKnownTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.hc.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return "", fmt.Errorf("GET %s: %d", u.Redacted(), res.StatusCode)
	}
	var md struct {
		Issuer string `json:"issuer"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxResponseSize)).Decode(&md); err != nil {
		return "", fmt.Errorf("GET %s: not JSON", u.Redacted())
	}
	if strings.TrimSpace(md.Issuer) == "" {
		return "", fmt.Errorf("GET %s: no issuer", u.Redacted())
	}
	return md.Issuer, nil
}

type transportError struct{ err error }

func (e *transportError) Error() string { return "maskinporten: token request: " + e.err.Error() }
func (e *transportError) Unwrap() error { return e.err }

// transient is what a grant is retried after: a transport error that is not the caller giving up, or a gateway
// status. 4xx (invalid_grant, invalid_client, ...) and 500 are not retried.
func transient(err error) bool {
	var te *transportError
	if errors.As(err, &te) {
		callerGaveUp := errors.Is(te.err, context.Canceled) || errors.Is(te.err, context.DeadlineExceeded)
		return !callerGaveUp || isTimeout(te.err)
	}
	var ge *GrantError
	if errors.As(err, &ge) {
		switch ge.Status {
		case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}
	}
	return false
}

func isTimeout(err error) bool {
	var t interface{ Timeout() bool }
	return errors.As(err, &t) && t.Timeout()
}

// Expiry reads the exp claim of a JWT without checking its signature: the token is passed on, not trusted here.
// Errors never contain the token.
func Expiry(tok string) (time.Time, error) {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return time.Time{}, errors.New("not a JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, errors.New("JWT payload is not base64url")
	}
	var claims struct {
		Exp *json.Number `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return time.Time{}, errors.New("JWT payload is not a JSON object")
	}
	if claims.Exp == nil {
		return time.Time{}, errors.New("JWT has no exp claim")
	}
	sec, err := claims.Exp.Int64()
	if err != nil {
		return time.Time{}, errors.New("JWT exp claim is not a whole number")
	}
	return time.Unix(sec, 0), nil
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	for n > 0 && (s[n]&0xC0) == 0x80 {
		n--
	}
	return s[:n] + "…"
}
