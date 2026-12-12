package sharedtests

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/internal/expr"
)

// Function folders the backend does not implement yet, as in .NET TestFunctions.
var notYetImplementedFolders = []string{"authContext", "externalApi", "value"}

// Function folders that stay frontend-only: they depend on frontend state or navigation, or are experimental.
var frontendOnlyFolders = []string{
	"_experimentalSelectAndMap",
	"displayValue",
	"linkToComponent",
	"linkToPage",
	"optionLabel",
}

// runFolders are the function folders that are run. A folder in the test data that is in neither this list nor
// the skip lists, and has a file that is not disabled for the backend, fails TestSharedFunctionFolders until
// someone decides what to do with it. Folders where every file is disabled need no entry.
var runFolders = []string{
	"and", "argv", "average", "commaContains", "compare-equals", "compare-error", "compare-greaterThan",
	"compare-isAfter", "compare-isAfterEq", "compare-isBefore", "compare-isBeforeEq", "compare-isSameDay",
	"component", "concat", "contains", "count", "countDataElements", "dataModel", "dataModelMultiple", "divide",
	"endsWith", "equals", "formatDate", "frontendSettings", "greaterThan", "greaterThanEq", "if",
	"instanceContext", "jmespath", "language", "lessThan", "lessThanEq", "list", "lowerCase", "lowerCaseFirst",
	"minus", "multiply", "not", "notContains", "notEquals", "object", "or", "plus", "round", "startsWith",
	"stringIndexOf", "stringLength", "stringReplace", "stringSlice", "sum", "text", "unknown", "upperCase",
	"upperCaseFirst",
}

// skipFiles skips single files (path relative to evaluation/, such as "functions/if/x.json") or single cases
// ("functions/if/x.json#case name"). Every entry needs a real reason: what differs and why it is accepted.
var skipFiles = map[string]string{}

func skippedFolders() []string {
	return slices.Concat(notYetImplementedFolders, frontendOnlyFolders)
}

// testItem is one expression with its expectation.
type testItem struct {
	Name           string          `json:"name"`
	Expression     json.RawMessage `json:"expression"`
	Expects        json.RawMessage `json:"expects"`
	ExpectsFailure *string         `json:"expectsFailure"`
}

// functionsFile is a file in functions/.
type functionsFile struct {
	scenario
	testItem
	ExpectsFailureBackend *string    `json:"expectsFailureBackend"`
	TestCases             []testItem `json:"testCases"`
	DisabledBackend       bool       `json:"disabledBackend"`
}

func (f *functionsFile) caseCount() int {
	n := len(f.TestCases)
	if isPresent(f.Expression) {
		n++
	}
	return n
}

