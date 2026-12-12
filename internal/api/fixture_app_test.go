package api_test

import (
	"bytes"
	"io/fs"
	"os"
	"testing"
)

// testdata/form-app/App is the app the .NET answers in testdata/form-app/captured were taken with, kept frozen so
// the tests can compare with those captures. It started as a copy of examples/form-app/App, which has grown since
// (more fields, a calculated summary). A file may differ from the example only when it is listed here with the reason;
// any other difference is drift that nobody decided on.
func TestFixtureAppFollowsTheExampleApp(t *testing.T) {
	const reason = "the example has grown the summary fields (fulltNavn, initialer, eier, antallTotalt) that the .NET capture does not have"
	const processReason = "the example has the M3 reference process (Task_2, Task_Pdf, ref-data-as-pdf, confirm and reject in the policy)"
	allowed := map[string]string{
		"config/texts/resource.nb.json": reason,
		"config/texts/resource.en.json": reason,
		"models/skjema.schema.json":     reason,
		"ui/Task_1/layouts/Side1.json":  reason,
		// The example got the process of docs/m3-reference (WP6): the fixture keeps the single data task of the M1/M2 captures.
		"config/process/process.bpmn":     processReason,
		"config/authorization/policy.xml": processReason,
		"config/applicationmetadata.json": processReason,
	}
	fixture, example := os.DirFS("testdata/form-app/App"), os.DirFS("../../examples/form-app/App")
	seen := map[string]bool{}
	err := fs.WalkDir(fixture, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		a, err := fs.ReadFile(fixture, path)
		if err != nil {
			return err
		}
		b, err := fs.ReadFile(example, path)
		if err != nil {
			t.Errorf("%s is in the fixture app and not in the example app: %v", path, err)
			return nil
		}
		differs := !bytes.Equal(a, b)
		_, ok := allowed[path]
		switch {
		case differs && !ok:
			t.Errorf("%s differs from the example app and is not listed as allowed to", path)
		case !differs && ok:
			t.Errorf("%s no longer differs from the example app: remove it from the allowed list", path)
		}
		seen[path] = true
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for path := range allowed {
		if !seen[path] {
			t.Errorf("%s is listed as allowed to differ and is not in the fixture app", path)
		}
	}
}
