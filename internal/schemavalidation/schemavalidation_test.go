package schemavalidation

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/validation"
)

func TestCompileErrors(t *testing.T) {
	tests := []struct{ name, schema, msg string }{
		{"empty", ``, "invalid JSON"},
		{"not JSON", `{"type": `, "invalid JSON"},
		{"trailing data", `{} {}`, "invalid JSON"},
		{"not an object", `["type"]`, "root must be a JSON object"},
		{"null", `null`, "root must be a JSON object"},
		{"invalid schema", `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": 12}`, "type"},
		{"invalid draft-07 schema", `{"$schema": "http://json-schema.org/draft-07/schema#", "properties": {"a": {"minLength": -1}}}`, "minLength"},
		{"missing $ref", `{"$schema": "https://json-schema.org/draft/2020-12/schema", "properties": {"a": {"$ref": "#/$defs/Missing"}}}`, "Missing"},
		{"remote $ref", `{"$schema": "https://json-schema.org/draft/2020-12/schema", "properties": {"a": {"$ref": "http://192.0.2.1/other.schema.json"}}}`,
			"outside the schema file"},
		{"file $ref", `{"$schema": "https://json-schema.org/draft/2020-12/schema", "properties": {"a": {"$ref": "file:///etc/passwd"}}}`,
			"outside the schema file"},
		{"unknown $schema", `{"$schema": "http://192.0.2.1/my-meta-schema", "type": "object"}`, "outside the schema file"},
		{"rootNode that is not there", `{"info": {"rootNode": "#/definitions/Missing"}, "definitions": {}}`, "Missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			v, err := Compile("model.schema.json", []byte(tt.schema))
			if err == nil {
				t.Fatalf("got a validator, want an error")
			}
			if v != nil {
				t.Error("got a validator with the error")
			}
			if !strings.Contains(err.Error(), "model.schema.json") || !strings.Contains(err.Error(), tt.msg) {
				t.Errorf("error %q does not name the file and %q", err, tt.msg)
			}
			if d := time.Since(start); d > 2*time.Second {
				t.Errorf("took %v: something was fetched", d)
			}
		})
	}
}

func TestDrafts(t *testing.T) {
	// Ajv, as the frontend creates it, applies keywords next to $ref in every draft.
	body := `"properties": {"a": {"$ref": "#/definitions/S", "maxLength": 2}, "n": {"$ref": "#/definitions/N"}},
		"definitions": {"S": {"type": "string"}, "N": {"type": "number", "totalDigits": 2}}`
	for _, schema := range []string{
		`{"$schema": "https://json-schema.org/draft/2020-12/schema", ` + body + `}`,
		`{"$schema": "http://json-schema.org/draft-07/schema#", ` + body + `}`,
		`{"$schema": "http://json-schema.org/schema#", ` + body + `}`,
		`{` + body + `}`,
		"\ufeff{\n  // App files support comments\n  " + body + ",\n}",
	} {
		v := compileT(t, schema)
		if got := validateT(t, v, `{"a": "abc", "n": 1.23}`, "nb"); len(got) != 2 || got[0].Code != "maxLength" || got[1].Code != "totalDigits" {
			t.Errorf("%s: got %+v, want maxLength and totalDigits", schema, got)
		}
	}
}

func TestRoot(t *testing.T) {
	defs := `"definitions": {"Skjema": {"properties": {"a": {"type": "string", "maxLength": 1}}}}`
	tests := []struct {
		name, schema string
		opts         []Option
	}{
		{"rootNode as a pointer", `{"info": {"rootNode": "#/definitions/Skjema"}, ` + defs + `}`, nil},
		{"rootNode as a root property, as formdata reads it", `{"info": {"rootNode": "melding"},
			"properties": {"melding": {"$ref": "#/definitions/Skjema"}}, ` + defs + `}`, nil},
		{"SERES meldingsnavn", `{"$schema": "http://json-schema.org/schema#", "info": {"meldingsnavn": "melding"},
			"properties": {"melding": {"$ref": "#/definitions/Skjema"}}, ` + defs + `}`, nil},
		{"classRef", `{"properties": {"melding": {"$ref": "#/definitions/Skjema"}}, ` + defs + `}`,
			[]Option{WithClassRef("Altinn.App.Models.Skjema")}},
		{"classRef in $defs", `{"$schema": "https://json-schema.org/draft/2020-12/schema",
			"$defs": {"Skjema": {"properties": {"a": {"type": "string", "maxLength": 1}}}}}`,
			[]Option{WithClassRef("Altinn.App.Models.Skjema")}},
		{"root oneOf with one $ref", `{"$schema": "https://json-schema.org/draft/2020-12/schema", "oneOf": [{"$ref": "#/$defs/Skjema"}],
			"$defs": {"Skjema": {"properties": {"a": {"type": "string", "maxLength": 1}}}}}`, nil},
		{"root allOf", `{"$schema": "https://json-schema.org/draft/2020-12/schema", "allOf": [{"$ref": "#/$defs/Skjema"}],
			"$defs": {"Skjema": {"properties": {"a": {"type": "string", "maxLength": 1}}}}}`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := compileT(t, tt.schema, tt.opts...)
			if got := validateT(t, v, `{"a": "ab"}`, "nb"); len(got) != 1 || got[0].Field != "a" {
				t.Errorf("got %+v, want one issue on a", got)
			}
		})
	}
	// A classRef that names no definition leaves the root.
	v := compileT(t, `{"properties": {"a": {"type": "string", "maxLength": 1}}}`, WithClassRef("Altinn.App.Models.Missing"))
	if got := validateT(t, v, `{"a": "ab"}`, "nb"); len(got) != 1 {
		t.Errorf("got %+v, want one issue", got)
	}
}

