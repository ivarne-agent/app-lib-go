// Package orgtoken gives the app a service owner token: an Altinn token for the app's org (urn:altinn:org), which
// the process callbacks use for every Storage write. The .NET counterpart is AuthenticationMethod.ServiceOwner(),
// MaskinportenClient.GetAltinnExchangedToken (Altinn.App.Core/Features/Maskinporten/MaskinportenClient.cs).
//
// Only the localtest source exists so far: localtest's /Home/GetTestOrgToken issues the token directly. The
// Maskinporten source (a JWK client assertion exchanged at {authentication}/exchange/maskinporten) is later work.
//
// A service owner token can do everything the org may do in every instance of every app of the org. Nothing in
// this package logs it or puts it in an error.
package orgtoken

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"altinn.studio/app-lib-go/internal/httpx"
)

// Source gives a service owner token for the app's org.
type Source interface {
	Token(ctx context.Context) (string, error)
}

// DefaultScopes are the scopes .NET asks for (AuthenticationMethod.ServiceOwner).
var DefaultScopes = []string{"altinn:serviceowner", "altinn:serviceowner/instances.read", "altinn:serviceowner/instances.write"}

// RefreshBefore is how long before its exp a cached token is replaced.
const RefreshBefore = 60 * time.Second

// maxTokenSize bounds the token response; a JWT of the localtest kind is about 1 KiB.
const maxTokenSize = 64 << 10

// NewLocaltest fetches GET {platformBase}Home/GetTestOrgToken?org={org}&authenticationLevel=3&scopes={scopes}
// and caches the token until RefreshBefore its exp. Concurrent callers share one fetch. platformBase is the
// localtest front door, such as "http://local.altinn.cloud:8000/"; scopes nil means DefaultScopes.
func NewLocaltest(platformBase, org string, scopes []string, http ...httpx.Option) (Source, error) {
	if org == "" {
		return nil, errors.New("orgtoken: org is required")
	}
	if scopes == nil {
		scopes = DefaultScopes
	}
	if !strings.HasSuffix(platformBase, "/") {
		platformBase += "/"
	}
	opts := append(append([]httpx.Option(nil), http...), httpx.WithMaxBodySize(maxTokenSize))
	hc, err := httpx.New(platformBase, opts...)
	if err != nil {
		return nil, fmt.Errorf("orgtoken: %w", err)
	}
	return &localtest{
		http: hc,
		query: url.Values{
			"org":                 {org},
			"authenticationLevel": {"3"},
			"scopes":              {strings.Join(scopes, " ")},
		},
		now: time.Now,
	}, nil
}

type localtest struct {
	http  *httpx.Client
	query url.Values
	now   func() time.Time

	mu       sync.Mutex
	token    string
	exp      time.Time
	inflight *fetch
}

// fetch is one token request that every caller waiting for a token shares.
type fetch struct {
	done  chan struct{}
	token string
	exp   time.Time
	err   error
}

// Token implements Source.
func (s *localtest) Token(ctx context.Context) (string, error) {
	s.mu.Lock()
	if s.token != "" && s.now().Before(s.exp.Add(-RefreshBefore)) {
		tok := s.token
		s.mu.Unlock()
		return tok, nil
	}
	f := s.inflight
	if f == nil {
		f = &fetch{done: make(chan struct{})}
		s.inflight = f
		// The fetch outlives a caller that gives up, so that the others still get the token.
		go s.run(context.WithoutCancel(ctx), f)
	}
	s.mu.Unlock()
	select {
	case <-f.done:
		if f.err != nil {
			return "", f.err
		}
		return f.token, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (s *localtest) run(ctx context.Context, f *fetch) {
	f.token, f.exp, f.err = s.get(ctx)
	s.mu.Lock()
	if f.err == nil {
		s.token, s.exp = f.token, f.exp
	}
	s.inflight = nil
	s.mu.Unlock()
	close(f.done)
}

func (s *localtest) get(ctx context.Context) (string, time.Time, error) {
	resp, err := s.http.Do(ctx, httpx.Request{
		Method: http.MethodGet, Path: "Home/GetTestOrgToken", Query: s.query,
		Header: http.Header{"Accept": {"text/plain"}},
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("orgtoken: get localtest token: %w", err)
	}
	tok := strings.TrimSpace(string(resp.Body))
	exp, err := expiry(tok)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("orgtoken: localtest token: %w", err)
	}
	return tok, exp, nil
}

// expiry reads the exp claim of a JWT without checking its signature: the token is passed on, not trusted
// here. Errors never contain the token.
func expiry(tok string) (time.Time, error) {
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
