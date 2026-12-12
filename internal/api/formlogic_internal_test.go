package api

import (
	"log/slog"
	"os"
	"testing"

	"altinn.studio/app-lib-go/internal/appfiles"
)

// A text lookup reads the texts parsed at startup: it neither allocates nor parses the file again.
func TestTextResourcesParsedOnce(t *testing.T) {
	files, err := appfiles.Load(os.DirFS("testdata/form-app"), "App")
	if err != nil {
		t.Fatal(err)
	}
	logic, err := newFormLogic(files, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	d := &evalData{s: &Server{files: files, logic: logic}}
	texts, err := d.TextResources("nb")
	if err != nil || len(texts) == 0 {
		t.Fatalf("texts %v, %v", texts, err)
	}
	if allocs := testing.AllocsPerRun(10, func() { _, _ = d.TextResources("nb") }); allocs != 0 {
		t.Errorf("%v allocations per lookup", allocs)
	}
	if texts, err := d.TextResources("xx"); texts != nil || err != nil {
		t.Errorf("unknown language: %v, %v", texts, err)
	}
}