func TestWarnings(t *testing.T) {
	v := compileT(t, `{"$schema": "https://json-schema.org/draft/2020-12/schema", "properties": {
		"bad": {"type": "string", "pattern": "(unclosed"},
		"bad2": {"type": "string", "pattern": "(unclosed"},
		"unknown": {"type": "string", "format": "no-such-format"},
		"limit": {"type": "string", "format": "year", "formatMinimum": "2000"},
		"digits": {"type": "number", "totalDigits": "five"}
	}}`)
	w := v.Warnings()
	for _, want := range []string{`pattern "(unclosed"`, `format "no-such-format"`, `formatMinimum is not checked for format "year"`, "totalDigits five"} {
		n := 0
		for _, s := range w {
			if strings.Contains(s, want) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("warnings %q: %d with %q, want 1", w, n, want)
		}
	}
	// A pattern that is not checked matches everything.
	if got := validateT(t, v, `{"bad": "x", "unknown": "x", "limit": "1000", "digits": 123456}`, "nb"); len(got) != 0 {
		t.Errorf("got %+v, want no issues", got)
	}
	// Format "regex" on a value warns about nothing and rejects what does not compile.
	r := compileT(t, `{"$schema": "https://json-schema.org/draft/2020-12/schema", "properties": {"re": {"type": "string", "format": "regex"}}}`)
	if got := validateT(t, r, `{"re": "(unclosed"}`, "nb"); len(got) != 1 || got[0].Code != "format" {
		t.Errorf("got %+v, want a format issue", got)
	}
	if len(r.Warnings()) != 0 {
		t.Errorf("warnings after validation: %q", r.Warnings())
	}
}

// TestLookahead runs a pattern Go's regexp cannot compile end to end: it must be enforced or produce a warning,
// never be ignored silently.
func TestLookahead(t *testing.T) {
	v := compileT(t, `{"$schema": "https://json-schema.org/draft/2020-12/schema", "properties": {
		"passord": {"type": "string", "pattern": "^(?=.*[A-Z])(?=.*\\d).{8,}$"}}}`)
	got := validateT(t, v, `{"passord": "abcdefgh"}`, "nb")
	enforced := len(got) == 1 && got[0].Code == "pattern"
	warned := len(v.Warnings()) == 1
	if enforced == warned {
		t.Errorf("enforced %v, warned %v (%q): want exactly one", enforced, warned, v.Warnings())
	}
	if enforced {
		if got := validateT(t, v, `{"passord": "Abcdefg1"}`, "nb"); len(got) != 0 {
			t.Errorf("valid value: got %+v", got)
		}
	}
}

func TestMalformedInput(t *testing.T) {
	var nilV *Validator
	if got := nilV.Validate(formdata.New(), "nb"); got != nil {
		t.Errorf("nil validator: %+v", got)
	}
	v := compileT(t, designerSchema)
	if got := v.Validate(nil, "nb"); got != nil {
		t.Errorf("nil document: %+v", got)
	}
	if got := v.Validate(formdata.New(), "nb"); got != nil {
		t.Errorf("empty document: %+v", got)
	}
	// Values of the wrong kind everywhere.
	if got := validateT(t, v, `{"navn": [1], "varer": {"a": 1}, "adresse": "x", "kontakt": [], "unike": "x"}`, "nb"); len(got) == 0 {
		t.Error("wrong kinds: no issues")
	}
	// Deep nesting in the data, under a schema that recurses.
	rec := compileT(t, `{"$schema": "https://json-schema.org/draft/2020-12/schema", "$ref": "#/$defs/N",
		"$defs": {"N": {"type": "object", "properties": {"n": {"$ref": "#/$defs/N"}, "s": {"type": "string", "maxLength": 1}}}}}`)
	deep := strings.Repeat(`{"n": `, 200) + `{"s": "xx"}` + strings.Repeat(`}`, 200)
	got := validateT(t, rec, deep, "nb")
	if len(got) != 1 || !strings.HasSuffix(got[0].Field, ".n.s") {
		t.Errorf("deep: got %+v", got)
	}
	// A schema that refers to itself without end.
	self := compileT(t, `{"$ref": "#"}`)
	_ = validateT(t, self, `{"a": 1}`, "nb")
	// Deeply nested schema.
	if _, err := Compile("deep.schema.json", []byte(strings.Repeat(`{"items": `, 5000)+`{}`+strings.Repeat(`}`, 5000))); err == nil ||
		!strings.Contains(err.Error(), "deeper") {
		t.Errorf("deep schema: %v", err)
	}
	for _, s := range []string{`"x"`, `1`, `true`, `{"properties": []}`, `{"$ref": 1}`, `{"oneOf": {}}`, `{"$schema": 7}`} {
		if _, err := Compile("odd.schema.json", []byte(s)); err == nil {
			t.Errorf("%s: compiled", s)
		}
	}
}

