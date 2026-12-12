// Package workflow holds what the app needs to trust the workflow engine's callbacks: the WorkflowEngineCallback
// app codes, the callback token minted at enqueue and checked on every callback, and the sealed state that
// travels through the engine between steps.
//
// The token and the state are both keyed by the raw UTF-8 bytes of an app code, as in .NET, and fail together
// when a code expires. Every check fails with ErrUnauthorized (token) or ErrInvalidState (state); the reason is
// in the wrapped message and never contains a code.
//
// Sources: design/process.md 2.6, 2.7; Altinn.App.Core Internal/WorkflowEngine/Authentication/*,
// WorkflowStateSigner.cs, WorkflowCallbackStateService.cs, Infrastructure/Clients/Secrets/AppCodesSettings.cs.
package workflow

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	// clockSkew is how long after its expiry a code still verifies, and the leeway on token exp and nbf.
	clockSkew = 5 * time.Minute
	// minCodeBytes is HS256's minimum key size as .NET enforces it (WorkflowCallbackAppCodesValidator.cs:17).
	minCodeBytes = 16
	// maxCodesFileSize bounds the app codes file.
	maxCodesFileSize = 1 << 20
	// reloadInterval is how often the file is reread at most; Kubernetes swaps a mounted secret's symlink.
	reloadInterval = time.Second
)

// AppCode is one WorkflowEngineCallback code.
type AppCode struct {
	ID, Code            string
	IssuedAt, ExpiresAt time.Time
}

// Codes is the WorkflowEngineCallback list of app-codes.json.
type Codes interface {
	// Signing returns the first code in file order that has not expired at now.
	Signing(now time.Time) (AppCode, error)
	// ByID returns the code with this id, also when it expired up to 5 minutes before now.
	ByID(id string, now time.Time) (AppCode, bool)
}

// ErrNoSigningCode means every code has expired.
var ErrNoSigningCode = errors.New("workflow: no unexpired WorkflowEngineCallback code")

type codeList []AppCode

func (l codeList) Signing(now time.Time) (AppCode, error) {
	for _, c := range l {
		if c.ExpiresAt.After(now) {
			return c, nil
		}
	}
	return AppCode{}, ErrNoSigningCode
}

func (l codeList) ByID(id string, now time.Time) (AppCode, bool) {
	for _, c := range l {
		if c.ID == id {
			if now.After(c.ExpiresAt.Add(clockSkew)) {
				return AppCode{}, false
			}
			return c, true
		}
	}
	return AppCode{}, false
}

// StaticCodes returns a fixed Codes, for tests. It is not validated.
func StaticCodes(codes ...AppCode) Codes { return codeList(codes) }

// FileCodes is the app codes file, reread at most once a second when a code is asked for. A changed file that
// does not pass validation is not taken: the codes read last stay in use, and ReloadError says why.
type FileCodes struct {
	path string
	now  func() time.Time

	mu        sync.Mutex
	codes     codeList
	raw       []byte
	checked   time.Time
	reloadErr error
}

// LoadCodes reads $dir/$file and validates it as .NET does at startup: at least one code, one unexpired, none
// shorter than 16 bytes, no two with the same Id. Also refused: an empty Id, and a file name with a path
// separator (ProvisionedSecretFile.cs:62-72). dir and file are RUNTIME_APP_SECRETS_DIR and
// RUNTIME_APP_SECRETS_APPCODES_FILENAME; both are required.
func LoadCodes(dir, file string) (Codes, error) {
	return loadCodes(dir, file, time.Now)
}

