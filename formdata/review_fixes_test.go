package formdata

import (
	"encoding/json"
	"errors"
	"strconv"
	"testing"
)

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

func TestCheckShapeRejectsNumberBeyondFloat64Range(t *testing.T) {
	d := mustDoc(t, `{}`, WithSchema(mustSchema(t, numberSchema)))
	if err := d.ApplyPatch(parseOps(t, `[{"op":"add","path":"/n","value":1e400}]`)); err != nil {
		t.Fatal(err)
	}
	if errs := d.CheckShape(); len(errs) != 1 {
		t.Errorf("CheckShape = %v, want one error for 1e400", errs)
	}
	if _, err := strconv.ParseFloat("1e400", 64); !errors.Is(err, strconv.ErrRange) {
		t.Fatal("test premise")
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

func TestIsPointerIndex(t *testing.T) {
	for tok, want := range map[string]bool{"0": true, "7": true, "123456789": true, "01": false, "1234567890": false, "": false, "-": false, "1a": false} {
		if got := isPointerIndex(tok); got != want {
			t.Errorf("isPointerIndex(%q) = %v", tok, got)
		}
	}
}

func TestPathOverlaps(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"a.b", "a.b", true},
		{"a", "a.b", true},
		{"a.b", "a", true},
		{"", "a.b", true},
		{"a.b", "a.c", false},
		{"a.b[1]", "a.b[2]", false},
		{"a[1].x", "a[1]", true},
		{"a[1].x", "a[2].x", false},
		{"a.x", "a[2].x", true}, // a dotted name without a row index covers every row
		{"a[2].x", "a.x", true},
		{"a.x", "a[2]", true},
		{"/a/x", "/a/2/x", false}, // pointers keep a numeric token as it is
		{"/a/2/x", "/a/2/x", true},
		{"/a/2/b", "a.b", false}, // "2" may be an object key, not a row
		{"a.b", "/a/2/b", false},
	}
	for _, tt := range tests {
		a, err := Parse(tt.a)
		if err != nil {
			t.Fatal(err)
		}
		b, err := Parse(tt.b)
		if err != nil {
			t.Fatal(err)
		}
		if got := a.Overlaps(b); got != tt.want {
			t.Errorf("%q.Overlaps(%q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
		if got := b.Overlaps(a); got != tt.want {
			t.Errorf("%q.Overlaps(%q) = %v, want %v", tt.b, tt.a, got, tt.want)
		}
	}
}

func TestChangedPathsConcreteRowsOverlapDottedQuery(t *testing.T) {
	changed := ChangedPaths(mustDoc(t, `{"a":[{"b":1}]}`), mustDoc(t, `{"a":[{"b":2}]}`))
	q, _ := Parse("a.b")
	if len(changed) != 1 || !q.Overlaps(changed[0]) {
		t.Errorf("changed = %v", changed)
	}
}

func TestErrNotContainerMessage(t *testing.T) {
	if got := ErrNotContainer.Error(); got != "not an object or list" {
		t.Errorf("message = %q", got)
	}
}

func TestApplyPatchUsesCurrentValueOfDecodedOperation(t *testing.T) {
	ops := parseOps(t, `[{"op":"add","path":"/a","value":1}]`)
	ops[0].Value = json.RawMessage("2")
	d := mustDoc(t, `{}`)
	if err := d.ApplyPatch(ops); err != nil {
		t.Fatal(err)
	}
	if got := d.String(); got != `{"a":2}` {
		t.Errorf("document = %s, want the edited value", got)
	}
}

func TestApplyPatchRejectsEditedInvalidValue(t *testing.T) {
	ops := parseOps(t, `[{"op":"add","path":"/a","value":1}]`)
	ops[0].Value = json.RawMessage("{")
	if err := mustDoc(t, `{}`).ApplyPatch(ops); !errors.Is(err, ErrInvalidPatch) {
		t.Errorf("err = %v", err)
	}
}

func TestChangedPathsWithNilDocument(t *testing.T) {
	d := mustDoc(t, `{"a":1}`)
	if got := ChangedPaths(nil, d); len(got) != 1 || !got[0].IsRoot() {
		t.Errorf("ChangedPaths(nil, d) = %v, want the root", got)
	}
	if got := ChangedPaths(d, nil); len(got) != 1 || !got[0].IsRoot() {
		t.Errorf("ChangedPaths(d, nil) = %v, want the root", got)
	}
	if got := ChangedPaths(nil, nil); got != nil {
		t.Errorf("ChangedPaths(nil, nil) = %v", got)
	}
}
