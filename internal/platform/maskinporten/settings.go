package maskinporten

import (
	"bytes"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
)

const (
	// maxSettingsFileSize bounds the settings file; a 4096-bit RSA JWK is about 3.5 KiB.
	maxSettingsFileSize = 1 << 20
	// reloadInterval is how often the file is reread at most; Kubernetes swaps a mounted secret's symlink, and
	// .NET polls the file too (ProvisionedSecrets.cs:274-296).
	reloadInterval = time.Second
)

// Settings is the MaskinportenSettings section of the provisioned file (MaskinportenSettings.cs): the app's one
// Maskinporten client.
type Settings struct {
	// Authority is the Maskinporten base URL, such as "https://test.maskinporten.no/".
	Authority string
	// ClientID is the client registered with Maskinporten, the assertion's iss.
	ClientID string
	// Key is the private RSA key the assertion is signed with; Key.KeyID is the header's kid.
	Key jose.JSONWebKey
}

// SettingsSource gives the current settings. A file source rereads its file when it changes.
type SettingsSource interface {
	Settings() (Settings, error)
}

// Static is a SettingsSource that never changes.
type Static Settings

// Settings implements SettingsSource.
func (s Static) Settings() (Settings, error) { return Settings(s), nil }

// jwkFields are the twelve JWK members .NET requires, all non-empty (MaskinportenSettings.cs:172-194), named as
// .NET names them in its message.
var jwkFields = []string{"kty", "use", "kid", "alg", "n", "e", "d", "p", "q", "qi", "dp", "dq"}

