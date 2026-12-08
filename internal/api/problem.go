package api

import (
	"encoding/json"
	"net/http"
)

// problem is an RFC 7807 body, the shape ASP.NET's ProblemDetails has. Extra members go in Extensions.
type problem struct {
	Type       string
	Title      string
	Status     int
	Detail     string
	Extensions map[string]any
}

func (p problem) MarshalJSON() ([]byte, error) {
	m := map[string]any{"type": p.Type, "title": p.Title, "status": p.Status}
	if p.Detail != "" {
		m["detail"] = p.Detail
	}
	for k, v := range p.Extensions {
		m[k] = v
	}
	return json.Marshal(m)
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
	p := problem{
		Type:       problemTypes[status],
		Title:      http.StatusText(status),
		Status:     status,
		Detail:     detail,
		Extensions: ext,
	}
	body, err := json.Marshal(p)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(status)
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
