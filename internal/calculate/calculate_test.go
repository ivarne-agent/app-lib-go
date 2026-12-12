package calculate_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/calculate"
	"altinn.studio/app-lib-go/internal/layout"
)

const elementID = "0f1e0000-0000-4000-8000-000000000001"

const schemaJSON = `{
  "type": "object",
  "properties": {
    "text": {"type": "string"},
    "decimal": {"type": "number"},
    "integer": {"type": "integer"},
    "object": {"type": "object", "properties": {"text": {"type": "string"}}},
    "rows": {"type": "array", "items": {"type": "object", "properties": {"text": {"type": "string"}, "total": {"type": "number"}}}},
    "any": {}
  }
}`

// data is one form data element of type "default" and no layouts.
type data struct {
	inst *instance.Instance
	doc  *formdata.Document
}

func (d *data) Instance() *instance.Instance { return d.inst }
func (d *data) FormData(id string) (*formdata.Document, error) {
	if id != elementID {
		return nil, errors.New("no such data element")
	}
	return d.doc, nil
}
func (d *data) DataType(id string) (layout.DataType, bool) {
	return layout.DataType{ID: id, MaxCount: 1, HasAppLogic: true}, id == "default"
}
func (d *data) TextResources(string) ([]layout.TextResource, error) { return nil, nil }
func (d *data) FrontendSettings() map[string]string                 { return nil }
func (d *data) Language() string                                    { return "nb" }
func (d *data) GatewayAction() string                               { return "" }
func (d *data) TimeZone() *time.Location                            { return time.UTC }

func newState(t *testing.T, content string, schema bool, opts ...formdata.Option) (*layout.State, *formdata.Document) {
	t.Helper()
	if schema {
		sc, err := formdata.ParseSchema("default", []byte(schemaJSON))
		if err != nil {
			t.Fatal(err)
		}
		opts = append(opts, formdata.WithSchema(sc))
	}
	doc, err := formdata.ParseDocument([]byte(content), opts...)
	if err != nil {
		t.Fatal(err)
	}
	d := &data{inst: &instance.Instance{ID: "1/2", AppID: "org/app",
		Data: []instance.DataElement{{ID: elementID, DataType: "default"}}}, doc: doc}
	return layout.NewState(nil, d), doc
}

