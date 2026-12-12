package sharedtests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/calculate"
	"altinn.studio/app-lib-go/internal/layout"
)

// calculationDir is the shared calculation tests, relative to this package.
var calculationDir = filepath.Join("..", "..", "testdata", "expression-tests", "calculation")

const (
	calculationSchemaFile = "model.schema.json"
	calculationTaskID     = "Task_1"
	calculationInstanceID = "1337/fa0678ad-960d-4307-aba2-ba29c9804c9d"
	// calculationElementID is the data element of "dataModel", as in SharedCalculationTests.GetDataModels.
	calculationElementID = "30844cc0-81af-4429-9f9e-035d78f1f9da"
	newRowID             = "<new>"
)

// skipCalculations skips a file ("folder/file.json") or one case of it ("folder/file.json#case name", the name as
// the runner prints it). Every entry needs the precise reason the Go runtime cannot pass it. Cases with
// disabledBackend are skipped without an entry, as .NET does.
var skipCalculations = map[string]string{
	// The C# model of the test has non-nullable value types in valueTypes (decimal, int, bool, and an int with
	// the property initializer 5). Set gives such a property the value it has in a new object when the result is
	// null, and the calculator warns. The Go document is the JSON Schema: it does not read "required", which is
	// what marks a value type in a Studio schema, and has no property initializers, so null is stored and nothing
	// is logged. The default of numberDefaultFive exists only in C#.
	"null/null-into-value-type.json": "null into a non-nullable .NET value type sets its C# default; the schema-backed document stores null",
}

// calculationFixture is a file in calculation/, or one of its testCases (SharedCalculations/CalculationFixture.cs).
type calculationFixture struct {
	Name                  string               `json:"name"`
	Comment               string               `json:"comment"`
	DisabledFrontend      bool                 `json:"disabledFrontend"`
	DisabledBackend       bool                 `json:"disabledBackend"`
	DataModel             json.RawMessage      `json:"dataModel"`
	DataModels            []calcDataModel      `json:"dataModels"`
	Calculations          json.RawMessage      `json:"calculations"`
	Expects               json.RawMessage      `json:"expects"`
	ExpectsBackend        json.RawMessage      `json:"expectsBackend"`
	ExpectsFailure        *string              `json:"expectsFailure"`
	ExpectsFailureBackend *string              `json:"expectsFailureBackend"`
	ExpectsWarnings       []string             `json:"expectsWarnings"`
	ExpectsErrors         []string             `json:"expectsErrors"`
	TestCases             []calculationFixture `json:"testCases"`
}

type calcDataModel struct {
	DataElement struct {
		ID       string `json:"id"`
		DataType string `json:"dataType"`
	} `json:"dataElement"`
	Data json.RawMessage `json:"data"`
}

func (f *calculationFixture) hasExpectation() bool {
	return isPresent(f.Expects) || f.ExpectsFailure != nil || f.ExpectsFailureBackend != nil
}

// cases are the root when it has an expectation, then each test case with what it does not set taken from the
// root, as CalculationFixture.GetCases does.
func (f *calculationFixture) cases() []calculationFixture {
	var out []calculationFixture
	if f.hasExpectation() {
		out = append(out, *f)
	}
	for _, tc := range f.TestCases {
		c := tc
		c.Name = f.Name + " / " + tc.Name
		if c.Comment == "" {
			c.Comment = f.Comment
		}
		c.DisabledFrontend = f.DisabledFrontend || tc.DisabledFrontend
		c.DisabledBackend = f.DisabledBackend || tc.DisabledBackend
		if !isPresent(tc.DataModel) && tc.DataModels == nil {
			c.DataModel, c.DataModels = f.DataModel, f.DataModels
		}
		if !isPresent(tc.Calculations) {
			c.Calculations = f.Calculations
		}
		c.TestCases = nil
		out = append(out, c)
	}
	return out
}

func loadCalculationFixture(path string) (*calculationFixture, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var f calculationFixture
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &f, nil
}

// calculationFiles lists the fixture files under calculation/, relative and with / as separator, in name order.
func calculationFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(calculationDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".json" {
			return nil
		}
		rel, err := filepath.Rel(calculationDir, path)
		if err != nil {
			return err
		}
		if rel = filepath.ToSlash(rel); rel != calculationSchemaFile {
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read %s: %v", calculationDir, err)
	}
	slices.Sort(files)
	return files
}

