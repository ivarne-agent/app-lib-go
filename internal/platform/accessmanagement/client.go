package accessmanagement

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/register"
)

// maxBodySize is the largest authorized parties response the client reads; a larger one is an error.
const maxBodySize = 32 << 20

// authorizedPartiesQuery is AuthorizationClient._authorizedPartiesQuery, in the order .NET sends it.
// includePartiesViaKeyRoles is set explicitly because Access Management otherwise narrows the list by the user's
// profile settings.
const authorizedPartiesQuery = "includeRoles=true&includeAccessPackages=true&includeResources=true&includeInstances=true" +
	"&includePartiesViaKeyRoles=true&includeSubParties=true&includeInactiveParties=true"

// StatusError is any answer other than 200. .NET logs it and treats the list as unavailable (null). It unwraps to
// the *httpx.Error of the answer, when there is one.
type StatusError struct {
	Status int
	Body   string
	cause  *httpx.Error
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("accessmanagement: unexpected status %d: %s", e.Status, e.Body)
}

// Unwrap returns the *httpx.Error the answer came as, or nil.
func (e *StatusError) Unwrap() error {
	if e.cause == nil {
		return nil
	}
	return e.cause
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
type HTTPClient struct {
	http   *httpx.Client
	subKey string
}

var _ Client = (*HTTPClient)(nil)

// New returns an HTTPClient.
func New(cfg Config) (*HTTPClient, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("accessmanagement: BaseURL is required")
	}
	opts := []httpx.Option{
		httpx.WithMaxBodySize(maxBodySize),
		// The query is set as one string, because httpx would sort the parameters and .NET sends them in this order.
		httpx.WithRequestHook(func(_ context.Context, req *http.Request) error {
			req.URL.RawQuery = authorizedPartiesQuery
			return nil
		}),
	}
	if cfg.HTTPClient != nil {
		opts = append(opts, httpx.WithHTTPClient(cfg.HTTPClient))
	}
	c, err := httpx.New(cfg.BaseURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("accessmanagement: %w", err)
	}
	return &HTTPClient{http: c, subKey: cfg.SubscriptionKey}, nil
}

// GetAuthorizedParties implements Client.
func (c *HTTPClient) GetAuthorizedParties(ctx context.Context, token string) ([]register.Party, error) {
	h := http.Header{}
	if token != "" {
		h.Set("Authorization", "Bearer "+token)
	}
	if c.subKey != "" {
		h.Set("Ocp-Apim-Subscription-Key", c.subKey)
	}
	var out struct {
		Data []AuthorizedParty `json:"data"`
	}
	_, err := c.http.DoJSON(ctx, httpx.Request{Method: http.MethodGet, Path: "enduser/authorizedparties", Header: h}, nil, &out)
	if err != nil {
		var he *httpx.Error
		if errors.As(err, &he) {
			return nil, &StatusError{Status: he.Status, Body: he.BodyExcerpt, cause: he}
		}
		return nil, fmt.Errorf("accessmanagement: %w", err)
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
