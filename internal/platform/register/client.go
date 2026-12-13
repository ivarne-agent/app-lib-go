// Package register is the client of the Altinn Register, as much as the instantiate flow and the frontend's party
// data need: a party by id and a party by organisation number or national identity number.
//
// Sources: Altinn.App.Core Infrastructure/Clients/Register/AltinnPartyClient.cs (GetParty, LookupParty),
// Helpers/InstantiationHelper.cs.
package register

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"altinn.studio/app-lib-go/internal/httpx"
)

// maxBodySize is the largest Register response the client reads; a larger one is an error.
const maxBodySize = 8 << 20

// ErrPartyNotFound means the Register has no such party for this caller. GetParty returns it for the answers .NET
// maps to null: 401 (a user token deliberately gets 401 for "not yours" too), 404 and 400.
var ErrPartyNotFound = errors.New("register: party not found")

// StatusError is an unexpected answer from the Register (.NET: PlatformHttpException). The instantiate flow maps
// Status 401 of LookupParty to a 403 response. It unwraps to the *httpx.Error of the answer, when there is one.
type StatusError struct {
	Status int
	Body   string
	cause  *httpx.Error
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("register: unexpected status %d: %s", e.Status, e.Body)
}

// Unwrap returns the *httpx.Error the answer came as, or nil.
func (e *StatusError) Unwrap() error {
	if e.cause == nil {
		return nil
	}
	return e.cause
}

// statusError converts the error of an httpx call: an *httpx.Error becomes a *StatusError, anything else is
// returned with the package name.
func statusError(err error) error {
	var he *httpx.Error
	if errors.As(err, &he) {
		return &StatusError{Status: he.Status, Body: he.BodyExcerpt, cause: he}
	}
	return fmt.Errorf("register: %w", err)
}

// Client is what handlers code against.
type Client interface {
	// GetParty reads GET parties/{partyID} with the caller's token. Returns ErrPartyNotFound for 401, 404 and 400.
	GetParty(ctx context.Context, token string, partyID int) (*Party, error)
	// GetPartyUnchecked is .NET's IRegisterClient.GetPartyUnchecked: POST parties/partylist?fetchSubUnits=true with
	// [partyID] and the caller's token. Register does not check that the caller may represent the party (GET
	// parties/{id} does: 401 for anyone else's party). Returns ErrPartyNotFound for 404 or a list without the party;
	// any other status other than 200 is a *StatusError.
	GetPartyUnchecked(ctx context.Context, token string, partyID int) (*Party, error)
	// LookupParty reads POST parties/lookup with {"ssn":..,"orgNo":..}. Any status other than 200 is a *StatusError.
	LookupParty(ctx context.Context, token string, lookup Lookup) (*Party, error)
}

// Config configures the HTTP client.
type Config struct {
	// BaseURL is PlatformSettings:ApiRegisterEndpoint, for example "http://local.altinn.cloud:8000/register/api/v1/".
	BaseURL string
	// SubscriptionKey is PlatformSettings:SubscriptionKey, sent as Ocp-Apim-Subscription-Key when not empty.
	SubscriptionKey string
	// PlatformAccessToken returns the PlatformAccessToken header value; nil or an empty result omits the header
	// (localtest, and runtime version 9 where the platform proxy adds it).
	PlatformAccessToken func(ctx context.Context) (string, error)
	// HTTPClient defaults to a client with a 30 s timeout.
	HTTPClient *http.Client
}

// HTTPClient implements Client against the Register API. Safe for concurrent use.
type HTTPClient struct {
	http   *httpx.Client
	subKey string
}

var _ Client = (*HTTPClient)(nil)

// New returns an HTTPClient.
func New(cfg Config) (*HTTPClient, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("register: BaseURL is required")
	}
	opts := []httpx.Option{httpx.WithMaxBodySize(maxBodySize)}
	if cfg.HTTPClient != nil {
		opts = append(opts, httpx.WithHTTPClient(cfg.HTTPClient))
	}
	if cfg.PlatformAccessToken != nil {
		opts = append(opts, httpx.WithRequestHook(func(ctx context.Context, req *http.Request) error {
			pat, err := cfg.PlatformAccessToken(ctx)
			if err != nil {
				return fmt.Errorf("platform access token: %w", err)
			}
			if pat != "" {
				req.Header.Set(httpx.HeaderPlatformAccessToken, pat)
			}
			return nil
		}))
	}
	c, err := httpx.New(cfg.BaseURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("register: %w", err)
	}
	return &HTTPClient{http: c, subKey: cfg.SubscriptionKey}, nil
}

// GetParty implements Client.
func (c *HTTPClient) GetParty(ctx context.Context, token string, partyID int) (*Party, error) {
	var p Party
	_, err := c.http.DoJSON(ctx, c.request(http.MethodGet, "parties/"+strconv.Itoa(partyID), token), nil, &p)
	if err != nil {
		switch status := httpx.StatusOf(err); status {
		case http.StatusUnauthorized, http.StatusNotFound, http.StatusBadRequest:
			return nil, fmt.Errorf("%w: party %d, status %d", ErrPartyNotFound, partyID, status)
		}
		return nil, statusError(err)
	}
	return &p, nil
}

// GetPartyUnchecked implements Client.
func (c *HTTPClient) GetPartyUnchecked(ctx context.Context, token string, partyID int) (*Party, error) {
	var list []Party
	req := c.request(http.MethodPost, "parties/partylist", token)
	req.Query = url.Values{"fetchSubUnits": {"true"}}
	req.Idempotent = true // a read
	_, err := c.http.DoJSON(ctx, req, []int{partyID}, &list)
	if err != nil {
		if httpx.StatusOf(err) == http.StatusNotFound {
			return nil, fmt.Errorf("%w: party %d, status 404", ErrPartyNotFound, partyID)
		}
		return nil, statusError(err)
	}
	for i := range list {
		if list[i].PartyID == partyID {
			return &list[i], nil
		}
	}
	return nil, fmt.Errorf("%w: party %d not in the party list", ErrPartyNotFound, partyID)
}

// LookupParty implements Client.
func (c *HTTPClient) LookupParty(ctx context.Context, token string, lookup Lookup) (*Party, error) {
	var p Party
	_, err := c.http.DoJSON(ctx, c.request(http.MethodPost, "parties/lookup", token), lookup, &p)
	if err != nil {
		return nil, statusError(err)
	}
	return &p, nil
}

// request builds the request with the headers every Register call carries; the platform access token is added by
// a hook.
func (c *HTTPClient) request(method, path, token string) httpx.Request {
	h := http.Header{}
	if token != "" {
		h.Set("Authorization", "Bearer "+token)
	}
	if c.subKey != "" {
		h.Set(httpx.HeaderSubscriptionKey, c.subKey)
	}
	return httpx.Request{Method: method, Path: path, Header: h}
}
