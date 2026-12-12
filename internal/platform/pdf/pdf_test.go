package pdf_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"sync/atomic"
	"testing"

	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/pdf"
)

type captured struct {
	URL        string            `json:"url"`
	ReqHeaders map[string]string `json:"reqHeaders"`
	ReqBody    string            `json:"reqBody"`
}

func load(t *testing.T) (captured, []byte) {
	t.Helper()
	b, err := os.ReadFile("testdata/m3-capture/pdf-request.json")
	if err != nil {
		t.Fatal(err)
	}
	var c captured
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile("testdata/m3-capture/localtest-minimal.pdf")
	if err != nil {
		t.Fatal(err)
	}
	return c, doc
}

// The request .NET sent for Task_Pdf (A-12 seq 619), rebuilt with NewRequest from the page URL and the token,
// posted through Generate to a server that answers the emulator's PDF: the body must be the captured one but
// for the trace cookie, which Go sends only when it has a trace.
func TestGenerateMatchesCapture(t *testing.T) {
	c, doc := load(t)
	var want map[string]any
	if err := json.Unmarshal([]byte(c.ReqBody), &want); err != nil {
		t.Fatal(err)
	}
	cookies := want["cookies"].([]any)
	runtime := cookies[1].(map[string]any)
	want["cookies"] = cookies[1:]

	var got *http.Request
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, body = r, must(io.ReadAll(r.Body))
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(doc)
	}))
	defer srv.Close()
	client, err := pdf.New(srv.URL + "/pdf")
	if err != nil {
		t.Fatal(err)
	}
	req := pdf.NewRequest(want["url"].(string), []pdf.Cookie{pdf.RuntimeCookie(runtime["value"].(string))})
	out, err := client.Generate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, doc) {
		t.Errorf("got %d bytes", len(out))
	}
	if got.Method != "POST" || got.URL.Path != c.URL || got.Header.Get("Content-Type") != c.ReqHeaders["content-type"] ||
		got.Header.Get("Authorization") != "" || got.Header.Get("Cookie") != "" {
		t.Errorf("request %s %s %v", got.Method, got.URL.Path, got.Header)
	}
	var sent map[string]any
	if err := json.Unmarshal(body, &sent); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sent, want) {
		t.Errorf("body\n got %s\nwant %v", body, want)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestNewRequestKeepsGivenCookieFields(t *testing.T) {
	r := pdf.NewRequest("http://local.altinn.cloud:8000/ttd/app/instance/1/g/Task_Pdf?pdf=1", []pdf.Cookie{
		{Name: "a", Value: "1", Domain: "other.example", SameSite: "Strict"},
		{Name: "b", Value: "2"},
	})
	want := []pdf.Cookie{
		{Name: "a", Value: "1", Domain: "other.example", SameSite: "Strict"},
		{Name: "b", Value: "2", Domain: "local.altinn.cloud", SameSite: "Lax"},
	}
	if !reflect.DeepEqual(r.Cookies, want) || r.WaitFor != pdf.WaitForSelector || r.Options.Format != "A4" {
		t.Errorf("request = %+v", r)
	}
	if b, _ := json.Marshal(pdf.NewRequest("http://x/", nil)); !bytes.Contains(b, []byte(`"cookies":[]`)) {
		t.Errorf("no cookies = %s", b)
	}
}

// A failure is an *httpx.Error and is not retried: the engine retries the step.
func TestGenerateErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		check  func(err error) bool
	}{
		{"server error", 500, "render failed", func(err error) bool { return httpx.IsStatus(err, 500) }},
		{"gateway error", 503, "", func(err error) bool { return httpx.IsStatus(err, 503) }},
		{"empty body", 200, "", func(err error) bool { return err != nil && httpx.StatusOf(err) == 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var n atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n.Add(1)
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			c, _ := pdf.New(srv.URL+"/pdf", httpx.WithRetries(3), httpx.WithBackoff(0))
			if _, err := c.Generate(context.Background(), pdf.NewRequest("http://x/", nil)); !tt.check(err) || n.Load() != 1 {
				t.Errorf("err = %v after %d requests", err, n.Load())
			}
		})
	}
}

func TestNewEndpoint(t *testing.T) {
	tests := []struct {
		endpoint string
		ok       bool
		path     string
	}{
		{"http://pdf.local.altinn.cloud:8000/pdf", true, "/pdf"},
		{"http://host/api/v1/pdf/", true, "/api/v1/pdf"},
		{"http://host/", false, ""},
		{"http://host", false, ""},
		{"pdf", false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.endpoint, func(t *testing.T) {
			var path string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path = r.URL.Path
				_, _ = w.Write([]byte("%PDF"))
			}))
			defer srv.Close()
			c, err := pdf.New(tt.endpoint, httpx.WithHTTPClient(&http.Client{Transport: rewrite(srv.URL)}))
			if (err == nil) != tt.ok {
				t.Fatalf("err = %v", err)
			}
			if !tt.ok {
				return
			}
			if _, err := c.Generate(context.Background(), pdf.NewRequest("http://x/", nil)); err != nil || path != tt.path {
				t.Errorf("path %q, %v", path, err)
			}
		})
	}
}

// rewrite sends every request to target, keeping the path.
type rewrite string

func (r rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	t := must(url.Parse(string(r)))
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host = t.Scheme, t.Host
	return http.DefaultTransport.RoundTrip(req)
}