func TestParse(t *testing.T) {
	for _, tc := range []struct {
		name, json string
		fields     []string // the fields parsed, or
		err        string   // a part of the error
	}{
		{name: "list", json: `{"calculations":[{"field":"a","expression":1},{"field":"rows[].b","expression":["argv",0]}]}`,
			fields: []string{"a", "rows[].b"}},
		{name: "names in any case, the last of duplicates, unknown properties",
			json:   `{"$schema":"x","Calculations":[{"FIELD":"x","Field":"a","Expression":"v","other":1}]}`,
			fields: []string{"a"}},
		{name: "empty list", json: `{"calculations":[]}`, fields: []string{}},
		{name: "empty", json: ``, err: "empty"},
		{name: "not JSON", json: `{`, err: "not valid JSON"},
		{name: "null", json: `null`, err: "The calculation configuration is null"},
		{name: "list root", json: `[]`, err: "array, not an object"},
		{name: "v8", json: `{"calculations":{"a":{"expression":1}}}`, err: "v8 format"},
		{name: "first calculations decides the format", json: `{"calculations":{},"CALCULATIONS":[]}`, err: "v8 format"},
		{name: "missing", json: `{}`, err: "missing required properties including: 'calculations'"},
		{name: "calculations null", json: `{"calculations":null}`, err: `"calculations" must be an array`},
		{name: "null item", json: `{"calculations":[null]}`, err: `"calculations" must not contain null`},
		{name: "item not an object", json: `{"calculations":[1]}`, err: "must be an object"},
		{name: "no field", json: `{"calculations":[{"expression":1}]}`, err: "'field'"},
		{name: "no expression", json: `{"calculations":[{"field":"a"}]}`, err: "'expression'"},
		{name: "blank field", json: `{"calculations":[{"field":" ","expression":1}]}`, err: `"field" must be a non-empty string`},
		{name: "null field", json: `{"calculations":[{"field":null,"expression":1}]}`, err: `"field" must be a non-empty string`},
		{name: "field not a string", json: `{"calculations":[{"field":1,"expression":1}]}`, err: `"field" must be a string`},
		{name: "malformed index", json: `{"calculations":[{"field":"a[x].b","expression":1}]}`, err: "invalid field"},
		{name: "empty part", json: `{"calculations":[{"field":"a..b","expression":1}]}`, err: "invalid field"},
		{name: "null expression", json: `{"calculations":[{"field":"a","expression":null}]}`, err: `"expression" must not be null`},
		{name: "object expression", json: `{"calculations":[{"field":"a","expression":{}}]}`, err: "the expression of a"},
		{name: "empty expression", json: `{"calculations":[{"field":"a","expression":[]}]}`, err: "the expression of a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := calculate.Parse([]byte(tc.json))
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("error %v, want %q", err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			fields := []string{}
			for _, c := range cfg.Calculations() {
				fields = append(fields, c.Field)
			}
			if strings.Join(fields, ",") != strings.Join(tc.fields, ",") {
				t.Errorf("fields %v, want %v", fields, tc.fields)
			}
		})
	}
}

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name         string
		data         string
		noSchema     bool
		strict       bool
		calculations string
		want         map[string]string // path: JSON of the value afterwards
		events       []string          // "level field: part of the message"
	}{
		{
			// Without a schema a field is resolved from the data, so "new" must be there.
			name: "without a schema the value is written as it is", noSchema: true,
			data:         `{"text":"a","new":null}`,
			calculations: `[{"field":"text","expression":5},{"field":"new","expression":["list",1,"x"]}]`,
			want:         map[string]string{"text": `5`, "new": `[1,"x"]`},
		},
		{
			name:         "a field the schema does not constrain takes the value as it is",
			data:         `{}`,
			calculations: `[{"field":"any","expression":["list",true,2]}]`,
			want:         map[string]string{"any": `[true,2]`},
		},
		{
			name:         "numbers beyond the field type",
			data:         `{"decimal":1,"integer":1}`,
			calculations: `[{"field":"decimal","expression":"1e29"},{"field":"integer","expression":1e19},{"field":"text","expression":1e21}]`,
			want:         map[string]string{"decimal": `1`, "integer": `1`, "text": `"1E+21"`},
			events: []string{
				"warning decimal: Could not set calculated value for field decimal in data element " + elementID,
				"warning integer: field integer",
			},
		},
		{
			name:         "a large number is written in plain notation",
			data:         `{}`,
			calculations: `[{"field":"decimal","expression":1e21},{"field":"integer","expression":"-12"}]`,
			want:         map[string]string{"decimal": `1000000000000000000000`, "integer": `-12`},
		},
		{
			name:         "an evaluation error names the field and carries the error",
			data:         `{"rows":[{"text":"a"},{"text":"b"}]}`,
			calculations: `[{"field":"rows.total","expression":["plus",["dataModel","rows.text"],1]}]`,
			want:         map[string]string{"rows[0].total": `null`},
			events: []string{
				"error rows[0].total: Error while evaluating calculation for field rows[0].total",
				"error rows[1].total: Error while evaluating calculation for field rows[1].total",
			},
		},
		{
			name:         "an object result sets the id of the row it is calculated for",
			data:         `{"rows":[{"altinnRowId":"a0000000-0000-4000-8000-000000000001","text":"a"}]}`,
			calculations: `[{"field":"rows[]","expression":["object","altinnRowId"," A0000000-0000-4000-8000-00000000000B ","total",1]}]`,
			want:         map[string]string{"rows": `[{"altinnRowId":"a0000000-0000-4000-8000-00000000000b","text":"a","total":1}]`},
		},
		{
			name:         "an id on an object that is not a row is not written",
			data:         `{}`,
			calculations: `[{"field":"object","expression":["object","altinnRowId","a0000000-0000-4000-8000-000000000001","text","t"]}]`,
			want:         map[string]string{"object": `{"text":"t"}`},
			events:       []string{"warning object: field object.altinnRowId"},
		},
		{
			name:         "a list of objects for a field that is not a list",
			data:         `{"text":"a"}`,
			calculations: `[{"field":"text","expression":["list",["object","x",1]]},{"field":"object","expression":["list",["object","text","x"]]}]`,
			want:         map[string]string{"text": `"a"`, "object": `null`},
			events: []string{
				"warning text: The result is a list of objects, and the rows of the field cannot be set to objects",
				"warning object: field object in data element",
			},
		},
		{
			name:         "current rows are matched by an id in any form a Guid reads",
			data:         `{"rows":[{"altinnRowId":"{a0000000-0000-4000-8000-000000000001}","text":"a"},{"altinnRowId":"a0000000000040008000000000000002","text":"b"}]}`,
			calculations: `[{"field":"rows","expression":["list",["object","altinnRowId","a0000000-0000-4000-8000-000000000002","total",2],["object","altinnRowId","a0000000-0000-4000-8000-000000000001","total",1]]}]`,
			want: map[string]string{
				"rows[0].text": `"b"`, "rows[0].total": `2`, "rows[1].text": `"a"`, "rows[1].total": `1`,
			},
		},
		{
			// TryGetProperty matches the name exactly, so rows with AltinnRowId have no id and merge by position.
			name:         "an id in another case does not match rows by id",
			data:         `{"rows":[{"altinnRowId":"a0000000-0000-4000-8000-000000000001","text":"a"},{"altinnRowId":"a0000000-0000-4000-8000-000000000002","text":"b"}]}`,
			calculations: `[{"field":"rows","expression":["list",["object","AltinnRowId","a0000000-0000-4000-8000-000000000002","total",2],["object","AltinnRowId","a0000000-0000-4000-8000-000000000001","total",1]]}]`,
			want: map[string]string{"rows": `[{"altinnRowId":"a0000000-0000-4000-8000-000000000001","text":"a","total":2},` +
				`{"altinnRowId":"a0000000-0000-4000-8000-000000000002","text":"b","total":1}]`},
			events: []string{"warning rows: field rows[0].AltinnRowId", "warning rows: field rows[1].AltinnRowId"},
		},
		{
			name: "a strict document reports unknown keys as warnings", strict: true,
			data:         `{}`,
			calculations: `[{"field":"object","expression":["object","nope",1,"text","t"]}]`,
			want:         map[string]string{"object.text": `"t"`},
			events:       []string{"warning object: field object.nope"},
		},
		{
			name:         "a result of an expression in a row reads the row",
			data:         `{"rows":[{"text":"a"},{"text":"b"}]}`,
			calculations: `[{"field":"rows.total","expression":["if",["equals",["dataModel","rows.text"],"b"],2,"else",1]}]`,
			want:         map[string]string{"rows[0].total": `1`, "rows[1].total": `2`},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var opts []formdata.Option
			if tc.strict {
				opts = append(opts, formdata.WithStrict(true), formdata.WithReport(func(err error) { t.Errorf("report: %v", err) }))
			}
			state, doc := newState(t, tc.data, !tc.noSchema, opts...)
			cfg, err := calculate.Parse([]byte(`{"calculations":` + tc.calculations + `}`))
			if err != nil {
				t.Fatal(err)
			}
			var events []calculate.Event
			if err := cfg.Run(state, elementID, func(e calculate.Event) { events = append(events, e) }); err != nil {
				t.Fatal(err)
			}
			for path, want := range tc.want {
				v := doc.Get(path)
				if !v.Exists() {
					t.Errorf("%s is missing, want %s", path, want)
					continue
				}
				if got := mustCompact(t, string(v.JSON())); got != mustCompact(t, want) {
					t.Errorf("%s = %s, want %s", path, got, want)
				}
			}
			if len(events) != len(tc.events) {
				t.Errorf("events %v, want %v", events, tc.events)
			}
			for i, want := range tc.events {
				if i >= len(events) {
					break
				}
				e := events[i]
				level, rest, _ := strings.Cut(want, " ")
				field, msg, _ := strings.Cut(rest, ": ")
				if e.Level.String() != level || e.Field != field || !strings.Contains(e.String(), msg) {
					t.Errorf("event %d is %s %s: %s, want %s", i, e.Level, e.Field, e, want)
				}
				if e.Level == calculate.LevelError && strings.HasPrefix(e.Message, "Error while evaluating") && e.Err == nil {
					t.Errorf("event %d has no error", i)
				}
			}
		})
	}
}

