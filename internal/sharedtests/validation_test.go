package sharedtests

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/internal/validate"
	"altinn.studio/app-lib-go/validation"
)

// validationDir is the shared expression validation tests, relative to this package.
var validationDir = filepath.Join("..", "..", "testdata", "expression-tests", "validation")

// dotnetValidationDir is the backend-only expression validation tests of .NET, copied unchanged.
var dotnetValidationDir = filepath.Join("testdata", "dotnet-validation-backend")

// skipValidationFiles skips files by folder and name, such as "validation/x.json". Every entry needs a real reason: what differs and why it
// is accepted. Files with disabledBackend are skipped without an entry, as .NET does.
var skipValidationFiles = map[string]string{}

// validationFile is a file in validation/. componentId and componentIdFrontend of the expectations are for the
// frontend; the .NET runner compares message, severity and field only.
type validationFile struct {
	Name             string          `json:"name"`
	Expects          []expectedIssue `json:"expects"`
	ValidationConfig json.RawMessage `json:"validationConfig"`
	FormData         json.RawMessage `json:"formData"`
	Layouts          json.RawMessage `json:"layouts"`
	TextResources    json.RawMessage `json:"textResources"`
}

type expectedIssue struct {
	Message  string `json:"message"`
	Severity string `json:"severity"`
	Field    string `json:"field"`
}

// TestSharedValidation runs validation/*.json as RunExpressionValidationTestsForShared does in .NET: the layouts
// are the layout set "layout" of the data type "default", formData is the one data element, and the issues of
// the Expression validator must equal "expects" (message as text key, severity and field) in any order.
func TestSharedValidation(t *testing.T) {
	runValidationFolder(t, validationDir, "validation")
}

// TestDotnetValidationBackend runs the backend-only files as RunExpressionValidationTestsForBackend does.
func TestDotnetValidationBackend(t *testing.T) {
	runValidationFolder(t, dotnetValidationDir, "dotnet-backend")
}

func runValidationFolder(t *testing.T, dir, folder string) {
	st := newStats()
	defer st.log(t, folder)

	for _, name := range jsonFiles(t, dir) {
		path := filepath.Join(dir, name)
		disabled, err := isDisabledForBackend(path)
		if err != nil {
			t.Error(err)
			continue
		}
		switch {
		case disabled:
			st.skippedFile(folder, "disabled", 1)
			continue
		case skipValidationFiles[folder+"/"+name] != "":
			st.skippedFile(folder, "map", 1)
			continue
		}
		st.file(folder)
		t.Run(name, func(t *testing.T) {
			defer st.caseDone(folder, t)
			runValidationFile(t, path)
		})
	}
}

func runValidationFile(t *testing.T, path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f validationFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("load: %v", err)
	}

	sc := scenario{
		Layouts:       f.Layouts,
		DataModel:     f.FormData,
		TextResources: f.TextResources,
		Instance:      json.RawMessage(`{"id": "1337/fa0678ad-960d-4307-aba2-ba29c9804c9d", "appId": "org/app"}`),
	}
	b, err := sc.build(contextNone)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	elementID, ok := b.state.DefaultDataElementID()
	if !ok {
		t.Fatal("no data element")
	}
	cfg, err := safely(func() (*validate.ExpressionConfig, error) { return validate.ParseExpressionConfig(f.ValidationConfig) })
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	for _, s := range cfg.Skipped() {
		t.Logf("skipped: %s", s)
	}
	issues, err := safely(func() ([]validation.Issue, error) { return cfg.Validate(b.state, elementID) })
	if err != nil {
		t.Fatalf("validate: %v", err)
	}

	got := make([]string, 0, len(issues))
	for _, i := range issues {
		got = append(got, issueKey(i.CustomTextKey, frontendSeverity(i.Severity), i.Field))
	}
	want := make([]string, 0, len(f.Expects))
	for _, e := range f.Expects {
		want = append(want, issueKey(e.Message, e.Severity, e.Field))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("issues\n got %s\nwant %s", strings.Join(got, "\n     "), strings.Join(want, "\n     "))
	}
}

func issueKey(message, severity, field string) string {
	return fmt.Sprintf("%s | %s | %q", field, severity, message)
}

// frontendSeverity is the name FrontendSeverityConverter writes.
func frontendSeverity(s validation.Severity) string {
	switch s {
	case validation.SeverityError:
		return "error"
	case validation.SeverityWarning:
		return "warning"
	case validation.SeverityInformational:
		return "info"
	case validation.SeveritySuccess:
		return "success"
	}
	return s.String()
}
