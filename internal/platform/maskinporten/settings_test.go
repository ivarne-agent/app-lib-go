package maskinporten

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"

	"altinn.studio/app-lib-go/internal/platform/maskinporten/maskinportentest"
)

func dOf(t *testing.T, key jose.JSONWebKey) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(maskinportentest.JWKJSON(t, key), &m); err != nil {
		t.Fatal(err)
	}
	d, _ := m["d"].(string)
	if len(d) < 20 {
		t.Fatalf("unexpected d %q", d)
	}
	return d
}

func settingsJSON(t *testing.T, section map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"MaskinportenSettings": section})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func validSection(t *testing.T, key jose.JSONWebKey) map[string]any {
	return map[string]any{
		"authority": "https://test.maskinporten.no/",
		"clientId":  "client-1",
		"jwk":       json.RawMessage(maskinportentest.JWKJSON(t, key)),
	}
}

func TestParseSettings_Valid(t *testing.T) {
	key := maskinportentest.NewClientKey(t, "kid-1")
	s, err := ParseSettings(settingsJSON(t, validSection(t, key)))
	if err != nil {
		t.Fatal(err)
	}
	if s.Authority != "https://test.maskinporten.no/" || s.ClientID != "client-1" {
		t.Fatalf("settings %+v", s)
	}
	if s.Key.KeyID != "kid-1" {
		t.Fatalf("kid %q", s.Key.KeyID)
	}
	if _, ok := s.Key.Key.(*rsa.PrivateKey); !ok {
		t.Fatalf("key type %T", s.Key.Key)
	}
}