// TestSharedCalculations runs calculation/**/*.json as SharedCalculationTests.Calculation does in .NET: the data
// models are data elements of Task_1, each data type with calculations runs them on each of its elements, in
// instance order, and the result is compared with expectsBackend or expects, and the logged warnings and errors
// with expectsWarnings and expectsErrors.
func TestSharedCalculations(t *testing.T) {
	schemaJSON, err := os.ReadFile(filepath.Join(calculationDir, calculationSchemaFile))
	if err != nil {
		t.Fatal(err)
	}
	st := newStats()
	defer st.log(t, "calculation")

	files := calculationFiles(t)
	if len(files) == 0 {
		t.Fatal("no calculation tests found")
	}
	used := map[string]bool{}
	for _, rel := range files {
		folder, _, _ := strings.Cut(rel, "/")
		f, err := loadCalculationFixture(filepath.Join(calculationDir, filepath.FromSlash(rel)))
		if err != nil {
			t.Error(err)
			continue
		}
		cases := f.cases()
		if len(cases) == 0 {
			t.Errorf("%s has no case with an expectation", rel)
			continue
		}
		if skipCalculations[rel] != "" {
			used[rel] = true
			st.skippedFile(folder, "map", len(cases))
			continue
		}
		if !slices.ContainsFunc(cases, func(c calculationFixture) bool { return !c.DisabledBackend }) {
			st.skippedFile(folder, "disabled", len(cases))
			continue
		}
		st.file(folder)
		t.Run(rel, func(t *testing.T) {
			for _, c := range cases {
				t.Run(c.Name, func(t *testing.T) {
					defer st.caseDone(folder, t)
					key := rel + "#" + c.Name
					switch {
					case c.DisabledBackend:
						t.Skip("disabledBackend: " + c.Comment)
					case skipCalculations[key] != "":
						used[key] = true
						t.Skip(skipCalculations[key])
					}
					runCalculationCase(t, c, schemaJSON)
				})
			}
		})
	}
	for key := range skipCalculations {
		if !used[key] {
			t.Errorf("skipCalculations names %q, which is not a file or case of %s", key, calculationDir)
		}
	}
}

type calcElement struct {
	id, dataType string
	doc          *formdata.Document
	inputIDs     []string
}

func runCalculationCase(t *testing.T, c calculationFixture, schemaJSON []byte) {
	if c.Comment != "" {
		t.Log(c.Comment)
	}
	models := c.DataModels
	if models == nil {
		m := calcDataModel{Data: c.DataModel}
		m.DataElement.ID, m.DataElement.DataType = calculationElementID, defaultType
		if !isPresent(m.Data) {
			m.Data = json.RawMessage(`{}`)
		}
		models = []calcDataModel{m}
	}
	data := &fakeData{docs: map[string]*formdata.Document{}, types: map[string]layout.DataType{}, language: "nb",
		settings: map[string]string{}}
	data.inst = &instance.Instance{ID: calculationInstanceID, AppID: "org/app",
		Process: &instance.ProcessState{CurrentTask: &instance.ProcessElementInfo{ElementID: calculationTaskID}}}
	schemas := map[string]*formdata.Schema{}
	var elements []calcElement
	for _, m := range models {
		dt := m.DataElement.DataType
		sc := schemas[dt]
		if sc == nil {
			var err error
			if sc, err = formdata.ParseSchema(dt, schemaJSON); err != nil {
				t.Fatalf("schema: %v", err)
			}
			schemas[dt] = sc
			data.types[dt] = layout.DataType{ID: dt, MaxCount: 1, HasAppLogic: true}
		}
		doc, err := formdata.ParseDocument(m.Data, formdata.WithSchema(sc))
		if err != nil {
			t.Fatalf("data of %s: %v", m.DataElement.ID, err)
		}
		if errs := doc.CheckShape(); len(errs) > 0 {
			t.Fatalf("data of %s does not fit the schema: %v", m.DataElement.ID, errs)
		}
		data.inst.Data = append(data.inst.Data, instance.DataElement{ID: m.DataElement.ID, DataType: dt})
		data.docs[m.DataElement.ID] = doc
		elements = append(elements, calcElement{id: m.DataElement.ID, dataType: dt, doc: doc, inputIDs: rowIDs(m.Data)})
	}

	var events []calculate.Event
	err := func() error {
		configs, err := calculationConfigs(c.Calculations, models[0].DataElement.DataType)
		if err != nil {
			return err
		}
		state := layout.NewState(nil, data)
		for _, el := range elements {
			cfg := configs[el.dataType]
			if cfg == nil {
				continue
			}
			if _, err := safely(func() (struct{}, error) {
				return struct{}{}, cfg.Run(state, el.id, func(e calculate.Event) { events = append(events, e) })
			}); err != nil {
				return err
			}
		}
		return nil
	}()
	for _, e := range events {
		t.Logf("%s: %s", e.Level, e)
	}

	failure := c.ExpectsFailureBackend
	if failure == nil {
		failure = c.ExpectsFailure
	}
	if failure != nil {
		if err == nil {
			t.Fatalf("expected the calculation to fail with %q", *failure)
		}
		if !strings.Contains(err.Error(), *failure) {
			t.Fatalf("failed with %q, expected a message with %q", err, *failure)
		}
		return
	}
	if err != nil {
		t.Fatalf("the calculation failed: %v", err)
	}
	checkEvents(t, "error", c.ExpectsErrors, events, calculate.LevelError)

	expects := c.ExpectsBackend
	if !isPresent(expects) {
		expects = c.Expects
	}
	byElement, err := expectedByElement(expects, c.DataModels != nil, elements)
	if err != nil {
		t.Fatal(err)
	}
	for _, el := range elements {
		el.doc.InitializeRowIDs()
		var actual, expected any
		if err := decodeNumbers(el.doc.Bytes(), &actual); err != nil {
			t.Fatal(err)
		}
		if err := decodeNumbers(byElement[el.id], &expected); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s expected: %s", el.dataType, byElement[el.id])
		t.Logf("%s actual:   %s", el.dataType, el.doc.Bytes())
		var errs []string
		ids := &newRowIDs{input: el.inputIDs, actual: rowIDsOf(actual), counts: countPlaceholders(expected, map[string]int{}),
			matched: map[string]string{}}
		compareCalculated(expected, actual, el.dataType, &errs, ids)
		if len(errs) > 0 {
			t.Error(strings.Join(errs, "\n"))
		}
	}
	checkEvents(t, "warning", c.ExpectsWarnings, events, calculate.LevelWarning)
}

