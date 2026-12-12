package schemavalidation

import (
	"encoding/json"
	"maps"
	"testing"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/validation"
)

// designerSchema is shaped like what Altinn Studio Designer writes: a root oneOf with one $ref, $defs, @xsd
// keywords, totalDigits, nillable values as a type list, as @xsdNillable next to a $ref and as oneOf with null,
// and a repeating group two levels deep.
const designerSchema = `{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "http://altinn-repositories:3000/ttd/app/App/models/model.schema.json",
  "info": {"rootNode": ""},
  "@xsdNamespaces": {"xsd": "http://www.w3.org/2001/XMLSchema"},
  "@xsdRootElement": "Skjema",
  "oneOf": [{"$ref": "#/$defs/Skjema"}],
  "$defs": {
    "Skjema": {
      "type": "object",
      "properties": {
        "navn": {"type": "string", "minLength": 2, "maxLength": 5, "@xsdType": "string"},
        "kode": {"type": "string", "pattern": "^[0-9]+$"},
        "alder": {"type": "integer", "minimum": 18, "maximum": 120, "@xsdType": "int"},
        "belop": {"type": "number", "exclusiveMinimum": 0, "exclusiveMaximum": 1000000.0, "totalDigits": 5, "@xsdType": "decimal"},
        "heltall": {"type": "integer", "totalDigits": 3, "@xsdType": "integer"},
        "andel": {"type": "number", "multipleOf": 0.01},
        "farge": {"type": "string", "enum": ["rod", "gronn", "bla"]},
        "versjon": {"type": "string", "const": "1.0"},
        "dato": {"type": "string", "format": "date", "formatMinimum": "2000-01-01", "formatMaximum": "2030-12-31"},
        "epost": {"type": ["string", "null"], "format": "email"},
        "valgfrittTall": {"type": ["integer", "null"], "minimum": 1},
        "adresse": {"$ref": "#/$defs/Adresse", "@xsdNillable": true},
        "kontakt": {"oneOf": [{"$ref": "#/$defs/Kontakt"}, {"type": "null"}]},
        "alternativ": {"anyOf": [{"type": "string", "maxLength": 3}, {"type": "null"}]},
        "ikke": {"type": "string", "not": {"const": "forbudt"}},
        "unike": {"type": "array", "uniqueItems": true, "items": {"type": "string"}},
        "flagg": {"type": "boolean"},
        "varer": {"type": "array", "minItems": 1, "maxItems": 3, "items": {"$ref": "#/$defs/Vare"}}
      },
      "required": ["navn", "alder"]
    },
    "Adresse": {
      "type": "object",
      "properties": {"postnr": {"type": "string", "pattern": "^[0-9]{4}$", "errorMessage": "postnr.feil"}}
    },
    "Kontakt": {
      "type": "object",
      "additionalProperties": false,
      "properties": {"tlf": {"type": "string", "maxLength": 8}}
    },
    "Vare": {
      "type": "object",
      "additionalProperties": false,
      "properties": {
        "antall": {"type": "integer", "minimum": 1},
        "linjer": {"type": "array", "items": {"$ref": "#/$defs/Linje"}}
      },
      "required": ["antall"]
    },
    "Linje": {"type": "object", "properties": {"tekst": {"type": "string", "maxLength": 3}}}
  }
}`

// want is an issue in both languages.
type want struct {
	field, code, key string
	params           map[string]string
	nb, en           string
}

