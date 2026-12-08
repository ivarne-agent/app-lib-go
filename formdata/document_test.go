package formdata

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func jsonOf(t *testing.T, d *Document, path string, rows ...int) string {
	t.Helper()
	v := d.Get(path, rows...)
	if v.Err() != nil {
		t.Fatalf("Get(%q): %v", path, v.Err())
	}
	if !v.Exists() {
		return "<missing>"
	}
	return string(v.JSON())
}

func TestGetThreeStates(t *testing.T) {
	d := mustDoc(t, `{"s":"x","e":"","n":null,"z":0,"list":[{"a":1},null],"o":{}}`)
	tests := []struct {
		path                    string
		exists, isNull, isEmpty bool
	}{
		{"s", true, false, false},
		{"e", true, false, true},
		{"n", true, true, true},
		{"z", true, false, false},
		{"missing", false, false, true},
		{"missing.deeper", false, false, true},
		{"list[1]", true, true, true},
		{"list[1].a", false, false, true}, // through a null row
		{"list[5]", false, false, true},
		{"s.x", false, false, true}, // through a string: missing, not an error without strict
		{"/list/0/a", true, false, false},
		{"", true, false, false},
	}
	for _, tt := range tests {
		v := d.Get(tt.path)
		if v.Exists() != tt.exists || v.IsNull() != tt.isNull || v.IsEmpty() != tt.isEmpty {
			t.Errorf("Get(%q): exists=%v null=%v empty=%v, want %v %v %v (err %v)",
				tt.path, v.Exists(), v.IsNull(), v.IsEmpty(), tt.exists, tt.isNull, tt.isEmpty, v.Err())
		}
		if v.Err() != nil {
			t.Errorf("Get(%q) carries %v", tt.path, v.Err())
		}
	}
}

func TestGetErrorsChain(t *testing.T) {
	d := skjema(t, false)
	for _, path := range []string{"a[", "skjemainnhold[-1]", "eierAdresse[0]"} {
		v := d.Get(path)
		if v.Err() == nil || v.Exists() {
			t.Errorf("Get(%q) = %#v, want a missing Value with an error", path, v)
		}
		// every reader works on it
		if _, ok := v.AsInt(); ok {
			t.Error("Int ok on an error Value")
		}
		if v.Text() != "" || !v.IsEmpty() || v.Len() != 0 || v.JSON() != nil {
			t.Errorf("accessors of an error Value are not empty")
		}
	}
}

func TestGetPathAndRelativeRows(t *testing.T) {
	d := skjema(t, false)
	p, _ := d.Resolve("skjemainnhold.tidligere-adresse.gate", 1, 1)
	if s, _ := d.GetPath(p).AsString(); s != "gate2" {
		t.Errorf("GetPath = %q", s)
	}
	if got := jsonOf(t, d, "skjemainnhold.tidligere-adresse.tags", 1, 1); got != `["tag1","tag2"]` {
		t.Errorf("context rows: %s", got)
	}
	if got := jsonOf(t, d, "skjemainnhold[1].tidligere-adresse[1].tags[0]"); got != `"tag1"` {
		t.Errorf("explicit: %s", got)
	}
	if got := jsonOf(t, d, "/skjemainnhold/1/tidligere-adresse/1/tags/1"); got != `"tag2"` {
		t.Errorf("pointer: %s", got)
	}
}

func TestSetSimpleValues(t *testing.T) {
	// the table of TestSet_SimpleValues_BothImplementations in the .NET tests
	tests := []struct {
		path  string
		value any
		want  string
	}{
		{"skjemanummer", "new-value", `"new-value"`},
		{"skjemainnhold[0].navn", "updated-name", `"updated-name"`},
		{"skjemainnhold[0].alder", 50, `50`},
		{"skjemainnhold[0].deltar", false, `false`},
		{"skjemainnhold[1].adresse.gate", "new-street", `"new-street"`},
		{"skjemainnhold[1].adresse.postnummer", 9999, `9999`},
		{"skjemainnhold[1].tidligere-adresse[0].gate", "old-street-updated", `"old-street-updated"`},
		{"skjemainnhold[1].tidligere-adresse[1].tags[0]", "new-tag", `"new-tag"`},
		{"eierAdresse.postnummer", int64(6000), `6000`},
		{"/skjemainnhold/0/alder", uint8(7), `7`},
		{"skjemainnhold[0].belop", 12.5, `12.5`},
		{"skjemainnhold[0].belop", float32(0.1), `0.1`},
		{"skjemainnhold[0].belop", json.Number("1.50"), `1.50`},
		{"skjemainnhold[0].belop", mustDec(t, "2.50"), `2.50`},
		{"skjemainnhold[0].alder", float64(30), `30`},
	}
	for _, tt := range tests {
		d := skjema(t, false)
		if err := d.Set(tt.path, tt.value); err != nil {
			t.Errorf("Set(%q, %v): %v", tt.path, tt.value, err)
			continue
		}
		if got := jsonOf(t, d, tt.path); got != tt.want {
			t.Errorf("after Set(%q) Get = %s, want %s", tt.path, got, tt.want)
		}
	}
}

func mustDec(t *testing.T, s string) Decimal {
	t.Helper()
	d, ok := ParseDecimal(s)
	if !ok {
		t.Fatalf("ParseDecimal(%q)", s)
	}
	return d
}

