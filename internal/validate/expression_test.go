package validate

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/validation"
)

// ruleSummary writes the rules of a config as "field: severity message condition".
func ruleSummary(cfg *ExpressionConfig) []string {
	var out []string
	for _, f := range cfg.Fields() {
		for _, r := range f.Rules {
			out = append(out, fmt.Sprintf("%s: %d %s %s", f.Field, r.Severity, r.Message, r.Condition))
		}
		if len(f.Rules) == 0 {
			out = append(out, f.Field+": none")
		}
	}
	return out
}

func TestParseExpressionConfig(t *testing.T) {
	tests := []struct {
		name, config string
		want         []string
		skipped      []string
	}{
		{name: "empty", config: ``},
		{name: "empty object", config: `{}`},
		{
			name:   "inline rule with default severity",
			config: `{"validations": {"a": [{"message": "m", "condition": ["equals", 1, 1]}]}}`,
			want:   []string{`a: 1 "m" ["equals",1,1]`},
		},
		{
			name: "definitions, string reference, ref and override",
			config: `{
				"validations": {
					"a": ["def", {"ref": "def", "severity": "warning"}, {"ref": "def2", "message": ["text", "k"]}],
					"b": [{"ref": "def", "condition": false, "severity": "info"}, {"message": "s", "condition": true, "severity": "success"}]
				},
				"definitions": {
					"def": {"message": "m", "condition": true},
					"def2": {"ref": "def", "severity": "warning"}
				}
			}`,
			want: []string{
				`a: 1 "m" true`,
				`a: 2 "m" true`,
				`a: 2 ["text","k"] true`,
				`b: 3 "m" false`,
				`b: 5 "s" true`,
			},
		},
		{
			name: "unresolvable rules are skipped",
			config: `{
				"definitions": {
					"later": {"ref": "def", "message": "x"},
					"def": {"message": "m", "condition": true},
					"noMessage": {"condition": true},
					"noCondition": {"message": "m"},
					"nothing": null,
					"onBroken": {"ref": "noMessage", "message": "m"}
				},
				"validations": {
					"a": ["missing", {"ref": "missing", "message": "m", "condition": true}, null, {"condition": true}, {"message": "m"}, "later", "def"],
					"b": ["missing"],
					"c": []
				}
			}`,
			want: []string{`a: 1 "m" true`, "b: none"},
			skipped: []string{
				"Could not resolve reference def for validation later",
				"Validation definition later could not be resolved",
				"Validation noMessage is missing message",
				"Validation definition noMessage could not be resolved",
				"Validation noCondition is missing condition",
				"Validation definition noCondition could not be resolved",
				"Validation definition nothing could not be parsed",
				"Validation definition nothing could not be resolved",
				"Could not resolve reference noMessage for validation onBroken",
				"Validation definition onBroken could not be resolved",
				"Could not resolve reference missing for validation for field a",
				"Validation for field a could not be resolved",
				"Could not resolve reference missing for validation for field a",
				"Validation for field a could not be resolved",
				"Validation for field a could not be parsed",
				"Validation for field a could not be resolved",
				"Validation for field a is missing message",
				"Validation for field a could not be resolved",
				"Validation for field a is missing condition",
				"Validation for field a could not be resolved",
				"Could not resolve reference later for validation for field a",
				"Validation for field a could not be resolved",
				"Could not resolve reference missing for validation for field b",
				"Validation for field b could not be resolved",
			},
		},
		{
			name:   "null properties are not set and names are case-sensitive",
			config: `{"validations": {"a": [{"message": "m", "condition": true, "severity": null, "ref": null, "Message": "x", "Severity": "bad"}]}}`,
			want:   []string{`a: 1 "m" true`},
		},
		{
			name:   "the last of duplicate properties wins",
			config: `{"validations": {"a": [{"message": "m", "message": "n", "condition": true}]}, "validations": {"b": [{"message": "m", "condition": true}]}}`,
			want:   []string{`b: 1 "m" true`},
		},
		{
			name:   "a field listed twice keeps one entry",
			config: `{"validations": {"a": [{"message": "1", "condition": true}], "b": [{"message": "2", "condition": true}], "a": [{"message": "3", "condition": true}]}}`,
			want:   []string{`a: 1 "1" true`, `a: 1 "3" true`, `b: 1 "2" true`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := ParseExpressionConfig([]byte(tt.config))
			if err != nil {
				t.Fatal(err)
			}
			if got := ruleSummary(cfg); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("rules\n got %q\nwant %q", got, tt.want)
			}
			if got := cfg.Skipped(); !reflect.DeepEqual(got, tt.skipped) {
				t.Errorf("skipped\n got %q\nwant %q", got, tt.skipped)
			}
		})
	}
}

