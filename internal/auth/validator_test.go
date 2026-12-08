package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"

	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/auth/authtest"
)

func TestValidate(t *testing.T) {
	p := authtest.New(t, "k1")
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	v := auth.NewValidator(p.WellKnown(), auth.WithClock(fixedClock))

	tests := []struct {
		name    string
		token   func() string
		wantErr bool
		check   func(t *testing.T, pr *auth.Principal)
	}{
		{
			name:  "user token",
			token: func() string { return p.Sign(t, "k1", authtest.UserClaims(fixedNow.Add(time.Hour))) },
			check: func(t *testing.T, pr *auth.Principal) {
				if pr.Kind != auth.KindUser || pr.UserID != 1337 || pr.PartyID != 50002 || pr.AuthLevel != 3 || pr.Username != "ola" {
					t.Fatalf("principal = %+v", pr)
				}
			},
		},
		{
			name: "numeric claims",
			token: func() string {
				c := authtest.UserClaims(fixedNow.Add(time.Hour))
				c["urn:altinn:userid"] = 7
				c["urn:altinn:authlevel"] = 4
				return p.Sign(t, "k1", c)
			},
			check: func(t *testing.T, pr *auth.Principal) {
				if pr.UserID != 7 || pr.AuthLevel != 4 {
					t.Fatalf("principal = %+v", pr)
				}
			},
		},
		{
			name: "service owner",
			token: func() string {
				return p.Sign(t, "k1", map[string]any{"urn:altinn:org": "ttd", "urn:altinn:orgNumber": "991825827", "exp": fixedNow.Add(time.Hour).Unix()})
			},
			check: func(t *testing.T, pr *auth.Principal) {
				if pr.Kind != auth.KindServiceOwner || pr.Org != "ttd" || pr.OrgNumber != "991825827" {
					t.Fatalf("principal = %+v", pr)
				}
			},
		},
		{
			name: "organisation",
			token: func() string {
				return p.Sign(t, "k1", map[string]any{"urn:altinn:orgNumber": "991825827", "exp": fixedNow.Add(time.Hour).Unix()})
			},
			check: func(t *testing.T, pr *auth.Principal) {
				if pr.Kind != auth.KindOrganisation {
					t.Fatalf("principal = %+v", pr)
				}
			},
		},
		{
			name:  "expired within skew is accepted",
			token: func() string { return p.Sign(t, "k1", authtest.UserClaims(fixedNow.Add(-5*time.Second))) },
		},
		{
			name:    "expired beyond skew",
			token:   func() string { return p.Sign(t, "k1", authtest.UserClaims(fixedNow.Add(-30*time.Second))) },
			wantErr: true,
		},
		{
			name: "not yet valid",
			token: func() string {
				c := authtest.UserClaims(fixedNow.Add(time.Hour))
				c["nbf"] = fixedNow.Add(time.Minute).Unix()
				return p.Sign(t, "k1", c)
			},
			wantErr: true,
		},
		{
			name: "missing exp",
			token: func() string {
				c := authtest.UserClaims(fixedNow)
				delete(c, "exp")
				return p.Sign(t, "k1", c)
			},
			wantErr: true,
		},
		{
			name: "signed by another key with a known kid",
			token: func() string {
				return authtest.SignWith(t, other, "k1", jose.RS256, authtest.UserClaims(fixedNow.Add(time.Hour)))
			},
			wantErr: true,
		},
		{
			name: "hmac with public key material is refused",
			token: func() string {
				return authtest.SignWith(t, []byte("0123456789abcdef0123456789abcdef"), "k1", jose.HS256, authtest.UserClaims(fixedNow.Add(time.Hour)))
			},
			wantErr: true,
		},
		{name: "garbage", token: func() string { return "not.a.jwt" }, wantErr: true},
		{name: "unsigned", token: func() string { return "eyJhbGciOiJub25lIn0.e30." }, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pr, err := v.Validate(context.Background(), tt.token())
			if tt.wantErr {
				if !errors.Is(err, auth.ErrInvalidToken) {
					t.Fatalf("err = %v, want ErrInvalidToken", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tt.check != nil {
				tt.check(t, pr)
			}
		})
	}
}

func TestKeyRotationRefreshesOnUnknownKid(t *testing.T) {
	p := authtest.New(t, "k1")
	now := fixedNow
	v := auth.NewValidator(p.WellKnown(), auth.WithClock(func() time.Time { return now }))
	ctx := context.Background()

	if _, err := v.Validate(ctx, p.Sign(t, "k1", authtest.UserClaims(now.Add(time.Hour)))); err != nil {
		t.Fatal(err)
	}
	if _, err := v.Validate(ctx, p.Sign(t, "k1", authtest.UserClaims(now.Add(time.Hour)))); err != nil {
		t.Fatal(err)
	}
	if got := p.JWKSCalls.Load(); got != 1 {
		t.Fatalf("jwks fetched %d times for a cached key, want 1", got)
	}

	p.AddKey(t, "k2")
	tokK2 := p.Sign(t, "k2", authtest.UserClaims(now.Add(time.Hour)))

	// Right after the first fetch a refresh is rate limited, so the new key is not found yet.
	if _, err := v.Validate(ctx, tokK2); !errors.Is(err, auth.ErrInvalidToken) {
		t.Fatalf("err = %v, want rejection while rate limited", err)
	}
	now = now.Add(11 * time.Second)
	if _, err := v.Validate(ctx, tokK2); err != nil {
		t.Fatalf("after rotation and interval: %v", err)
	}
	if got := p.JWKSCalls.Load(); got != 2 {
		t.Fatalf("jwks fetched %d times, want 2", got)
	}
}

func TestBogusKidsDoNotHammerTheIssuer(t *testing.T) {
	p := authtest.New(t, "k1")
	v := auth.NewValidator(p.WellKnown(), auth.WithClock(fixedClock))
	p.AddKey(t, "ghost")
	tok := p.Sign(t, "ghost", authtest.UserClaims(fixedNow.Add(time.Hour)))
	p.RemoveKey("ghost")
	for range 20 {
		if _, err := v.Validate(context.Background(), tok); err == nil {
			t.Fatal("token with unknown kid accepted")
		}
	}
	if got := p.JWKSCalls.Load(); got != 1 {
		t.Fatalf("jwks fetched %d times, want 1", got)
	}
}

func TestIssuerUnreachable(t *testing.T) {
	p := authtest.New(t, "k1")
	tok := p.Sign(t, "k1", authtest.UserClaims(fixedNow.Add(time.Hour)))
	p.Close()
	v := auth.NewValidator(p.WellKnown(), auth.WithClock(fixedClock))
	if _, err := v.Validate(context.Background(), tok); err == nil {
		t.Fatal("expected an error")
	}
}

// flakyIdP wraps a transport and can be switched to answer 503 after a delay, counting every request that reaches it.
type flakyIdP struct {
	next  http.RoundTripper
	down  atomic.Bool
	delay time.Duration
	calls atomic.Int32
}

func (f *flakyIdP) RoundTrip(r *http.Request) (*http.Response, error) {
	if !f.down.Load() {
		return f.next.RoundTrip(r)
	}
	f.calls.Add(1)
	select {
	case <-time.After(f.delay):
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: io.NopCloser(strings.NewReader("")), Header: http.Header{}, Request: r}, nil
}

func TestFailingIssuerIsNotHammeredByUnknownKids(t *testing.T) {
	p := authtest.New(t, "k1")
	flaky := &flakyIdP{next: http.DefaultTransport, delay: 100 * time.Millisecond}
	flaky.down.Store(true)
	v := auth.NewValidator(p.WellKnown(), auth.WithClock(fixedClock), auth.WithHTTPClient(&http.Client{Transport: flaky}))
	p.AddKey(t, "ghost")
	tok := p.Sign(t, "ghost", authtest.UserClaims(fixedNow.Add(time.Hour)))

	start := time.Now()
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := v.Validate(context.Background(), tok); err == nil {
				t.Error("token accepted while the issuer is down")
			}
		}()
	}
	wg.Wait()
	if got := flaky.calls.Load(); got > 1 {
		t.Fatalf("%d outbound requests for 50 bogus tokens, want at most 1", got)
	}
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Fatalf("authentication stalled for %v", d)
	}
}

