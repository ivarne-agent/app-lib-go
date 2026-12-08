package accesstoken_test

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"

	"altinn.studio/app-lib-go/internal/platform/accesstoken"
)

const (
	pfxPath   = "testdata/localtest-accesstoken.pfx"
	pemKey    = "testdata/localtest-accesstoken.key.pem"
	pemCert   = "testdata/localtest-accesstoken.cer"
	wantKeyID = "3062E8B4007A1022A1990592FC3E5F4FC0DEBE53"
)

func loadAll(t *testing.T) *accesstoken.Credentials {
	t.Helper()
	c, err := accesstoken.LoadCredentials(pfxPath)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestLoadCredentials(t *testing.T) {
	key, _ := os.ReadFile(pemKey)
	cert, _ := os.ReadFile(pemCert)
	tests := []struct {
		name    string
		data    []byte
		wantErr string
	}{
		{"unencrypted pfx", mustRead(t, pfxPath), ""},
		{"pem key then cert", append(append([]byte{}, key...), cert...), ""},
		{"pem cert then key", append(append([]byte{}, cert...), key...), ""},
		{"pem key only", key, "certificate"},
		{"pem cert only", cert, "private key"},
		{"garbage", []byte("hello"), "PKCS #12"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, err := accesstoken.ParseCredentials(tc.data)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if c.KeyID() != wantKeyID {
				t.Errorf("KeyID = %s", c.KeyID())
			}
			if c.NotAfter().Year() != 2036 {
				t.Errorf("NotAfter = %v", c.NotAfter())
			}
		})
	}
	if _, err := accesstoken.LoadCredentials("testdata/missing.pfx"); err == nil {
		t.Error("want error for missing file")
	}
}

func TestEncryptedPKCS12IsReportedClearly(t *testing.T) {
	// testdata/encrypted.pfx is the same test key exported by openssl with a password (encrypted bags).
	_, err := accesstoken.LoadCredentials("testdata/encrypted.pfx")
	if !errors.Is(err, accesstoken.ErrEncryptedPKCS12) {
		t.Fatalf("err = %v, want ErrEncryptedPKCS12", err)
	}
}

func mustRead(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type clock struct {
	t  time.Time
	mu sync.Mutex
}

func (c *clock) now() time.Time          { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) advance(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

func decode(t *testing.T, tok string) (header map[string]any, claims map[string]any) {
	t.Helper()
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d parts", len(parts))
	}
	for i, dst := range []*map[string]any{&header, &claims} {
		b, err := base64.RawURLEncoding.DecodeString(parts[i])
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, dst); err != nil {
			t.Fatal(err)
		}
	}
	return header, claims
}

