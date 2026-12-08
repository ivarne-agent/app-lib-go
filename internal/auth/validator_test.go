package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"

	"altinn.studio/app-lib-go/internal/auth"
)

func TestValidate(t *testing.T) {
	p := newIDP(t, "k1")
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	v := auth.NewValidator(p.wellKnown(), auth.WithClock(fixedClock))

	tests := []struct {
		name    string
		token   func() string
		wantErr bool
		check   func(t *testing.T, pr *auth.Principal)
	}{
		{
			name:  "user token",
			token: func() string { return p.sign(t, "k1", userClaims(fixedNow.Add(time.Hour))) },
			check: func(t *testing.T, pr *auth.Principal) {
				if pr.Kind != auth.KindUser || pr.UserID != 1337 || pr.PartyID != 50002 || pr.AuthLevel != 3 || pr.Username != "ola" {
					t.Fatalf("principal = %+v", pr)
				}
			},
		},
		{
			name: "numeric claims",
			token: func() string {
				c := userClaims(fixedNow.Add(time.Hour))
				c["urn:altinn:userid"] = 7
				c["urn:altinn:authlevel"] = 4
				return p.sign(t, "k1", c)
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
				return p.sign(t, "k1", map[string]any{"urn:altinn:org": "ttd", "urn:altinn:orgNumber": "991825827", "exp": fixedNow.Add(time.Hour).Unix()})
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
				return p.sign(t, "k1", map[string]any{"urn:altinn:orgNumber": "991825827", "exp": fixedNow.Add(time.Hour).Unix()})
			},
			check: func(t *testing.T, pr *auth.Principal) {
				if pr.Kind != auth.KindOrganisation {
					t.Fatalf("principal = %+v", pr)
				}
			},
		},
		{
			name:  "expired within skew is accepted",
			token: func() string { return p.sign(t, "k1", userClaims(fixedNow.Add(-5*time.Second))) },
		},
		{
			name:    "expired beyond skew",
			token:   func() string { return p.sign(t, "k1", userClaims(fixedNow.Add(-30*time.Second))) },
			wantErr: true,
		},
		{
			name: "not yet valid",
			token: func() string {
				c := userClaims(fixedNow.Add(time.Hour))
				c["nbf"] = fixedNow.Add(time.Minute).Unix()
				return p.sign(t, "k1", c)
			},
			wantErr: true,
		},
		{
			name: "missing exp",
			token: func() string {
				c := userClaims(fixedNow)
				delete(c, "exp")
				return p.sign(t, "k1", c)
			},
			wantErr: true,
		},
		{
			name:    "signed by another key with a known kid",
			token:   func() string { return signWith(t, other, "k1", jose.RS256, userClaims(fixedNow.Add(time.Hour))) },
			wantErr: true,
		},
		{
			name: "hmac with public key material is refused",
			token: func() string {
				return signWith(t, []byte("0123456789abcdef0123456789abcdef"), "k1", jose.HS256, userClaims(fixedNow.Add(time.Hour)))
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
	p := newIDP(t, "k1")
	now := fixedNow
	v := auth.NewValidator(p.wellKnown(), auth.WithClock(func() time.Time { return now }))
	ctx := context.Background()

	if _, err := v.Validate(ctx, p.sign(t, "k1", userClaims(now.Add(time.Hour)))); err != nil {
		t.Fatal(err)
	}
	if _, err := v.Validate(ctx, p.sign(t, "k1", userClaims(now.Add(time.Hour)))); err != nil {
		t.Fatal(err)
	}
	if got := p.jwksCalls.Load(); got != 1 {
		t.Fatalf("jwks fetched %d times for a cached key, want 1", got)
	}

	p.addKey(t, "k2")
	tokK2 := p.sign(t, "k2", userClaims(now.Add(time.Hour)))

	// Right after the first fetch a refresh is rate limited, so the new key is not found yet.
	if _, err := v.Validate(ctx, tokK2); !errors.Is(err, auth.ErrInvalidToken) {
		t.Fatalf("err = %v, want rejection while rate limited", err)
	}
	now = now.Add(11 * time.Second)
	if _, err := v.Validate(ctx, tokK2); err != nil {
		t.Fatalf("after rotation and interval: %v", err)
	}
	if got := p.jwksCalls.Load(); got != 2 {
		t.Fatalf("jwks fetched %d times, want 2", got)
	}
}

func TestBogusKidsDoNotHammerTheIssuer(t *testing.T) {
	p := newIDP(t, "k1")
	v := auth.NewValidator(p.wellKnown(), auth.WithClock(fixedClock))
	p.addKey(t, "ghost")
	tok := p.sign(t, "ghost", userClaims(fixedNow.Add(time.Hour)))
	delete(p.keys, "ghost")
	for range 20 {
		if _, err := v.Validate(context.Background(), tok); err == nil {
			t.Fatal("token with unknown kid accepted")
		}
	}
	if got := p.jwksCalls.Load(); got != 1 {
		t.Fatalf("jwks fetched %d times, want 1", got)
	}
}

func TestIssuerUnreachable(t *testing.T) {
	p := newIDP(t, "k1")
	tok := p.sign(t, "k1", userClaims(fixedNow.Add(time.Hour)))
	p.srv.Close()
	v := auth.NewValidator(p.wellKnown(), auth.WithClock(fixedClock))
	if _, err := v.Validate(context.Background(), tok); err == nil {
		t.Fatal("expected an error")
	}
}