func TestParseExpressionConfigErrors(t *testing.T) {
	tests := []struct{ name, config, want string }{
		{"not JSON", `{`, "validation config"},
		{"comments", `{/* x */}`, "validation config"},
		{"root not an object", `[]`, "expected an object, not an array"},
		{"trailing data", `{} {}`, "data after the object"},
		{"definitions not an object", `{"definitions": []}`, "definitions: expected an object"},
		{"definitions null", `{"definitions": null}`, "definitions: expected an object, not null"},
		{"validations not an object", `{"validations": 1}`, "validations: expected an object"},
		{"rules not a list", `{"validations": {"a": "def"}}`, "validations of a: expected an array"},
		{"rule a number", `{"validations": {"a": [1]}}`, "validation of a: expected an object, not a number"},
		{"definition a string", `{"definitions": {"d": "x"}}`, "definition d: expected an object, not a string"},
		{"unknown severity", `{"validations": {"a": [{"message": "m", "condition": true, "severity": "fatal"}]}}`, `unknown severity "fatal"`},
		{"severity a number", `{"validations": {"a": [{"message": "m", "condition": true, "severity": 1}]}}`, "severity must be a string"},
		{"ref a number", `{"definitions": {"d": {"ref": 1}}}`, "ref must be a string"},
		{"bad expression", `{"validations": {"a": [{"message": "m", "condition": {"a": 1}}]}}`, "condition:"},
		{"empty call", `{"definitions": {"d": {"message": [], "condition": true}}}`, "message:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseExpressionConfig([]byte(tt.config))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func mustConfig(t *testing.T, config string) *ExpressionConfig {
	t.Helper()
	cfg, err := ParseExpressionConfig([]byte(config))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Skipped()) > 0 {
		t.Fatalf("skipped: %q", cfg.Skipped())
	}
	return cfg
}

func TestExpressionValidate(t *testing.T) {
	const layouts = `{"Page1": {"data": {"layout": [
		{"id": "name", "type": "Input", "dataModelBindings": {"simpleBinding": "form.name"}},
		{"id": "hiddenInput", "type": "Input", "hidden": true, "dataModelBindings": {"simpleBinding": "form.secret"}},
		{"id": "people", "type": "RepeatingGroup", "dataModelBindings": {"group": "form.people"}, "children": ["age"],
		 "hiddenRow": ["equals", ["dataModel", "form.people.hide"], true]},
		{"id": "age", "type": "Input", "dataModelBindings": {"simpleBinding": "form.people.age"}}
	]}}}`
	const data = `{"form": {
		"name": "none", "secret": "none", "secretive": "none", "empty": null,
		"people": [{"age": 5}, {"age": 200, "hide": true}, {"age": 300}, null]
	}}`
	tests := []struct {
		name, config string
		want         []string
	}{
		{
			name:   "field with argv",
			config: `{"validations": {"form.name": [{"message": "none", "condition": ["equals", ["dataModel", ["argv", 0]], "none"]}]}}`,
			want:   []string{`form.name 1 "none"`},
		},
		{
			name: "hidden field and a field that starts with it",
			config: `{"validations": {"form.secret": ["d"], "form.secretive": ["d"]},
				"definitions": {"d": {"message": "x", "condition": true}}}`,
			want: []string{},
		},
		{
			name:   "null and missing values are skipped",
			config: `{"validations": {"form.empty": [{"message": "x", "condition": true}], "form.missing": [{"message": "x", "condition": true}]}}`,
			want:   []string{},
		},
		{
			name: "rows, hidden rows and argv in rows",
			config: `{"validations": {"form.people.age": [
				{"message": ["concat", "age ", ["dataModel", ["argv", 0]]], "severity": "warning", "condition": ["greaterThan", ["dataModel", "form.people.age"], 10]}]}}`,
			want: []string{`form.people[2].age 2 "age 300"`},
		},
		{
			name:   "message that is null",
			config: `{"validations": {"form.name": [{"message": ["if", false, "x"], "condition": true}]}}`,
			want:   []string{`form.name 1 ""`},
		},
		{
			name:   "message that is a number",
			config: `{"validations": {"form.name": [{"message": ["plus", 1, 2], "condition": true}]}}`,
			want:   []string{`form.name 1 "3"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues, err := mustConfig(t, tt.config).Validate(newState(t, layouts, data), elementID)
			if err != nil {
				t.Fatal(err)
			}
			got := []string{}
			for _, i := range issues {
				if i.Code != i.CustomTextKey || i.DataElementID != elementID {
					t.Errorf("issue %+v", i)
				}
				got = append(got, fmt.Sprintf("%s %d %q", i.Field, i.Severity, i.CustomTextKey))
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestExpressionValidateErrors(t *testing.T) {
	const layouts = `{"Page1": {"data": {"layout": [{"id": "p", "type": "Paragraph"}]}}}`
	tests := []struct{ name, config, want string }{
		{"condition not a boolean", `{"validations": {"a": [{"message": "m", "condition": "true"}]}}`,
			"Validation condition for DataReference { Field = a, DataElementIdentifier = " + elementID + " } did not evaluate to a boolean"},
		{"condition null", `{"validations": {"a": [{"message": "m", "condition": ["if", false, true]}]}}`, "did not evaluate to a boolean"},
		{"condition fails", `{"validations": {"a": [{"message": "m", "condition": ["nope"]}]}}`, "nope"},
		{"message fails", `{"validations": {"a": [{"message": ["equals", 1], "condition": true}]}}`, "Expected 2 argument(s)"},
		{"bad field", `{"validations": {"a..b": [{"message": "m", "condition": true}]}}`, "empty part"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := mustConfig(t, tt.config).Validate(newState(t, layouts, `{"a": 1}`), elementID)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %v, want one containing %q", err, tt.want)
			}
		})
	}
	if _, err := mustConfig(t, `{"validations": {"a": [{"message": "m", "condition": true}]}}`).
		Validate(newState(t, layouts, `{"a": 1}`), "other"); err == nil {
		t.Error("unknown data element: no error")
	}
}

// TestExpressionValidateWithoutLayouts is ValidateFormData_TaskWithoutLayouts_ValidatesAllFields of .NET.
func TestExpressionValidateWithoutLayouts(t *testing.T) {
	doc, err := formdata.ParseDocument([]byte(`{"form": {"name": "none"}}`))
	if err != nil {
		t.Fatal(err)
	}
	state := layout.NewState(nil, &fakeData{
		inst: &instance.Instance{ID: "1337/x", AppID: "org/app", Data: []instance.DataElement{{ID: elementID, DataType: "default"}}},
		doc:  doc,
	})
	cfg := mustConfig(t, `{
		"validations": { "form.name": ["none-is-not-allowed"] },
		"definitions": {
			"none-is-not-allowed": {
				"message": "none is not allowed",
				"severity": "error",
				"condition": ["equals", ["dataModel", ["argv", 0]], "none"]
			}
		}
	}`)
	issues, err := cfg.Validate(state, elementID)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Field != "form.name" || issues[0].CustomTextKey != "none is not allowed" {
		t.Errorf("issues %+v", issues)
	}
}

func TestExpressionIssueJSON(t *testing.T) {
	state := newState(t, `{"P": {"data": {"layout": [{"id": "p", "type": "Paragraph"}]}}}`, `{"people": [{"name": "x"}]}`)
	cfg := mustConfig(t, `{"validations": {"people.name": [{"message": "name.invalid", "severity": "warning", "condition": true}]}}`)
	issues, err := cfg.Validate(state, elementID)
	if err != nil || len(issues) != 1 {
		t.Fatalf("%v %v", issues, err)
	}
	issue := issues[0]
	issue.Source = SourceExpression
	b, err := json.Marshal(issue)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"severity":2,"dataElementId":"` + elementID + `","field":"people[0].name","code":"name.invalid",` +
		`"description":null,"source":"Expression","customTextKey":"name.invalid"}`
	if string(b) != want {
		t.Errorf("got  %s\nwant %s", b, want)
	}
	if issue.RowIndexes != nil || issue.ComponentID != "" || issue.Severity != validation.SeverityWarning {
		t.Errorf("issue %+v", issue)
	}
}

func TestRowIndices(t *testing.T) {
	tests := []struct {
		field string
		want  []int
		err   bool
	}{
		{"a.b", nil, false},
		{"a[1].b[22].c", []int{1, 22}, false},
		{"a[1", nil, true},
		{"a[x]", nil, true},
	}
	for _, tt := range tests {
		got, err := rowIndices(tt.field)
		if (err != nil) != tt.err || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: %v %v", tt.field, got, err)
		}
	}
}
