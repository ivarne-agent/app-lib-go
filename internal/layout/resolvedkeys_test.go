package layout

import (
	"reflect"
	"testing"

	"altinn.studio/app-lib-go/formdata"
)

const resolvedKeysData = `{
	"name": "Ola",
	"nothing": null,
	"form": {"inner": {"x": 1}},
	"people": [
		{"number": 1, "names": [{"name": "a"}, {"name": "b"}]},
		null,
		{"number": 3, "names": []},
		{"number": 4, "names": [null, {"name": "c"}]}
	]
}`

const resolvedKeysSchema = `{
	"type": "object",
	"properties": {
		"name": {"type": "string"},
		"form": {"$ref": "#/$defs/Form"},
		"people": {"type": "array", "items": {"$ref": "#/$defs/Person"}}
	},
	"$defs": {
		"Form": {"type": "object", "properties": {"inner": {"type": "object", "properties": {"x": {"type": "integer"}}}}},
		"Person": {"type": "object", "properties": {
			"number": {"type": "integer"},
			"names": {"type": "array", "items": {"type": "object", "properties": {"name": {"type": "string"}}}}
		}}
	}
}`

func TestResolvedKeys(t *testing.T) {
	tests := []struct {
		name, data, field string
		schema            bool
		want              []string
	}{
		{"plain field", resolvedKeysData, "name", false, []string{"name"}},
		{"nested object", resolvedKeysData, "form.inner.x", false, []string{"form.inner.x"}},
		{"null field", resolvedKeysData, "nothing", false, []string{"nothing"}},
		{"missing field", resolvedKeysData, "missing", false, nil},
		{"missing parent", resolvedKeysData, "missing.x", false, nil},
		{"under null without schema", resolvedKeysData, "nothing.x", false, nil},
		{"list at the end is the list", resolvedKeysData, "people", false, []string{"people"}},
		{"empty index gives every row", resolvedKeysData, "people[]", false, []string{"people[0]", "people[2]", "people[3]"}},
		{"row index", resolvedKeysData, "people[2]", false, []string{"people[2]"}},
		{"row index beyond the list", resolvedKeysData, "people[9]", false, nil},
		{"null row", resolvedKeysData, "people[1].number", false, nil},
		{"through rows", resolvedKeysData, "people.number", false, []string{"people[0].number", "people[2].number", "people[3].number"}},
		{"nested rows", resolvedKeysData, "people.names.name", false,
			[]string{"people[0].names[0].name", "people[0].names[1].name", "people[3].names[1].name"}},
		{"explicit outer index", resolvedKeysData, "people[0].names.name", false,
			[]string{"people[0].names[0].name", "people[0].names[1].name"}},
		{"inner list at the end", resolvedKeysData, "people.names", false,
			[]string{"people[0].names", "people[2].names", "people[3].names"}},
		{"index on a scalar is dropped", resolvedKeysData, "name[0]", false, []string{"name"}},

		{"schema: missing field", `{}`, "name", true, []string{"name"}},
		{"schema: under missing object", `{}`, "form.inner.x", true, []string{"form.inner.x"}},
		{"schema: not in schema", resolvedKeysData, "nothing", true, nil},
		{"schema: missing list", `{}`, "people.number", true, nil},
		{"schema: list at the end", `{}`, "people", true, []string{"people"}},
		{"schema: rows", resolvedKeysData, "people.names.name", true,
			[]string{"people[0].names[0].name", "people[0].names[1].name", "people[3].names[1].name"}},
	}
	sc, err := formdata.ParseSchema("default", []byte(resolvedKeysSchema))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opts []formdata.Option
			data := tt.data
			if tt.schema {
				opts = append(opts, formdata.WithSchema(sc))
				if data == resolvedKeysData {
					data = `{"name": "Ola", "form": {"inner": {"x": 1}}, "people": [
						{"number": 1, "names": [{"name": "a"}, {"name": "b"}]}, null,
						{"number": 3, "names": []}, {"number": 4, "names": [null, {"name": "c"}]}]}`
				}
			}
			doc, err := formdata.ParseDocument([]byte(data), opts...)
			if err != nil {
				t.Fatal(err)
			}
			got, err := resolvedKeys(doc, tt.field)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolvedKeysErrors(t *testing.T) {
	doc, err := formdata.ParseDocument([]byte(`{"a": [1]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"", "a..b", "a[x]", "a[-1]", "a[+1]", "[1]"} {
		if _, err := resolvedKeys(doc, field); err == nil {
			t.Errorf("%q: no error", field)
		}
	}
}

func TestStateResolvedKeys(t *testing.T) {
	s, _ := mustState(t, groupsLayout, groupsData)
	got, err := s.ResolvedKeys(DataReference{DataElementID: "d1", Field: "Bedrifter.Ansatte.Navn"})
	if err != nil {
		t.Fatal(err)
	}
	want := []DataReference{
		{"d1", "Bedrifter[0].Ansatte[0].Navn"},
		{"d1", "Bedrifter[1].Ansatte[0].Navn"},
		{"d1", "Bedrifter[1].Ansatte[1].Navn"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if _, err := s.ResolvedKeys(DataReference{DataElementID: "nope", Field: "a"}); err == nil {
		t.Error("unknown data element: no error")
	}
}
