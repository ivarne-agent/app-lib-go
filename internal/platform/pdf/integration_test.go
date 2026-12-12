//go:build integration

// Against the localtest-v2 stack in minimal mode, where the PDF generator is emulated:
// go test -tags integration ./internal/platform/pdf/ (PDF_ENDPOINT defaults to http://pdf.local.altinn.cloud:8000/pdf).
package pdf_test

import (
	"bytes"
	"context"
	"os"
	"testing"

	"altinn.studio/app-lib-go/internal/platform/pdf"
)

// The emulator answers every request with the same 602-byte PDF, the one in testdata.
func TestIntegrationEmulatorAnswers(t *testing.T) {
	endpoint := os.Getenv("PDF_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://pdf.local.altinn.cloud:8000/pdf"
	}
	c, err := pdf.New(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	r := pdf.NewRequest("http://local.altinn.cloud:8000/ttd/go-form-app/instance/530001/00000000-0000-4000-8000-000000000000/Task_Pdf?pdf=1&lang=nb",
		[]pdf.Cookie{pdf.RuntimeCookie("not-a-token")})
	got, err := c.Generate(context.Background(), r)
	if err != nil {
		t.Fatalf("generate: %v (is the localtest stack running?)", err)
	}
	want, err := os.ReadFile("testdata/m3-capture/localtest-minimal.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 602 || !bytes.HasPrefix(got, []byte("%PDF")) || !bytes.Equal(got, want) {
		t.Errorf("got %d bytes, starting %q", len(got), got[:min(len(got), 8)])
	}
}
