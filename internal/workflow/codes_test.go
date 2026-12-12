package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var (
	t0      = time.Date(2026, 12, 12, 21, 27, 15, 0, time.UTC)
	devCode = AppCode{ID: "local-dev", Code: "LOCAL-DEV-ONLY-workflow-engine-callback-secret",
		IssuedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), ExpiresAt: time.Date(2999, 1, 1, 0, 0, 0, 0, time.UTC)}
)

// The file studioctl provisions (src/cli/internal/appsecrets/appcodes.go:30-52).
const devFile = `{"AppCodes":{"WorkflowEngineCallback":[{"Id":"local-dev","Code":"LOCAL-DEV-ONLY-workflow-engine-callback-secret","IssuedAt":"2020-01-01T00:00:00Z","ExpiresAt":"2999-01-01T00:00:00Z"}]}}`

func writeCodes(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "app-codes.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func codesJSON(entries ...string) string {
	return `{"AppCodes":{"WorkflowEngineCallback":[` + strings.Join(entries, ",") + `]}}`
}

func entry(id, code, expires string) string {
	return `{"Id":"` + id + `","Code":"` + code + `","IssuedAt":"2020-01-01T00:00:00Z","ExpiresAt":"` + expires + `"}`
}

func TestLoadCodes(t *testing.T) {
	const long = "0123456789abcdef"
	tests := []struct {
		name    string
		body    string
		file    string
		wantErr string
	}{
		{name: "studioctl dev file", body: devFile},
		{name: "names in any case", body: `{"appcodes":{"workflowEngineCallback":[{"id":"a","code":"` + long + `","expiresAt":"2999-01-01T00:00:00Z"}]}}`},
		{name: "one expired, one valid", body: codesJSON(entry("old", long, "2020-01-01T00:00:00Z"), entry("new", long, "2999-01-01T00:00:00Z"))},
		{name: "no codes", body: codesJSON(), wantErr: "no codes"},
		{name: "no section", body: `{"AppCodes":{}}`, wantErr: "no codes"},
		{name: "all expired", body: codesJSON(entry("a", long, "2020-01-01T00:00:00Z")), wantErr: "expired"},
		{name: "short code", body: codesJSON(entry("a", "fifteen-bytes!!", "2999-01-01T00:00:00Z")), wantErr: "shorter than 16"},
		{name: "duplicate ids", body: codesJSON(entry("a", long, "2999-01-01T00:00:00Z"), entry("a", long+"x", "2999-01-01T00:00:00Z")), wantErr: "two codes"},
		{name: "empty id", body: codesJSON(entry("", long, "2999-01-01T00:00:00Z")), wantErr: "no Id"},
		{name: "not JSON", body: `{"AppCodes":` + long, wantErr: "not valid JSON"},
		{name: "bad date", body: codesJSON(entry("a", long, "soon")), wantErr: "not valid JSON"},
		{name: "path in file name", file: "../app-codes.json", wantErr: "inside the secrets directory"},
		{name: "missing file", file: "absent.json", wantErr: "no such file"},
		{name: "no file name", file: " ", wantErr: "APPCODES_FILENAME"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeCodes(t, dir, tt.body)
			file := "app-codes.json"
			if tt.file != "" {
				file = tt.file
			}
			codes, err := loadCodes(dir, file, func() time.Time { return t0 })
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				if strings.Contains(err.Error(), long) {
					t.Errorf("error leaks the code: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := codes.Signing(t0); err != nil {
				t.Fatal(err)
			}
		})
	}
	if _, err := LoadCodes("", "app-codes.json"); err == nil || !strings.Contains(err.Error(), "RUNTIME_APP_SECRETS_DIR") {
		t.Errorf("no dir: %v", err)
	}
}

func TestCodesSigningAndByID(t *testing.T) {
	expired := AppCode{ID: "expired", Code: "expired-code-0123456789", ExpiresAt: t0.Add(-time.Minute)}
	older := AppCode{ID: "older", Code: "older-code-0123456789", ExpiresAt: t0.Add(time.Hour)}
	newer := AppCode{ID: "newer", Code: "newer-code-0123456789", ExpiresAt: t0.Add(48 * time.Hour)}
	codes := StaticCodes(expired, older, newer)

	if c, err := codes.Signing(t0); err != nil || c.ID != "older" {
		t.Errorf("Signing = %v, %v; want the first unexpired in file order", c.ID, err)
	}
	if c, err := codes.Signing(t0.Add(2 * time.Hour)); err != nil || c.ID != "newer" {
		t.Errorf("Signing later = %v, %v", c.ID, err)
	}
	if _, err := codes.Signing(t0.Add(49 * time.Hour)); err == nil {
		t.Error("Signing with every code expired")
	}
	if _, err := codes.Signing(older.ExpiresAt); err != nil {
		t.Error("a code is valid until its expiry, the next one takes over")
	}

	tests := []struct {
		id   string
		now  time.Time
		want bool
	}{
		{"older", t0, true},
		{"expired", t0, true}, // 1 minute past expiry, within the 5 minute skew
		{"expired", t0.Add(4 * time.Minute), true},
		{"expired", t0.Add(4*time.Minute + time.Second), false},
		{"unknown", t0, false},
		{"", t0, false},
		{"OLDER", t0, false},
	}
	for _, tt := range tests {
		if _, ok := codes.ByID(tt.id, tt.now); ok != tt.want {
			t.Errorf("ByID(%q, %v) = %v, want %v", tt.id, tt.now, ok, tt.want)
		}
	}
}

