package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/guid"
	"altinn.studio/app-lib-go/internal/httpx"
)

// The version headers of Storage (ST/Helpers/StorageHeaders.cs).
const (
	HeaderInstanceVersion            = "Instance-Version"
	HeaderProcessStateVersion        = "Process-State-Version"
	HeaderIfInstanceVersionMatch     = "If-Instance-Version-Match"
	HeaderIfProcessStateVersionMatch = "If-Process-State-Version-Match"
	HeaderIdempotencyKey             = "Idempotency-Key"
)

// The problem types Storage answers a mutation with, as ProblemType returns them.
const (
	ProblemProcessStatusConflict       = "process_status_conflict"
	ProblemTaskBindingConflict         = "task_binding_conflict"
	ProblemInstanceVersionMismatch     = "instance_version_mismatch"
	ProblemProcessStateVersionMismatch = "process_state_version_mismatch"
	ProblemMalformedVersion            = "malformed_version_precondition"
	ProblemAuthorizationUnavailable    = "authorization_unavailable"
)

// Versions are Storage's optimistic concurrency counters of an instance: Instance grows with every write,
// ProcessState with every write of the process state. Storage starts both at 1.
type Versions struct{ Instance, ProcessState int }

// Mutation is the body of POST instances/{id}/mutations (ST InstanceMutationRequest). Empty fields are left
// out; Storage reads a missing key as null or empty.
type Mutation struct {
	// ExpectedProcessStatus must equal the stored process status; empty means idle.
	ExpectedProcessStatus instance.ProcessStatus `json:"expectedProcessStatus,omitempty"`
	CreateDataElements    []CreateDataElement    `json:"createDataElements,omitempty"`
	UpdateDataElements    []UpdateDataElement    `json:"updateDataElements,omitempty"`
	DeleteDataElements    []DeleteDataElement    `json:"deleteDataElements,omitempty"`
	DeleteInstance        *DeleteInstance        `json:"deleteInstance,omitempty"`
	// DataValues and PresentationTexts are merged into the instance; a nil or empty value removes the key.
	DataValues              map[string]*string `json:"dataValues,omitempty"`
	PresentationTexts       map[string]*string `json:"presentationTexts,omitempty"`
	AddCompleteConfirmation bool               `json:"addCompleteConfirmation,omitempty"`
	// ProcessState replaces the process state and records the events. Storage refuses it together with data
	// element operations.
	ProcessState *instance.ProcessStateUpdate `json:"processState,omitempty"`
}

// CreateDataElement creates a data element from the multipart part named ContentPartName. ContentType and
// Filename fall back to the part's.
type CreateDataElement struct {
	DataType          string   `json:"dataType"`
	ContentPartName   string   `json:"contentPartName"`
	ContentType       string   `json:"contentType,omitempty"`
	Filename          string   `json:"filename,omitempty"`
	Refs              []string `json:"refs,omitempty"`
	GeneratedFromTask string   `json:"generatedFromTask,omitempty"`
}

// UpdateDataElement changes a data element. With ContentPartName the content is replaced, and Storage then
// sets refs and the generatedFromTask reference from this update, so a caller sends the element's own back to
// keep them. ExpectedCurrentBlobVersion makes the update conditional (412 when it differs).
type UpdateDataElement struct {
	DataElementID              string `json:"dataElementId"`
	ContentPartName            string `json:"contentPartName,omitempty"`
	ExpectedCurrentBlobVersion string `json:"expectedCurrentBlobVersion,omitempty"`
	ContentType                string `json:"contentType,omitempty"`
	Filename                   string `json:"filename,omitempty"`
	// Refs nil leaves the refs alone (sent as null, which Storage reads as absent); an empty slice clears them.
	Refs              []string `json:"refs"`
	GeneratedFromTask string   `json:"generatedFromTask,omitempty"`
}

// DeleteDataElement deletes a data element.
type DeleteDataElement struct {
	DataElementID string `json:"dataElementId"`
}

// DeleteInstance hard deletes the instance. Storage accepts only Hard: true.
type DeleteInstance struct {
	Hard bool `json:"hard"`
}

