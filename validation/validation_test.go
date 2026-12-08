package validation_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"altinn.studio/app-lib-go/validation"
)

func TestConstructorsKeepThePathTheAppGave(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"soker.adresse[2].gate", "soker.adresse[2].gate"},
		{"/soker/adresse/2/gate", "/soker/adresse/2/gate"}, // a pointer is kept as given
		{"verge.fnr", "verge.fnr"},
		{"", ""},
		{"bad[", "bad["}, // unparsable: kept as written
	} {
		if got := validation.Error(tc.in, "k").Field; got != tc.want {
			t.Errorf("Error(%q).Field = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSeverities(t *testing.T) {
	for _, tc := range []struct {
		issue validation.Issue
		want  validation.Severity
	}{
		{validation.Error("a", "k"), 1}, {validation.Warning("a", "k"), 2}, {validation.Info("a", "k"), 3},
	} {
		if tc.issue.Severity != tc.want {
			t.Errorf("severity = %d, want %d", tc.issue.Severity, tc.want)
		}
	}
	if validation.SeveritySuccess.String() != "Success" || validation.Severity(9).String() != "Unspecified" {
		t.Error("String")
	}
}

func TestJSONShape(t *testing.T) {
	for _, tc := range []struct {
		name  string
		issue validation.Issue
		want  string
	}{
		{"minimal", validation.Error("verge.fnr", "verge.mangler"),
			`{"severity":1,"dataElementId":null,"field":"verge.fnr","code":"verge.mangler","description":null,"source":"","customTextKey":"verge.mangler"}`},
		{"full", validation.Warning("varer[1].navn", "k").OnElement("e1").WithRows(1).WithComponent("c").
			WithDescription("d").WithCode("x").WithParams(map[string]string{"n": "1"}),
			`{"severity":2,"dataElementId":"e1","field":"varer[1].navn","componentId":"c","rowIndexes":[1],"code":"x","description":"d","source":"","customTextKey":"k","customTextParameters":{"n":"1"}}`},
		{"task level", validation.Error("", "k"),
			`{"severity":1,"dataElementId":null,"field":null,"code":"k","description":null,"source":"","customTextKey":"k"}`},
	} {
		b, err := json.Marshal(tc.issue)
		if err != nil || string(b) != tc.want {
			t.Errorf("%s: got %s (%v)\nwant %s", tc.name, b, err, tc.want)
		}
		var back validation.Issue
		if err := json.Unmarshal(b, &back); err != nil || !reflect.DeepEqual(back, tc.issue) {
			t.Errorf("%s: round trip %+v (%v)", tc.name, back, err)
		}
	}
	var bad validation.Issue
	if json.Unmarshal([]byte(`{"severity":"x"}`), &bad) == nil {
		t.Error("want error for a string severity")
	}
}

func ExampleError() {
	issue := validation.Error("/verge/fnr", "verge.mangler").WithParams(map[string]string{"navn": "Ola"})
	b, _ := json.Marshal(issue)
	fmt.Println(string(b))
	// Output:
	// {"severity":1,"dataElementId":null,"field":"verge.fnr","code":"verge.mangler","description":null,"source":"","customTextKey":"verge.mangler","customTextParameters":{"navn":"Ola"}}
}

func fieldOnWire(t *testing.T, i validation.Issue) string {
	t.Helper()
	b, err := json.Marshal(i)
	if err != nil {
		t.Fatal(err)
	}
	var w struct{ Field *string }
	if err := json.Unmarshal(b, &w); err != nil || w.Field == nil {
		t.Fatalf("%s (%v)", b, err)
	}
	return *w.Field
}

func TestNumericPointerTokenIsNotGuessedAsRowIndex(t *testing.T) {
	i := validation.Error("/years/2020/sum", "k")
	if !i.NeedsResolve() {
		t.Error("a numeric token may be an index or a key: the runner must resolve it against the document")
	}
	if got := fieldOnWire(t, i); got == "years[2020].sum" {
		t.Errorf("guessed a row index: %q", got)
	}
	if i.Field != "/years/2020/sum" {
		t.Errorf("Field = %q, want the raw path", i.Field)
	}
}

func TestUnambiguousPointerIsDottedOnTheWire(t *testing.T) {
	i := validation.Error("/verge/fnr", "k")
	if i.NeedsResolve() {
		t.Error("nothing to resolve")
	}
	if got := fieldOnWire(t, i); got != "verge.fnr" {
		t.Errorf("wire field = %q", got)
	}
}

func TestDottedPathNeverNeedsResolving(t *testing.T) {
	i := validation.Error("a.b[2].c", "k")
	if i.NeedsResolve() || fieldOnWire(t, i) != "a.b[2].c" {
		t.Error("dotted path must pass through")
	}
}

func TestInvalidPointerEscapeIsLeftAsWritten(t *testing.T) {
	i := validation.Error("/a~2b", "k")
	if i.NeedsResolve() || fieldOnWire(t, i) != "/a~2b" {
		t.Errorf("got %q", fieldOnWire(t, i))
	}
}
