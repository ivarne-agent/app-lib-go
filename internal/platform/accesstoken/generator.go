package accesstoken

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"altinn.studio/app-lib-go/internal/httpx"
)

// Header is the request header the platform reads the token from.
const Header = httpx.HeaderPlatformAccessToken

const (
	// audience is what AccessTokenGenerator sets; the platform does not check it.
	audience = "platform.altinn.no"
	// DefaultLifetime and DefaultNotBeforeAdjustment are AccessTokenSettings' defaults
	// (TokenLifetimeInSeconds 300, ValidFromAdjustmentSeconds -5).
	DefaultLifetime            = 300 * time.Second
	DefaultNotBeforeAdjustment = -5 * time.Second
	// renewMargin is how long before expiry a cached token is replaced. .NET caches for lifetime minus 5 s; a
	// minute leaves a token that is sent just before renewal enough life for the platform to validate it.
	renewMargin = 60 * time.Second
)

// Config configures a Generator.
type Config struct {
	// Credentials sign the tokens. Required.
	Credentials *Credentials
	// Now returns the current time. Defaults to time.Now; for tests.
	Now func() time.Time
	// Org is the service owner code, such as "ttd": the iss claim. Required.
	Org string
	// App is the app name without the org, such as "go-form-app": the urn:altinn:app claim. Empty leaves it out.
	App string
	// Lifetime defaults to DefaultLifetime.
	Lifetime time.Duration
	// NotBeforeAdjustment is added to the issue time to get nbf; it should be negative, to tolerate clock
	// differences. Defaults to DefaultNotBeforeAdjustment.
	NotBeforeAdjustment time.Duration
}

// Generator mints and caches the platform access token of one app. It is safe for concurrent use.
type Generator struct {
	now       func() time.Time
	creds     *Credentials
	token     string
	renewAt   time.Time
	org       string
	app       string
	lifetime  time.Duration
	nbfAdjust time.Duration
	mu        sync.Mutex
}

// NewGenerator returns a generator for the app.
func NewGenerator(cfg Config) (*Generator, error) {
	if cfg.Credentials == nil {
		return nil, errors.New("access token generator needs credentials")
	}
	if cfg.Org == "" {
		return nil, errors.New("access token generator needs the service owner code")
	}
	g := &Generator{
		creds: cfg.Credentials, org: cfg.Org, app: cfg.App, now: cfg.Now,
		lifetime: cfg.Lifetime, nbfAdjust: cfg.NotBeforeAdjustment,
	}
	if g.now == nil {
		g.now = time.Now
	}
	if g.lifetime <= 0 {
		g.lifetime = DefaultLifetime
	}
	if g.nbfAdjust == 0 {
		g.nbfAdjust = DefaultNotBeforeAdjustment
	}
	return g, nil
}

// Token returns a token that is valid for at least another minute (or half its lifetime if that is shorter),
// minting a new one when the cached one is due for renewal.
func (g *Generator) Token() (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	if g.token != "" && now.Before(g.renewAt) {
		return g.token, nil
	}
	tok, err := g.sign(now)
	if err != nil {
		return "", err
	}
	g.token = tok
	g.renewAt = now.Add(g.lifetime - min(renewMargin, g.lifetime/2))
	return tok, nil
}

// Apply sets the PlatformAccessToken header on req. It has the shape of httpx.RequestHook, so it can be
// registered with httpx.WithRequestHook and runs on every attempt.
func (g *Generator) Apply(_ context.Context, req *http.Request) error {
	tok, err := g.Token()
	if err != nil {
		return fmt.Errorf("platform access token: %w", err)
	}
	req.Header.Set(Header, tok)
	return nil
}

type tokenHeader struct {
	Algorithm  string `json:"alg"`
	KeyID      string `json:"kid"`
	Type       string `json:"typ"`
	Thumbprint string `json:"x5t"`
}

type tokenClaims struct {
	App       string `json:"urn:altinn:app,omitempty"`
	Issuer    string `json:"iss"`
	Audience  string `json:"aud"`
	NotBefore int64  `json:"nbf"`
	Expires   int64  `json:"exp"`
	IssuedAt  int64  `json:"iat"`
}

func (g *Generator) sign(now time.Time) (string, error) {
	h, err := segment(tokenHeader{Algorithm: "RS256", KeyID: g.creds.keyID, Type: "JWT", Thumbprint: g.creds.thumbprint})
	if err != nil {
		return "", err
	}
	c, err := segment(tokenClaims{
		App: g.app, Issuer: g.org, Audience: audience,
		NotBefore: now.Add(g.nbfAdjust).Unix(), Expires: now.Add(g.lifetime).Unix(), IssuedAt: now.Unix(),
	})
	if err != nil {
		return "", err
	}
	input := h + "." + c
	digest := sha256.Sum256([]byte(input))
	sig, err := rsa.SignPKCS1v15(rand.Reader, g.creds.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("sign platform access token: %w", err)
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func segment(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("encode platform access token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
