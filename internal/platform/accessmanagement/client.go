package accessmanagement

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"altinn.studio/app-lib-go/internal/platform/register"
)

// authorizedPartiesQuery is AuthorizationClient._authorizedPartiesQuery, in the order .NET sends it.
// includePartiesViaKeyRoles is set explicitly because Access Management otherwise narrows the list by the user's
// profile settings.
const authorizedPartiesQuery = "includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true" +
	"&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true"

// StatusError is any answer other than 200. .NET logs it and treats the list as unavailable (null).
type StatusError struct {
	Status int
	Body   string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("accessmanagement: unexpected status %d: %s", e.Status, e.Body)
}

// Client is what handlers code against.
type Client interface {
	// GetAuthorizedParties reads the parties the token's user can act for, mapped to register parties with
	// subunits as ChildParties (AuthorizationClient.GetPartyList). An error corresponds to .NET's null.
	GetAuthorizedParties(ctx context.Context, token string) ([]register.Party, error)
}

// Config configures the HTTP client.
type Config struct {
	// BaseURL is PlatformSettings:ApiAccessManagementEndpoint, for example
	// "http://local.altinn.cloud:8000/accessmanagement/api/v1/". A trailing slash is optional.
	BaseURL string
	// SubscriptionKey is PlatformSettings:SubscriptionKey, sent as Ocp-Apim-Subscription-Key when not empty.
	SubscriptionKey string
	// HTTPClient defaults to a client with a 30 s timeout.
	HTTPClient *http.Client
}

// HTTPClient implements Client. Safe for concurrent use. It sends no PlatformAccessToken: .NET passes none for
// this call.
//
// Not shared with internal/httpx on purpose: this package was written while that helper was being built.
type HTTPClient struct {
	url  string
	cfg  Config
	http *http.Client
}

var _ Client = (*HTTPClient)(nil)

// New returns an HTTPClient.
func New(cfg Config) (*HTTPClient, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("accessmanagement: BaseURL is required")
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	u, err := url.JoinPath(strings.TrimRight(cfg.BaseURL, "/"), "enduser", "authorizedparties")
	if err != nil {
		return nil, fmt.Errorf("accessmanagement: BaseURL: %w", err)
	}
	return &HTTPClient{url: u + "?" + authorizedPartiesQuery, cfg: cfg, http: hc}, nil
}

// GetAuthorizedParties implements Client.
func (c *HTTPClient) GetAuthorizedParties(ctx context.Context, token string) ([]register.Party, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, fmt.Errorf("accessmanagement: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if c.cfg.SubscriptionKey != "" {
		req.Header.Set("Ocp-Apim-Subscription-Key", c.cfg.SubscriptionKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("accessmanagement: GET authorizedparties: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("accessmanagement: read authorizedparties: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		if len(body) > 300 {
			body = body[:300]
		}
		return nil, &StatusError{Status: resp.StatusCode, Body: string(body)}
	}
	var out struct {
		Data []AuthorizedParty `json:"data"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("accessmanagement: decode authorizedparties: %w", err)
	}
	return ToParties(out.Data), nil
}

// Fake is an in-memory Client for handler tests.
type Fake struct {
	mu      sync.Mutex
	Parties []register.Party
	// Err, when set, is returned by every call (the .NET null).
	Err error
	// Tokens records the token of every call.
	Tokens []string
}

var _ Client = (*Fake)(nil)

// NewFake returns a Fake serving the given parties.
func NewFake(parties ...register.Party) *Fake { return &Fake{Parties: parties} }

// GetAuthorizedParties implements Client. It returns deep-enough copies so that callers may filter in place.
func (f *Fake) GetAuthorizedParties(_ context.Context, token string) ([]register.Party, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Tokens = append(f.Tokens, token)
	if f.Err != nil {
		return nil, f.Err
	}
	out := make([]register.Party, len(f.Parties))
	for i, p := range f.Parties {
		out[i] = clone(p)
	}
	return out, nil
}

func clone(p register.Party) register.Party {
	if p.ChildParties != nil {
		kids := make([]register.Party, len(p.ChildParties))
		for i, c := range p.ChildParties {
			kids[i] = clone(c)
		}
		p.ChildParties = kids
	}
	return p
}
