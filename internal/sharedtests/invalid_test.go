package sharedtests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"altinn.studio/app-lib-go/internal/expr"
)

// invalidFile is a file in invalid/.
type invalidFile struct {
	scenario
	Name           string          `json:"name"`
	Expression     json.RawMessage `json:"expression"`
	ExpectsFailure *string         `json:"expectsFailure"`
}

// TestSharedInvalid runs invalid/*.json, as TestInvalid does in .NET: setting up, parsing and evaluating the
// expression must fail with a message that starts with expectsFailure (which may hold wildcards).
func TestSharedInvalid(t *testing.T) {
	st := newStats()
	defer st.log(t, "invalid")

	dir := filepath.Join(evaluationDir, "invalid")
	for _, name := range jsonFiles(t, dir) {
		rel := "invalid/" + name
		path := filepath.Join(dir, name)
		disabled, err := isDisabledForBackend(path)
		if err != nil {
			t.Error(err)
			continue
		}
		if disabled {
			st.skippedFile("invalid", "disabled", 1)
			continue
		}
		if skipFiles[rel] != "" {
			st.skippedFile("invalid", "map", 1)
			continue
		}
		st.file("invalid")
		t.Run(rel, func(t *testing.T) {
			defer st.caseDone("invalid", t)
			runInvalidFile(t, path)
		})
	}
}

func runInvalidFile(t *testing.T, path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f invalidFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("load: %v", err)
	}
	if f.ExpectsFailure == nil {
		t.Fatal("file has no expectsFailure")
	}

	// No text resources or gateway action in these tests.
	f.TextResources, f.GatewayAction, f.Positional = nil, "", nil
	var got expr.Value
	err = func() error {
		b, err := f.scenario.build(contextNoComponent)
		if err != nil {
			return err
		}
		e, err := safely(func() (expr.Expr, error) { return expr.Parse(f.Expression) })
		if err != nil {
			return err
		}
		got, err = safely(func() (expr.Value, error) { return b.state.Evaluate(e, b.context, nil) })
		return err
	}()
	checkFailure(t, *f.ExpectsFailure, err, got, prefixMatch)
}