// MutationPart is one content part of a multipart mutation, named by a ContentPartName.
type MutationPart struct {
	Name, ContentType, Filename string
	Content                     []byte
}

// MutationOptions are the fences of a mutation. Zero means "not sent".
type MutationOptions struct {
	// IfInstanceVersion is If-Instance-Version-Match; required with IdempotencyKey.
	IfInstanceVersion int
	// IfProcessStateVersion is If-Process-State-Version-Match.
	IfProcessStateVersion int
	// IdempotencyKey is a GUID, the engine step id. A repeat with the same key and IfInstanceVersion after
	// the first one committed answers Replayed with the current instance.
	IdempotencyKey string
}

// MutationResult is Storage's answer (ST InstanceMutationResponse) plus the version headers.
type MutationResult struct {
	Instance              *instance.Instance `json:"instance"`
	CreatedDataElementIDs []string           `json:"createdDataElementIds"`
	Replayed              bool               `json:"replayed"`
	// Versions are from the response headers; zero when Storage sent none.
	Versions Versions `json:"-"`
}

// GetInstanceVersioned implements API: GetInstance plus the Instance-Version and Process-State-Version
// headers. A response without them is an error: the versions are what a later mutation fences on.
func (c *Client) GetInstanceVersioned(ctx context.Context, instanceID string) (*instance.Instance, Versions, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, Versions{}, err
	}
	h, err := c.header(ctx)
	if err != nil {
		return nil, Versions{}, err
	}
	var out instance.Instance
	resp, err := c.http.DoJSON(ctx, httpx.Request{Method: http.MethodGet, Path: p, Header: h}, nil, &out)
	if err != nil {
		return nil, Versions{}, fmt.Errorf("storage get instance: %w", err)
	}
	v, ok, err := versionsFromHeader(resp.Header)
	if err != nil {
		return nil, Versions{}, fmt.Errorf("storage get instance: %w", err)
	}
	if !ok {
		return nil, Versions{}, errors.New("storage get instance: response has no Instance-Version and Process-State-Version headers")
	}
	return &out, v, nil
}

// Mutate implements API: POST instances/{id}/mutations. The body is JSON when parts is empty and multipart
// otherwise, with the mutation JSON as the first part "mutation" and then one part per MutationPart. Events in
// m.ProcessState get the instance id. The call is not retried. Errors are *httpx.Error; ProblemType gives the
// problem type and ErrorVersions the versions Storage reported with a 412.
func (c *Client) Mutate(ctx context.Context, instanceID string, m Mutation, parts []MutationPart, o MutationOptions) (*MutationResult, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, err
	}
	if err := CheckMutation(o, parts); err != nil {
		return nil, err
	}
	if m.ProcessState != nil {
		if err := CheckProcessEvents(m.ProcessState.Events); err != nil {
			return nil, err
		}
	}
	h, err := c.header(ctx)
	if err != nil {
		return nil, err
	}
	if m.ProcessState != nil && len(m.ProcessState.Events) > 0 {
		ps := *m.ProcessState
		ps.Events = append([]instance.InstanceEvent(nil), ps.Events...)
		for i := range ps.Events {
			ps.Events[i].InstanceID = instanceID
		}
		m.ProcessState = &ps
	}
	body, contentType, err := mutationBody(m, parts)
	if err != nil {
		return nil, err
	}
	h.Set("Content-Type", contentType)
	if o.IfInstanceVersion > 0 {
		h.Set(HeaderIfInstanceVersionMatch, strconv.Itoa(o.IfInstanceVersion))
	}
	if o.IfProcessStateVersion > 0 {
		h.Set(HeaderIfProcessStateVersionMatch, strconv.Itoa(o.IfProcessStateVersion))
	}
	if o.IdempotencyKey != "" {
		h.Set(HeaderIdempotencyKey, o.IdempotencyKey)
	}
	resp, err := c.http.Do(ctx, httpx.Request{Method: http.MethodPost, Path: p + "/mutations", Header: h, Body: body, NoRetry: true})
	if err != nil {
		return nil, fmt.Errorf("storage mutate: %w", err)
	}
	var out MutationResult
	if err := json.Unmarshal(resp.Body, &out); err != nil {
		return nil, fmt.Errorf("storage mutate: decode response: %w", err)
	}
	if out.Instance == nil {
		return nil, errors.New("storage mutate: response has no instance")
	}
	if v, ok, err := versionsFromHeader(resp.Header); err == nil && ok {
		out.Versions = v
	}
	return &out, nil
}

