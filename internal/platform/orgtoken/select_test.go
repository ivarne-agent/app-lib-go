package orgtoken

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/internal/config"
	"altinn.studio/app-lib-go/internal/platform/maskinporten/maskinportentest"
)

func TestIsLocaltestHost(t *testing.T) {
	for host, want := range map[string]bool{
		"local.altinn.cloud":      true,
		"LOCAL.altinn.cloud:8000": true,
		"altinn3local.no":         true,
		"local.altinn.test":       false,
		"":                        false,
		"tt02.altinn.no":          false,
	} {
		if got := IsLocaltestHost(host); got != want {
			t.Errorf("IsLocaltestHost(%q) = %v, want %v", host, got, want)
		}
	}
}

func cfgFrom(t *testing.T, env ...string) config.Config {
	t.Helper()
	cfg, err := config.FromEnv(env)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestFromConfig_LocaltestDefault(t *testing.T) {
	src, kind, detail, err := FromConfig(cfgFrom(t), "ttd", nil)
	if err != nil {
		t.Fatal(err)
	}
	if kind != KindLocaltest || src == nil {
		t.Fatalf("kind %q, src %v", kind, src)
	}
	if !strings.Contains(detail, "Home/GetTestOrgToken") {
		t.Fatalf("detail %q", detail)
	}
	lt, ok := src.(*localtest)
	if !ok {
		t.Fatalf("source %T", src)
	}
	if lt.query.Get("org") != "ttd" {
		t.Fatalf("query %v", lt.query)
	}
}

func TestFromConfig_LocaltestIgnoresMissingMaskinportenFile(t *testing.T) {
	cfg := cfgFrom(t,
		"RUNTIME_APP_SECRETS_DIR="+t.TempDir(),
		"RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME=does-not-exist.json")
	src, kind, _, err := FromConfig(cfg, "ttd", nil)
	if err != nil || kind != KindLocaltest || src == nil {
		t.Fatalf("%v %q %v", err, kind, src)
	}
}

func TestFromConfig_NoneWhenNotLocaltestAndNoFile(t *testing.T) {
	src, kind, detail, err := FromConfig(cfgFrom(t, "GeneralSettings__HostName=local.altinn.test"), "ttd", nil)
	if err != nil || kind != KindNone || src != nil {
		t.Fatalf("%v %q %v", err, kind, src)
	}
	if detail == "" {
		t.Fatal("expected a detail")
	}
}

func TestFromConfig_MaskinportenErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte(`{"nope":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	host := "GeneralSettings__HostName=tt02.altinn.no"
	tests := map[string][]string{
		"dir unset":    {host, "RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME=mp.json"},
		"file missing": {host, "RUNTIME_APP_SECRETS_DIR=" + dir, "RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME=missing.json"},
		"invalid file": {host, "RUNTIME_APP_SECRETS_DIR=" + dir, "RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME=bad.json"},
	}
	for name, env := range tests {
		t.Run(name, func(t *testing.T) {
			src, kind, _, err := FromConfig(cfgFrom(t, env...), "ttd", nil)
			if err == nil {
				t.Fatalf("expected an error, got kind %q", kind)
			}
			if src != nil || kind != KindNone {
				t.Fatalf("src %v kind %q", src, kind)
			}
		})
	}
}

func TestFromConfig_Maskinporten(t *testing.T) {
	key := maskinportentest.NewClientKey(t, "kid-1")
	fake := maskinportentest.New(t, "client-1", key)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mp.json"), fake.SettingsFile(t, key), 0o600); err != nil {
		t.Fatal(err)
	}
	var jwk map[string]any
	if err := json.Unmarshal(maskinportentest.JWKJSON(t, key), &jwk); err != nil {
		t.Fatal(err)
	}
	d, _ := jwk["d"].(string)
	if len(d) < 20 {
		t.Fatalf("d %q", d)
	}
	cfg := cfgFrom(t,
		"GeneralSettings__HostName=tt02.altinn.no",
		"PlatformSettings__ApiAuthenticationEndpoint="+fake.AuthenticationEndpoint,
		"RUNTIME_APP_SECRETS_DIR="+dir,
		"RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME=mp.json")
	src, kind, detail, err := FromConfig(cfg, "ttd", nil)
	if err != nil {
		t.Fatal(err)
	}
	if kind != KindMaskinporten {
		t.Fatalf("kind %q", kind)
	}
	if _, ok := src.(*maskinportenSource); !ok {
		t.Fatalf("source %T", src)
	}
	for _, w := range []string{"client-1", "NEVER RUN AGAINST REAL MASKINPORTEN"} {
		if !strings.Contains(detail, w) {
			t.Errorf("detail %q lacks %q", detail, w)
		}
	}
	if strings.Contains(detail, d) {
		t.Error("detail leaks the private exponent")
	}
}
