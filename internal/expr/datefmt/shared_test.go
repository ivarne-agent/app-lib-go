package datefmt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type sharedCase struct {
	Name            string            `json:"name"`
	Expression      []json.RawMessage `json:"expression"`
	Expects         json.RawMessage   `json:"expects"`
	ExpectsFailure  *string           `json:"expectsFailure"`
	ProfileSettings *struct {
		Language string `json:"language"`
	} `json:"profileSettings"`
	TestCases []sharedCase `json:"testCases"`
}

// TestSharedFormatDate runs every shared formatDate test with literal arguments through Parse and Format, the
// way the evaluator does with the test time zone UTC and the default language nb.
func TestSharedFormatDate(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "testdata", "expression-tests", "evaluation", "functions", "formatDate")
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("no shared tests in %s", dir)
	}
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var c sharedCase
			if err := json.Unmarshal(data, &c); err != nil {
				t.Fatal(err)
			}
			language := "nb"
			if c.ProfileSettings != nil && c.ProfileSettings.Language != "" {
				language = c.ProfileSettings.Language
			}
			runShared(t, c, language)
			for _, sub := range c.TestCases {
				runShared(t, sub, language)
			}
		})
	}
}

func runShared(t *testing.T, c sharedCase, language string) {
	t.Helper()
	var fn string
	if len(c.Expression) < 2 || len(c.Expression) > 3 || json.Unmarshal(c.Expression[0], &fn) != nil || fn != "formatDate" {
		t.Fatalf("not a simple formatDate expression: %v", c.Expression)
	}
	var date *string
	if err := json.Unmarshal(c.Expression[1], &date); err != nil {
		if c.ExpectsFailure == nil {
			t.Fatalf("non-string date %s without expectsFailure", c.Expression[1])
		}
		t.Skipf("non-string date %s is rejected by the evaluator before Parse", c.Expression[1])
	}
	if date == nil {
		if string(c.Expects) != "null" && c.Expects != nil {
			t.Fatalf("null date expects %s", c.Expects)
		}
		t.Skip("a null date gives null in the evaluator before Parse")
	}
	var pattern string
	if len(c.Expression) == 3 {
		if err := json.Unmarshal(c.Expression[2], &pattern); err != nil {
			t.Fatalf("pattern is not a string: %s", c.Expression[2])
		}
	}

	parsed, hasZone, err := Parse(*date)
	if c.ExpectsFailure != nil {
		if err == nil {
			t.Fatalf("Parse(%q) = %v, want error containing %q", *date, parsed, *c.ExpectsFailure)
		}
		if !strings.Contains(err.Error(), *c.ExpectsFailure) {
			t.Fatalf("Parse(%q) error %q, want it to contain %q", *date, err, *c.ExpectsFailure)
		}
		return
	}
	if err != nil {
		t.Fatalf("Parse(%q): %v", *date, err)
	}
	if hasZone {
		parsed = parsed.UTC()
	}
	var want string
	if err := json.Unmarshal(c.Expects, &want); err != nil {
		t.Fatalf("expects is not a string: %s", c.Expects)
	}
	if got := Format(parsed, pattern, language); got != want {
		t.Errorf("Format(%q, %q, %q) = %q, want %q", *date, pattern, language, got, want)
	}
}
