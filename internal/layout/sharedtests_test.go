package layout

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const sharedTests = "../../testdata/expression-tests/evaluation"

// contextSpec is a context as the shared tests write it. The synthetic row contexts of repeating groups are left
// out: their children appear directly under the group, as in .NET ComponentContextForTestSpec.FromContext.
type contextSpec struct {
	Component     string        `json:"component"`
	CurrentLayout string        `json:"currentLayout"`
	RowIndices    []int         `json:"rowIndices,omitempty"`
	Children      []contextSpec `json:"children,omitempty"`
}

func specOf(c *Context) contextSpec {
	spec := contextSpec{Component: c.Component().ID(), CurrentLayout: c.Component().PageID(), RowIndices: c.RowIndices()}
	for _, child := range c.Children() {
		if child.Component().IsRow() {
			for _, grandchild := range child.Children() {
				spec.Children = append(spec.Children, specOf(grandchild))
			}
			continue
		}
		spec.Children = append(spec.Children, specOf(child))
	}
	return spec
}

func TestSharedContextLists(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(sharedTests, "context-lists", "*", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 19 {
		t.Errorf("found %d context-list files, expected 19", len(files))
	}
	for _, file := range files {
		name, _ := filepath.Rel(sharedTests, file)
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var test struct {
				Layouts   json.RawMessage `json:"layouts"`
				DataModel json.RawMessage `json:"dataModel"`
				Expected  []contextSpec   `json:"expectedContexts"`
			}
			if err := json.Unmarshal(raw, &test); err != nil {
				t.Fatal(err)
			}
			data := "{}"
			if len(test.DataModel) > 0 && string(test.DataModel) != "null" {
				data = string(test.DataModel)
			}
			state, _ := mustState(t, string(test.Layouts), data)
			pages, err := state.Contexts()
			if err != nil {
				t.Fatal(err)
			}
			got := make([]contextSpec, 0, len(pages))
			for _, p := range pages {
				got = append(got, specOf(p))
			}
			if !reflect.DeepEqual(got, test.Expected) {
				gotJSON, _ := json.MarshalIndent(got, "", "  ")
				wantJSON, _ := json.MarshalIndent(test.Expected, "", "  ")
				t.Errorf("contexts differ\ngot:  %s\nwant: %s", gotJSON, wantJSON)
			}
		})
	}
}

// TestSharedInvalidLayouts runs the invalid shared tests that have layouts: parsing must fail with a message
// that matches the expected pattern.
func TestSharedInvalidLayouts(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(sharedTests, "invalid", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	ran := 0
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var test struct {
			Layouts        json.RawMessage `json:"layouts"`
			ExpectsFailure string          `json:"expectsFailure"`
		}
		if err := json.Unmarshal(raw, &test); err != nil {
			t.Fatal(err)
		}
		if len(test.Layouts) == 0 {
			continue
		}
		ran++
		t.Run(filepath.Base(file), func(t *testing.T) {
			_, err := ParseLayoutSet("layout", "default", pagesFromJSON(t, test.Layouts))
			if err == nil {
				t.Fatalf("no error, expected %q", test.ExpectsFailure)
			}
			if !wildcardMatch(strings.ToLower(test.ExpectsFailure), strings.ToLower(err.Error())) {
				t.Errorf("error %q does not match %q", err, test.ExpectsFailure)
			}
		})
	}
	if ran != 3 {
		t.Errorf("ran %d invalid layout tests, expected 3", ran)
	}
}

// wildcardMatch matches a pattern where * is any text; a pattern without * matches anywhere in the text.
func wildcardMatch(pattern, text string) bool {
	if !strings.Contains(pattern, "*") {
		return strings.Contains(text, pattern)
	}
	parts := strings.Split(pattern, "*")
	if !strings.HasPrefix(text, parts[0]) {
		return false
	}
	text = text[len(parts[0]):]
	for i, part := range parts[1:] {
		if i == len(parts)-2 {
			return strings.HasSuffix(text, part)
		}
		j := strings.Index(text, part)
		if j < 0 {
			return false
		}
		text = text[j+len(part):]
	}
	return true
}
