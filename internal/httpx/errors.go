package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"
)

const bodyExcerptSize = 512

// ProblemDetails is an RFC 9457 problem document, as ASP.NET Core returns for failed requests.
type ProblemDetails struct {
	Type     string `json:"type,omitempty"`
	Title    string `json:"title,omitempty"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
	Status   int    `json:"status,omitempty"`
}

// Error is a response with a non-2xx status.
type Error struct {
	// Problem is the decoded problem document, nil when the body was not one.
	Problem *ProblemDetails
	// Header holds the response headers, for example Instance-Version on a version conflict.
	Header http.Header
	Method string
	// URL is the request URL without its query string.
	URL string
	// BodyExcerpt is the start of the response body (at most 512 bytes), whatever its form: Storage often
	// answers with a plain-text message instead of a problem document.
	BodyExcerpt string
	Status      int
}

func newError(method, url string, res *http.Response, body []byte) *Error {
	e := &Error{Method: method, URL: url, Status: res.StatusCode, Header: res.Header, BodyExcerpt: excerpt(body)}
	if ContentTypeIsJSON(res.Header.Get("Content-Type")) {
		var p ProblemDetails
		if json.Unmarshal(body, &p) == nil && (p.Title != "" || p.Detail != "" || p.Type != "") {
			e.Problem = &p
		}
	}
	return e
}

func excerpt(body []byte) string {
	if len(body) > bodyExcerptSize {
		body = body[:bodyExcerptSize]
		for len(body) > 0 && !utf8.Valid(body) {
			body = body[:len(body)-1]
		}
	}
	return strings.TrimSpace(string(body))
}

// Error implements error. It names the method, URL and status and, when there is one, the problem or body text.
func (e *Error) Error() string {
	msg := fmt.Sprintf("%s %s: %d %s", e.Method, e.URL, e.Status, http.StatusText(e.Status))
	switch {
	case e.Problem != nil && e.Problem.Detail != "":
		return msg + ": " + e.Problem.Detail
	case e.Problem != nil && e.Problem.Title != "":
		return msg + ": " + e.Problem.Title
	case e.BodyExcerpt != "":
		return msg + ": " + e.BodyExcerpt
	}
	return msg
}

// TransportError is a failure before a complete response arrived: connection refused, reset, timeout.
type TransportError struct {
	Err    error
	Method string
	URL    string
}

// Error implements error.
func (e *TransportError) Error() string { return fmt.Sprintf("%s %s: %v", e.Method, e.URL, e.Err) }

// Unwrap returns the underlying error.
func (e *TransportError) Unwrap() error { return e.Err }

// StatusOf returns the HTTP status carried by err, or 0 if err holds no *Error.
func StatusOf(err error) int {
	var e *Error
	if errors.As(err, &e) {
		return e.Status
	}
	return 0
}

// IsStatus reports whether err is, or wraps, an *Error with the given status.
func IsStatus(err error, status int) bool { return StatusOf(err) == status }