// calculationConfigs parses the calculations as the app parses models/<dataType>.calculation.json: a list is the
// calculations of the first data type, an object has a list per data type.
func calculationConfigs(raw json.RawMessage, firstDataType string) (map[string]*calculate.Config, error) {
	lists := map[string]json.RawMessage{}
	if t := bytes.TrimSpace(raw); len(t) > 0 && t[0] == '[' {
		lists[firstDataType] = raw
	} else if err := json.Unmarshal(raw, &lists); err != nil {
		return nil, fmt.Errorf("calculations: %w", err)
	}
	out := map[string]*calculate.Config{}
	for dt, list := range lists {
		file := []byte(`{"calculations": ` + string(list) + `}`)
		cfg, err := safely(func() (*calculate.Config, error) { return calculate.Parse(file) })
		if err != nil {
			return nil, fmt.Errorf("App/models/%s.calculation.json: %w", dt, err)
		}
		out[dt] = cfg
	}
	return out, nil
}

// expectedByElement is the expected data of each element: the whole of expects for "dataModel", else keyed by
// data element id or by data type.
func expectedByElement(expects json.RawMessage, keyed bool, elements []calcElement) (map[string]json.RawMessage, error) {
	if !isPresent(expects) {
		return nil, fmt.Errorf("the case has no expects")
	}
	out := map[string]json.RawMessage{}
	if !keyed {
		out[elements[0].id] = expects
		return out, nil
	}
	var byKey map[string]json.RawMessage
	if err := json.Unmarshal(expects, &byKey); err != nil {
		return nil, fmt.Errorf("expects: %w", err)
	}
	for _, el := range elements {
		v, ok := byKey[el.id]
		if !ok {
			v, ok = byKey[el.dataType]
		}
		if !ok {
			return nil, fmt.Errorf("expects has neither %s nor %s", el.id, el.dataType)
		}
		out[el.id] = v
	}
	return out, nil
}

// checkEvents is AssertLogs: every expected substring matches an event of the level, and every event matches one.
func checkEvents(t *testing.T, level string, expected []string, events []calculate.Event, l calculate.Level) {
	t.Helper()
	var texts []string
	for _, e := range events {
		if e.Level == l {
			texts = append(texts, e.String())
		}
	}
	for _, sub := range expected {
		if !slices.ContainsFunc(texts, func(s string) bool { return strings.Contains(s, sub) }) {
			t.Errorf("expected an %s with %q", level, sub)
		}
	}
	for _, text := range texts {
		if !slices.ContainsFunc(expected, func(sub string) bool { return strings.Contains(text, sub) }) {
			t.Errorf("unexpected %s: %s", level, text)
		}
	}
}

func decodeNumbers(data []byte, v *any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	return dec.Decode(v)
}

