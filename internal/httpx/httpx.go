// Package httpx is a small HTTP client wrapper for the platform clients: it joins paths onto a base URL, encodes
// and decodes JSON, turns error responses into a typed error, and retries idempotent requests a bounded number
// of times when the connection fails or the server answers 502, 503 or 504.
//
// The .NET clients (Altinn.App.Core/Infrastructure/Clients) have no retry at all, so the default here is
// deliberately conservative: two retries, only for idempotent methods, only for transport errors and gateway
// statuses, never for a cancelled or expired context. Nothing in this package logs headers or bodies.
package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// The headers every platform client sets.
const (
	// HeaderSubscriptionKey carries PlatformSettings__SubscriptionKey to the API gateway.
	HeaderSubscriptionKey = "Ocp-Apim-Subscription-Key"
	// HeaderPlatformAccessToken carries the token the app signs for itself.
	HeaderPlatformAccessToken = "PlatformAccessToken"
)

const (
	defaultTimeout     = 30 * time.Second
	defaultRetries     = 2
	defaultBackoff     = 100 * time.Millisecond
	maxBackoff         = 2 * time.Second
	defaultMaxBodySize = 64 << 20
	maxRedirects       = 10
)

// RequestHook is called for every attempt, after the request is built and before it is sent. It adds headers
// that must be fresh on each attempt, such as a platform access token. An error aborts the request.
type RequestHook func(ctx context.Context, req *http.Request) error

// Client sends requests to one base URL. It is safe for concurrent use.
type Client struct {
	base        *url.URL
	hc          *http.Client
	hooks       []RequestHook
	log         *slog.Logger
	sleep       func(ctx context.Context, d time.Duration) error
	backoff     time.Duration
	maxBodySize int64
	retries     int
	timeout     *time.Duration // set by WithTimeout, applied after all options
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient replaces the underlying http.Client (transport, proxy, TLS). Its Timeout applies per attempt.
func WithHTTPClient(hc *http.Client) Option { return func(c *Client) { c.hc = hc } }

// WithTimeout sets the timeout of one attempt, response body included. Zero means no timeout.
// The default is 30 seconds. It overrides the timeout of a client given with WithHTTPClient.
// The option order does not matter.
func WithTimeout(d time.Duration) Option { return func(c *Client) { c.timeout = &d } }

// WithRetries sets how many times an idempotent request is repeated after a transient failure. Zero disables
// retries. The default is 2.
func WithRetries(n int) Option { return func(c *Client) { c.retries = max(n, 0) } }

// WithBackoff sets the delay before the first retry; each further retry doubles it, up to two seconds. The
// default is 100 ms.
func WithBackoff(d time.Duration) Option { return func(c *Client) { c.backoff = d } }

// WithRequestHook adds a hook that runs for every attempt, in the order added.
func WithRequestHook(h RequestHook) Option { return func(c *Client) { c.hooks = append(c.hooks, h) } }

// WithLogger sets the logger for debug messages. The default discards everything.
func WithLogger(l *slog.Logger) Option { return func(c *Client) { c.log = l } }

// WithMaxBodySize limits how many bytes of a response body are read. A larger body is an error. The default is
// 64 MiB.
func WithMaxBodySize(n int64) Option { return func(c *Client) { c.maxBodySize = n } }

// New returns a client for baseURL, such as "http://host/storage/api/v1/". The path of baseURL is kept, and
// request paths are appended to it.
func New(baseURL string, opts ...Option) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("base URL %q must be absolute", baseURL)
	}
	c := &Client{
		base:        u,
		hc:          NewHTTPClient(),
		log:         slog.New(slog.DiscardHandler),
		retries:     defaultRetries,
		backoff:     defaultBackoff,
		maxBodySize: defaultMaxBodySize,
		sleep:       sleepContext,
	}
	for _, o := range opts {
		o(c)
	}
	if c.hc == nil {
		c.hc = NewHTTPClient()
	}
	if c.timeout != nil {
		hc := *c.hc
		hc.Timeout = *c.timeout
		c.hc = &hc
	}
	return c, nil
}

// NewHTTPClient returns the default http.Client for platform clients: a 30 second timeout per attempt and a
// redirect policy that follows redirects to the same host only. A redirect to another host is an error, so
// headers such as PlatformAccessToken and the subscription key never reach a host the client was not
// configured for. (Go drops Authorization on its own, but not custom headers.)
func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: defaultTimeout, CheckRedirect: sameHostRedirects}
}

func sameHostRedirects(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("stopped after %d redirects", maxRedirects)
	}
	if req.URL.Host != via[0].URL.Host {
		return fmt.Errorf("refusing redirect to another host (%s)", req.URL.Hostname())
	}
	return nil
}

