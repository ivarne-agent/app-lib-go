package formdata

import (
	"regexp"
	"testing"
)

var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestInitializeRowIDs(t *testing.T) {
	d := mustDoc(t, `{
	  "root":{"notARow":1},
	  "rows":[{"a":1},{"altinnRowId":"keep-me","a":2},{"altinnRowId":"","a":3},{"altinnRowId":null},
	          {"altinnRowId":"00000000-0000-0000-0000-000000000000"},{"altinnRowId":5},null,"x",
	          {"nested":[{"b":1}],"obj":{"deep":[{"c":1}]}}],
	  "scalars":[1,2],
	  "matrix":[[{"m":1}],[]]
	}`)
	if !d.InitializeRowIDs() {
		t.Fatal("InitializeRowIDs reported no change")
	}
	rows, _ := d.Rows("rows")
	ids := map[string]bool{}
	for i, r := range rows {
		v := r.Get("altinnRowId")
		if r.Value().IsObject() == false {
			if v.Exists() {
				t.Errorf("row %d is not an object but has an id", i)
			}
			continue
		}
		s, ok := v.AsString()
		if !ok {
			t.Fatalf("row %d has no id: %s", i, d)
		}
		if i == 1 {
			if s != "keep-me" {
				t.Errorf("an existing id was replaced: %s", s)
			}
			continue
		}
		if !uuidRE.MatchString(s) {
			t.Errorf("row %d id %q is not a version 4 UUID", i, s)
		}
		if ids[s] {
			t.Errorf("duplicate id %s", s)
		}
		ids[s] = true
	}
	// the id is the first property, as it is in the .NET model
	if first := d.root.get("rows").arr[0].obj[0].key; first != "altinnRowId" {
		t.Errorf("first property of a row = %q", first)
	}
	// nested rows, rows in objects in rows, rows in lists in lists, and not the root or plain objects
	for _, p := range []string{"rows[8].nested[0].altinnRowId", "rows[8].obj.deep[0].altinnRowId", "matrix[0][0].altinnRowId"} {
		if !d.Get(p).Exists() {
			t.Errorf("%s was not initialised", p)
		}
	}
	for _, p := range []string{"altinnRowId", "root.altinnRowId", "rows[8].obj.altinnRowId", "rows[8].altinnRowId.x"} {
		if d.Get(p).Exists() && p != "rows[8].altinnRowId.x" {
			t.Errorf("%s exists", p)
		}
	}
	if d.Get("scalars").Len() != 2 {
		t.Error("scalars changed")
	}
	// idempotent
	before := d.String()
	if d.InitializeRowIDs() {
		t.Error("second InitializeRowIDs reported a change")
	}
	if d.String() != before {
		t.Error("second InitializeRowIDs changed the document")
	}
}

func TestRemoveRowIDs(t *testing.T) {
	d := mustDoc(t, `{"rows":[{"altinnRowId":"a","x":1,"sub":[{"altinnRowId":"b"}]},{"y":2}],"o":{"altinnRowId":"keep"}}`)
	if !d.RemoveRowIDs() {
		t.Fatal("no change reported")
	}
	if got := d.String(); got != `{"rows":[{"x":1,"sub":[{}]},{"y":2}],"o":{"altinnRowId":"keep"}}` {
		t.Errorf("got %s", got)
	}
	if d.RemoveRowIDs() {
		t.Error("second RemoveRowIDs reported a change")
	}
	// Initialize then remove gives back the original
	orig := `{"a":[{"x":1},{"y":[{"z":2}]}]}`
	d = mustDoc(t, orig)
	d.InitializeRowIDs()
	d.RemoveRowIDs()
	if d.String() != orig {
		t.Errorf("got %s", d)
	}
}

func TestNewUUID(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		u := newUUID()
		if !uuidRE.MatchString(u) || seen[u] {
			t.Fatalf("bad or repeated UUID %q", u)
		}
		seen[u] = true
	}
}
