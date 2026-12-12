package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/validation"
)

func TestCheckFileRunsAnalysersThenValidators(t *testing.T) {
	var a App
	var order []string
	a.FileAnalyzer("mime", func(_ context.Context, f *File) (FileAnalysis, error) {
		order = append(order, "mime")
		return FileAnalysis{MimeType: "application/pdf", Extensions: []string{"pdf"}, AnalyzerID: "ignored"}, nil
	})
	a.FileAnalyzer("size", func(_ context.Context, f *File) (FileAnalysis, error) {
		order = append(order, "size")
		return FileAnalysis{Metadata: map[string]string{"bytes": "3"}}, nil
	})
	var seen *FileCheck
	a.FileValidator("kun-pdf", func(_ context.Context, c *FileCheck) ([]validation.Issue, error) {
		order = append(order, "kun-pdf")
		seen = c
		if m, _ := c.Analysis("mime"); m.MimeType != "application/pdf" {
			return []validation.Issue{validation.Error("", "kun.pdf")}, nil
		}
		return []validation.Issue{validation.Warning("", "bare.en.advarsel")}, nil // dropped: no error
	})
	a.FileValidator("aldri", func(context.Context, *FileCheck) ([]validation.Issue, error) {
		order = append(order, "aldri")
		return []validation.Issue{validation.Error("", "nei"), validation.Warning("", "og.dette")}, nil
	})

	f := api.UploadedFile{DataType: "vedlegg", Filename: "a.pdf", ContentType: "application/pdf", Content: []byte("pdf"), Language: "nb",
		Analysers: []string{"mime", "size"}, Validators: []string{"kun-pdf", "aldri"}}
	issues, err := a.hooks.CheckFile(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(order, []string{"mime", "size", "kun-pdf", "aldri"}) {
		t.Errorf("order %v", order)
	}
	if seen == nil || string(seen.Content) != "pdf" || seen.Filename != "a.pdf" || len(seen.Analyses) != 2 ||
		seen.Analyses[0].AnalyzerID != "mime" || seen.Analyses[0].Filename != "a.pdf" || seen.Analyses[1].AnalyzerID != "size" {
		t.Errorf("validator saw %+v", seen)
	}
	// Only the refusing validator's issues, all of them, with its id as source.
	if len(issues) != 2 || issues[0].Code != "nei" || issues[1].Code != "og.dette" || issues[0].Source != "aldri" || issues[1].Source != "aldri" {
		t.Errorf("issues %+v", issues)
	}

	f.Validators = []string{"kun-pdf"}
	if issues, err := a.hooks.CheckFile(context.Background(), f); err != nil || issues != nil {
		t.Errorf("accepted upload: %v %v", issues, err)
	}
}

func TestCheckFileErrors(t *testing.T) {
	var a App
	a.FileAnalyzer("boom", func(context.Context, *File) (FileAnalysis, error) { return FileAnalysis{}, errors.New("boom") })
	_, err := a.hooks.CheckFile(context.Background(), api.UploadedFile{Analysers: []string{"boom"}})
	var he *HookError
	if !errors.As(err, &he) || he.Kind != `FileAnalyzer("boom")` {
		t.Errorf("err = %v", err)
	}
	if _, err := a.hooks.CheckFile(context.Background(), api.UploadedFile{Validators: []string{"missing"}}); err == nil {
		t.Error("an unregistered validator was not an error")
	}
}

func TestStartupCheckFileHooks(t *testing.T) {
	const types = `[{"id":"vedlegg","enabledFileAnalysers":["mime"],"enabledFileValidators":["kun-pdf"]}]`
	files := loadApp(t, types, bpmnWithTasks("Task_1"), nil)
	var a App
	err := a.registry().check(files)
	if err == nil || !strings.Contains(err.Error(), `file analyser "mime"`) || !strings.Contains(err.Error(), `file validator "kun-pdf"`) {
		t.Errorf("err = %v", err)
	}
	a.FileAnalyzer("mime", func(context.Context, *File) (FileAnalysis, error) { return FileAnalysis{}, nil })
	a.FileValidator("kun-pdf", func(context.Context, *FileCheck) ([]validation.Issue, error) { return nil, nil })
	if err := a.registry().check(files); err != nil {
		t.Error(err)
	}
	a.FileValidator("kun-pdf", func(context.Context, *FileCheck) ([]validation.Issue, error) { return nil, nil })
	a.FileValidator("", func(context.Context, *FileCheck) ([]validation.Issue, error) { return nil, nil })
	a.FileAnalyzer("x", nil)
	err = a.registry().check(files)
	if err == nil || !strings.Contains(err.Error(), "already registered") || !strings.Contains(err.Error(), "id is empty") || !strings.Contains(err.Error(), "fn is nil") {
		t.Errorf("err = %v", err)
	}
}

// TestOnChangeOfDataBinaryType: a task validator can name an attachment type without paths, and then runs for an
// upload, delete or tag change of that type, and not for one of another type.
func TestOnChangeOfDataBinaryType(t *testing.T) {
	const types = `[{"id":"skjema","appLogic":{"classRef":"X"}},{"id":"vedlegg"},{"id":"annet"}]`
	files := loadApp(t, types, bpmnWithTasks("Task_1"), nil)
	var a App
	runs := 0
	a.Task("Task_1").Validate(func(_ context.Context, d DataAccessor) ([]validation.Issue, error) {
		runs++
		return nil, nil
	}, OnChangeOfData("vedlegg"))
	if err := a.registry().check(files); err != nil {
		t.Fatal(err)
	}
	a.Task("Task_1").Validate(func(context.Context, DataAccessor) ([]validation.Issue, error) { return nil, nil }, OnChangeOfData("vedlegg", "x"))
	if err := a.registry().check(files); err == nil || !strings.Contains(err.Error(), "no appLogic") {
		t.Errorf("paths on a binary type: %v", err)
	}

	var b App
	b.Task("Task_1").Validate(func(_ context.Context, d DataAccessor) ([]validation.Issue, error) {
		runs++
		return nil, nil
	}, OnChangeOfData("vedlegg"))
	f := newFixture(t)
	vedlegg := f.work.Instance.Data[2]
	for _, tc := range []struct {
		kind     api.ElementKind
		dataType string
		want     int
	}{{api.ElementCreated, "vedlegg", 1}, {api.ElementDeleted, "vedlegg", 1}, {api.ElementTagsChanged, "vedlegg", 1}, {api.ElementCreated, "annet", 0}} {
		runs = 0
		w := f.work
		w.Changed = nil
		el := vedlegg
		el.DataType = tc.dataType
		w.Elements = []api.ElementChange{{DataElement: el, DataType: tc.dataType, Kind: tc.kind}}
		if _, err := b.hooks.Validate(context.Background(), w, nil); err != nil {
			t.Fatal(err)
		}
		if runs != tc.want {
			t.Errorf("%v of %s: %d runs, want %d", tc.kind, tc.dataType, runs, tc.want)
		}
	}
}

// TestElementChangesAreIncremental: an upload is not a full validation, so a data type validator of form data that
// did not change does not run; the task hooks see the binary change; a deleted element is gone for them but in
// Previous.
func TestElementChangesAreIncremental(t *testing.T) {
	var a App
	dataRuns := 0
	a.Validate("skjema", func(context.Context, *DataValidation) ([]validation.Issue, error) { dataRuns++; return nil, nil })
	var got Changes
	var listed []string
	var prevBin []byte
	a.Task("Task_1").OnDataWrite(func(ctx context.Context, d DataMutator, c Changes) error {
		got = c
		for _, el := range d.DataElements() {
			listed = append(listed, el.ID)
		}
		var err error
		prevBin, err = d.Previous().Binary(ctx, "e-vedlegg")
		return err
	})
	f := newFixture(t)
	w := f.work
	w.Changed = nil
	w.Elements = []api.ElementChange{{DataElement: w.Instance.Data[2], DataType: "vedlegg", Kind: api.ElementDeleted}}
	if _, err := a.hooks.Validate(context.Background(), w, nil); err != nil {
		t.Fatal(err)
	}
	if dataRuns != 0 {
		t.Errorf("data validator ran %d times for an element change", dataRuns)
	}
	out, err := a.hooks.DataWritten(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Removed) != 0 {
		t.Errorf("the handler's own deletion came back as outcome: %v", out.Removed)
	}
	if es := got.Elements(); len(es) != 1 || !es[0].Binary || !es[0].Deleted || es[0].Created || !got.Any() || !got.Touched("vedlegg", "") || !got.Touched("vedlegg", "a.b") || got.Touched("skjema", "") {
		t.Errorf("changes %+v", es)
	}
	if slices.Contains(listed, "e-vedlegg") || string(prevBin) != "pdf" {
		t.Errorf("listed %v, previous binary %q", listed, prevBin)
	}
}
