// Package orgtoken gives the app a service owner token: an Altinn token for the app's org (urn:altinn:org), which
// the process callbacks use for every Storage write. The .NET counterpart is AuthenticationMethod.ServiceOwner(),
// MaskinportenClient.GetAltinnExchangedToken (Altinn.App.Core/Features/Maskinporten/MaskinportenClient.cs).
//
// Two sources share one cache (cache.go: single flight, refresh a margin before exp, failures not kept):
//
//   - NewLocaltest: localtest's /Home/GetTestOrgToken issues the token directly, as .NET does when
//     GeneralSettings:HostName is a localtest host (MaskinportenClient.cs:162-163,343-371).
//   - NewMaskinporten: a Maskinporten token (JWT-bearer grant signed with the app's JWK, package
//     internal/platform/maskinporten) exchanged at {ApiAuthenticationEndpoint}/exchange/maskinporten.
//     NEVER RUN AGAINST REAL MASKINPORTEN: it is verified only against the strict fakes in
//     internal/platform/maskinporten/maskinportentest (and, planned, localtest's fake Maskinporten).
//
// FromConfig picks one of them, or none, from the configuration.
//
// A service owner token can do everything the org may do in every instance of every app of the org. Nothing in
// this package logs it or puts it in an error.
package orgtoken

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/maskinporten"
)

// Source gives a service owner token for the app's org.
type Source interface {
	Token(ctx context.Context) (string, error)
}

// DefaultScopes are the scopes .NET asks for (AuthenticationMethod.ServiceOwner).
var DefaultScopes = []string{"altinn:serviceowner", "altinn:serviceowner/instances.read", "altinn:serviceowner/instances.write"}

// RefreshBefore is how long before its exp a cached localtest token is replaced (O16: localtest tokens are cheap,
// so the margin stays 60 s; the Maskinporten source uses .NET's 30 s, MaskinportenRefreshBefore).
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
	s := &localtest{
		http: hc,
		query: url.Values{
			"org":                 {org},
			"authenticationLevel": {"3"},
			"scopes":              {strings.Join(scopes, " ")},
		},
	}
	s.cache = newCache(s.get, RefreshBefore)
	return s, nil
}

type localtest struct {
	*cache
	http  *httpx.Client
	query url.Values
}

func (s *localtest) get(ctx context.Context) (string, time.Time, error) {
	resp, err := s.http.Do(ctx, httpx.Request{
		Method: http.MethodGet, Path: "Home/GetTestOrgToken", Query: s.query,
		Header: http.Header{"Accept": {"text/plain"}},
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("orgtoken: get localtest token: %w", sanitize(err))
	}
	tok := strings.TrimSpace(string(resp.Body))
	exp, err := expiry(tok)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("orgtoken: localtest token: %w", err)
	}
	return tok, exp, nil
}

// expiry reads the exp claim of a JWT without checking its signature. Errors never contain the token.
func expiry(tok string) (time.Time, error) { return maskinporten.Expiry(tok) }
