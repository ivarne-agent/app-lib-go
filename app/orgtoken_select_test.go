package app_test

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/internal/platform/maskinporten/maskinportentest"
)

// The start-up log says which service owner token source was chosen (design/m4.md T1).
func TestServiceOwnerTokenSourceIsLogged(t *testing.T) {
	key := maskinportentest.NewClientKey(t, "k1")
	fake := maskinportentest.New(t, "client-1", key)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "maskinporten-settings.json"), fake.SettingsFile(t, key), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.json"), []byte(`{"MaskinportenSettings":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// RUNTIME_APP_SECRETS_DIR also requires the app codes file.
	codes := `{"AppCodes":{"WorkflowEngineCallback":[{"Id":"c1","Code":"0123456789abcdef0123","IssuedAt":"2026-01-01T00:00:00Z","ExpiresAt":"2099-01-01T00:00:00Z"}]}}`
	if err := os.WriteFile(filepath.Join(dir, "app-codes.json"), []byte(codes), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RUNTIME_APP_SECRETS_APPCODES_FILENAME", "app-codes.json")
	t.Setenv("RUNTIME_APP_SECRETS_DIR", dir)
	tests := []struct {
		name    string
		env     map[string]string
		want    string
		wantErr bool
	}{
		{"localtest", map[string]string{}, "source=localtest", false},
		{"localtest wins over a Maskinporten file", map[string]string{
			"RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME": "broken.json",
		}, "source=localtest", false},
		{"none", map[string]string{"GeneralSettings__HostName": "local.altinn.test"}, "source=none", false},
		{"maskinporten", map[string]string{
			"GeneralSettings__HostName":                 "local.altinn.test",
			"RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME": "maskinporten-settings.json",
		}, "source=maskinporten", false},
		{"unusable Maskinporten file stops the start", map[string]string{
			"GeneralSettings__HostName":                 "local.altinn.test",
			"RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME": "broken.json",
		}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			t.Setenv("AccessTokenSettings__AccessTokenSigningKeysFolder", "/nonexistent/")
			var logs bytes.Buffer
			_, err := app.New(app.WithLogger(slog.New(slog.NewTextHandler(&logs, nil))), app.WithFiles(os.DirFS("../internal/testdata"), "App"))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v", err)
			}
			if tt.wantErr {
				if !strings.Contains(err.Error(), "service owner token") || !strings.Contains(err.Error(), "clientId") {
					t.Errorf("err = %v", err)
				}
				return
			}
			var line string
			for l := range strings.SplitSeq(logs.String(), "\n") {
				if strings.Contains(l, "service owner token source") {
					line = l
				}
			}
			t.Log(line)
			if !strings.Contains(line, tt.want) {
				t.Errorf("log line %q, want %s\n%s", line, tt.want, logs.String())
			}
			if strings.Contains(logs.String(), `"d"`) {
				t.Error("the key reached the log")
			}
		})
	}
}