func loadCodes(dir, file string, now func() time.Time) (*FileCodes, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("workflow: RUNTIME_APP_SECRETS_DIR is not set")
	}
	if strings.TrimSpace(file) == "" {
		return nil, errors.New("workflow: RUNTIME_APP_SECRETS_APPCODES_FILENAME is not set")
	}
	if strings.ContainsAny(file, `/\`) || file == "." || file == ".." {
		return nil, fmt.Errorf("workflow: app codes file name %q must name a file inside the secrets directory", file)
	}
	f := &FileCodes{path: filepath.Join(dir, file), now: now}
	raw, err := f.read()
	if err != nil {
		return nil, err
	}
	codes, err := parseCodes(raw, now())
	if err != nil {
		return nil, fmt.Errorf("workflow: %s: %w", f.path, err)
	}
	f.codes, f.raw, f.checked = codes, raw, now()
	return f, nil
}

func (f *FileCodes) read() ([]byte, error) {
	fh, err := os.Open(f.path)
	if err != nil {
		return nil, fmt.Errorf("workflow: read app codes: %w", err)
	}
	defer fh.Close()
	raw, err := io.ReadAll(io.LimitReader(fh, maxCodesFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("workflow: read app codes: %w", err)
	}
	if len(raw) > maxCodesFileSize {
		return nil, fmt.Errorf("workflow: app codes file %s is larger than %d bytes", f.path, maxCodesFileSize)
	}
	return raw, nil
}

// parseCodes reads {"AppCodes":{"WorkflowEngineCallback":[{Id,Code,IssuedAt,ExpiresAt}]}}. Names match
// case-insensitively, as .NET configuration binding does.
func parseCodes(raw []byte, now time.Time) (codeList, error) {
	var file struct {
		AppCodes struct {
			WorkflowEngineCallback []struct {
				ID        string    `json:"Id"`
				Code      string    `json:"Code"`
				IssuedAt  time.Time `json:"IssuedAt"`
				ExpiresAt time.Time `json:"ExpiresAt"`
			} `json:"WorkflowEngineCallback"`
		} `json:"AppCodes"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		// The decoder's message can quote the input, which holds the codes.
		return nil, errors.New("app codes file is not valid JSON of the expected shape")
	}
	entries := file.AppCodes.WorkflowEngineCallback
	if len(entries) == 0 {
		return nil, errors.New("AppCodes:WorkflowEngineCallback has no codes")
	}
	codes := make(codeList, 0, len(entries))
	seen := map[string]bool{}
	unexpired := false
	for i, e := range entries {
		switch {
		case e.ID == "":
			return nil, fmt.Errorf("WorkflowEngineCallback code %d has no Id", i)
		case seen[e.ID]:
			return nil, fmt.Errorf("WorkflowEngineCallback has two codes with Id %q", e.ID)
		case len(e.Code) < minCodeBytes:
			return nil, fmt.Errorf("WorkflowEngineCallback code %q is shorter than %d bytes", e.ID, minCodeBytes)
		}
		seen[e.ID] = true
		unexpired = unexpired || e.ExpiresAt.After(now)
		codes = append(codes, AppCode{ID: e.ID, Code: e.Code, IssuedAt: e.IssuedAt, ExpiresAt: e.ExpiresAt})
	}
	if !unexpired {
		return nil, errors.New("every WorkflowEngineCallback code has expired")
	}
	return codes, nil
}

// Signing implements Codes.
func (f *FileCodes) Signing(now time.Time) (AppCode, error) {
	return f.current().Signing(now)
}

// ByID implements Codes.
func (f *FileCodes) ByID(id string, now time.Time) (AppCode, bool) {
	return f.current().ByID(id, now)
}

// ReloadError is the reason the last changed file was not taken, nil when the codes in use are the file's.
func (f *FileCodes) ReloadError() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reloadErr
}

func (f *FileCodes) current() codeList {
	f.mu.Lock()
	defer f.mu.Unlock()
	if now := f.now(); now.Sub(f.checked) >= reloadInterval || now.Before(f.checked) {
		f.checked = now
		f.reloadLocked(now)
	}
	return f.codes
}

// Reload rereads the file now. It returns the reason a changed file was not taken.
func (f *FileCodes) Reload() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checked = f.now()
	f.reloadLocked(f.checked)
	return f.reloadErr
}

func (f *FileCodes) reloadLocked(now time.Time) {
	raw, err := f.read()
	if err != nil {
		f.reloadErr = err
		return
	}
	if bytes.Equal(raw, f.raw) {
		f.reloadErr = nil
		return
	}
	codes, err := parseCodes(raw, now)
	if err != nil {
		f.reloadErr = fmt.Errorf("workflow: %s: %w", f.path, err)
		return
	}
	f.codes, f.raw, f.reloadErr = codes, raw, nil
}
