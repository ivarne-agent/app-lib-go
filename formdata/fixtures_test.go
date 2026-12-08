package formdata

import "testing"

// skjemaSchema mirrors the Skjema model of the .NET source generator tests (SourceGenerator.Integration.Tests):
// a list of rows with a nested object and a nested list, lists of scalars, and kebab-case property names.
const skjemaSchema = `{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "properties": {
    "skjemanummer": {"type": "string"},
    "skjemaversjon": {"type": "string"},
    "skjemainnhold": {"type": "array", "items": {"$ref": "#/$defs/SkjemaInnhold"}},
    "eierAdresse": {"$ref": "#/$defs/Adresse"}
  },
  "$defs": {
    "SkjemaInnhold": {
      "type": "object",
      "properties": {
        "navn": {"type": "string"},
        "alder": {"type": "integer"},
        "deltar": {"type": "boolean"},
        "belop": {"type": ["number", "null"]},
        "adresse": {"$ref": "#/$defs/Adresse"},
        "tidligere-adresse": {"type": "array", "items": {"$ref": "#/$defs/Adresse"}},
        "withListOfInt": {"type": "array", "items": {"type": "integer"}}
      }
    },
    "Adresse": {
      "type": "object",
      "properties": {
        "gate": {"type": "string"},
        "postnummer": {"type": "integer"},
        "poststed": {"type": ["string", "null"]},
        "tags": {"type": "array", "items": {"type": "string"}}
      }
    }
  }
}`

// skjemaData is the document of the .NET tests CreateTestSkjema.
const skjemaData = `{
  "skjemanummer": "1243",
  "skjemaversjon": "x4",
  "skjemainnhold": [
    {"navn": "navn", "alder": 42, "deltar": true},
    {"navn": "navn2", "alder": 43, "deltar": false,
     "adresse": {"gate": "gate", "postnummer": 1234},
     "tidligere-adresse": [
       {"gate": "gate1", "postnummer": 1235},
       {"gate": "gate2", "postnummer": 1236, "tags": ["tag1", "tag2"]}
     ]},
    null
  ],
  "eierAdresse": {"gate": "owner street", "postnummer": 5000}
}`

func mustSchema(t testing.TB, src string) *Schema {
	t.Helper()
	s, err := ParseSchema("model", []byte(src))
	if err != nil {
		t.Fatalf("ParseSchema: %v", err)
	}
	return s
}

func mustDoc(t testing.TB, src string, opts ...Option) *Document {
	t.Helper()
	d, err := ParseDocument([]byte(src), opts...)
	if err != nil {
		t.Fatalf("ParseDocument: %v", err)
	}
	return d
}

// skjema returns the test document with the test schema, optionally strict.
func skjema(t testing.TB, strict bool) *Document {
	t.Helper()
	return mustDoc(t, skjemaData, WithSchema(mustSchema(t, skjemaSchema)), WithStrict(strict))
}