func loadFunctionsFile(path string) (*functionsFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f functionsFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

func isDisabledForBackend(path string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	var f struct {
		DisabledBackend bool `json:"disabledBackend"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	return f.DisabledBackend, nil
}

// jsonFiles lists the *.json files of a folder in name order.
func jsonFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			files = append(files, e.Name())
		}
	}
	return files
}

func subDirs(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	return dirs
}

// TestSharedFunctionFolders makes a new function folder in the test data fail until it is run or skipped on
// purpose, as Ensure_tests_For_All_Folders does in .NET.
func TestSharedFunctionFolders(t *testing.T) {
	root := filepath.Join(evaluationDir, "functions")
	onDisk := subDirs(t, root)

	known := map[string]bool{}
	for _, f := range runFolders {
		if known[f] {
			t.Errorf("folder %q is listed twice in runFolders", f)
		}
		known[f] = true
	}
	for _, f := range skippedFolders() {
		if known[f] {
			t.Errorf("folder %q is both run and skipped", f)
		}
		known[f] = true
		if !slices.Contains(onDisk, f) {
			t.Errorf("skip list names folder %q, which does not exist in %s", f, root)
		}
	}
	for _, f := range runFolders {
		if !slices.Contains(onDisk, f) {
			t.Errorf("runFolders names folder %q, which does not exist in %s", f, root)
		}
	}

	for _, dir := range onDisk {
		if known[dir] {
			continue
		}
		for _, name := range jsonFiles(t, filepath.Join(root, dir)) {
			disabled, err := isDisabledForBackend(filepath.Join(root, dir, name))
			if err != nil {
				t.Error(err)
			}
			if !disabled {
				t.Errorf("function folder %q has tests for the backend but is neither run nor skipped: add it to runFolders or the skip lists", dir)
				break
			}
		}
	}
}

func TestSharedFunctions(t *testing.T) {
	st := newStats()
	defer st.log(t, "functions")

	root := filepath.Join(evaluationDir, "functions")
	skipped := skippedFolders()
	for _, dir := range subDirs(t, root) {
		folder := filepath.Join("functions", dir)
		for _, name := range jsonFiles(t, filepath.Join(root, dir)) {
			rel := filepath.ToSlash(filepath.Join(folder, name))
			path := filepath.Join(root, dir, name)

			disabled, err := isDisabledForBackend(path)
			if err != nil {
				t.Errorf("%v", err)
				continue
			}
			var reason string
			switch {
			case disabled:
				reason = "disabled"
			case slices.Contains(skipped, dir):
				reason = "folder"
			case skipFiles[rel] != "":
				reason = "map"
			}
			if reason != "" {
				cases := 1
				if f, err := loadFunctionsFile(path); err == nil {
					cases = f.caseCount()
				}
				st.skippedFile(dir, reason, cases)
				continue
			}

			st.file(dir)
			t.Run(rel, func(t *testing.T) { runFunctionsFile(t, st, dir, rel, path) })
		}
	}
}

func runFunctionsFile(t *testing.T, st *stats, dir, rel, path string) {
	f, err := loadFunctionsFile(path)
	if err != nil {
		t.Fatalf("load %s: %v", rel, err)
	}

	// expectsFailureBackend replaces expectsFailure.
	failure := f.ExpectsFailure
	if f.ExpectsFailureBackend != nil {
		failure = f.ExpectsFailureBackend
	}

	var items []testItem
	if isPresent(f.Expression) {
		items = append(items, testItem{Name: "expression", Expression: f.Expression, Expects: f.Expects, ExpectsFailure: failure})
	}
	items = append(items, f.TestCases...)

	b, setupErr := f.scenario.build(contextFirstPage)
	for i, item := range items {
		name := item.Name
		if name == "" {
			name = fmt.Sprintf("case %d", i)
		}
		t.Run(name, func(t *testing.T) {
			defer st.caseDone(dir, t)
			if reason := skipFiles[rel+"#"+name]; reason != "" {
				t.Skip(reason)
			}
			runItem(t, b, setupErr, item)
		})
	}
}

// runItem parses and evaluates one expression and checks the outcome. A setup error is the evaluation error.
func runItem(t *testing.T, b *built, setupErr error, item testItem) {
	t.Helper()
	e, err := safely(func() (expr.Expr, error) { return expr.Parse(item.Expression) })
	if err != nil {
		_, isPanic := err.(panicError)
		switch {
		case isPanic:
			t.Errorf("parse: %v", err)
		case item.ExpectsFailure == nil:
			t.Errorf("expression does not parse: %v", err)
		case err.Error() != *item.ExpectsFailure:
			t.Errorf("parse error %q, want exactly %q", err.Error(), *item.ExpectsFailure)
		}
		return
	}

	var got expr.Value
	evalErr := setupErr
	if evalErr == nil {
		got, evalErr = safely(func() (expr.Value, error) { return b.state.Evaluate(e, b.context, b.positional) })
	}

	if item.ExpectsFailure != nil {
		checkFailure(t, *item.ExpectsFailure, evalErr, got, containsMatch)
		return
	}
	if evalErr != nil {
		t.Errorf("unexpected error: %v", evalErr)
		return
	}
	if err := checkExpected(item.Expects, got); err != nil {
		t.Error(err)
	}
}

// checkFailure checks that err is an error whose message matches the pattern.
func checkFailure(t *testing.T, pattern string, err error, got expr.Value, match func(pattern, message string) bool) {
	t.Helper()
	switch _, isPanic := err.(panicError); {
	case err == nil:
		t.Errorf("expected an error matching %q, got %v %s", pattern, got.Kind(), got.JSON())
	case isPanic:
		t.Errorf("expected an error matching %q, got %v", pattern, err)
	case !match(pattern, err.Error()):
		t.Errorf("error %q does not match %q", firstLine(err.Error()), pattern)
	}
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
