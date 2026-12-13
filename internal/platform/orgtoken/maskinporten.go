package orgtoken

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/maskinporten"
)

// MaskinportenRefreshBefore is how long before its exp a cached exchanged token is replaced, .NET's
// TokenExpirationMargin (MaskinportenClient.cs:28; O16). The Maskinporten token itself must also be valid for at
// least this long when it arrives.
const MaskinportenRefreshBefore = 30 * time.Second

// MaskinportenConfig configures NewMaskinporten.
type MaskinportenConfig struct {
	// Grant gets the Maskinporten token.
	Grant *maskinporten.Client
	// AuthenticationEndpoint is PlatformSettings__ApiAuthenticationEndpoint.
	AuthenticationEndpoint string
	// SubscriptionKey is PlatformSettings__SubscriptionKey, sent as Ocp-Apim-Subscription-Key when not empty.
	SubscriptionKey string
	// Org is the app's org; ttd asks the exchange for a test token (?test=true, MaskinportenClient.cs:294-297,379).
	Org string
	// Scopes nil means DefaultScopes.
	Scopes []string
	// HTTP options for the exchange client (tests).
	HTTP []httpx.Option
	// Log gets one info line per new Altinn token (never the token): which source, which client, when it expires.
	// nil logs nothing.
	Log *slog.Logger
	// ClientID is only for that log line.
	ClientID string
}

// NewMaskinporten gets a Maskinporten token with the JWT-bearer grant and exchanges it at
// GET {AuthenticationEndpoint}exchange/maskinporten for an Altinn token, which is cached until
// MaskinportenRefreshBefore its exp (MaskinportenClient.cs:155-167,281-336,722-743).
//
// NEVER RUN AGAINST REAL MASKINPORTEN: verified only against maskinportentest's fakes.
func NewMaskinporten(cfg MaskinportenConfig) (Source, error) {
	if cfg.Grant == nil {
		return nil, errors.New("orgtoken: a Maskinporten client is required")
	}
	if cfg.Org == "" {
		return nil, errors.New("orgtoken: org is required")
	}
	if cfg.AuthenticationEndpoint == "" {
		return nil, errors.New("orgtoken: PlatformSettings__ApiAuthenticationEndpoint is required")
	}
	scopes := cfg.Scopes
	if scopes == nil {
		scopes = DefaultScopes
	}
	if _, err := maskinporten.FormatScopes(scopes); err != nil {
		return nil, fmt.Errorf("orgtoken: %w", err)
	}
	base := cfg.AuthenticationEndpoint
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	opts := append(append([]httpx.Option(nil), cfg.HTTP...), httpx.WithMaxBodySize(maxTokenSize))
	hc, err := httpx.New(base, opts...)
	if err != nil {
		return nil, fmt.Errorf("orgtoken: %w", err)
	}
	log := cfg.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	s := &maskinportenSource{grant: cfg.Grant, http: hc, scopes: scopes, subscriptionKey: cfg.SubscriptionKey, log: log, clientID: cfg.ClientID}
	if strings.EqualFold(cfg.Org, "ttd") {
		s.query = url.Values{"test": {"true"}}
	}
	s.cache = newCache(s.get, MaskinportenRefreshBefore)
	return s, nil
}

type maskinportenSource struct {
	*cache
	grant           *maskinporten.Client
	http            *httpx.Client
	scopes          []string
	subscriptionKey string
	query           url.Values
	log             *slog.Logger
	clientID        string
}

func (s *maskinportenSource) get(ctx context.Context) (string, time.Time, error) {
	mp, err := s.grant.Token(ctx, s.scopes)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("orgtoken: maskinporten: %w", err)
	}
	if !s.now().Before(mp.Expires.Add(-MaskinportenRefreshBefore)) {
		return "", time.Time{}, fmt.Errorf("orgtoken: maskinporten token: %w", ErrTokenExpired)
	}
	h := http.Header{"Authorization": {"Bearer " + mp.Value}, "Accept": {"text/plain"}}
	if s.subscriptionKey != "" {
		h.Set(httpx.HeaderSubscriptionKey, s.subscriptionKey)
	}
	resp, err := s.http.Do(ctx, httpx.Request{Method: http.MethodGet, Path: "exchange/maskinporten", Query: s.query, Header: h})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("orgtoken: token exchange: %w", sanitize(err))
	}
	tok := strings.TrimSpace(string(resp.Body))
	exp, err := maskinporten.Expiry(tok)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("orgtoken: exchanged token: %w", err)
	}
	s.log.InfoContext(ctx, "service owner token from Maskinporten and the exchange", "client", s.clientID, "expires", exp.UTC().Format(time.RFC3339))
	return tok, exp, nil
}