func mustCompact(t *testing.T, s string) string {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func TestRunErrors(t *testing.T) {
	cfg, err := calculate.Parse([]byte(`{"calculations":[{"field":"text","expression":"a"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	state, _ := newState(t, `{}`, true)
	if err := cfg.Run(state, "not-there", nil); err == nil {
		t.Error("no error for form data that cannot be read")
	}
	// A nil log is allowed.
	if err := cfg.Run(state, elementID, nil); err != nil {
		t.Error(err)
	}
}

// FuzzRun checks that no calculation file and no data makes Run panic.
func FuzzRun(f *testing.F) {
	f.Add(`{"rows":[{"text":"a"}]}`, `[{"field":"rows","expression":["list",["object","total",1],null]}]`)
	f.Add(`{"object":{"text":"a"}}`, `[{"field":"object","expression":["object","text",["list",1]]}]`)
	f.Add(`{}`, `[{"field":"rows[0].text","expression":"x"}]`)
	f.Fuzz(func(t *testing.T, content, calculations string) {
		cfg, err := calculate.Parse([]byte(`{"calculations":` + calculations + `}`))
		if err != nil {
			return
		}
		sc, _ := formdata.ParseSchema("default", []byte(schemaJSON))
		doc, err := formdata.ParseDocument([]byte(content), formdata.WithSchema(sc))
		if err != nil {
			return
		}
		d := &data{inst: &instance.Instance{ID: "1/2", Data: []instance.DataElement{{ID: elementID, DataType: "default"}}}, doc: doc}
		_ = cfg.Run(layout.NewState(nil, d), elementID, nil)
	})
}
