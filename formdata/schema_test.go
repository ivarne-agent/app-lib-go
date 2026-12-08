package formdata

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSchemaTypes(t *testing.T) {
	s := mustSchema(t, skjemaSchema)
	root := s.Root()
	if root.Kind() != KindObject || s.Name() != "model" {
		t.Fatalf("root = %v %q", root.Kind(), s.Name())
	}
	if got := strings.Join(root.Properties(), ","); got != "skjemanummer,skjemaversjon,skjemainnhold,eierAdresse" {
		t.Errorf("Properties = %s", got)
	}
	lookups := []struct {
		path     string
		kind     Kind
		nullable bool
		rowList  bool
	}{
		{"skjemanummer", KindString, false, false},
		{"skjemainnhold", KindArray, false, true},
		{"skjemainnhold[3]", KindObject, false, false},
		{"skjemainnhold[3].alder", KindInteger, false, false},
		{"skjemainnhold.deltar", KindBoolean, false, false}, // no completion in Lookup: the type is the same
		{"skjemainnhold[0].belop", KindNumber, true, false},
		{"skjemainnhold[0].withListOfInt", KindArray, false, false},
		{"skjemainnhold[0].withListOfInt[0]", KindInteger, false, false},
		{"/skjemainnhold/0/tidligere-adresse/1/tags/-", KindString, false, false},
		{"/skjemainnhold/0/tidligere-adresse/1/poststed", KindString, true, false},
		{"eierAdresse", KindObject, false, false},
		{"", KindObject, false, false},
	}
	for _, tt := range lookups {
		p, err := Parse(tt.path)
		if err != nil {
			t.Fatal(err)
		}
		typ, err := s.Lookup(p)
		if err != nil {
			t.Errorf("Lookup(%q): %v", tt.path, err)
			continue
		}
		if typ.Kind() != tt.kind || typ.Nullable() != tt.nullable || typ.IsRowList() != tt.rowList {
			t.Errorf("Lookup(%q) = %v nullable=%v rowList=%v", tt.path, typ.Kind(), typ.Nullable(), typ.IsRowList())
		}
	}
	if typ, _ := s.Lookup(Path{}.Child("skjemainnhold")); typ.Elem() == nil || typ.Elem().Kind() != KindObject {
		t.Error("Elem of a list")
	}
	if root.Elem() != nil {
		t.Error("Elem of an object")
	}
	if _, ok := root.Property("nope"); ok {
		t.Error("Property(nope)")
	}

	errs := []struct{ path, msg string }{
		{"skjemanummer.x", `"skjemanummer" is a string and has no children`},
		{"skjemainnhold[0].navn.x", `"skjemainnhold[0].navn" is a string`},
		{"skjemainnhold[0].aldr", `did you mean "alder"`},
		{"eierAdresse[0]", ""}, // an index into an object: the type has no place for it
		{"x", `the root has no property "x"`},
	}
	for _, tt := range errs {
		p, _ := Parse(tt.path)
		_, err := s.Lookup(p)
		if !errors.Is(err, ErrNotInSchema) {
			t.Errorf("Lookup(%q) = %v", tt.path, err)
			continue
		}
		if tt.msg != "" && !strings.Contains(err.Error(), tt.msg) {
			t.Errorf("Lookup(%q): %v does not contain %q", tt.path, err, tt.msg)
		}
	}
}

func TestSchemaGeneratorShapes(t *testing.T) {
	// The shapes Altinn Studio's generator emits: a root oneOf with a $ref, definitions with and without a type,
	// nullable types written as a type list, and a nullable $ref as oneOf with null.
	src := `{
	  "$schema": "https://json-schema.org/draft/2020-12/schema",
	  "$id": "schema.json",
	  "@xsdRootElement": "Skjema",
	  "type": "object",
	  "oneOf": [{"$ref": "#/$defs/Skjema"}],
	  "$defs": {
	    "Skjema": {
	      "properties": {
	        "Navn": {"@xsdType": "string", "type": "string", "@xsdMinOccurs": 1},
	        "Mellomnavn": {"type": ["string", "null"]},
	        "Adresse": {"$ref": "#/$defs/Adresse", "@xsdMinOccurs": 1},
	        "ValgfriAdresse": {"oneOf": [{"type": "null"}, {"$ref": "#/$defs/Adresse"}]},
	        "AllOfAdresse": {"allOf": [{"$ref": "#/$defs/Adresse"}], "type": ["object", "null"]},
	        "Fnr": {"$ref": "#/$defs/fodselsnummer"},
	        "Liste": {"type": "array", "items": {"$ref": "#/$defs/Adresse"}},
	        "Fri": {},
	        "Blandet": {"oneOf": [{"type": "string"}, {"type": "integer"}]},
	        "Barn": {"$ref": "#/$defs/Person"},
	        "Tuppel": {"type": "array", "items": [{"type": "string"}]},
	        "Ukjent": {"type": "foo"}
	      },
	      "required": ["Navn"]
	    },
	    "Adresse": {"properties": {"Gate": {"type": "string"}, "Nr": {"type": "integer"}}},
	    "fodselsnummer": {"type": "string", "pattern": "^[0-9]{11}$"},
	    "Person": {"type": "object", "properties": {"Navn": {"type": "string"}, "Barn": {"type": "array", "items": {"$ref": "#/$defs/Person"}}}}
	  }
	}`
	s := mustSchema(t, src)
	get := func(path string) *Type {
		t.Helper()
		p, _ := Parse(path)
		typ, err := s.Lookup(p)
		if err != nil {
			t.Fatalf("Lookup(%q): %v", path, err)
		}
		return typ
	}
	tests := []struct {
		path     string
		kind     Kind
		nullable bool
	}{
		{"Navn", KindString, false},
		{"Mellomnavn", KindString, true},
		{"Adresse", KindObject, false},
		{"Adresse.Nr", KindInteger, false},
		{"ValgfriAdresse", KindObject, true},
		{"ValgfriAdresse.Gate", KindString, false},
		{"AllOfAdresse", KindObject, true},
		{"AllOfAdresse.Nr", KindInteger, false},
		{"Fnr", KindString, false},
		{"Liste", KindArray, false},
		{"Fri", KindAny, false},
		{"Blandet", KindAny, false},
		{"Tuppel", KindArray, false},
		{"Ukjent", KindAny, false},
		{"/Barn/Barn/0/Barn/0/Navn", KindString, false}, // a recursive schema
	}
	for _, tt := range tests {
		typ := get(tt.path)
		if typ.Kind() != tt.kind || typ.Nullable() != tt.nullable {
			t.Errorf("%s = %v nullable=%v, want %v %v", tt.path, typ.Kind(), typ.Nullable(), tt.kind, tt.nullable)
		}
	}
	// A type the schema does not constrain accepts any path below it
	if get("Fri.a.b[3]").Kind() != KindAny {
		t.Error("below Any")
	}
	if KindAny.String() != "any" || KindBoolean.String() != "boolean" || KindNumber.String() != "number" || KindObject.String() != "object" {
		t.Error("Kind.String")
	}
}