func compileT(t *testing.T, schema string, opts ...Option) *Validator {
	t.Helper()
	v, err := Compile("test.schema.json", []byte(schema), opts...)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func validateT(t *testing.T, v *Validator, data, language string) []validation.Issue {
	t.Helper()
	doc, err := formdata.ParseDocument([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return v.Validate(doc, language)
}

func checkIssues(t *testing.T, v *Validator, data string, wants []want) {
	t.Helper()
	for _, lang := range []string{"nb", "en"} {
		got := validateT(t, v, data, lang)
		if len(got) != len(wants) {
			t.Errorf("%s: got %d issues, want %d: %+v", lang, len(got), len(wants), got)
			continue
		}
		for i, w := range wants {
			g := got[i]
			desc := w.nb
			if lang == "en" {
				desc = w.en
			}
			if g.Severity != validation.SeverityError || g.Field != w.field || g.Code != w.code ||
				g.CustomTextKey != w.key || !maps.Equal(g.CustomTextParameters, w.params) || g.Description != desc ||
				g.DataElementID != "" || g.Source != "" {
				t.Errorf("%s: issue %d =\n %+v\nwant\n %+v (description %q)", lang, i, g, w, desc)
			}
		}
	}
}

func TestMapping(t *testing.T) {
	v := compileT(t, designerSchema)
	const pat = "validation_errors.pattern"
	wrongNB, wrongEN := "Feil format eller verdi", "Wrong format or value"
	tests := []struct {
		name string
		data string
		want []want
	}{
		{"minLength", `{"navn": "a"}`, []want{{"navn", "minLength", "", map[string]string{"limit": "2"},
			"Bruk 2 eller flere tegn", "Use 2 or more characters"}}},
		{"maxLength", `{"navn": "abcdef"}`, []want{{"navn", "maxLength", "", map[string]string{"limit": "5"},
			"Bruk 5 eller færre tegn", "Use 5 or fewer characters"}}},
		{"pattern", `{"kode": "12a"}`, []want{{"kode", "pattern", pat, map[string]string{"pattern": "^[0-9]+$"}, wrongNB, wrongEN}}},
		{"minimum", `{"alder": 17}`, []want{{"alder", "minimum", "", map[string]string{"limit": "18"},
			"Minste gyldig tall er 18", "Minimum valid number is 18"}}},
		{"maximum", `{"alder": 121}`, []want{{"alder", "maximum", "", map[string]string{"limit": "120"},
			"Største gyldig tall er 120", "Maximum valid number is 120"}}},
		{"exclusiveMinimum", `{"belop": 0}`, []want{{"belop", "exclusiveMinimum", "", map[string]string{"limit": "0"},
			"Minste gyldig tall er 0", "Minimum valid number is 0"}}},
		{"exclusiveMaximum and totalDigits, limit as written", `{"belop": 1000000}`, []want{
			{"belop", "exclusiveMaximum", "", map[string]string{"limit": "1000000.0"},
				"Største gyldig tall er 1000000.0", "Maximum valid number is 1000000.0"},
			{"belop", "totalDigits", pat, map[string]string{"totalDigits": "5"}, wrongNB, wrongEN}}},
		{"totalDigits decimal within", `{"belop": 123.45}`, nil},
		{"totalDigits decimal counts written scale", `{"belop": 123.450}`, []want{
			{"belop", "totalDigits", pat, map[string]string{"totalDigits": "5"}, wrongNB, wrongEN}}},
		{"totalDigits integer", `{"heltall": 1234}`, []want{
			{"heltall", "totalDigits", pat, map[string]string{"totalDigits": "3"}, wrongNB, wrongEN}}},
		{"totalDigits integer, sign not counted", `{"heltall": -123}`, nil},
		{"multipleOf", `{"andel": 0.015}`, []want{{"andel", "multipleOf", "", map[string]string{"multipleOf": "0.01"},
			"The value must be a multiple of 0.01.", "The value must be a multiple of 0.01."}}},
		{"multipleOf exact", `{"andel": 0.3}`, nil},
		{"enum", `{"farge": "gul"}`, []want{{"farge", "enum", "", map[string]string{"allowedValues": "rod, gronn, bla"},
			"Kun verdiene rod, gronn, bla er tillatt", "Only the values rod, gronn, bla are permitted"}}},
		{"const", `{"versjon": "2.0"}`, []want{{"versjon", "const", "", map[string]string{"allowedValue": "1.0"},
			"Kun verdiene 1.0 er tillatt", "Only the values 1.0 are permitted"}}},
		{"format, and no formatMinimum for a value that breaks the format", `{"dato": "1999-13-01"}`, []want{
			{"dato", "format", pat, map[string]string{"format": "date"}, wrongNB, wrongEN}}},
		{"formatMinimum", `{"dato": "1999-12-31"}`, []want{{"dato", "formatMinimum", "", map[string]string{"limit": "2000-01-01"},
			"Minste gyldig verdi er 2000-01-01", "Minimum valid value is 2000-01-01"}}},
		{"formatMaximum", `{"dato": "2031-01-01"}`, []want{{"dato", "formatMaximum", "", map[string]string{"limit": "2030-12-31"},
			"Største gyldig verdi er 2030-12-31", "Maximum valid value is 2030-12-31"}}},
		{"format on a nullable type", `{"epost": "ikke-epost"}`, []want{
			{"epost", "format", pat, map[string]string{"format": "email"}, wrongNB, wrongEN}}},
		{"type", `{"alder": "abc"}`, []want{{"alder", "type", pat, map[string]string{"type": "integer"}, wrongNB, wrongEN}}},
		{"a numeric string is coerced as Ajv does", `{"alder": "20"}`, nil},
		{"the coerced value is checked", `{"alder": "17", "navn": 12345678, "flagg": "true", "farge": true}`, []want{
			{"alder", "minimum", "", map[string]string{"limit": "18"}, "Minste gyldig tall er 18", "Minimum valid number is 18"},
			{"navn", "maxLength", "", map[string]string{"limit": "5"}, "Bruk 5 eller færre tegn", "Use 5 or fewer characters"},
			{"farge", "enum", "", map[string]string{"allowedValues": "rod, gronn, bla"},
				"Kun verdiene rod, gronn, bla er tillatt", "Only the values rod, gronn, bla are permitted"}}},
		{"enum after a type error, as Ajv with allErrors", `{"farge": [1]}`, []want{
			{"farge", "type", pat, map[string]string{"type": "string"}, wrongNB, wrongEN},
			{"farge", "enum", "", map[string]string{"allowedValues": "rod, gronn, bla"},
				"Kun verdiene rod, gronn, bla er tillatt", "Only the values rod, gronn, bla are permitted"}}},
		{"a fraction is not coerced to integer", `{"alder": "20.5"}`, []want{
			{"alder", "type", pat, map[string]string{"type": "integer"}, wrongNB, wrongEN}}},
		{"type list", `{"valgfrittTall": "x"}`, []want{
			{"valgfrittTall", "type", pat, map[string]string{"type": "integer, null"}, wrongNB, wrongEN}}},
		{"minimum on a nullable type", `{"valgfrittTall": 0}`, []want{{"valgfrittTall", "minimum", "", map[string]string{"limit": "1"},
			"Minste gyldig tall er 1", "Minimum valid number is 1"}}},
		{"not", `{"ikke": "forbudt"}`, []want{{"ikke", "not", "", nil, "The value is not allowed.", "The value is not allowed."}}},
		{"uniqueItems", `{"unike": ["a", "b", "a"]}`, []want{{"unike", "uniqueItems", "", nil,
			"Rows 1 and 3 are equal; the rows must be unique.", "Rows 1 and 3 are equal; the rows must be unique."}}},
		{"minItems", `{"varer": []}`, []want{{"varer", "minItems", "", map[string]string{"limit": "1"},
			"Minst 1 rader er påkrevd", "A minimum of 1 rows are required"}}},
		{"maxItems", `{"varer": [{"antall": 1}, {"antall": 1}, {"antall": 1}, {"antall": 1}]}`, []want{
			{"varer", "maxItems", "", map[string]string{"limit": "3"}, "Maks 3 rader er tillatt", "A maximum of 3 rows are permitted"}}},
		{"errorMessage through $ref next to @xsdNillable", `{"adresse": {"postnr": "12"}}`, []want{
			{"adresse.postnr", "pattern", "postnr.feil", nil, "postnr.feil", "postnr.feil"}}},
		{"oneOf with null: the leaf of the other branch", `{"kontakt": {"tlf": "123456789"}}`, []want{
			{"kontakt.tlf", "maxLength", "", map[string]string{"limit": "8"}, "Bruk 8 eller færre tegn", "Use 8 or fewer characters"}}},
		{"anyOf with null: the leaf of the other branch", `{"alternativ": "abcd"}`, []want{
			{"alternativ", "maxLength", "", map[string]string{"limit": "3"}, "Bruk 3 eller færre tegn", "Use 3 or fewer characters"}}},
		{"rows two levels deep", `{"varer": [{"antall": 1, "linjer": [{"tekst": "a"}, {"tekst": "b"}, {"tekst": "abcd"}]}, {"antall": 0}]}`, []want{
			{"varer[0].linjer[2].tekst", "maxLength", "", map[string]string{"limit": "3"}, "Bruk 3 eller færre tegn", "Use 3 or fewer characters"},
			{"varer[1].antall", "minimum", "", map[string]string{"limit": "1"}, "Minste gyldig tall er 1", "Minimum valid number is 1"}}},
		{"valid", `{"navn": "Ola", "kode": "123", "alder": 40, "belop": 12.5, "heltall": 999, "andel": 0.25, "farge": "rod",
			"versjon": "1.0", "dato": "2020-02-29", "epost": "ola@example.no", "valgfrittTall": 3, "adresse": {"postnr": "0150"},
			"kontakt": {"tlf": "12345678"}, "alternativ": "abc", "ikke": "lov", "unike": ["a", "b"], "flagg": true,
			"varer": [{"altinnRowId": "7f2c1d1e-0000-4000-8000-000000000000", "antall": 2, "linjer": []}]}`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkIssues(t, v, tt.data, tt.want) })
	}
}

func TestFilter(t *testing.T) {
	v := compileT(t, designerSchema)
	tests := []struct{ name, data string }{
		{"missing required", `{}`},
		{"null everywhere, the shape of a complete document", `{"navn": null, "kode": null, "alder": null, "belop": null,
			"heltall": null, "andel": null, "farge": null, "versjon": null, "dato": null, "epost": null, "valgfrittTall": null,
			"adresse": null, "kontakt": null, "alternativ": null, "ikke": null, "unike": null, "flagg": null, "varer": null}`},
		{"empty strings", `{"navn": "", "kode": "", "farge": "", "versjon": "", "dato": "", "epost": "", "ikke": "", "alternativ": ""}`},
		{"null in a row", `{"varer": [{"antall": null, "linjer": [{"tekst": null}]}]}`},
		{"altinnRowId and unknown properties with additionalProperties false", `{"kontakt": {"tlf": "1", "x": 1},
			"varer": [{"altinnRowId": "7f2c1d1e-0000-4000-8000-000000000000", "antall": 1, "ukjent": true}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validateT(t, v, tt.data, "nb"); len(got) != 0 {
				t.Errorf("got %+v, want no issues", got)
			}
		})
	}
}

func TestOneOfAnyOf(t *testing.T) {
	v := compileT(t, `{"$schema": "https://json-schema.org/draft/2020-12/schema", "properties": {
		"begge": {"oneOf": [{"type": "integer"}, {"type": "number"}]},
		"ingen": {"oneOf": [{"type": "integer", "minimum": 5}, {"type": "string", "maxLength": 1}]},
		"any": {"anyOf": [{"type": "string", "pattern": "^a"}, {"type": "string", "pattern": "^b"}]},
		"dobbel": {"allOf": [{"$ref": "#/$defs/Kort"}, {"$ref": "#/$defs/Kort"}]},
		"uevaluert": {"type": "object", "properties": {"a": {"type": "string"}}, "unevaluatedProperties": false}
	}, "$defs": {"Kort": {"type": "string", "maxLength": 2}}}`)
	tests := []struct {
		name, data string
		want       []want
	}{
		{"oneOf that two branches match: nothing, as the frontend", `{"begge": 1}`, nil},
		{"oneOf that no branch matches: the leaves", `{"ingen": 2.5}`, []want{
			{"ingen", "type", "validation_errors.pattern", map[string]string{"type": "integer"}, "Feil format eller verdi", "Wrong format or value"},
			{"ingen", "maxLength", "", map[string]string{"limit": "1"}, "Bruk 1 eller færre tegn", "Use 1 or fewer characters"}}},
		{"oneOf with a branch that is valid after coercion", `{"ingen": 2}`, nil},
		{"oneOf, coerced in both branches", `{"ingen": true}`, []want{
			{"ingen", "maxLength", "", map[string]string{"limit": "1"}, "Bruk 1 eller færre tegn", "Use 1 or fewer characters"},
			{"ingen", "minimum", "", map[string]string{"limit": "5"}, "Minste gyldig tall er 5", "Minimum valid number is 5"}}},
		{"anyOf: the leaves, not the wrapper", `{"any": "c"}`, []want{
			{"any", "pattern", "validation_errors.pattern", map[string]string{"pattern": "^a"}, "Feil format eller verdi", "Wrong format or value"},
			{"any", "pattern", "validation_errors.pattern", map[string]string{"pattern": "^b"}, "Feil format eller verdi", "Wrong format or value"}}},
		{"the same definition reached twice: one issue", `{"dobbel": "abc"}`, []want{
			{"dobbel", "maxLength", "", map[string]string{"limit": "2"}, "Bruk 2 eller færre tegn", "Use 2 or fewer characters"}}},
		{"unevaluatedProperties false is not an issue", `{"uevaluert": {"a": "x", "b": 1}}`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkIssues(t, v, tt.data, tt.want) })
	}
}

func TestFieldPaths(t *testing.T) {
	v := compileT(t, `{"$schema": "https://json-schema.org/draft/2020-12/schema", "properties": {
		"varer": {"type": "array", "items": {"properties": {"antall": {"type": "integer", "minimum": 1}}}},
		"a": {"type": "array", "items": {"properties": {"b": {"type": "array", "items": {"properties": {"c": {"type": "string", "maxLength": 1}}}}}}},
		"aar": {"type": "object", "properties": {"2020": {"type": "integer", "minimum": 1}}},
		"med.punktum": {"type": "string", "maxLength": 1},
		"tall": {"type": "array", "items": {"type": "integer", "minimum": 1}}
	}}`)
	tests := []struct{ data, field string }{
		{`{"varer": [{"antall": 1}, {"antall": 0}]}`, "varer[1].antall"},
		{`{"a": [{"b": [{"c": "x"}, {"c": "x"}, {"c": "xy"}]}]}`, "a[0].b[2].c"},
		{`{"aar": {"2020": 0}}`, "aar.2020"},
		{`{"med.punktum": "xy"}`, "/med.punktum"},
		{`{"tall": [1, 0]}`, "tall[1]"},
	}
	for _, tt := range tests {
		got := validateT(t, v, tt.data, "nb")
		if len(got) != 1 || got[0].Field != tt.field {
			t.Errorf("%s: got %+v, want one issue on %q", tt.data, got, tt.field)
		}
	}
}

// TestErrorMessage ports "custom error message" of SchemaValidation.test.tsx and adds the placements the
// frontend reads errorMessage from (the parent schema of the failing keyword) and does not.
func TestErrorMessage(t *testing.T) {
	phone := `{"type": "string", "pattern": "^[0-9]{8}$", "errorMessage": "phoneNumber.error"}`
	frontend := []struct {
		name, schema string
		opts         []Option
	}{
		{"a root property", `{"$schema": "https://json-schema.org/draft/2020-12/schema",
			"properties": {"contact": {"properties": {"phoneNumber": ` + phone + `}}}}`, nil},
		{"a definition without nested $ref", `{"$schema": "https://json-schema.org/draft/2020-12/schema",
			"properties": {"contact": {"$ref": "#/$defs/Contact"}}, "$defs": {"Contact": {"properties": {"phoneNumber": ` + phone + `}}}}`, nil},
		{"a definition with nested $ref", `{"$schema": "https://json-schema.org/draft/2020-12/schema",
			"properties": {"contact": {"$ref": "#/$defs/Contact"}}, "$defs": {"Contact": {"properties": {"phoneNumber": ` + phone + `,
			"address": {"$ref": "#/$defs/Address"}}}, "Address": {"properties": {"street": {"type": "string"}}}}}`, nil},
		{"a definition with nested $ref, validated against a sub schema", `{"info": {"rootNode": "#/definitions/Form"},
			"definitions": {"Form": {"properties": {"contact": {"$ref": "#/definitions/Contact"}}},
			"Contact": {"properties": {"phoneNumber": ` + phone + `, "address": {"$ref": "#/definitions/Address"}}},
			"Address": {"properties": {"street": {"type": "string"}}}}}`, nil},
	}
	for _, tt := range frontend {
		t.Run(tt.name, func(t *testing.T) {
			checkIssues(t, compileT(t, tt.schema, tt.opts...), `{"contact": {"phoneNumber": "123"}}`, []want{
				{"contact.phoneNumber", "pattern", "phoneNumber.error", nil, "phoneNumber.error", "phoneNumber.error"}})
		})
	}

	v := compileT(t, `{"$schema": "https://json-schema.org/draft/2020-12/schema", "properties": {
		"nextToRef": {"$ref": "#/$defs/Kort", "errorMessage": "ignored.error"},
		"object": {"type": "string", "maxLength": 1, "errorMessage": {"maxLength": "x"}},
		"defEntry": {"$ref": "#/$defs/MedTekst"}
	}, "$defs": {"Kort": {"type": "string", "maxLength": 1}, "MedTekst": {"type": "string", "maxLength": 1, "errorMessage": "def.error"}}}`)
	checkIssues(t, v, `{"nextToRef": "ab", "object": "ab", "defEntry": "ab"}`, []want{
		{"nextToRef", "maxLength", "", map[string]string{"limit": "1"}, "Bruk 1 eller færre tegn", "Use 1 or fewer characters"},
		{"object", "maxLength", "", map[string]string{"limit": "1"}, "Bruk 1 eller færre tegn", "Use 1 or fewer characters"},
		{"defEntry", "maxLength", "def.error", nil, "def.error", "def.error"},
	})
}

func TestOrderAndLanguage(t *testing.T) {
	v := compileT(t, `{"$schema": "https://json-schema.org/draft/2020-12/schema", "properties": {
		"a": {"type": "string", "maxLength": 1}, "b": {"type": "string", "maxLength": 1},
		"c": {"type": "array", "items": {"properties": {"z": {"type": "string", "maxLength": 1}, "y": {"type": "string", "maxLength": 1}}}}}}`)
	data := `{"b": "xx", "c": [{"z": "xx", "y": "xx"}, {"y": "xx"}], "a": "xx"}`
	wantFields := []string{"b", "c[0].z", "c[0].y", "c[1].y", "a"}
	for range 20 {
		got := validateT(t, v, data, "nb")
		var fields []string
		for _, is := range got {
			fields = append(fields, is.Field)
		}
		if len(fields) != len(wantFields) {
			t.Fatalf("got %v, want %v", fields, wantFields)
		}
		for i := range fields {
			if fields[i] != wantFields[i] {
				t.Fatalf("got %v, want %v (document order)", fields, wantFields)
			}
		}
	}
	for lang, want := range map[string]string{"nb": "Bruk 1 eller færre tegn", "nn": "Bruk 1 eller færre teikn",
		"en": "Use 1 or fewer characters", "EN": "Use 1 or fewer characters", "de": "Bruk 1 eller færre tegn", "": "Bruk 1 eller færre tegn"} {
		if got := validateT(t, v, `{"a": "xx"}`, lang); len(got) != 1 || got[0].Description != want {
			t.Errorf("language %q: got %+v, want %q", lang, got, want)
		}
	}
}

// TestGoldenJSON checks the JSON the frontend reads, after the runtime has set the data element and source.
func TestGoldenJSON(t *testing.T) {
	v := compileT(t, designerSchema)
	issues := validateT(t, v, `{"kode": "x", "alder": 10, "varer": [{"antall": 0}], "adresse": {"postnr": "1"}}`, "nb")
	for i := range issues {
		issues[i] = issues[i].OnElement("0d9d3d8e-5c2f-4b5a-9d55-111111111111")
		issues[i].Source = "DataAnnotations"
	}
	got, err := json.MarshalIndent(issues, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	const golden = `[
  {
    "severity": 1,
    "dataElementId": "0d9d3d8e-5c2f-4b5a-9d55-111111111111",
    "field": "kode",
    "code": "pattern",
    "description": "Feil format eller verdi",
    "source": "DataAnnotations",
    "customTextKey": "validation_errors.pattern",
    "customTextParameters": {
      "pattern": "^[0-9]+$"
    }
  },
  {
    "severity": 1,
    "dataElementId": "0d9d3d8e-5c2f-4b5a-9d55-111111111111",
    "field": "alder",
    "code": "minimum",
    "description": "Minste gyldig tall er 18",
    "source": "DataAnnotations",
    "customTextParameters": {
      "limit": "18"
    }
  },
  {
    "severity": 1,
    "dataElementId": "0d9d3d8e-5c2f-4b5a-9d55-111111111111",
    "field": "varer[0].antall",
    "code": "minimum",
    "description": "Minste gyldig tall er 1",
    "source": "DataAnnotations",
    "customTextParameters": {
      "limit": "1"
    }
  },
  {
    "severity": 1,
    "dataElementId": "0d9d3d8e-5c2f-4b5a-9d55-111111111111",
    "field": "adresse.postnr",
    "code": "pattern",
    "description": "postnr.feil",
    "source": "DataAnnotations",
    "customTextKey": "postnr.feil"
  }
]`
	if string(got) != golden {
		t.Errorf("got\n%s\nwant\n%s", got, golden)
	}
}