// ParseSettings reads {"MaskinportenSettings": {"authority", "clientId", "jwk" | "jwkBase64"}}. Names match
// case-insensitively, as .NET configuration binding does; jwkBase64 wins over jwk when both are set
// (MaskinportenSettings.cs:64-86). Errors name fields, never values.
func ParseSettings(raw []byte) (Settings, error) {
	var file struct {
		MaskinportenSettings *struct {
			Authority string          `json:"authority"`
			ClientID  string          `json:"clientId"`
			JWK       json.RawMessage `json:"jwk"`
			JWKBase64 string          `json:"jwkBase64"`
		} `json:"MaskinportenSettings"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		// The decoder's message can quote the input, which holds the key.
		return Settings{}, errors.New("not valid JSON of the expected shape")
	}
	m := file.MaskinportenSettings
	if m == nil {
		return Settings{}, errors.New("no MaskinportenSettings section")
	}
	var missing []string
	if strings.TrimSpace(m.Authority) == "" {
		missing = append(missing, "authority")
	}
	if strings.TrimSpace(m.ClientID) == "" {
		missing = append(missing, "clientId")
	}
	if len(missing) > 0 {
		return Settings{}, fmt.Errorf("MaskinportenSettings is missing %s", strings.Join(missing, ", "))
	}
	jwkJSON := []byte(m.JWK)
	source := "jwk"
	if strings.TrimSpace(m.JWKBase64) != "" {
		dec, err := base64.StdEncoding.DecodeString(strings.TrimSpace(m.JWKBase64))
		if err != nil {
			return Settings{}, errors.New("MaskinportenSettings.jwkBase64 is not base64")
		}
		jwkJSON, source = dec, "jwkBase64"
	}
	if len(bytes.TrimSpace(jwkJSON)) == 0 || bytes.Equal(bytes.TrimSpace(jwkJSON), []byte("null")) {
		return Settings{}, errors.New("no private key configured, neither MaskinportenSettings.jwk nor MaskinportenSettings.jwkBase64 was supplied")
	}
	key, err := parseJWK(jwkJSON)
	if err != nil {
		return Settings{}, fmt.Errorf("MaskinportenSettings.%s: %w", source, err)
	}
	return Settings{Authority: strings.TrimSpace(m.Authority), ClientID: strings.TrimSpace(m.ClientID), Key: key}, nil
}

func parseJWK(raw []byte) (jose.JSONWebKey, error) {
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return jose.JSONWebKey{}, errors.New("not a JSON object")
	}
	var missing []string
	for _, f := range jwkFields {
		if v, ok := fields[f].(string); !ok || strings.TrimSpace(v) == "" {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		return jose.JSONWebKey{}, fmt.Errorf("the JWK lacks %s (all of %s are required, as in .NET)",
			strings.Join(missing, ", "), strings.Join(jwkFields, ", "))
	}
	var key jose.JSONWebKey
	if err := key.UnmarshalJSON(raw); err != nil {
		// go-jose's messages name members, not values.
		return jose.JSONWebKey{}, fmt.Errorf("not a usable JWK: %w", err)
	}
	priv, ok := key.Key.(*rsa.PrivateKey)
	if !ok {
		return jose.JSONWebKey{}, errors.New("not an RSA private key (the assertion is signed RS256, as in .NET)")
	}
	if err := priv.Validate(); err != nil {
		return jose.JSONWebKey{}, errors.New("the RSA key is inconsistent")
	}
	if priv.N.BitLen() < 2048 {
		return jose.JSONWebKey{}, fmt.Errorf("the RSA key has %d bits, at least 2048 are required", priv.N.BitLen())
	}
	return key, nil
}

// File is a SettingsSource over the provisioned file $RUNTIME_APP_SECRETS_DIR/$RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME.
// It rereads the file at most once per second; a changed file that cannot be used is not taken, and the last
// good settings stay in use (ReloadError says why).
type File struct {
	path string
	now  func() time.Time

	mu        sync.Mutex
	raw       []byte
	settings  Settings
	checked   time.Time
	reloadErr error
}

// LoadFile reads the settings file once and fails if it cannot be used, as .NET's start-up check does outside
// localtest (MaskinportenSettingsStartupCheck.cs:150-156). name must be a file name, not a path
// (ProvisionedSecretFile.cs:137-145).
func LoadFile(dir, name string) (*File, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("maskinporten: RUNTIME_APP_SECRETS_DIR is not set")
	}
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("maskinporten: RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME is not set")
	}
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return nil, fmt.Errorf("maskinporten: RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME must name a file inside RUNTIME_APP_SECRETS_DIR, got %q", name)
	}
	f := &File{path: filepath.Join(dir, name), now: time.Now}
	raw, err := f.read()
	if err != nil {
		return nil, err
	}
	s, err := ParseSettings(raw)
	if err != nil {
		return nil, fmt.Errorf("maskinporten: %s: %w", f.path, err)
	}
	f.raw, f.settings, f.checked = raw, s, f.now()
	return f, nil
}

// Path is the file's path.
func (f *File) Path() string { return f.path }

// Settings implements SettingsSource.
func (f *File) Settings() (Settings, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if now := f.now(); now.Sub(f.checked) >= reloadInterval || now.Before(f.checked) {
		f.checked = now
		f.reloadLocked()
	}
	return f.settings, nil
}

// ReloadError is the reason the last changed file was not taken, nil when the settings in use are the file's.
func (f *File) ReloadError() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reloadErr
}

func (f *File) reloadLocked() {
	raw, err := f.read()
	if err != nil {
		f.reloadErr = err
		return
	}
	if bytes.Equal(raw, f.raw) {
		f.reloadErr = nil
		return
	}
	s, err := ParseSettings(raw)
	if err != nil {
		f.reloadErr = fmt.Errorf("maskinporten: %s: %w", f.path, err)
		return
	}
	f.raw, f.settings, f.reloadErr = raw, s, nil
}

func (f *File) read() ([]byte, error) {
	fh, err := os.Open(f.path)
	if err != nil {
		return nil, fmt.Errorf("maskinporten: settings file: %w", err)
	}
	defer fh.Close()
	raw, err := io.ReadAll(io.LimitReader(fh, maxSettingsFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("maskinporten: read settings file: %w", err)
	}
	if len(raw) > maxSettingsFileSize {
		return nil, fmt.Errorf("maskinporten: settings file %s is larger than %d bytes", f.path, maxSettingsFileSize)
	}
	return raw, nil
}