func TestCodesReload(t *testing.T) {
	dir := t.TempDir()
	writeCodes(t, dir, devFile)
	now := t0
	codes, err := loadCodes(dir, "app-codes.json", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	const rotated = "rotated-code-0123456789"
	writeCodes(t, dir, codesJSON(entry("rotated", rotated, "2999-01-01T00:00:00Z"), entry("local-dev", devCode.Code, "2999-01-01T00:00:00Z")))

	// Not reread within the interval.
	if c, _ := codes.Signing(now); c.ID != "local-dev" {
		t.Fatalf("reread too early: %s", c.ID)
	}
	now = now.Add(reloadInterval)
	if c, _ := codes.Signing(now); c.ID != "rotated" || c.Code != rotated {
		t.Fatalf("after reload: %s", c.ID)
	}
	if _, ok := codes.ByID("local-dev", now); !ok {
		t.Fatal("the old code still verifies")
	}

	// A broken file is not taken; the codes in use stay, and the reason is kept.
	writeCodes(t, dir, codesJSON(entry("short", "short", "2999-01-01T00:00:00Z")))
	if err := codes.Reload(); err == nil || codes.ReloadError() == nil {
		t.Fatal("broken file taken")
	}
	if c, _ := codes.Signing(now); c.ID != "rotated" {
		t.Fatalf("after broken reload: %s", c.ID)
	}
	if err := os.Remove(filepath.Join(dir, "app-codes.json")); err != nil {
		t.Fatal(err)
	}
	if err := codes.Reload(); err == nil {
		t.Fatal("missing file not reported")
	}
	if c, _ := codes.Signing(now); c.ID != "rotated" {
		t.Fatalf("after missing file: %s", c.ID)
	}
	writeCodes(t, dir, devFile)
	if err := codes.Reload(); err != nil || codes.ReloadError() != nil {
		t.Fatalf("valid file: %v", err)
	}
	if _, ok := codes.ByID("rotated", now); ok {
		t.Fatal("a code removed from the file still verifies")
	}
}

// Kubernetes updates a mounted secret by swapping the ..data symlink; the reread follows it.
func TestCodesReloadFollowsSymlinkSwap(t *testing.T) {
	dir := t.TempDir()
	for _, v := range []string{"v1", "v2"} {
		if err := os.Mkdir(filepath.Join(dir, v), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeCodes(t, filepath.Join(dir, "v1"), devFile)
	writeCodes(t, filepath.Join(dir, "v2"), codesJSON(entry("v2", "second-code-0123456789", "2999-01-01T00:00:00Z")))
	if err := os.Symlink("v1", filepath.Join(dir, "..data")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("..data/app-codes.json", filepath.Join(dir, "codes.json")); err != nil {
		t.Fatal(err)
	}
	codes, err := loadCodes(dir, "codes.json", func() time.Time { return t0 })
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("v2", filepath.Join(dir, "..data.tmp")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "..data.tmp"), filepath.Join(dir, "..data")); err != nil {
		t.Fatal(err)
	}
	if err := codes.Reload(); err != nil {
		t.Fatal(err)
	}
	if c, _ := codes.Signing(t0); c.ID != "v2" {
		t.Fatalf("after swap: %s", c.ID)
	}
}

func FuzzParseCodes(f *testing.F) {
	f.Add([]byte(devFile))
	f.Add([]byte(codesJSON(entry("a", "0123456789abcdef", "2999-01-01T00:00:00Z"), entry("a", "x", "2020-01-01T00:00:00Z"))))
	f.Add([]byte(`{"AppCodes":{"WorkflowEngineCallback":null}}`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		codes, err := parseCodes(raw, t0)
		if err != nil {
			return
		}
		ids := map[string]bool{}
		for _, c := range codes {
			if c.ID == "" || ids[c.ID] || len(c.Code) < minCodeBytes {
				t.Fatalf("accepted %+v", codes)
			}
			ids[c.ID] = true
		}
		if _, err := codes.Signing(t0); err != nil {
			t.Fatalf("accepted codes without a signing code: %v", err)
		}
	})
}
