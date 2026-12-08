package api

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sort"
)

// problem is an RFC 7807 body, the shape ASP.NET's ProblemDetails has. Extra members go in Extensions.
type problem struct {
	Type       string
	Title      string
	Status     int
	Detail     string
	Extensions map[string]any
	// TraceID is written last as "traceId", where ProblemDetailsFactory puts the W3C trace id. Empty omits it.
	TraceID string
}

// MarshalJSON writes the members in the order ASP.NET does: type, title, status, detail, the extensions by name, traceId.
func (p problem) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	add := func(key string, v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		if buf.Len() > 1 {
			buf.WriteByte(',')
		}
		k, _ := json.Marshal(key)
		buf.Write(k)
		buf.WriteByte(':')
		buf.Write(b)
		return nil
	}
	if err := add("type", p.Type); err != nil {
		return nil, err
	}
	if err := add("title", p.Title); err != nil {
		return nil, err
	}
	if err := add("status", p.Status); err != nil {
		return nil, err
	}
	if p.Detail != "" {
		if err := add("detail", p.Detail); err != nil {
			return nil, err
		}
	}
	keys := make([]string, 0, len(p.Extensions))
	for k := range p.Extensions {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := add(k, p.Extensions[k]); err != nil {
			return nil, err
		}
	}
	if p.TraceID != "" {
		if err := add("traceId", p.TraceID); err != nil {
			return nil, err
		}
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// newTraceID is a W3C traceparent value in the shape ASP.NET writes in traceId ("00-<32 hex>-<16 hex>-02"). The
// runtime has no tracing yet, so it is only random.
func newTraceID() string {
	var b [24]byte
	_, _ = rand.Read(b[:])
	return "00-" + hex.EncodeToString(b[:16]) + "-" + hex.EncodeToString(b[16:]) + "-02"
}

// problemTypes are the URLs ASP.NET Core puts in ProblemDetails.Type (ProblemDetailsDefaults).
var problemTypes = map[int]string{
	http.StatusBadRequest:          "https://tools.ietf.org/html/rfc9110#section-15.5.1",
	http.StatusUnauthorized:        "https://tools.ietf.org/html/rfc9110#section-15.5.2",
	http.StatusForbidden:           "https://tools.ietf.org/html/rfc9110#section-15.5.4",
	http.StatusNotFound:            "https://tools.ietf.org/html/rfc9110#section-15.5.5",
	http.StatusConflict:            "https://tools.ietf.org/html/rfc9110#section-15.5.10",
	http.StatusInternalServerError: "https://tools.ietf.org/html/rfc9110#section-15.6.1",
	http.StatusNotImplemented:      "https://tools.ietf.org/html/rfc9110#section-15.6.2",
	http.StatusBadGateway:          "https://tools.ietf.org/html/rfc9110#section-15.6.3",
}

func writeProblem(w http.ResponseWriter, status int, detail string, ext map[string]any) {
	writeProblemBody(w, problem{
		Type:       problemTypes[status],
		Title:      http.StatusText(status),
		Status:     status,
		Detail:     detail,
		Extensions: ext,
	})
}

// writeNotFound is what a controller's NotFound() answers in .NET: a 404 problem without detail.
func writeNotFound(w http.ResponseWriter) { writeProblem(w, http.StatusNotFound, "", nil) }

// writeEmptyStatus answers with a status and no body, which is what ASP.NET does for a route that does not exist
// (404) or does not allow the method (405), and for a missing static file.
func writeEmptyStatus(w http.ResponseWriter, status int) { w.WriteHeader(status) }

// writeValidationProblem is the 400 that [ApiController] model binding failures give: errors by parameter name.
func writeValidationProblem(w http.ResponseWriter, errors map[string][]string) {
	writeProblemBody(w, problem{
		Type:       problemTypes[http.StatusBadRequest],
		Title:      "One or more validation errors occurred.",
		Status:     http.StatusBadRequest,
		Extensions: map[string]any{"errors": errors},
	})
}

func writeProblemBody(w http.ResponseWriter, p problem) {
	p.TraceID = newTraceID()
	body, err := json.Marshal(p)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(p.Status)
	_, _ = w.Write(body)
}

// writeJSON marshals v. Raw JSON (already valid) can be passed as json.RawMessage.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "could not encode response", nil)
		return
	}
	writeBytes(w, status, "application/json; charset=utf-8", body)
}

func writeBytes(w http.ResponseWriter, status int, contentType string, body []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func writeText(w http.ResponseWriter, status int, text string) {
	writeBytes(w, status, "text/plain; charset=utf-8", []byte(text))
}
