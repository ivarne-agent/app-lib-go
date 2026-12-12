package expr

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// The shared tests that need no layout, data model or instance run here against a fake Source; the layout
// package runs all of them with the real one.

const sharedFunctionsDir = "../../testdata/expression-tests/evaluation/functions"

// sharedKeys are the keys a shared test file may have to run here.
var sharedKeys = []string{
	"name", "expression", "expects", "expectsFailure", "expectsFailureBackend", "testCases",
	"positionalArguments", "profileSettings", "comment", "disabledFrontend",
}

// sharedSkips are shared tests (file, or file#case name) that fail here, with the reason.
var sharedSkips = map[string]string{}

type sharedCase struct {
	Name                  string          `json:"name"`
	Expression            json.RawMessage `json:"expression"`
	Expects               json.RawMessage `json:"expects"`
	ExpectsFailure        *string         `json:"expectsFailure"`
	ExpectsFailureBackend *string         `json:"expectsFailureBackend"`
}

type sharedFile struct {
	sharedCase
	TestCases           []sharedCase      `json:"testCases"`
	PositionalArguments []json.RawMessage `json:"positionalArguments"`
	ProfileSettings     *struct {
		Language string `json:"language"`
	} `json:"profileSettings"`
}

func TestSharedPureFunctions(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(sharedFunctionsDir, "*", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no shared tests in %s: %v", sharedFunctionsDir, err)
	}
	ran, skipped := 0, 0
	for _, path := range files {
		rel, _ := filepath.Rel(sharedFunctionsDir, path)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var keys map[string]json.RawMessage
		if err := json.Unmarshal(data, &keys); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		pure := true
		for k := range keys {
			if !slices.Contains(sharedKeys, k) {
				pure = false
			}
		}
		if !pure {
			continue
		}
		var file sharedFile
		if err := json.Unmarshal(data, &file); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		src := &fakeSource{language: "nb"}
		if file.ProfileSettings != nil && file.ProfileSettings.Language != "" {
			src.language = file.ProfileSettings.Language
		}
		var positional []Value
		for _, raw := range file.PositionalArguments {
			v, err := FromJSON(raw)
			if err != nil {
				t.Fatalf("%s: positional argument: %v", rel, err)
			}
			positional = append(positional, v)
		}
		cases := file.TestCases
		if file.Expression != nil {
			cases = append([]sharedCase{file.sharedCase}, cases...)
		}
		for _, c := range cases {
			id := rel
			if c.Name != file.Name || len(file.TestCases) > 0 {
				id = rel + "#" + c.Name
			}
			t.Run(id, func(t *testing.T) {
				if reason, ok := sharedSkips[id]; ok {
					skipped++
					t.Skip(reason)
				}
				if reason, ok := sharedSkips[rel]; ok {
					skipped++
					t.Skip(reason)
				}
				ran++
				runSharedCase(t, c, src, positional)
			})
		}
	}
	t.Logf("shared function tests: %d run, %d skipped", ran, skipped)
}

func runSharedCase(t *testing.T, c sharedCase, src Source, positional []Value) {
	t.Helper()
	failure := c.ExpectsFailure
	if c.ExpectsFailureBackend != nil {
		failure = c.ExpectsFailureBackend
	}
	e, err := Parse(c.Expression)
	if err != nil {
		if failure == nil || err.Error() != *failure {
			t.Fatalf("parse %s: %v, want failure %v", c.Expression, err, deref(failure))
		}
		return
	}
	got, err := Evaluate(e, src, positional)
	if failure != nil {
		if err == nil {
			t.Fatalf("%s = %s, want failure %q", c.Expression, got, *failure)
		}
		if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(*failure)) {
			t.Fatalf("%s: error %q, want it to contain %q", c.Expression, err, *failure)
		}
		return
	}
	if err != nil {
		t.Fatalf("%s: %v, want %s", c.Expression, err, c.Expects)
	}
	if !sharedEqual(got, c.Expects) {
		t.Fatalf("%s = %s (%s), want %s", c.Expression, got, got.KindName(), c.Expects)
	}
}

func deref(s *string) string {
	if s == nil {
		return "<none>"
	}
	return *s
}

// sharedEqual compares a result with an expectation: numbers as float64, strings, booleans and null by kind and
// value, objects and arrays by their JSON value.
func sharedEqual(got Value, expects json.RawMessage) bool {
	if expects == nil {
		return got.Kind() == KindUndefined
	}
	want, err := FromJSON(expects)
	if err != nil {
		return false
	}
	if got.Kind() != want.Kind() {
		return false
	}
	switch want.Kind() {
	case KindObject, KindArray:
		var a, b any
		if json.Unmarshal([]byte(got.JSON()), &a) != nil || json.Unmarshal(expects, &b) != nil {
			return false
		}
		return reflect.DeepEqual(a, b)
	case KindNumber:
		g, _ := got.AsNumber()
		w, _ := want.AsNumber()
		return g == w
	}
	return got == want
}

var errNoData = errors.New("fake source: no data")

// fakeSource is a Source without data, layouts or instance.
type fakeSource struct {
	language   string
	data       map[string]Value
	components map[string]Value
	settings   map[string]string
	texts      map[string]string
	action     *string
	zone       *time.Location
	counts     map[string]int
	instance   map[string]string
}

func (s *fakeSource) DataModel(field, dataType string) (Value, error) {
	if s.data == nil {
		return Undefined, errNoData
	}
	v, ok := s.data[dataType+":"+field]
	if !ok {
		return Null, nil
	}
	return v, nil
}

func (s *fakeSource) Component(id string) (Value, error) {
	v, ok := s.components[id]
	if !ok {
		return Undefined, errors.New("Unable to find component with identifier " + id)
	}
	return v, nil
}

func (s *fakeSource) CountDataElements(dataType string) int { return s.counts[dataType] }

func (s *fakeSource) InstanceContext(key string) (string, error) {
	v, ok := s.instance[key]
	if !ok {
		return "", errors.New("Unknown Instance context property " + key)
	}
	return v, nil
}

func (s *fakeSource) FrontendSetting(key string) (string, bool) {
	v, ok := s.settings[key]
	return v, ok
}

func (s *fakeSource) Text(key string) (string, error) {
	if v, ok := s.texts[key]; ok {
		return v, nil
	}
	return key, nil
}

func (s *fakeSource) Language() string {
	if s.language == "" {
		return "nb"
	}
	return s.language
}

func (s *fakeSource) GatewayAction() (string, bool) {
	if s.action == nil {
		return "", false
	}
	return *s.action, true
}

func (s *fakeSource) TimeZone() *time.Location { return s.zone }
