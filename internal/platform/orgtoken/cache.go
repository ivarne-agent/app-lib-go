package orgtoken

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"altinn.studio/app-lib-go/internal/httpx"
)

// ErrTokenExpired means a token arrived that expires within the refresh margin, so it cannot be used. .NET throws
// MaskinportenTokenExpiredException in the same case (MaskinportenClient.cs:705-711,734-740).
var ErrTokenExpired = errors.New("orgtoken: the issued token expires within the refresh margin")

// fetchFunc gets a new token and its exp. Its errors must not contain the token.
type fetchFunc func(ctx context.Context) (token string, exp time.Time, err error)

// cache is the one token cache every source uses: it keeps the last token until margin before its exp, lets
// concurrent callers share one fetch (single flight), and never keeps a failure, so the next caller tries again.
// A fetch outlives a caller that gives up, so that the other waiters still get the token.
type cache struct {
	fetch  fetchFunc
	margin time.Duration
	now    func() time.Time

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

func newCache(f fetchFunc, margin time.Duration) *cache {
	return &cache{fetch: f, margin: margin, now: time.Now}
}

// Token implements Source.
func (c *cache) Token(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.token != "" && c.now().Before(c.exp.Add(-c.margin)) {
		tok := c.token
		c.mu.Unlock()
		return tok, nil
	}
	f := c.inflight
	if f == nil {
		f = &fetch{done: make(chan struct{})}
		c.inflight = f
		go c.run(context.WithoutCancel(ctx), f)
	}
	c.mu.Unlock()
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

func (c *cache) run(ctx context.Context, f *fetch) {
	f.token, f.exp, f.err = c.fetch(ctx)
	if f.err == nil && !c.now().Before(f.exp.Add(-c.margin)) {
		f.token, f.err = "", fmt.Errorf("%w (exp %s, margin %s)", ErrTokenExpired, f.exp.UTC().Format(time.RFC3339), c.margin)
	}
	c.mu.Lock()
	if f.err == nil {
		c.token, c.exp = f.token, f.exp
	}
	c.inflight = nil
	c.mu.Unlock()
	close(f.done)
}

// sanitize drops the response body and headers from an HTTP error, keeping method, URL (already without its
// query) and status, so that an error can never carry a token a server echoed. Other errors pass unchanged.
func sanitize(err error) error {
	var he *httpx.Error
	if !errors.As(err, &he) {
		return err
	}
	return &httpx.Error{Method: he.Method, URL: he.URL, Status: he.Status}
}