// checkPath rejects a request path that would be resolved or mangled when joined onto the base URL.
func checkPath(p string) error {
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.ContainsAny(seg, `%\`) {
			return fmt.Errorf("unsafe request path %q: segments must be non-empty, not . or .., and without %% or \\", p)
		}
	}
	return nil
}

// Request describes one call.
type Request struct {
	// Query is added to the URL.
	Query url.Values
	// Header is added to the request before the hooks run, so a hook may overwrite it.
	Header http.Header
	// Method is the HTTP method.
	Method string
	// Path is relative to the client's base URL, without a leading slash. Segments are not escaped: pass them
	// already safe (GUIDs, ids).
	Path string
	// Body is sent as is. Set the content type in Header.
	Body []byte
	// Idempotent marks a POST as safe to repeat, such as one that carries an Idempotency-Key. GET, HEAD, PUT,
	// DELETE and OPTIONS are always treated as idempotent.
	Idempotent bool
	// NoRetry turns retries off for this request, for example a DELETE whose repeat would answer 404 if the
	// first attempt had been carried out and only its response was lost.
	NoRetry bool
}

// Response is a completed call with a 2xx status.
type Response struct {
	Header http.Header
	Body   []byte
	Status int
}

// Do sends the request and returns the response if the status is 2xx. Any other status is an *Error.
func (c *Client) Do(ctx context.Context, r Request) (*Response, error) {
	if err := checkPath(r.Path); err != nil {
		return nil, err
	}
	target := c.base.JoinPath(r.Path)
	if len(r.Query) > 0 {
		target.RawQuery = r.Query.Encode()
	}
	retryable := !r.NoRetry && (r.Idempotent || isIdempotent(r.Method))

	var lastErr error
	for attempt := 0; ; attempt++ {
		resp, err := c.attempt(ctx, r, target)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !retryable || attempt >= c.retries || ctx.Err() != nil || !isTransient(err) {
			return nil, err
		}
		delay := min(c.backoff<<attempt, maxBackoff)
		c.log.DebugContext(ctx, "retrying platform request", "method", r.Method, "path", target.Path,
			"attempt", attempt+1, "delay", delay, "error", err)
		if err := c.sleep(ctx, delay); err != nil {
			return nil, fmt.Errorf("%w (last error: %w)", err, lastErr)
		}
	}
}

// DoJSON sends in as JSON (when not nil) and decodes a JSON response into out (when not nil).
func (c *Client) DoJSON(ctx context.Context, r Request, in, out any) (*Response, error) {
	if in != nil {
		body, err := json.Marshal(in)
		if err != nil {
			return nil, fmt.Errorf("encode request body: %w", err)
		}
		r.Body = body
		r.Header = withHeader(r.Header, "Content-Type", "application/json")
	}
	r.Header = withHeader(r.Header, "Accept", "application/json")
	resp, err := c.Do(ctx, r)
	if err != nil {
		return nil, err
	}
	if out != nil {
		if err := json.Unmarshal(resp.Body, out); err != nil {
			return resp, fmt.Errorf("decode %s %s response: %w", r.Method, r.Path, err)
		}
	}
	return resp, nil
}

func (c *Client) attempt(ctx context.Context, r Request, target *url.URL) (*Response, error) {
	var body io.Reader
	if r.Body != nil {
		body = bytes.NewReader(r.Body)
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, target.String(), body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	for k, v := range r.Header {
		req.Header[http.CanonicalHeaderKey(k)] = append([]string(nil), v...)
	}
	for _, h := range c.hooks {
		if err := h(ctx, req); err != nil {
			return nil, fmt.Errorf("request hook: %w", err)
		}
	}

	start := time.Now()
	res, err := c.hc.Do(req)
	if err != nil {
		c.log.DebugContext(ctx, "platform request failed", "method", r.Method, "path", target.Path,
			"duration", time.Since(start), "error", err)
		return nil, &TransportError{Method: r.Method, URL: redact(target), Err: err}
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, c.maxBodySize+1))
	if err != nil {
		return nil, &TransportError{Method: r.Method, URL: redact(target), Err: fmt.Errorf("read response body: %w", err)}
	}
	if int64(len(data)) > c.maxBodySize {
		return nil, fmt.Errorf("%s %s: response body larger than %d bytes", r.Method, redact(target), c.maxBodySize)
	}
	c.log.DebugContext(ctx, "platform request", "method", r.Method, "path", target.Path,
		"status", res.StatusCode, "duration", time.Since(start), "bytes", len(data))

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, newError(r.Method, redact(target), res, data)
	}
	return &Response{Status: res.StatusCode, Header: res.Header, Body: data}, nil
}

func isIdempotent(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete, http.MethodOptions:
		return true
	}
	return false
}

func isTransient(err error) bool {
	var te *TransportError
	if errors.As(err, &te) {
		callerGaveUp := errors.Is(te.Err, context.Canceled) || errors.Is(te.Err, context.DeadlineExceeded)
		return !callerGaveUp || isClientTimeout(te.Err)
	}
	var he *Error
	if errors.As(err, &he) {
		switch he.Status {
		case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}
	}
	return false
}

// isClientTimeout reports a per-attempt http.Client timeout, which is worth another attempt, unlike the
// caller's own deadline (the caller checks ctx.Err() for that).
func isClientTimeout(err error) bool {
	var t interface{ Timeout() bool }
	return errors.As(err, &t) && t.Timeout()
}

// redact returns the URL without its query string, which may carry identifiers a log should not repeat.
func redact(u *url.URL) string {
	c := *u
	c.RawQuery = ""
	c.User = nil
	return c.String()
}

func withHeader(h http.Header, key, value string) http.Header {
	out := h.Clone()
	if out == nil {
		out = http.Header{}
	}
	if out.Get(key) == "" {
		out.Set(key, value)
	}
	return out
}

func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// ContentTypeIsJSON reports whether a Content-Type header names a JSON media type.
func ContentTypeIsJSON(contentType string) bool {
	mt, _, _ := strings.Cut(contentType, ";")
	mt = strings.ToLower(strings.TrimSpace(mt))
	return mt == "application/json" || mt == "application/problem+json" || strings.HasSuffix(mt, "+json")
}