// rowIDs are the row ids in data before the calculations, which a new row must not have.
func rowIDs(data json.RawMessage) []string {
	var v any
	if err := decodeNumbers(data, &v); err != nil {
		return nil
	}
	return rowIDsOf(v)
}

func rowIDsOf(v any) []string {
	var out []string
	var visit func(any)
	visit = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, c := range x {
				if s, ok := c.(string); ok && k == "altinnRowId" {
					out = append(out, s)
				} else {
					visit(c)
				}
			}
		case []any:
			for _, c := range x {
				visit(c)
			}
		}
	}
	visit(v)
	return out
}

func isNewRowID(s string) bool {
	return s == newRowID || strings.HasPrefix(s, "<new:") && strings.HasSuffix(s, ">")
}

func countPlaceholders(v any, counts map[string]int) map[string]int {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			if s, ok := c.(string); ok && k == "altinnRowId" && isNewRowID(s) {
				counts[s]++
			} else {
				countPlaceholders(c, counts)
			}
		}
	case []any:
		for _, c := range x {
			countPlaceholders(c, counts)
		}
	}
	return counts
}

// newRowIDs checks the ids that placeholders match: an id not in the input, that no other row has for "<new>",
// and that exactly the rows with the same "<new:label>" have.
type newRowIDs struct {
	input, actual []string
	counts        map[string]int
	matched       map[string]string
}

func (n *newRowIDs) check(placeholder, actual string) string {
	if actual == "" || slices.Contains(n.input, actual) {
		return "a new row id for " + placeholder
	}
	want := 1
	if placeholder != newRowID {
		want = n.counts[placeholder]
	}
	got := 0
	for _, id := range n.actual {
		if id == actual {
			got++
		}
	}
	if got != want {
		return fmt.Sprintf("a row id that %d row(s) have for %s", want, placeholder)
	}
	if prev, ok := n.matched[placeholder]; ok && placeholder != newRowID && prev != actual {
		return fmt.Sprintf("the same row id as the other %s, %s", placeholder, prev)
	}
	n.matched[placeholder] = actual
	return ""
}

func jsonText(v any) string {
	if v == nil {
		return "null"
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// compareCalculated is Compare of SharedCalculationTests: values exactly, numbers by value, row id placeholders,
// and a property expected data leaves out must be null or missing.
func compareCalculated(expected, actual any, path string, errs *[]string, ids *newRowIDs) {
	fail := func(format string, args ...any) { *errs = append(*errs, path+": "+fmt.Sprintf(format, args...)) }
	switch e := expected.(type) {
	case nil:
		if actual != nil {
			fail("expected null, got %s", jsonText(actual))
		}
	case map[string]any:
		a, ok := actual.(map[string]any)
		if !ok {
			fail("expected an object, got %s", jsonText(actual))
			return
		}
		for k, ev := range e {
			av, ok := a[k]
			if !ok {
				*errs = append(*errs, fmt.Sprintf("%s.%s: expected %s, but it is missing", path, k, jsonText(ev)))
				continue
			}
			if s, isStr := ev.(string); isStr && k == "altinnRowId" && isNewRowID(s) {
				got, _ := av.(string)
				if msg := ids.check(s, got); msg != "" {
					*errs = append(*errs, fmt.Sprintf("%s.%s: expected %s, got %s", path, k, msg, jsonText(av)))
				}
				continue
			}
			compareCalculated(ev, av, path+"."+k, errs, ids)
		}
		for k, av := range a {
			if _, ok := e[k]; !ok && av != nil {
				*errs = append(*errs, fmt.Sprintf("%s.%s: expected null or missing, got %s", path, k, jsonText(av)))
			}
		}
	case []any:
		a, ok := actual.([]any)
		if !ok {
			fail("expected a list, got %s", jsonText(actual))
			return
		}
		if len(a) != len(e) {
			fail("expected %d items, got %s", len(e), jsonText(actual))
			return
		}
		for i := range e {
			compareCalculated(e[i], a[i], fmt.Sprintf("%s[%d]", path, i), errs, ids)
		}
	case json.Number:
		a, ok := actual.(json.Number)
		if !ok {
			fail("expected %s, got %s", e, jsonText(actual))
			return
		}
		x, okX := formdata.ParseDecimal(string(e))
		y, okY := formdata.ParseDecimal(string(a))
		if !okX || !okY || x.Cmp(y) != 0 {
			fail("expected %s, got %s", e, a)
		}
	default:
		if jsonText(expected) != jsonText(actual) {
			fail("expected %s, got %s", jsonText(expected), jsonText(actual))
		}
	}
}