// maxPartHeaderBytes bounds the header lines of a content part. ASP.NET's MultipartReader refuses a part whose
// headers exceed 16 KiB (HeadersLengthLimit) with 400 "Malformed multipart body".
const maxPartHeaderBytes = 8 << 10

// CheckMutation makes the checks Mutate makes before it sends anything: positive versions, an idempotency key
// that is a GUID and comes with IfInstanceVersion (Storage refuses both with 400), and parts with unique names
// other than "mutation" made of RFC 7230 token characters (Storage compares the quoted name without unescaping
// it), a content type that is a valid media type (no header injection), and part headers well below Storage's
// 16 KiB limit (a long file name). storagetest.Fake makes the same checks.
func CheckMutation(o MutationOptions, parts []MutationPart) error {
	if o.IfInstanceVersion < 0 || o.IfProcessStateVersion < 0 {
		return errors.New("storage mutate: versions must be positive")
	}
	if o.IdempotencyKey != "" {
		if !guid.Valid(o.IdempotencyKey) {
			return fmt.Errorf("storage mutate: idempotency key %q is not a GUID", o.IdempotencyKey)
		}
		if o.IfInstanceVersion == 0 {
			return errors.New("storage mutate: an idempotency key requires IfInstanceVersion")
		}
	}
	seen := map[string]bool{"mutation": true}
	for _, part := range parts {
		if part.Name == "" || seen[part.Name] {
			return fmt.Errorf("storage mutate: part name %q is empty, repeated or reserved", part.Name)
		}
		if !isToken(part.Name) {
			return fmt.Errorf("storage mutate: part name %q has characters other than RFC 7230 token characters", part.Name)
		}
		if part.ContentType == "" {
			return fmt.Errorf("storage mutate: part %q has no content type", part.Name)
		}
		if strings.ContainsAny(part.ContentType, "\r\n\x00") {
			return fmt.Errorf("storage mutate: part %q has a control character in its content type", part.Name)
		}
		if _, _, err := mime.ParseMediaType(part.ContentType); err != nil {
			return fmt.Errorf("storage mutate: part %q has an invalid content type: %w", part.Name, err)
		}
		if n := len(part.ContentType) + len(contentDisposition(part.Name, part.Filename)); n > maxPartHeaderBytes {
			return fmt.Errorf("storage mutate: the headers of part %q would be %d bytes, more than %d (is the file name too long?)",
				part.Name, n, maxPartHeaderBytes)
		}
		seen[part.Name] = true
	}
	return nil
}

// isToken reports whether s is an RFC 7230 token: no quoting or escaping is needed to send it.
func isToken(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0) {
			return false
		}
	}
	return s != ""
}

// CheckProcessEvents refuses process events that Storage stores but then cannot map: its process history
// (ST/Helpers/ProcessHelper.cs MapInstanceEventsToProcessHistory) dereferences processInfo of an end event and
// processInfo.currentTask of a task event, and compares element ids of earlier entries, so one such event makes
// GET process/history answer 500 for the instance for good. Each process_StartEvent, process_StartTask,
// process_EndTask and process_EndEvent needs processInfo with its element id (startEvent, currentTask.elementId,
// endEvent). Mutate, UpdateProcessAndEvents and storagetest.Fake make this check.
func CheckProcessEvents(events []instance.InstanceEvent) error {
	for i, e := range events {
		var id string
		pi := e.ProcessInfo
		switch e.EventType {
		case "process_StartEvent":
			if pi != nil {
				id = pi.StartEvent
			}
		case "process_StartTask", "process_EndTask":
			if pi != nil && pi.CurrentTask != nil {
				id = pi.CurrentTask.ElementID
			}
		case "process_EndEvent":
			if pi != nil {
				id = pi.EndEvent
			}
		default:
			continue
		}
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("storage: event %d (%s) has no processInfo with its element id; Storage would store it and then fail every process history read", i, e.EventType)
		}
	}
	return nil
}