func TestTokenFormatAndSignature(t *testing.T) {
	creds := loadAll(t)
	clk := &clock{t: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	g, err := accesstoken.NewGenerator(accesstoken.Config{Credentials: creds, Org: "ttd", App: "go-form-app", Now: clk.now})
	if err != nil {
		t.Fatal(err)
	}
	tok, err := g.Token()
	if err != nil {
		t.Fatal(err)
	}
	header, claims := decode(t, tok)

	// x5t is the base64url of the same thumbprint as kid.
	x5t, _ := base64.RawURLEncoding.DecodeString(header["x5t"].(string))
	if header["alg"] != "RS256" || header["typ"] != "JWT" || header["kid"] != wantKeyID || len(x5t) != 20 {
		t.Errorf("header = %v", header)
	}
	if strings.ToUpper(hexOf(x5t)) != wantKeyID {
		t.Errorf("x5t does not match kid")
	}
	now := clk.now().Unix()
	want := map[string]any{"iss": "ttd", "aud": "platform.altinn.no", "urn:altinn:app": "go-form-app",
		"nbf": float64(now - 5), "exp": float64(now + 300), "iat": float64(now)}
	for k, v := range want {
		if claims[k] != v {
			t.Errorf("claim %s = %v, want %v", k, claims[k], v)
		}
	}

	// The signature verifies with the certificate's public key.
	certPEM, _ := pem.Decode(mustRead(t, pemCert))
	cert, err := x509.ParseCertificate(certPEM.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	jws, err := jose.ParseSigned(tok, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jws.Verify(cert.PublicKey.(*rsa.PublicKey)); err != nil {
		t.Errorf("signature: %v", err)
	}
}

func hexOf(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 0, len(b)*2)
	for _, x := range b {
		out = append(out, digits[x>>4], digits[x&15])
	}
	return string(out)
}

func TestAppClaimOmittedWhenEmpty(t *testing.T) {
	g, _ := accesstoken.NewGenerator(accesstoken.Config{Credentials: loadAll(t), Org: "ttd"})
	tok, _ := g.Token()
	_, claims := decode(t, tok)
	if _, ok := claims["urn:altinn:app"]; ok {
		t.Errorf("claims = %v", claims)
	}
}

func TestTokenIsCachedUntilShortlyBeforeExpiry(t *testing.T) {
	clk := &clock{t: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	g, _ := accesstoken.NewGenerator(accesstoken.Config{Credentials: loadAll(t), Org: "ttd", App: "a", Now: clk.now})
	first, _ := g.Token()

	clk.advance(3 * time.Minute)
	if again, _ := g.Token(); again != first {
		t.Error("token minted again after 3 minutes, want cached")
	}
	clk.advance(61 * time.Second) // 4:01 into a 5:00 token: inside the 60 s renewal margin
	renewed, _ := g.Token()
	if renewed == first {
		t.Fatal("token not renewed inside the margin")
	}
	_, claims := decode(t, renewed)
	if int64(claims["exp"].(float64)) <= clk.now().Add(4*time.Minute).Unix() {
		t.Errorf("renewed token expires too early: %v", claims["exp"])
	}
}

func TestShortLifetimeRenewsAtHalf(t *testing.T) {
	clk := &clock{t: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	g, _ := accesstoken.NewGenerator(accesstoken.Config{Credentials: loadAll(t), Org: "ttd", Now: clk.now, Lifetime: 40 * time.Second})
	first, _ := g.Token()
	clk.advance(21 * time.Second)
	if second, _ := g.Token(); second == first {
		t.Error("want renewal after half of a 40 s lifetime")
	}
}

func TestConcurrentTokenCallsMintOnce(t *testing.T) {
	clk := &clock{t: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	g, _ := accesstoken.NewGenerator(accesstoken.Config{Credentials: loadAll(t), Org: "ttd", App: "a", Now: clk.now})
	tokens := make([]string, 32)
	var wg sync.WaitGroup
	for i := range tokens {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tokens[i], _ = g.Token()
		}()
	}
	wg.Wait()
	for _, tok := range tokens {
		if tok == "" || tok != tokens[0] {
			t.Fatalf("tokens differ or empty: %q vs %q", tok, tokens[0])
		}
	}
}

func TestApplySetsHeader(t *testing.T) {
	g, _ := accesstoken.NewGenerator(accesstoken.Config{Credentials: loadAll(t), Org: "ttd", App: "a"})
	req, _ := http.NewRequest("GET", "http://x/", nil)
	if err := g.Apply(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	want, _ := g.Token()
	if got := req.Header.Get(accesstoken.Header); got != want || accesstoken.Header != "PlatformAccessToken" {
		t.Errorf("header = %q", got)
	}
}

func TestNewGeneratorValidates(t *testing.T) {
	if _, err := accesstoken.NewGenerator(accesstoken.Config{Org: "ttd"}); err == nil {
		t.Error("want error without credentials")
	}
	if _, err := accesstoken.NewGenerator(accesstoken.Config{Credentials: loadAll(t)}); err == nil {
		t.Error("want error without org")
	}
}
