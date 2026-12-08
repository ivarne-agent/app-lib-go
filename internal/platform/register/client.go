// Package register is the client of the Altinn Register, as much as the instantiate flow and the frontend's party
// data need: a party by id and a party by organisation number or national identity number.
//
// Sources: Altinn.App.Core Infrastructure/Clients/Register/AltinnPartyClient.cs (GetParty, LookupParty),
// Helpers/InstantiationHelper.cs.
package register

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ErrPartyNotFound means the Register has no such party for this caller. GetParty returns it for the answers .NET
// maps to null: 401 (a user token deliberately gets 401 for "not yours" too), 404 and 400.
var ErrPartyNotFound = errors.New("register: party not found")

// StatusError is an unexpected answer from the Register (.NET: PlatformHttpException). The instantiate flow maps
// Status 401 of LookupParty to a 403 response.
type StatusError struct {
	Status int
	Body   string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("register: unexpected status %d: %s", e.Status, e.Body)
}

// Client is what handlers code against.
type Client interface {
	// GetParty reads GET parties/{partyID} with the caller's token. Returns ErrPartyNotFound for 401, 404 and 400.
	GetParty(ctx context.Context, token string, partyID int) (*Party, error)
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
//
// Not shared with internal/httpx on purpose: this package was written while that helper was being built.
type HTTPClient struct {
	base string
	cfg  Config
	http *http.Client
}

var _ Client = (*HTTPClient)(nil)

// New returns an HTTPClient.
func New(cfg Config) (*HTTPClient, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("register: BaseURL is required")
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &HTTPClient{base: strings.TrimRight(cfg.BaseURL, "/") + "/", cfg: cfg, http: hc}, nil
}

// GetParty implements Client.
func (c *HTTPClient) GetParty(ctx context.Context, token string, partyID int) (*Party, error) {
	status, body, err := c.do(ctx, http.MethodGet, "parties/"+strconv.Itoa(partyID), token, nil)
	if err != nil {
		return nil, err
	}
	switch status {
	case http.StatusOK:
		return decodeParty(body)
	case http.StatusUnauthorized, http.StatusNotFound, http.StatusBadRequest:
		return nil, fmt.Errorf("%w: party %d, status %d", ErrPartyNotFound, partyID, status)
	default:
		return nil, &StatusError{Status: status, Body: truncate(body)}
	}
}

// LookupParty implements Client.
func (c *HTTPClient) LookupParty(ctx context.Context, token string, lookup Lookup) (*Party, error) {
	payload, err := json.Marshal(lookup)
	if err != nil {
		return nil, err
	}
	status, body, err := c.do(ctx, http.MethodPost, "parties/lookup", token, payload)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, &StatusError{Status: status, Body: truncate(body)}
	}
	return decodeParty(body)
}

func decodeParty(body []byte) (*Party, error) {
	var p Party
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("register: decode party: %w", err)
	}
	return &p, nil
}

func (c *HTTPClient) do(ctx context.Context, method, path, token string, body []byte) (int, []byte, error) {
	u, err := url.JoinPath(c.base, path)
	if err != nil {
		return 0, nil, fmt.Errorf("register: build url: %w", err)
	}
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return 0, nil, fmt.Errorf("register: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if c.cfg.SubscriptionKey != "" {
		req.Header.Set("Ocp-Apim-Subscription-Key", c.cfg.SubscriptionKey)
	}
	if c.cfg.PlatformAccessToken != nil {
		pat, err := c.cfg.PlatformAccessToken(ctx)
		if err != nil {
			return 0, nil, fmt.Errorf("register: platform access token: %w", err)
		}
		if pat != "" {
			req.Header.Set("PlatformAccessToken", pat)
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("register: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return 0, nil, fmt.Errorf("register: read %s %s: %w", method, path, err)
	}
	return resp.StatusCode, data, nil
}

func truncate(b []byte) string {
	if len(b) > 300 {
		return string(b[:300]) + "..."
	}
	return string(b)
}