// mutationBody returns the request body and its content type.
func mutationBody(m Mutation, parts []MutationPart) ([]byte, string, error) {
	js, err := json.Marshal(m)
	if err != nil {
		return nil, "", fmt.Errorf("storage mutate: encode mutation: %w", err)
	}
	if len(parts) == 0 {
		return js, "application/json; charset=utf-8", nil
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	mh := textproto.MIMEHeader{}
	mh.Set("Content-Type", "application/json; charset=utf-8")
	mh.Set("Content-Disposition", `form-data; name="mutation"`)
	pw, err := w.CreatePart(mh)
	if err != nil {
		return nil, "", err
	}
	_, _ = pw.Write(js)
	for _, part := range parts {
		ph := textproto.MIMEHeader{}
		ph.Set("Content-Type", part.ContentType)
		ph.Set("Content-Disposition", contentDisposition(part.Name, part.Filename))
		pw, err := w.CreatePart(ph)
		if err != nil {
			return nil, "", err
		}
		_, _ = pw.Write(part.Content)
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

// contentDisposition is a form-data disposition like .NET's MultipartFormDataContent writes: the file name
// quoted and, for any name, also as RFC 5987 filename*, which ASP.NET prefers.
func contentDisposition(name, filename string) string {
	d := "form-data; name=" + quote(name)
	if filename != "" {
		d += "; filename=" + quote(asciiOnly(filename)) + "; filename*=utf-8''" + rfc5987(filename)
	}
	return d
}

func quote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

func asciiOnly(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e {
			return '_'
		}
		return r
	}, s)
}

// rfc5987 percent-encodes everything but the attr-chars of RFC 5987.
func rfc5987(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("!#$&+-.^_`|~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// ProcessHistory implements API: GET instances/{id}/process/history, returned as Storage sent it.
func (c *Client) ProcessHistory(ctx context.Context, instanceID string) (json.RawMessage, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, err
	}
	h, err := c.header(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(ctx, httpx.Request{Method: http.MethodGet, Path: p + "/process/history", Header: h})
	if err != nil {
		return nil, fmt.Errorf("storage process history: %w", err)
	}
	if !json.Valid(resp.Body) {
		return nil, errors.New("storage process history: response is not JSON")
	}
	return json.RawMessage(resp.Body), nil
}

// ProblemType returns the "type" of the problem document of a Storage error ("process_status_conflict",
// "instance_version_mismatch", ...), or "" when err carries none.
func ProblemType(err error) string {
	var he *httpx.Error
	if errors.As(err, &he) && he.Problem != nil {
		return he.Problem.Type
	}
	return ""
}

// ErrorVersions returns the current versions that Storage reported in the headers of an error response (it
// sends them with a 412 version or blob version mismatch).
func ErrorVersions(err error) (Versions, bool) {
	var he *httpx.Error
	if !errors.As(err, &he) {
		return Versions{}, false
	}
	v, ok, err := versionsFromHeader(he.Header)
	return v, ok && err == nil
}

// versionsFromHeader reads both version headers; ok is false when either is absent.
func versionsFromHeader(h http.Header) (Versions, bool, error) {
	iv, pv := h.Get(HeaderInstanceVersion), h.Get(HeaderProcessStateVersion)
	if iv == "" || pv == "" {
		return Versions{}, false, nil
	}
	i, err1 := strconv.Atoi(iv)
	p, err2 := strconv.Atoi(pv)
	if err1 != nil || err2 != nil {
		return Versions{}, false, fmt.Errorf("malformed version headers %q, %q", iv, pv)
	}
	return Versions{Instance: i, ProcessState: p}, true, nil
}