func TestParseSettings_CaseInsensitiveNames(t *testing.T) {
	key := maskinportentest.NewClientKey(t, "kid-ci")
	raw := `{"maskinportensettings":{"AUTHORITY":"https://a/","ClientId":"c","JWK":` + string(maskinportentest.JWKJSON(t, key)) + `}}`
	s, err := ParseSettings([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if s.Authority != "https://a/" || s.ClientID != "c" || s.Key.KeyID != "kid-ci" {
		t.Fatalf("settings %+v", s)
	}
}

func TestParseSettings_JWKBase64Wins(t *testing.T) {
	k1 := maskinportentest.NewClientKey(t, "plain-kid")
	k2 := maskinportentest.NewClientKey(t, "base64-kid")
	sec := validSection(t, k1)
	sec["jwkBase64"] = base64.StdEncoding.EncodeToString(maskinportentest.JWKJSON(t, k2))
	s, err := ParseSettings(settingsJSON(t, sec))
	if err != nil {
		t.Fatal(err)
	}
	if s.Key.KeyID != "base64-kid" {
		t.Fatalf("kid %q, want base64-kid", s.Key.KeyID)
	}
	// jwkBase64 alone works too.
	delete(sec, "jwk")
	if s, err = ParseSettings(settingsJSON(t, sec)); err != nil || s.Key.KeyID != "base64-kid" {
		t.Fatalf("%v %+v", err, s)
	}
}

func TestParseSettings_Errors(t *testing.T) {
	key := maskinportentest.NewClientKey(t, "kid-e")
	d := dOf(t, key)

	var jwkMap map[string]any
	if err := json.Unmarshal(maskinportentest.JWKJSON(t, key), &jwkMap); err != nil {
		t.Fatal(err)
	}
	noUseAlg := map[string]any{}
	for k, v := range jwkMap {
		if k != "use" && k != "alg" {
			noUseAlg[k] = v
		}
	}

	ecKey := jose.JSONWebKey{KeyID: "ec", Use: "sig", Algorithm: "ES256"}
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ecKey.Key = ec
	ecJWK := maskinportentest.JWKJSON(t, ecKey)

	small, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	small.Precompute()
	smallKey := jose.JSONWebKey{Key: small, KeyID: "small", Use: "sig", Algorithm: "RS256"}

	with := func(mod func(map[string]any)) []byte {
		sec := validSection(t, key)
		mod(sec)
		return settingsJSON(t, sec)
	}

	tests := []struct {
		name    string
		raw     []byte
		want    []string
		secrets []string
	}{
		{"missing section", []byte(`{"Other":{}}`), []string{"MaskinportenSettings"}, nil},
		{"missing authority and clientId", with(func(m map[string]any) { delete(m, "authority"); delete(m, "clientId") }), []string{"authority", "clientId"}, []string{d}},
		{"no key", with(func(m map[string]any) { delete(m, "jwk") }), []string{"no private key"}, nil},
		{"missing use and alg", with(func(m map[string]any) { m["jwk"] = noUseAlg }), []string{"use", "alg"}, []string{d}},
		{"EC key", with(func(m map[string]any) { m["jwk"] = json.RawMessage(ecJWK) }), nil, []string{dOf(t, ecKey)}},
		{"1024-bit RSA", with(func(m map[string]any) { m["jwk"] = json.RawMessage(maskinportentest.JWKJSON(t, smallKey)) }), []string{"1024"}, []string{dOf(t, smallKey)}},
		{"invalid JSON", []byte(`{"MaskinportenSettings": {"jwk": ` + d), nil, []string{d}},
		{"jwkBase64 not base64", with(func(m map[string]any) { delete(m, "jwk"); m["jwkBase64"] = "!!!not base64!!!" }), []string{"not base64"}, nil},
		{"jwk not an object", with(func(m map[string]any) { m["jwk"] = d }), nil, []string{d}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseSettings(tc.raw)
			if err == nil {
				t.Fatal("expected an error")
			}
			msg := err.Error()
			for _, w := range tc.want {
				if !strings.Contains(msg, w) {
					t.Errorf("error %q lacks %q", msg, w)
				}
			}
			for _, s := range append(tc.secrets, d) {
				if strings.Contains(msg, s) {
					t.Errorf("error leaks key material: %q", msg)
				}
			}
		})
	}
}

func writeSettings(t *testing.T, path string, raw []byte) {
	t.Helper()
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadFile_Errors(t *testing.T) {
	dir := t.TempDir()
	writeSettings(t, filepath.Join(dir, "bad.json"), []byte(`{"MaskinportenSettings":`))
	tests := []struct{ name, dir, file string }{
		{"dir empty", "", "x.json"},
		{"name empty", dir, ""},
		{"name with slash", dir, "a/b.json"},
		{"name with dotdot", dir, ".."},
		{"name with relative path", dir, "../x.json"},
		{"missing file", dir, "missing.json"},
		{"invalid file", dir, "bad.json"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if f, err := LoadFile(tc.dir, tc.file); err == nil || f != nil {
				t.Fatalf("got %v, %v; want an error", f, err)
			}
		})
	}
}

func TestLoadFile_Valid(t *testing.T) {
	dir := t.TempDir()
	key := maskinportentest.NewClientKey(t, "kid-f")
	writeSettings(t, filepath.Join(dir, "mp.json"), settingsJSON(t, validSection(t, key)))
	f, err := LoadFile(dir, "mp.json")
	if err != nil {
		t.Fatal(err)
	}
	if f.Path() != filepath.Join(dir, "mp.json") {
		t.Fatalf("path %q", f.Path())
	}
	s, err := f.Settings()
	if err != nil || s.Key.KeyID != "kid-f" || s.ClientID != "client-1" {
		t.Fatalf("%v %+v", err, s)
	}
}

func TestFile_Reload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mp.json")
	k1 := maskinportentest.NewClientKey(t, "kid-1")
	k2 := maskinportentest.NewClientKey(t, "kid-2")
	k3 := maskinportentest.NewClientKey(t, "kid-3")
	writeSettings(t, path, settingsJSON(t, validSection(t, k1)))

	clock := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	f, err := LoadFile(dir, "mp.json")
	if err != nil {
		t.Fatal(err)
	}
	f.now = func() time.Time { return clock }
	f.checked = clock

	kid := func() string {
		t.Helper()
		s, err := f.Settings()
		if err != nil {
			t.Fatal(err)
		}
		return s.Key.KeyID
	}

	writeSettings(t, path, settingsJSON(t, validSection(t, k2)))
	clock = clock.Add(500 * time.Millisecond)
	if got := kid(); got != "kid-1" {
		t.Fatalf("within the interval: kid %q, want kid-1", got)
	}
	clock = clock.Add(500 * time.Millisecond)
	if got := kid(); got != "kid-2" {
		t.Fatalf("after the interval: kid %q, want kid-2", got)
	}
	if f.ReloadError() != nil {
		t.Fatalf("reload error %v", f.ReloadError())
	}

	// Invalid file: last good settings stay, the error is kept and holds no key material.
	d3 := dOf(t, k3)
	writeSettings(t, path, []byte(`{"MaskinportenSettings":{"authority":"a","clientId":"c","jwk":{"kty":"RSA","d":"`+d3+`"}}}`))
	clock = clock.Add(2 * time.Second)
	if got := kid(); got != "kid-2" {
		t.Fatalf("after invalid file: kid %q, want kid-2", got)
	}
	rerr := f.ReloadError()
	if rerr == nil {
		t.Fatal("expected a reload error")
	}
	if strings.Contains(rerr.Error(), d3) {
		t.Fatalf("reload error leaks key material: %v", rerr)
	}

	writeSettings(t, path, settingsJSON(t, validSection(t, k3)))
	clock = clock.Add(2 * time.Second)
	if got := kid(); got != "kid-3" {
		t.Fatalf("kid %q, want kid-3", got)
	}
	if f.ReloadError() != nil {
		t.Fatalf("reload error %v", f.ReloadError())
	}
}