func TestKnownKeyStillValidatesWhenIssuerFailsAndKeysAreStale(t *testing.T) {
	p := authtest.New(t, "k1")
	flaky := &flakyIdP{next: http.DefaultTransport, delay: 50 * time.Millisecond}
	var mu sync.Mutex
	now := fixedNow
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	v := auth.NewValidator(p.WellKnown(), auth.WithClock(clock), auth.WithHTTPClient(&http.Client{Transport: flaky}))
	tok := p.Sign(t, "k1", authtest.UserClaims(fixedNow.Add(3*time.Hour)))
	if _, err := v.Validate(context.Background(), tok); err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	now = fixedNow.Add(2 * time.Hour) // key set older than the maximum age
	mu.Unlock()
	flaky.down.Store(true)
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := v.Validate(context.Background(), tok); err != nil {
				t.Errorf("known key rejected while the issuer is down: %v", err)
			}
		}()
	}
	wg.Wait()
	// Let a background refresh, if any, finish before counting.
	time.Sleep(150 * time.Millisecond)
	if got := flaky.calls.Load(); got > 1 {
		t.Fatalf("%d outbound requests for 20 tokens, want at most 1", got)
	}
}

func TestNewKeyIsPickedUpAfterFailedFetchOnceIntervalHasPassed(t *testing.T) {
	p := authtest.New(t, "k1")
	flaky := &flakyIdP{next: http.DefaultTransport, delay: time.Millisecond}
	now := fixedNow
	v := auth.NewValidator(p.WellKnown(), auth.WithClock(func() time.Time { return now }), auth.WithHTTPClient(&http.Client{Transport: flaky}))
	ctx := context.Background()
	if _, err := v.Validate(ctx, p.Sign(t, "k1", authtest.UserClaims(now.Add(time.Hour)))); err != nil {
		t.Fatal(err)
	}
	p.AddKey(t, "k2")
	tok := p.Sign(t, "k2", authtest.UserClaims(now.Add(time.Hour)))

	now = now.Add(11 * time.Second)
	flaky.down.Store(true)
	if _, err := v.Validate(ctx, tok); err == nil {
		t.Fatal("new key accepted while the issuer is down")
	}
	flaky.down.Store(false)
	if _, err := v.Validate(ctx, tok); err == nil {
		t.Fatal("refetch inside the minimum interval after a failed fetch")
	}
	now = now.Add(11 * time.Second)
	if _, err := v.Validate(ctx, tok); err != nil {
		t.Fatalf("new key not picked up after the interval: %v", err)
	}
}
