package authorization

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ErrPDPUnavailable wraps every failure to obtain a usable answer from the PDP: a transport error, a status other
// than 200 or an undecodable body. The .NET app treats all of these as "not authorized" (AuthorizationClient returns
// false, or an empty multi decision result), so handlers can answer 403 for it; use errors.Is to tell them apart from
// context cancellation, which is returned as is.
var ErrPDPUnavailable = errors.New("authorization: PDP unavailable")

const (
	headerSubscriptionKey = "Ocp-Apim-Subscription-Key"
	headerForwardedFor    = "x-forwarded-for"
	maxResponseBytes      = 8 << 20
)

// Config configures the PDP client.
type Config struct {
	// BaseURL is PlatformSettings:ApiAuthorizationEndpoint, for example "http://local.altinn.cloud:8000/authorization/api/v1/".
	BaseURL string
	// SubscriptionKey is PlatformSettings:SubscriptionKey. Sent as Ocp-Apim-Subscription-Key when not empty.
	SubscriptionKey string
	// HTTPClient is the HTTP client to use; nil means a client with a 30 s timeout.
	HTTPClient *http.Client
}

// Client posts XACML JSON requests to the PDP (Altinn.Common.PEP AuthorizationApiClient). It is safe for
// concurrent use.
//
// The call carries no bearer token and no platform access token: the PDP decides from the XACML subject attributes
// in the body alone. Headers: Content-Type application/json; charset=utf-8, Accept application/json,
// Ocp-Apim-Subscription-Key, and x-forwarded-for when the context has one (see WithForwardedFor).
//
// Not shared with internal/httpx on purpose: this package was written while that helper was being built.
type Client struct {
	url  string
	key  string
	http *http.Client
}

// NewClient returns a Client for cfg.
func NewClient(cfg Config) (*Client, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("authorization: BaseURL is required")
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{url: strings.TrimRight(cfg.BaseURL, "/") + "/decision", key: cfg.SubscriptionKey, http: hc}, nil
}

type forwardedForKey struct{}

// WithForwardedFor returns a context that makes the client send x-forwarded-for with the original caller's address,
// as .NET copies the header of the inbound request.
func WithForwardedFor(ctx context.Context, value string) context.Context {
	return context.WithValue(ctx, forwardedForKey{}, value)
}

// Decide posts req to {BaseURL}decision and returns the results of a 200 answer.
func (c *Client) Decide(ctx context.Context, req RequestRoot) ([]Result, error) {
	body, err := Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("authorization: encode request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("authorization: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json; charset=utf-8")
	httpReq.Header.Set("Accept", "application/json")
	if c.key != "" {
		httpReq.Header.Set(headerSubscriptionKey, c.key)
	}
	if ff, _ := ctx.Value(forwardedForKey{}).(string); ff != "" {
		httpReq.Header.Set(headerForwardedFor, ff)
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %v", ErrPDPUnavailable, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: read body: %v", ErrPDPUnavailable, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d: %s", ErrPDPUnavailable, resp.StatusCode, truncate(string(data), 300))
	}
	var out Response
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("%w: decode response: %v", ErrPDPUnavailable, err)
	}
	if out.Response == nil {
		// .NET: "response?.Response == null" is the same failure as a non-200 answer.
		return nil, fmt.Errorf("%w: response has no results", ErrPDPUnavailable)
	}
	return out.Response, nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
