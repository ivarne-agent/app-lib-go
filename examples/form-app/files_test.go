package main

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"os"
	"testing"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/validation"
)

func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestKunA4(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		content     []byte
		refused     bool
	}{
		{"A4 png", "image/png", pngOf(t, 595, 842), false},
		{"landscape A4 png", "image/png", pngOf(t, 842, 595), true},
		{"small png", "image/png", pngOf(t, 10, 10), true},
		{"not a png though called one", "image/png", []byte("%PDF-1.4"), true},
		{"pdf is not checked", "application/pdf", []byte("%PDF-1.4"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			issues, err := kunA4(context.Background(), &app.FileCheck{File: app.File{
				DataType: "vedlegg", Filename: "a.png", ContentType: tc.contentType, Content: tc.content,
			}})
			if err != nil {
				t.Fatal(err)
			}
			if got := len(issues) > 0; got != tc.refused {
				t.Fatalf("issues %v, refused want %v", issues, tc.refused)
			}
			if tc.refused && (issues[0].CustomTextKey != "vedlegg.ikke-a4" || issues[0].Severity != validation.SeverityError) {
				t.Errorf("issue %+v", issues[0])
			}
		})
	}
}

// TestFormAppRegistrationsMatchMetadata builds the app on the real App folder: startup refuses a validator id the
// data type lists and nobody registered (and the other way round is caught by the registry).
func TestFormAppRegistrationsMatchMetadata(t *testing.T) {
	a, err := app.New(app.WithFiles(os.DirFS("App"), "."))
	if err != nil {
		t.Fatal(err)
	}
	registerFiles(a)
	if err := a.CheckRegistrations(); err != nil {
		t.Fatal(err)
	}
	// Without the registration the metadata's enabledFileValidators names an unknown id.
	b, err := app.New(app.WithFiles(os.DirFS("App"), "."))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.CheckRegistrations(); err == nil {
		t.Fatal("startup accepted vedlegg with kun-a4 unregistered")
	}
}