func TestSchemaRootNode(t *testing.T) {
	s := mustSchema(t, `{"info":{"rootNode":"melding"},"type":"object","properties":{"melding":{"$ref":"#/definitions/M"}},"definitions":{"M":{"type":"object","properties":{"x":{"type":"string"}}}}}`)
	if _, ok := s.Root().Property("x"); !ok {
		t.Error("rootNode was not unwrapped")
	}
	s = mustSchema(t, `{"info":{"rootNode":"missing"},"properties":{"a":{"type":"string"}}}`)
	if _, ok := s.Root().Property("a"); !ok {
		t.Error("an unknown rootNode must leave the root alone")
	}
}

func TestParseSchemaErrors(t *testing.T) {
	for name, src := range map[string]string{
		"not json":        `{`,
		"not an object":   `[]`,
		"external ref":    `{"properties":{"a":{"$ref":"other.json#/x"}}}`,
		"dangling ref":    `{"properties":{"a":{"$ref":"#/$defs/nope"}}}`,
		"non-pointer ref": `{"properties":{"a":{"$ref":"#foo"}}}`,
		"bad escape":      `{"properties":{"a":{"$ref":"#/~2"}}}`,
		"bad percent":     `{"properties":{"a":{"$ref":"#/%zz"}}}`,
	} {
		if _, err := ParseSchema("m", []byte(src)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	deep := strings.Repeat(`{"properties":{"a":`, 300) + `{}` + strings.Repeat(`}}`, 300)
	if _, err := ParseSchema("m", []byte(deep)); err == nil {
		t.Error("a deeply nested schema is accepted")
	}
	// A reference into an array and into the root
	if _, err := ParseSchema("m", []byte(`{"allOf":[{"type":"string"}],"properties":{"a":{"$ref":"#/allOf/0"},"b":{"$ref":"#"}}}`)); err != nil {
		t.Errorf("array and root refs: %v", err)
	}
	if _, err := ParseSchema("m", []byte(`{"properties":{"a":{"$ref":"#/allOf/7"}},"allOf":[]}`)); err == nil {
		t.Error("ref beyond an array")
	}
	if _, err := ParseSchema("m", []byte(`{"properties":{"a":{"$ref":"#/type/x"}},"type":"object"}`)); err == nil {
		t.Error("ref through a string")
	}
}

func TestClosest(t *testing.T) {
	names := []string{"alder", "navn", "adresse", "postnummer"}
	tests := map[string]string{
		"aldr": "alder", "Alder": "alder", "navnn": "navn", "adress": "adresse", "postnumer": "postnummer",
		"zzzz": "", "alder": "", "": "", "x": "",
	}
	for in, want := range tests {
		if got := closest(in, names); got != want {
			t.Errorf("closest(%q) = %q, want %q", in, got, want)
		}
	}
	if got := closest("a", nil); got != "" {
		t.Errorf("no candidates: %q", got)
	}
	if editDistance("kitten", "sitting") != 3 || editDistance("", "abc") != 3 || editDistance("æøå", "aoa") != 3 {
		t.Error("editDistance")
	}
}

// TestRealSchemas loads every schema of the apps and templates available on this machine. It checks that the
// generator's shapes are accepted, not what they mean.
func TestRealSchemas(t *testing.T) {
	var files []string
	for _, pattern := range []string{
		"../examples/*/App/models/*.schema.json",
		"/home/agent/code/apps/*/App/models/*.schema.json",
		"/home/agent/code/altinn-studio/src/App/template/*/src/App/models/*.schema.json",
	} {
		m, _ := filepath.Glob(pattern)
		files = append(files, m...)
	}
	if len(files) == 0 {
		t.Skip("no schema files on this machine")
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s, err := ParseSchema(filepath.Base(f), data)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		if s.Root().Kind() != KindObject {
			t.Errorf("%s: root is %v", f, s.Root().Kind())
		}
		if len(s.Root().Properties()) == 0 {
			t.Errorf("%s: root has no properties", f)
		}
	}
}