func TestConcurrentUse(t *testing.T) {
	v := compileT(t, designerSchema)
	docs := []string{
		`{"navn": "a", "alder": 10, "varer": [{"antall": 0, "linjer": [{"tekst": "abcd"}]}]}`,
		`{"dato": "1999-01-01", "belop": 1234567, "kontakt": {"tlf": "123456789"}}`,
		`{"kode": "x", "farge": "gul", "unike": ["a", "a"]}`,
		`{"alder": "17", "navn": 1234567, "farge": [1]}`,
	}
	want := make([]string, len(docs))
	for i, d := range docs {
		want[i] = fmt.Sprint(validateT(t, v, d, "nb"))
	}
	parsed := make([]*formdata.Document, len(docs))
	for i, d := range docs {
		parsed[i], _ = formdata.ParseDocument([]byte(d))
	}
	var wg sync.WaitGroup
	for g := range 16 {
		wg.Go(func() {
			for n := range 50 {
				i := (g + n) % len(docs)
				doc := parsed[i].Clone()
				if got := fmt.Sprint(v.Validate(doc, "nb")); got != want[i] {
					t.Errorf("goroutine %d: got %s, want %s", g, got, want[i])
					return
				}
			}
		})
	}
	wg.Wait()
	if !reflect.DeepEqual(v.Warnings(), []string(nil)) && len(v.Warnings()) != 0 {
		t.Errorf("warnings: %q", v.Warnings())
	}
}

// One validation has one time budget for all its pattern matches, however many values a backtracking pattern
// meets. Values left when it is spent get no issue, and the error says how many there were.
func TestPatternBudgetIsPerValidation(t *testing.T) {
	const schema = `{"type": "object", "properties": {
		"rows": {"type": "array", "items": {"type": "string", "pattern": "^(a+)+$"}},
		"kort": {"type": "string", "maxLength": 2}}}`
	const rows = 20
	slow := `"` + strings.Repeat("a", 40) + `!"` // each match runs into matchTimeout
	data := `{"kort": "abc", "rows": [` + strings.Repeat(slow+",", rows-1) + slow + `]}`
	doc, err := formdata.ParseDocument([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	count := func(issues []validation.Issue, code string) int {
		n := 0
		for _, i := range issues {
			if i.Code == code {
				n++
			}
		}
		return n
	}

	t.Run("budget", func(t *testing.T) {
		v := compileT(t, schema, WithPatternBudget(50*time.Millisecond))
		start := time.Now()
		issues, err := v.ValidateContext(context.Background(), doc, "nb")
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Errorf("took %v", elapsed)
		}
		if !errors.Is(err, ErrPatternBudget) || !strings.Contains(err.Error(), "values not checked against their pattern") {
			t.Errorf("err = %v", err)
		}
		if n := count(issues, "pattern"); n > 1 {
			t.Errorf("%d pattern issues after the budget was spent", n)
		}
		if count(issues, "maxLength") != 1 {
			t.Errorf("the other keywords are not checked: %v", issues)
		}
	})
	t.Run("default budget", func(t *testing.T) {
		v := compileT(t, schema)
		start := time.Now()
		_ = v.Validate(doc, "nb")
		if elapsed := time.Since(start); elapsed > PatternBudget+2*time.Second {
			t.Errorf("took %v", elapsed)
		}
	})
	t.Run("cancelled context", func(t *testing.T) {
		v := compileT(t, schema)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		issues, err := v.ValidateContext(ctx, doc, "nb")
		if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), fmt.Sprintf("%d values", rows)) {
			t.Errorf("err = %v", err)
		}
		if count(issues, "pattern") != 0 || count(issues, "maxLength") != 1 {
			t.Errorf("issues %v", issues)
		}
	})
	t.Run("within the budget", func(t *testing.T) {
		v := compileT(t, schema)
		ok, _ := formdata.ParseDocument([]byte(`{"rows": ["aaa", "b"]}`))
		issues, err := v.ValidateContext(context.Background(), ok, "nb")
		if err != nil || count(issues, "pattern") != 1 {
			t.Errorf("%v, %v", issues, err)
		}
	})
}