func TestSetWithContextRows(t *testing.T) {
	d := skjema(t, false)
	if err := d.Set("skjemainnhold.tidligere-adresse.gate", "ctx", 1, 0); err != nil {
		t.Fatal(err)
	}
	if got := jsonOf(t, d, "skjemainnhold[1].tidligere-adresse[0].gate"); got != `"ctx"` {
		t.Errorf("got %s", got)
	}
	if err := d.Set("skjemainnhold.navn", "x"); !errors.Is(err, ErrNoRowIndex) {
		t.Errorf("Set without a row index: %v", err)
	}
}

func TestSetTypeCoercion(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		value   any
		want    string // "" means an error is expected
		wantErr error
	}{
		{"string to int", "skjemainnhold[0].alder", "25", "25", nil},
		{"padded string to int", "skjemainnhold[0].alder", " 25 ", "25", nil},
		{"string to int, decimal text", "skjemainnhold[0].alder", "25.0", "25.0", nil},
		{"string to int, not a number", "skjemainnhold[0].alder", "abc", "", ErrType},
		{"string to int, fraction", "skjemainnhold[0].alder", "2.5", "", ErrType},
		{"string to int, leading zero", "skjemainnhold[0].alder", "007", "", ErrType},
		{"string to int, empty", "skjemainnhold[0].alder", "", "", ErrType},
		{"float to int", "skjemainnhold[0].alder", 30.5, "", ErrType},
		{"bool to int", "skjemainnhold[0].alder", true, "", ErrType},
		{"int overflow", "skjemainnhold[0].alder", "99999999999999999999", "", ErrType},
		{"string to number", "skjemainnhold[0].belop", "12.5", "12.5", nil},
		{"string to bool", "skjemainnhold[0].deltar", "true", "true", nil},
		{"string to bool, not lowercase", "skjemainnhold[0].deltar", "TRUE", "", ErrType},
		{"int to bool", "skjemainnhold[0].deltar", 1, "", ErrType},
		{"int to string", "skjemainnhold[0].navn", 12345, "", ErrType},
		{"bool to string", "skjemainnhold[0].navn", true, "", ErrType},
		{"string to string", "skjemainnhold[0].navn", "x", `"x"`, nil},
		{"invalid utf-8 is replaced", "skjemainnhold[0].navn", "a\xffb", "\"a�b\"", nil},
		{"object to string", "skjemainnhold[0].navn", map[string]any{"a": 1}, "", ErrType},
		{"nil into a string", "skjemainnhold[0].navn", nil, "null", nil},
		{"nil into a nullable number", "skjemainnhold[0].belop", nil, "null", nil},
		{"nil into an object", "eierAdresse", nil, "null", nil},
		{"nil into a list", "skjemainnhold[1].tidligere-adresse", nil, "null", nil},
		{"nil into a row", "skjemainnhold[0]", nil, "null", nil},
		{"nil into an int row item", "skjemainnhold[1].withListOfInt[0]", nil, "", ErrType},
		{"NaN", "skjemainnhold[0].belop", nan(), "", ErrType},
		{"bad json.Number", "skjemainnhold[0].belop", json.Number("1e"), "", ErrType},
		{"raw json", "eierAdresse", json.RawMessage(`{"gate":"g","postnummer":"12","poststed":null}`), `{"gate":"g","postnummer":12,"poststed":null,"tags":null}`, nil},
		{"raw json, bad", "eierAdresse", json.RawMessage(`{"gate":`), "", ErrType},
		{"unknown property in an object", "eierAdresse", map[string]any{"gate": "x", "gaate": "y"}, "", ErrNotInSchema},
		{"wrong type deep in an object", "eierAdresse", map[string]any{"postnummer": "x"}, "", ErrType},
		{"whole list", "skjemainnhold[1].tidligere-adresse", []any{map[string]any{"gate": "a"}}, `[{"gate":"a","postnummer":null,"poststed":null,"tags":null}]`, nil},
		{"whole list, bad row", "skjemainnhold[1].tidligere-adresse", []any{"x"}, "", ErrType},
		{"list of int", "skjemainnhold[1].withListOfInt", []any{1, "2", 3}, `[1,2,3]`, nil},
		{"list of int, bad item", "skjemainnhold[1].withListOfInt", []any{1, "x"}, "", ErrType},
		{"list of int from a typed slice", "skjemainnhold[1].withListOfInt", []int{4, 5}, `[4,5]`, nil},
		{"struct", "eierAdresse", struct {
			Gate string `json:"gate"`
		}{"s"}, `{"gate":"s","postnummer":null,"poststed":null,"tags":null}`, nil},
		{"row with a row id", "skjemainnhold[0]", map[string]any{"navn": "n", "altinnRowId": "id-1"}, `{"altinnRowId":"id-1","navn":"n","alder":null,"deltar":null,"belop":null,"adresse":null,"tidligere-adresse":null,"withListOfInt":null}`, nil},
		{"row id on a non-row", "eierAdresse", map[string]any{"altinnRowId": "id-1"}, "", ErrNotInSchema},
		{"unsupported value", "skjemanummer", make(chan int), "", ErrType},
		{"unknown property", "skjemainnhold[0].finnes", "x", "", ErrNotInSchema},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := skjema(t, false)
			before := d.String()
			err := d.Set(tt.path, tt.value)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				if d.String() != before {
					t.Errorf("a failed Set changed the document")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := jsonOf(t, d, tt.path); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func nan() float64 { var z float64; return z / z }

func TestSetNullStoresNull(t *testing.T) {
	d := skjema(t, false)
	for _, path := range []string{"skjemainnhold[0].alder", "skjemainnhold[0].deltar", "skjemainnhold[0].navn", "eierAdresse"} {
		if err := d.Set(path, nil); err != nil {
			t.Fatal(err)
		}
		if v := d.Get(path); !v.IsNull() {
			t.Errorf("%s is %s, want null: Set(nil) stores null and never removes the property", path, v)
		}
	}
	// null in an object value is a property that is not set
	if err := d.Set("skjemainnhold[0]", map[string]any{"alder": nil}); err != nil {
		t.Errorf("null alder in an object: %v", err)
	}
	if v := d.Get("skjemainnhold[0].alder"); !v.IsNull() {
		t.Errorf("alder = %s", v)
	}
	// but not into an item of a list of numbers
	if err := d.Set("skjemainnhold[1].withListOfInt[0]", nil); !errors.Is(err, ErrType) {
		t.Errorf("null in a list of integers: %v", err)
	}
	// the whole path to it may be missing
	d = mustDoc(t, `{}`, WithSchema(mustSchema(t, skjemaSchema)))
	if err := d.Set("eierAdresse.postnummer", nil); err != nil {
		t.Fatal(err)
	}
	// without a schema it stores null too
	d = mustDoc(t, `{"a":1}`)
	if err := d.Set("a", nil); err != nil || d.String() != `{"a":null}` {
		t.Errorf("no schema: %v %s", err, d)
	}
}

func TestSetCreatesIntermediateObjects(t *testing.T) {
	d := mustDoc(t, `{}`, WithSchema(mustSchema(t, skjemaSchema)))
	if err := d.Set("eierAdresse.gate", "g"); err != nil {
		t.Fatal(err)
	}
	if got := d.String(); got != `{"skjemanummer":null,"skjemaversjon":null,"skjemainnhold":null,"eierAdresse":{"gate":"g","postnummer":null,"poststed":null,"tags":null}}` {
		t.Errorf("got %s", got) // the object that was created is complete, and so is the document
	}
	// a null on the way is replaced
	d = mustDoc(t, `{"eierAdresse":null}`)
	if err := d.Set("eierAdresse.gate", "g"); err != nil {
		t.Fatal(err)
	}
	if got := d.String(); got != `{"eierAdresse":{"gate":"g"}}` {
		t.Errorf("got %s", got)
	}
	// without a schema too, and with a pointer
	d = mustDoc(t, `{}`)
	if err := d.Set("/a/b/c", 1); err != nil {
		t.Fatal(err)
	}
	if got := d.String(); got != `{"a":{"b":{"c":1}}}` {
		t.Errorf("got %s", got)
	}
}

func TestSetFailuresLeaveTheDocumentUnchanged(t *testing.T) {
	tests := []struct {
		path    string
		wantErr error
	}{
		{"skjemainnhold[3].navn", ErrOutOfRange},             // beyond the end
		{"skjemainnhold[2].navn", nil},                       // a null row is replaced by an object
		{"skjemainnhold[1].withListOfInt[0]", ErrOutOfRange}, // list does not exist
		{"skjemainnhold[1].tidligere-adresse[5].gate", ErrOutOfRange},
		{"skjemanummer.x", ErrNotContainer},
		{"skjemainnhold.navn", ErrNoRowIndex},
		{"a[", ErrPathSyntax},
	}
	for _, tt := range tests {
		d := skjema(t, false)
		before := d.String()
		err := d.Set(tt.path, "1")
		if tt.wantErr == nil {
			if err != nil {
				t.Errorf("Set(%q): %v", tt.path, err)
			}
			continue
		}
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("Set(%q) = %v, want %v", tt.path, err, tt.wantErr)
		}
		if d.String() != before {
			t.Errorf("Set(%q) changed the document before failing", tt.path)
		}
	}
	// no schema: structure conflicts
	d := mustDoc(t, `{"s":"x","l":[1]}`)
	for _, p := range []string{"s.a", "l.a", "l[3]", "x[0]"} {
		if err := d.Set(p, 1); err == nil {
			t.Errorf("Set(%q) succeeded", p)
		}
	}
	if err := d.Set("", map[string]any{"a": 1}); err != nil || d.String() != `{"a":1}` {
		t.Errorf("Set root: %v %s", err, d)
	}
	if err := d.Set("", "x"); !errors.Is(err, ErrType) {
		t.Errorf("Set root to a string: %v", err)
	}
}

func TestSetValueAndDocumentCopy(t *testing.T) {
	d := skjema(t, false)
	src := d.Get("skjemainnhold[1].adresse")
	if err := d.Set("eierAdresse", src); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("eierAdresse.gate", "changed"); err != nil {
		t.Fatal(err)
	}
	if got := jsonOf(t, d, "skjemainnhold[1].adresse.gate"); got != `"gate"` {
		t.Errorf("the source was changed through the copy: %s", got)
	}
	if err := d.Set("eierAdresse", d.Get("missing")); err == nil {
		t.Error("Set from a missing Value succeeded")
	}
	if err := d.Set("eierAdresse", d.Get("a[")); err == nil {
		t.Error("Set from an error Value succeeded")
	}
	other := mustDoc(t, `{"gate":"from-doc"}`)
	if err := d.Set("eierAdresse", other); err != nil {
		t.Fatal(err)
	}
	if got := jsonOf(t, d, "eierAdresse.gate"); got != `"from-doc"` {
		t.Errorf("got %s", got)
	}
}

func TestAddRow(t *testing.T) {
	// the table of TestAddRow_BothImplementations
	tests := []struct {
		path  string
		value any
		count int
	}{
		{"skjemainnhold", map[string]any{"navn": "appended"}, 4},
		{"skjemainnhold", nil, 4}, // nullable row
		{"skjemainnhold[1].tidligere-adresse", map[string]any{"gate": "appended"}, 3},
		{"skjemainnhold[1].tidligere-adresse[1].tags", "tag3", 3},
		{"skjemainnhold[0].tidligere-adresse", map[string]any{"gate": "first"}, 1}, // the list is created
		{"skjemainnhold[1].withListOfInt", 4, 1},
		{"skjemainnhold[1].withListOfInt", "5", 1}, // coerced like Set
		{"/skjemainnhold", map[string]any{"navn": "x"}, 4},
		{"/skjemainnhold/-", map[string]any{"navn": "x"}, 4},
		{"skjemainnhold.tidligere-adresse", map[string]any{"gate": "ctx"}, 3}, // with the context row below
	}
	for _, tt := range tests {
		d := skjema(t, false)
		var rows []int
		if tt.path == "skjemainnhold.tidligere-adresse" {
			rows = []int{1}
		}
		rowPath, err := d.AddRow(tt.path, tt.value, rows...)
		if err != nil {
			t.Errorf("AddRow(%q): %v", tt.path, err)
			continue
		}
		list := strings.TrimSuffix(tt.path, "/-")
		if n, err := d.RowCount(list, rows...); err != nil || n != tt.count {
			t.Errorf("AddRow(%q): RowCount = %d, %v; want %d", tt.path, n, err, tt.count)
		}
		if v := d.GetPath(rowPath); !v.Exists() {
			t.Errorf("AddRow(%q) returned %s, which has no row", tt.path, rowPath)
		}
	}
	d := skjema(t, false)
	p, _ := d.AddRow("skjemainnhold", map[string]any{"navn": "z"})
	if p.String() != "skjemainnhold[3]" {
		t.Errorf("returned %s", p)
	}
}

func TestAddRowInvalid(t *testing.T) {
	// the table of TestAddRow_InvalidPathsAndValues_BothImplementations
	tests := []struct {
		path  string
		value any
		want  error
	}{
		{"", map[string]any{}, ErrNotList},
		{"not-exists", map[string]any{}, ErrNotInSchema},
		{"skjemanummer", "x", ErrNotList},
		{"eierAdresse", map[string]any{}, ErrNotList},
		{"skjemainnhold[0]", map[string]any{}, ErrNotList},
		{"skjemainnhold[0].navn", "x", ErrNotList},
		{"skjemainnhold[99].tidligere-adresse", map[string]any{}, ErrOutOfRange}, // no such row: the list cannot be created
		{"skjemainnhold[2].tidligere-adresse", map[string]any{}, nil},            // a null row on the way is replaced
		{"skjemainnhold[1].tidligere-adresse", "text", ErrType},
		{"skjemainnhold[1].withListOfInt", nil, ErrType}, // null into a list of integers
		{"skjemainnhold[1].withListOfInt", "text", ErrType},
		{"skjemainnhold", map[string]any{"navn": 1}, ErrType},
		{"skjemainnhold", map[string]any{"navn": "x"}, nil},
		{"skjemainnhold", 5, ErrType},
		{"skjemainnhold.navn", map[string]any{}, ErrNoRowIndex},
	}
	for _, tt := range tests {
		d := skjema(t, false)
		before := d.String()
		_, err := d.AddRow(tt.path, tt.value)
		if tt.want == nil {
			if err != nil {
				t.Errorf("AddRow(%q): %v", tt.path, err)
			}
			continue
		}
		if !errors.Is(err, tt.want) {
			t.Errorf("AddRow(%q, %v) = %v, want %v", tt.path, tt.value, err, tt.want)
		}
		if d.String() != before {
			t.Errorf("AddRow(%q) changed the document before failing", tt.path)
		}
	}
	// A path that ends in a row index is not a list, also with context rows.
	d := skjema(t, false)
	if _, err := d.AddRow("skjemainnhold", map[string]any{}, 0); !errors.Is(err, ErrNotList) {
		t.Errorf("AddRow with a surplus context row: %v", err)
	}
}

func TestAddRowWithoutSchema(t *testing.T) {
	d := mustDoc(t, `{"l":null,"x":1}`)
	if _, err := d.AddRow("l", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := d.AddRow("new.list", "a"); err != nil {
		t.Fatal(err)
	}
	if got := d.String(); got != `{"l":[1],"x":1,"new":{"list":["a"]}}` {
		t.Errorf("got %s", got)
	}
	if _, err := d.AddRow("x", 1); !errors.Is(err, ErrNotList) {
		t.Errorf("AddRow on a number: %v", err)
	}
}

// TestRemove ports TestRemove of TestGeneratedRemoval.cs.
func TestRemove(t *testing.T) {
	d := mustDoc(t, `{"skjemainnhold":[
	  {"navn":"Ola","alder":30},{"navn":"Kari","alder":25},{"navn":"Per","alder":40}],
	  "eierAdresse":{"gate":"Eierveien 1"}}`, WithSchema(mustSchema(t, skjemaSchema)))

	if err := d.Remove("skjemainnhold[0].navn", Ignore); err != nil { // Ignore only concerns rows
		t.Fatal(err)
	}
	if v := d.Get("skjemainnhold[0].navn"); !v.IsNull() {
		t.Errorf("navn = %s, want null: a removed property of a document with a schema is null again", v)
	}
	if n, _ := d.RowCount("skjemainnhold"); n != 3 {
		t.Fatalf("rows = %d", n)
	}
	if err := d.Remove("skjemainnhold[0]", SetToNull); err != nil {
		t.Fatal(err)
	}
	if n, _ := d.RowCount("skjemainnhold"); n != 3 || !d.Get("skjemainnhold[0]").IsNull() {
		t.Errorf("SetToNull: %s", d)
	}
	if err := d.Remove("skjemainnhold[1]", DeleteRow); err != nil {
		t.Fatal(err)
	}
	if n, _ := d.RowCount("skjemainnhold"); n != 2 {
		t.Fatalf("rows = %d", n)
	}
	if s, _ := d.Get("skjemainnhold[1].navn").AsString(); s != "Per" {
		t.Errorf("Per moved up? %s", d)
	}
	if err := d.Remove("skjemainnhold[1]", Ignore); err != nil || mustRowCount(t, d, "skjemainnhold") != 2 {
		t.Errorf("Ignore removed a row")
	}
	if err := d.Remove("skjemainnhold", Ignore); err != nil {
		t.Fatal(err)
	}
	if v := d.Get("skjemainnhold"); !v.IsNull() {
		t.Errorf("the list = %s, want null", v)
	}
	// removing what is not there, and through what is not there
	for _, p := range []string{"skjemainnhold[4]", "skjemainnhold[0].navn", "eierAdresse.poststed", "finnes.ikke", "eierAdresse.gate.x"} {
		if err := d.Remove(p, DeleteRow); err != nil {
			t.Errorf("Remove(%q): %v", p, err)
		}
	}
	if err := d.Remove("eierAdresse.gate", DeleteRow); err != nil || !d.Get("eierAdresse.gate").IsNull() {
		t.Errorf("Remove gate: %v", err)
	}
	if err := d.Remove("", DeleteRow); !errors.Is(err, ErrType) {
		t.Errorf("Remove root: %v", err)
	}
	if err := d.Remove("/skjemainnhold/-", DeleteRow); err == nil {
		t.Error("Remove of '-' succeeded")
	}
	if err := d.Remove("a[", DeleteRow); !errors.Is(err, ErrPathSyntax) {
		t.Errorf("Remove bad path: %v", err)
	}
	if err := d.Remove("skjemanummer[0]", DeleteRow); !errors.Is(err, ErrNotList) {
		t.Errorf("Remove index on a non-list: %v", err)
	}
}

func mustRowCount(t *testing.T, d *Document, path string, rows ...int) int {
	t.Helper()
	n, err := d.RowCount(path, rows...)
	if err != nil {
		t.Fatalf("RowCount(%q): %v", path, err)
	}
	return n
}

func TestRemoveWithContextRows(t *testing.T) {
	d := skjema(t, false)
	if err := d.Remove("skjemainnhold.tidligere-adresse.gate", DeleteRow, 1, 0); err != nil {
		t.Fatal(err)
	}
	if v := d.Get("skjemainnhold[1].tidligere-adresse[0].gate"); !v.IsNull() {
		t.Errorf("gate = %s, want null", v)
	}
	// the last row of a pointer
	if err := d.Remove("/skjemainnhold/1/tidligere-adresse/0", DeleteRow); err != nil {
		t.Fatal(err)
	}
	if mustRowCount(t, d, "skjemainnhold[1].tidligere-adresse") != 1 {
		t.Errorf("got %s", d)
	}
	// soft errors are not errors without strict
	if err := d.Remove("skjemainnhold.navn", DeleteRow); err != nil {
		t.Errorf("list without a row index: %v", err)
	}
}

func TestRowsAndRowCount(t *testing.T) {
	d := skjema(t, false)
	rows, err := d.Rows("skjemainnhold")
	if err != nil || len(rows) != 3 {
		t.Fatalf("Rows = %d, %v", len(rows), err)
	}
	if rows[1].Index != 1 || rows[1].Path.String() != "skjemainnhold[1]" {
		t.Errorf("row 1 = %d %s", rows[1].Index, rows[1].Path)
	}
	if s, ok := rows[0].Get("navn").AsString(); !ok || s != "navn" {
		t.Errorf("row 0 navn = %q", s)
	}
	if s, _ := rows[1].Get("/adresse/gate").AsString(); s != "gate" {
		t.Errorf("pointer relative to a row = %q", s)
	}
	if !rows[2].Get("navn").IsEmpty() || !rows[2].Value().IsNull() {
		t.Error("the null row is not null")
	}
	if rows[1].Get("a[").Err() == nil {
		t.Error("bad relative path has no error")
	}
	if !rows[1].Value().IsObject() {
		t.Error("Value() of a row is not an object")
	}

	nested, err := rows[1].Rows("tidligere-adresse")
	if err != nil || len(nested) != 2 {
		t.Fatalf("nested rows = %d, %v", len(nested), err)
	}
	if got := nested[1].Path.String(); got != "skjemainnhold[1].tidligere-adresse[1]" {
		t.Errorf("nested path = %s", got)
	}
	if err := nested[1].Set("gate", "G2"); err != nil {
		t.Fatal(err)
	}
	if err := rows[1].Set("a[", 1); err == nil {
		t.Error("Set with a bad relative path succeeded")
	}
	if got := jsonOf(t, d, "skjemainnhold[1].tidligere-adresse[1].gate"); got != `"G2"` {
		t.Errorf("got %s", got)
	}
	// rows of a list in a row with the context
	ctx, err := d.Rows("skjemainnhold.tidligere-adresse", 1)
	if err != nil || len(ctx) != 2 {
		t.Errorf("Rows with context = %d, %v", len(ctx), err)
	}
	if _, err := rows[0].Rows("a["); err == nil {
		t.Error("bad path accepted")
	}
	if empty, err := rows[0].Rows("tidligere-adresse"); err != nil || len(empty) != 0 {
		t.Errorf("missing nested list = %d, %v", len(empty), err)
	}

	// missing and wrong kinds
	if n, err := d.RowCount("skjemainnhold[0].tidligere-adresse"); err != nil || n != 0 {
		t.Errorf("RowCount of a list without rows = %d, %v", n, err)
	}
	if _, err := d.RowCount("skjemanummer"); !errors.Is(err, ErrNotList) {
		t.Errorf("RowCount of a string: %v", err)
	}
	if _, err := d.RowCount("eierAdresse"); !errors.Is(err, ErrNotList) {
		t.Errorf("RowCount of an object: %v", err)
	}
	if _, err := d.Rows("/skjemainnhold/-"); !errors.Is(err, ErrNotList) {
		t.Errorf("Rows of '-': %v", err)
	}
	if _, err := d.Rows("a["); !errors.Is(err, ErrPathSyntax) {
		t.Errorf("Rows of a bad path: %v", err)
	}
	if n, err := d.RowCount("finnes.ikke"); err != nil || n != 0 {
		t.Errorf("RowCount of an unknown path outside strict = %d, %v", n, err)
	}
	if n, err := d.RowCount("skjemainnhold.navn"); err != nil || n != 0 {
		t.Errorf("RowCount, list without index outside strict = %d, %v", n, err)
	}
}

func TestStrictMode(t *testing.T) {
	d := skjema(t, true)

	v := d.Get("skjemainnhold[0].aldr")
	if v.Exists() || !errors.Is(v.Err(), ErrNotInSchema) {
		t.Fatalf("Get = %#v", v)
	}
	want := `path "skjemainnhold[0].aldr" is not in the schema of "model": "skjemainnhold[0]" has no property "aldr", did you mean "alder"?`
	if v.Err().Error() != want {
		t.Errorf("message:\n got %s\nwant %s", v.Err(), want)
	}
	var pe *PathError
	if !errors.As(v.Err(), &pe) || pe.Suggestion != "alder" || pe.DataType != "model" {
		t.Errorf("PathError = %+v", pe)
	}

	// the same path, with a context row and a pointer
	if err := d.Get("skjemainnhold.aldr", 1).Err(); err == nil || !strings.Contains(err.Error(), `did you mean "alder"`) {
		t.Errorf("with rows: %v", err)
	}
	if err := d.Get("/skjemainnhold/1/aldr").Err(); err == nil || !strings.Contains(err.Error(), `did you mean "alder"`) {
		t.Errorf("pointer: %v", err)
	}
	// no suggestion when nothing is close
	if err := d.Get("zzzzzzzz").Err(); err == nil || strings.Contains(err.Error(), "did you mean") {
		t.Errorf("far from everything: %v", err)
	}
	// every operation fails
	for name, err := range map[string]error{
		"Set":                      d.Set("eierAdresse.gaate", "x"),
		"Remove":                   d.Remove("eierAdresse.gaate", DeleteRow),
		"AddRow":                   second(d.AddRow("skjemainnhold.nope", 1, 0)),
		"Rows":                     second(d.Rows("skjemainnhold.nope", 0)),
		"RowCount":                 second(d.RowCount("nope")),
		"list without a row index": d.Remove("skjemainnhold.navn", DeleteRow),
	} {
		if err == nil {
			t.Errorf("strict %s did not fail", name)
		}
	}
	// a path the schema has, but the data does not, is fine
	if v := d.Get("skjemainnhold[1].adresse.poststed"); v.Err() != nil || !v.IsEmpty() {
		t.Errorf("valid but empty path: %#v", v)
	}
	if v := d.Get("skjemainnhold.navn", 0); v.Err() != nil {
		t.Errorf("valid with rows: %v", v.Err())
	}

	// not strict: the same reads are missing without an error
	lax := skjema(t, false)
	if v := lax.Get("skjemainnhold[0].aldr"); v.Err() != nil || v.Exists() {
		t.Errorf("non-strict Get = %#v", v)
	}
	// but a Set cannot store into a property the schema lacks
	if err := lax.Set("skjemainnhold[0].aldr", 1); !errors.Is(err, ErrNotInSchema) {
		t.Errorf("non-strict Set = %v", err)
	}
	if _, err := lax.AddRow("skjemainnhold.nope", 1, 0); !errors.Is(err, ErrNotInSchema) {
		t.Errorf("non-strict AddRow = %v", err)
	}

	// strict without a schema does nothing
	ns := mustDoc(t, `{}`, WithStrict(true))
	if v := ns.Get("a.b"); v.Err() != nil {
		t.Errorf("strict without schema: %v", v.Err())
	}
}

// TestUnknownPathIsReportedOncePerPath is the non-strict half of strict mode: the path reads as missing, and the
// function of WithReport hears about it once for each path.
func TestUnknownPathIsReportedOncePerPath(t *testing.T) {
	var reports []error
	d := mustDoc(t, skjemaData, WithSchema(mustSchema(t, skjemaSchema)), WithReport(func(err error) { reports = append(reports, err) }))
	for range 3 {
		if v := d.Get("skjemainnhold[0].aldr"); v.Exists() || v.Err() != nil {
			t.Fatalf("Get = %#v", v)
		}
	}
	_ = d.Get("skjemainnhold[1].aldr") // the same path in another row
	_ = d.Remove("eierAdresse.gaate", DeleteRow)
	_, _ = d.Rows("nope")
	_ = d.Get("skjemanummer") // a known path is not reported
	if len(reports) != 3 {
		t.Fatalf("reports = %v, want 3 (skjemainnhold.aldr, eierAdresse.gaate, nope)", reports)
	}
	if !errors.Is(reports[0], ErrNotInSchema) || !strings.Contains(reports[0].Error(), `did you mean "alder"`) {
		t.Errorf("report = %v", reports[0])
	}
	// a clone starts again, so each request that makes a copy reports once
	c := d.Clone()
	_ = c.Get("skjemainnhold[0].aldr")
	if len(reports) != 4 {
		t.Errorf("after a clone: %d reports", len(reports))
	}
	// a strict document returns the error and does not report it
	reports = nil
	st := mustDoc(t, skjemaData, WithSchema(mustSchema(t, skjemaSchema)), WithStrict(true), WithReport(func(err error) { reports = append(reports, err) }))
	if st.Get("skjemainnhold[0].aldr").Err() == nil || len(reports) != 0 {
		t.Errorf("strict: reports = %v", reports)
	}
}

func second[T any](_ T, err error) error { return err }

func TestStrictTypedReaders(t *testing.T) {
	var reports []error
	d := mustDoc(t, skjemaData, WithSchema(mustSchema(t, skjemaSchema)), WithStrict(true),
		WithReport(func(err error) { reports = append(reports, err) }))

	// a reader that fits the schema type
	if s, ok := d.Get("skjemanummer").AsString(); !ok || s != "1243" {
		t.Errorf("String = %q %v", s, ok)
	}
	if n, ok := d.Get("skjemainnhold[0].alder").AsInt(); !ok || n != 42 {
		t.Errorf("Int = %d %v", n, ok)
	}
	if b, ok := d.Get("skjemainnhold[0].deltar").AsBool(); !ok || !b {
		t.Errorf("Bool = %v %v", b, ok)
	}
	if f, ok := d.Get("skjemainnhold[0].alder").AsFloat(); !ok || f != 42 {
		t.Errorf("Float on an integer property = %v %v", f, ok)
	}
	if len(reports) != 0 {
		t.Fatalf("reports for correct reads: %v", reports)
	}

	// readers that do not
	if _, ok := d.Get("skjemanummer").AsInt(); ok {
		t.Error("Int on a string property succeeded")
	}
	if _, ok := d.Get("skjemainnhold[0].alder").AsString(); ok {
		t.Error("String on an integer property succeeded")
	}
	if _, ok := d.Get("skjemainnhold[0].alder").AsBool(); ok {
		t.Error("Bool on an integer property succeeded")
	}
	if _, ok := d.Get("skjemanummer").AsDecimal(); ok {
		t.Error("Decimal on a string property succeeded")
	}
	if _, ok := d.Get("skjemanummer").AsNumber(); ok {
		t.Error("Number on a string property succeeded")
	}
	if _, ok := d.Get("skjemanummer").AsFloat(); ok {
		t.Error("Float on a string property succeeded")
	}
	if len(reports) != 6 || !errors.Is(reports[0], ErrType) {
		t.Fatalf("reports = %v", reports)
	}
	if !strings.Contains(reports[0].Error(), "read with AsInt, but the schema type is string") {
		t.Errorf("report = %v", reports[0])
	}
	// reported even when the value is missing
	reports = nil
	if _, ok := d.Get("skjemainnhold[1].navn").AsInt(); ok || len(reports) != 1 {
		t.Errorf("missing value: reports = %v", reports)
	}
	// not strict: value decides, nothing is reported
	lax := mustDoc(t, skjemaData, WithSchema(mustSchema(t, skjemaSchema)), WithReport(func(err error) { t.Error(err) }))
	if _, ok := lax.Get("skjemanummer").AsInt(); ok {
		t.Error("Int on a string value succeeded")
	}
}

func TestValueReaders(t *testing.T) {
	d := mustDoc(t, `{"s":"x","i":12,"i2":1.2e1,"f":1.5,"big":123456789012345678901234567890,"neg":-3,"b":true,"n":null,"o":{"a":1,"b":2},"l":[1,2,3],"huge":1e999,"exp":1e1001}`)
	if s, ok := d.Get("s").AsString(); !ok || s != "x" {
		t.Error("String")
	}
	for _, p := range []string{"i", "i2"} {
		if n, ok := d.Get(p).AsInt(); !ok || n != 12 {
			t.Errorf("Int(%s) = %d %v", p, n, ok)
		}
	}
	if n, ok := d.Get("neg").AsInt(); !ok || n != -3 {
		t.Errorf("Int(neg) = %d", n)
	}
	if _, ok := d.Get("f").AsInt(); ok {
		t.Error("Int of 1.5")
	}
	if _, ok := d.Get("big").AsInt(); ok {
		t.Error("Int of a number beyond int64")
	}
	if txt, ok := d.Get("big").AsNumber(); !ok || txt != "123456789012345678901234567890" {
		t.Errorf("Number = %q", txt)
	}
	if dec, ok := d.Get("big").AsDecimal(); !ok || dec.String() != "123456789012345678901234567890" {
		t.Errorf("Decimal of big = %v %v", dec, ok)
	}
	if f, ok := d.Get("f").AsFloat(); !ok || f != 1.5 {
		t.Error("Float")
	}
	if _, ok := d.Get("huge").AsFloat(); ok {
		t.Error("Float of 1e999")
	}
	if _, ok := d.Get("exp").AsDecimal(); ok {
		t.Error("Decimal of an exponent beyond the limit")
	}
	if b, ok := d.Get("b").AsBool(); !ok || !b {
		t.Error("Bool")
	}
	for _, p := range []string{"n", "missing", "s", "o"} {
		if _, ok := d.Get(p).AsBool(); ok {
			t.Errorf("Bool(%s)", p)
		}
		if _, ok := d.Get(p).AsNumber(); ok && p != "" {
			t.Errorf("Number(%s)", p)
		}
	}
	if _, ok := d.Get("i").AsString(); ok {
		t.Error("String of a number")
	}
	if d.Get("o").Len() != 2 || d.Get("l").Len() != 3 || d.Get("s").Len() != 0 || d.Get("missing").Len() != 0 {
		t.Error("Len")
	}
	if !d.Get("o").IsObject() || d.Get("o").IsArray() || !d.Get("l").IsArray() || d.Get("l").IsObject() {
		t.Error("IsObject/IsArray")
	}
	texts := map[string]string{"s": "x", "i": "12", "f": "1.5", "b": "true", "n": "", "missing": "", "o": "", "l": ""}
	for p, want := range texts {
		if got := d.Get(p).Text(); got != want {
			t.Errorf("Text(%s) = %q, want %q", p, got, want)
		}
	}
	if d.Get("l").Path().String() != "l" {
		t.Error("Path")
	}
	for _, p := range []string{"s", "missing", "a["} {
		if g := d.Get(p).GoString(); !strings.HasPrefix(g, "Value{") {
			t.Errorf("GoString = %s", g)
		}
	}
}

func TestDocumentBasics(t *testing.T) {
	d := skjema(t, false)
	c := d.Clone()
	if !d.Equal(c) {
		t.Fatal("clone is not equal")
	}
	if err := c.Set("skjemanummer", "other"); err != nil {
		t.Fatal(err)
	}
	if s, _ := d.Get("skjemanummer").AsString(); s != "1243" {
		t.Error("changing the clone changed the original")
	}
	if d.Equal(c) {
		t.Error("changed clone is equal")
	}
	if c.Schema() != d.Schema() || c.Schema() == nil || c.Schema().Name() != "model" {
		t.Error("clone lost the schema")
	}

	// json.Marshal and Unmarshal
	out, err := json.Marshal(map[string]*Document{"d": mustDoc(t, `{"a":1}`)})
	if err != nil || string(out) != `{"d":{"a":1}}` {
		t.Errorf("Marshal = %s, %v", out, err)
	}
	var back Document
	if err := json.Unmarshal([]byte(`{"a":[1,2]}`), &back); err != nil || back.String() != `{"a":[1,2]}` {
		t.Errorf("Unmarshal = %v %s", err, back.String())
	}
	if err := json.Unmarshal([]byte(`[1]`), &back); err == nil {
		t.Error("Unmarshal of an array succeeded")
	}
	if err := back.UnmarshalJSON([]byte(`{`)); err == nil {
		t.Error("Unmarshal of garbage succeeded")
	}
	if n := New(); n.String() != `{}` {
		t.Errorf("New = %s", n)
	}
}

func TestParseDocumentErrors(t *testing.T) {
	for _, in := range []string{``, `{`, `[1]`, `"x"`, `null`, `{"a":1,"a":2}`, `{"a":1} x`, `{"a":"\xff"}`, `{"a":01}`, `{"a":}`,
		strings.Repeat(`{"a":`, 300) + `1` + strings.Repeat(`}`, 300), `{"a":[` + strings.Repeat(`[`, 300) + strings.Repeat(`]`, 300) + `]}`} {
		if _, err := ParseDocument([]byte(in)); !errors.Is(err, ErrSyntax) {
			t.Errorf("ParseDocument(%.30q) = %v, want ErrSyntax", in, err)
		}
	}
	if _, err := ParseDocument([]byte("\xef\xbb\xbf{\"a\":1}")); err != nil {
		t.Errorf("BOM: %v", err)
	}
}

const numberSchema = `{"type":"object","properties":{"n":{"type":"number"},"i":{"type":"integer"}}}`

func TestSetRejectsNumberBeyondFloat64Range(t *testing.T) {
	d := mustDoc(t, `{}`, WithSchema(mustSchema(t, numberSchema)))
	if err := d.Set("n", json.Number("1e400")); !errors.Is(err, ErrType) {
		t.Errorf("Set(1e400) = %v, want ErrType", err)
	}
	if err := d.Set("n", json.Number("1e-400")); err != nil {
		t.Errorf("underflow is accepted: %v", err)
	}
}

func TestEqualNilDocument(t *testing.T) {
	d := mustDoc(t, `{}`)
	if d.Equal(nil) {
		t.Error("a document equals nil")
	}
	var nilDoc *Document
	if !nilDoc.Equal(nil) || nilDoc.Equal(d) {
		t.Error("nil equals only nil")
	}
}
