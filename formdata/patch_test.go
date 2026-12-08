package formdata

import (
	"encoding/json"
	"errors"
	"testing"
)

func parseOps(t *testing.T, src string) []PatchOperation {
	t.Helper()
	var ops []PatchOperation
	if err := json.Unmarshal([]byte(src), &ops); err != nil {
		t.Fatalf("decoding the patch: %v", err)
	}
	return ops
}

// The examples of RFC 6902 appendix A.
func TestPatchRFC6902Examples(t *testing.T) {
	tests := []struct {
		name, doc, patch, want string
	}{
		{"A.1 add an object member", `{"foo":"bar"}`, `[{"op":"add","path":"/baz","value":"qux"}]`, `{"foo":"bar","baz":"qux"}`},
		{"A.2 add an array element", `{"foo":["bar","baz"]}`, `[{"op":"add","path":"/foo/1","value":"qux"}]`, `{"foo":["bar","qux","baz"]}`},
		{"A.3 remove an object member", `{"baz":"qux","foo":"bar"}`, `[{"op":"remove","path":"/baz"}]`, `{"foo":"bar"}`},
		{"A.4 remove an array element", `{"foo":["bar","qux","baz"]}`, `[{"op":"remove","path":"/foo/1"}]`, `{"foo":["bar","baz"]}`},
		{"A.5 replace a value", `{"baz":"qux","foo":"bar"}`, `[{"op":"replace","path":"/baz","value":"boo"}]`, `{"baz":"boo","foo":"bar"}`},
		{"A.6 move a value", `{"foo":{"bar":"baz","waldo":"fred"},"qux":{"corge":"grault"}}`,
			`[{"op":"move","from":"/foo/waldo","path":"/qux/thud"}]`, `{"foo":{"bar":"baz"},"qux":{"corge":"grault","thud":"fred"}}`},
		{"A.7 move an array element", `{"foo":["all","grass","cows","eat"]}`,
			`[{"op":"move","from":"/foo/1","path":"/foo/3"}]`, `{"foo":["all","cows","eat","grass"]}`},
		{"A.8 test a value: success", `{"baz":"qux","foo":["a",2,"c"]}`,
			`[{"op":"test","path":"/baz","value":"qux"},{"op":"test","path":"/foo/1","value":2}]`, `{"baz":"qux","foo":["a",2,"c"]}`},
		{"A.10 add a nested member object", `{"foo":"bar"}`, `[{"op":"add","path":"/child","value":{"grandchild":{}}}]`, `{"foo":"bar","child":{"grandchild":{}}}`},
		{"A.11 ignore unrecognized elements", `{"foo":"bar"}`, `[{"op":"add","path":"/baz","value":"qux","xyz":123}]`, `{"foo":"bar","baz":"qux"}`},
		{"A.14 ~ escape ordering", `{"/":9,"~1":10}`, `[{"op":"test","path":"/~01","value":10}]`, `{"/":9,"~1":10}`},
		{"A.16 add an array value", `{"foo":["bar"]}`, `[{"op":"add","path":"/foo/-","value":["abc","def"]}]`, `{"foo":["bar",["abc","def"]]}`},
		{"copy", `{"a":{"x":1},"b":{}}`, `[{"op":"copy","from":"/a","path":"/b/c"},{"op":"replace","path":"/a/x","value":2}]`, `{"a":{"x":2},"b":{"c":{"x":1}}}`},
		{"replace the root", `{"a":1}`, `[{"op":"replace","path":"","value":{"b":2}}]`, `{"b":2}`},
		{"add at the root", `{"a":1}`, `[{"op":"add","path":"","value":{"b":2}}]`, `{"b":2}`},
		{"insert at the end by index", `{"l":[1]}`, `[{"op":"add","path":"/l/1","value":2}]`, `{"l":[1,2]}`},
		{"move to itself", `{"a":1}`, `[{"op":"move","from":"/a","path":"/a"}]`, `{"a":1}`},
		{"add replaces a member", `{"a":1}`, `[{"op":"add","path":"/a","value":2}]`, `{"a":2}`},
		{"test null", `{"a":null}`, `[{"op":"test","path":"/a","value":null}]`, `{"a":null}`},
		{"test number by value", `{"a":1.50}`, `[{"op":"test","path":"/a","value":1.5}]`, `{"a":1.50}`},
		{"test object, order ignored", `{"a":{"x":1,"y":2}}`, `[{"op":"test","path":"/a","value":{"y":2,"x":1}}]`, `{"a":{"x":1,"y":2}}`},
		{"empty patch", `{"a":1}`, `[]`, `{"a":1}`},
		{"numeric object key", `{"o":{"0":"a"}}`, `[{"op":"replace","path":"/o/0","value":"b"}]`, `{"o":{"0":"b"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := mustDoc(t, tt.doc)
			if err := d.ApplyPatch(parseOps(t, tt.patch)); err != nil {
				t.Fatal(err)
			}
			if got := d.String(); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

// The patch the frontend sends (createPatch.ts): a test of the old value before every change, row additions with
// "-" or an index, removals from the end, and a whole-array test and replace for lists of strings.
func TestPatchFrontendShapes(t *testing.T) {
	d := mustDoc(t, skjemaData) // plain JSON: without a schema nothing is completed
	patch := `[
	  {"op":"test","path":"/skjemainnhold/0/navn","value":"navn"},
	  {"op":"replace","path":"/skjemainnhold/0/navn","value":"Ola"},
	  {"op":"add","path":"/skjemainnhold/0/adresse","value":{"gate":"G"}},
	  {"op":"test","path":"/skjemainnhold/1/tidligere-adresse/1/tags","value":["tag1","tag2"]},
	  {"op":"replace","path":"/skjemainnhold/1/tidligere-adresse/1/tags","value":["tag1"]},
	  {"op":"test","path":"/skjemainnhold","value":[{"navn":"Ola","alder":42,"deltar":true,"adresse":{"gate":"G"}},{"navn":"navn2","alder":43,"deltar":false,"adresse":{"gate":"gate","postnummer":1234},"tidligere-adresse":[{"gate":"gate1","postnummer":1235},{"gate":"gate2","postnummer":1236,"tags":["tag1"]}]},null]},
	  {"op":"add","path":"/skjemainnhold/-","value":{"navn":"ny","altinnRowId":"abc"}},
	  {"op":"add","path":"/skjemainnhold/1","value":{"navn":"inserted"}},
	  {"op":"remove","path":"/skjemainnhold/3"},
	  {"op":"remove","path":"/eierAdresse/postnummer"}
	]`
	if err := d.ApplyPatch(parseOps(t, patch)); err != nil {
		t.Fatal(err)
	}
	want := `{"skjemanummer":"1243","skjemaversjon":"x4","skjemainnhold":[{"navn":"Ola","alder":42,"deltar":true,"adresse":{"gate":"G"}},{"navn":"inserted"},{"navn":"navn2","alder":43,"deltar":false,"adresse":{"gate":"gate","postnummer":1234},"tidligere-adresse":[{"gate":"gate1","postnummer":1235},{"gate":"gate2","postnummer":1236,"tags":["tag1"]}]},{"navn":"ny","altinnRowId":"abc"}],"eierAdresse":{"gate":"owner street"}}`
	if got := d.String(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if errs := d.CheckShape(); len(errs) != 0 {
		t.Errorf("shape: %v", errs)
	}
}

// TestPatchOnACompleteDocument is the patch of the frontend on a document with a schema: every unset property is
// null, so a test of null passes, and a property that a patch removes is null again.
func TestPatchOnACompleteDocument(t *testing.T) {
	d := mustDoc(t, `{"skjemanummer":"1"}`, WithSchema(mustSchema(t, skjemaSchema)))
	if got, want := d.String(), `{"skjemanummer":"1","skjemaversjon":null,"skjemainnhold":null,"eierAdresse":null}`; got != want {
		t.Fatalf("parsed: got %s, want %s", got, want)
	}
	patch := `[
	  {"op":"test","path":"/skjemaversjon","value":null},
	  {"op":"replace","path":"/skjemaversjon","value":"v1"},
	  {"op":"test","path":"/skjemainnhold","value":null},
	  {"op":"replace","path":"/skjemainnhold","value":[{"altinnRowId":"r1"}]},
	  {"op":"test","path":"/skjemanummer","value":"1"},
	  {"op":"remove","path":"/skjemanummer"}
	]`
	if err := d.ApplyPatch(parseOps(t, patch)); err != nil {
		t.Fatal(err)
	}
	want := `{"skjemaversjon":"v1","skjemainnhold":[{"altinnRowId":"r1","navn":null,"alder":null,"deltar":null,"belop":null,"adresse":null,"tidligere-adresse":null,"withListOfInt":null}],"eierAdresse":null,"skjemanummer":null}`
	if got := d.String(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if errs := d.CheckShape(); len(errs) != 0 {
		t.Errorf("shape: %v", errs)
	}
	// a failed patch leaves the document as it was, completed
	before := d.String()
	if err := d.ApplyPatch(parseOps(t, `[{"op":"add","path":"/eierAdresse","value":{"gate":"g"}},{"op":"test","path":"/nope","value":null}]`)); err == nil {
		t.Fatal("no error")
	}
	if d.String() != before {
		t.Errorf("changed: %s", d)
	}
}

func TestPatchErrorKinds(t *testing.T) {
	tests := []struct {
		name  string
		patch string
		want  error
		index int
	}{
		// 409: the target exists and holds another value
		{"test fails on a value", `[{"op":"test","path":"/a","value":2}]`, ErrPatchTestFailed, 0},
		{"test fails on an array", `[{"op":"test","path":"/l","value":[2]}]`, ErrPatchTestFailed, 0},
		{"test fails after a change", `[{"op":"replace","path":"/a","value":5},{"op":"test","path":"/a","value":1}]`, ErrPatchTestFailed, 1},
		{"test of null against a value", `[{"op":"test","path":"/a","value":null}]`, ErrPatchTestFailed, 0},
		// 422: everything else that fails to apply, a test of a missing path included
		{"test of a missing path", `[{"op":"test","path":"/nope","value":1}]`, ErrPatchFailed, 0},
		{"remove a missing path", `[{"op":"remove","path":"/nope"}]`, ErrPatchFailed, 0},
		{"replace a missing path", `[{"op":"replace","path":"/nope","value":1}]`, ErrPatchFailed, 0},
		{"add below a missing parent", `[{"op":"add","path":"/nope/x","value":1}]`, ErrPatchFailed, 0},
		{"add below a scalar", `[{"op":"add","path":"/a/x","value":1}]`, ErrPatchFailed, 0},
		{"index beyond the end", `[{"op":"add","path":"/l/5","value":1}]`, ErrPatchFailed, 0},
		{"index with a leading zero", `[{"op":"add","path":"/l/01","value":1}]`, ErrPatchFailed, 0},
		{"non-numeric index", `[{"op":"add","path":"/l/x","value":1}]`, ErrPatchFailed, 0},
		{"replace an index beyond the end", `[{"op":"replace","path":"/l/1","value":1}]`, ErrPatchFailed, 0},
		{"remove an index beyond the end", `[{"op":"remove","path":"/l/1"}]`, ErrPatchFailed, 0},
		{"remove the root", `[{"op":"remove","path":""}]`, ErrPatchFailed, 0},
		{"replace the root with a list", `[{"op":"replace","path":"","value":[]}]`, ErrPatchFailed, 0},
		{"the append token for a replace", `[{"op":"replace","path":"/l/-","value":1}]`, ErrPatchFailed, 0},
		{"move from a missing path", `[{"op":"move","from":"/nope","path":"/x"}]`, ErrPatchFailed, 0},
		{"copy from a missing path", `[{"op":"copy","from":"/nope","path":"/x"}]`, ErrPatchFailed, 0},
		{"move into itself", `[{"op":"move","from":"/o","path":"/o/x"}]`, ErrPatchFailed, 0},
		{"second operation fails", `[{"op":"replace","path":"/a","value":2},{"op":"remove","path":"/nope"}]`, ErrPatchFailed, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := mustDoc(t, `{"a":1,"l":[1],"o":{"k":"v"}}`)
			before := d.String()
			err := d.ApplyPatch(parseOps(t, tt.patch))
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			var pe *PatchError
			if !errors.As(err, &pe) || pe.Index != tt.index {
				t.Errorf("PatchError = %+v, want index %d", pe, tt.index)
			}
			if errors.Is(err, ErrPatchTestFailed) == errors.Is(err, ErrPatchFailed) {
				t.Errorf("the error matches both or neither kind")
			}
			if d.String() != before {
				t.Errorf("a failed patch changed the document:\n%s", d)
			}
			if pe != nil && pe.Error() == "" {
				t.Error("empty message")
			}
		})
	}
}

func TestPatchDecodeValidation(t *testing.T) {
	bad := []string{
		`[{"op":"add","path":"/a"}]`,                       // value required
		`[{"op":"replace","path":"/a"}]`,                   // value required
		`[{"op":"test","path":"/a"}]`,                      // value required
		`[{"op":"move","path":"/a"}]`,                      // from required
		`[{"op":"copy","path":"/a"}]`,                      // from required
		`[{"op":"move","from":"a","path":"/a"}]`,           // from is not a pointer
		`[{"op":"frobnicate","path":"/a"}]`,                // unknown op
		`[{"path":"/a"}]`,                                  // no op
		`[{"op":"remove"}]`,                                // no path
		`[{"op":"remove","path":"a"}]`,                     // not a pointer
		`[{"op":"remove","path":"/a~2"}]`,                  // bad escape
		`[{"op":"remove","path":5}]`,                       // path is not a string
		`[{"op":7,"path":"/a"}]`,                           // op is not a string
		`[{"op":"add","path":"/a","value":{"x":1,"x":2}}]`, // duplicate property names in the value
		`[5]`, `["x"]`, `[[]]`,
	}
	for _, src := range bad {
		var ops []PatchOperation
		err := json.Unmarshal([]byte(src), &ops)
		if !errors.Is(err, ErrInvalidPatch) {
			t.Errorf("%s: err = %v, want ErrInvalidPatch", src, err)
		}
	}
	// "value": null is a value
	var ops []PatchOperation
	if err := json.Unmarshal([]byte(`[{"op":"add","path":"/a","value":null}]`), &ops); err != nil {
		t.Fatal(err)
	}
	d := mustDoc(t, `{}`)
	if err := d.ApplyPatch(ops); err != nil || d.String() != `{"a":null}` {
		t.Errorf("add null: %v %s", err, d)
	}
	// root path "" is valid
	if err := json.Unmarshal([]byte(`[{"op":"test","path":"","value":{"a":null}}]`), &ops); err != nil {
		t.Fatal(err)
	}
	if err := d.ApplyPatch(ops); err != nil {
		t.Errorf("test of the root: %v", err)
	}
}

func TestPatchOperationsWrittenInGo(t *testing.T) {
	d := mustDoc(t, `{"a":1}`)
	ops := []PatchOperation{
		{Op: OpTest, Path: "/a", Value: json.RawMessage(`1`)},
		{Op: OpReplace, Path: "/a", Value: json.RawMessage(`2`)},
	}
	if err := d.ApplyPatch(ops); err != nil || d.String() != `{"a":2}` {
		t.Fatalf("%v %s", err, d)
	}
	// the same operations apply to another document: nothing was consumed
	d2 := mustDoc(t, `{"a":1}`)
	if err := d2.ApplyPatch(ops); err != nil || d2.String() != `{"a":2}` {
		t.Fatalf("%v %s", err, d2)
	}
	for _, op := range []PatchOperation{
		{Op: "nope", Path: "/a"},
		{Path: "/a"},
		{Op: OpAdd, Path: "/a"},
		{Op: OpAdd, Path: "a", Value: json.RawMessage(`1`)},
		{Op: OpAdd, Path: "/a", Value: json.RawMessage(`{`)},
		{Op: OpMove, Path: "/a", From: "x"},
	} {
		err := d.ApplyPatch([]PatchOperation{op})
		var pe *PatchError
		if !errors.Is(err, ErrInvalidPatch) || !errors.As(err, &pe) || pe.Index != 0 {
			t.Errorf("%+v: err = %v", op, err)
		}
	}
	if d.String() != `{"a":2}` {
		t.Error("invalid operations changed the document")
	}
	// the wire format round trips
	out, err := json.Marshal(ops)
	if err != nil || string(out) != `[{"op":"test","path":"/a","value":1},{"op":"replace","path":"/a","value":2}]` {
		t.Errorf("Marshal = %s, %v", out, err)
	}
}

func TestPatchDoesNotShareValues(t *testing.T) {
	var ops []PatchOperation
	if err := json.Unmarshal([]byte(`[{"op":"add","path":"/a","value":{"x":1}},{"op":"copy","from":"/a","path":"/b"},{"op":"replace","path":"/b/x","value":2}]`), &ops); err != nil {
		t.Fatal(err)
	}
	d := mustDoc(t, `{}`)
	if err := d.ApplyPatch(ops); err != nil || d.String() != `{"a":{"x":1},"b":{"x":2}}` {
		t.Fatalf("%v %s", err, d)
	}
	d2 := mustDoc(t, `{}`)
	if err := d2.ApplyPatch(ops); err != nil || d2.String() != `{"a":{"x":1},"b":{"x":2}}` {
		t.Fatalf("second application: %v %s", err, d2)
	}
}

func FuzzApplyPatch(f *testing.F) {
	f.Add(`[{"op":"add","path":"/a/0","value":1}]`)
	f.Add(`[{"op":"move","from":"/l","path":"/l/0"}]`)
	f.Add(`[{"op":"copy","from":"/o","path":"/o/k"}]`)
	f.Add(`[{"op":"test","path":"","value":{}}]`)
	f.Fuzz(func(t *testing.T, patch string) {
		var ops []PatchOperation
		if err := json.Unmarshal([]byte(patch), &ops); err != nil {
			return
		}
		d := mustDoc(t, `{"a":1,"l":[1,2],"o":{"k":[{"x":1}]}}`)
		before := d.String()
		if err := d.ApplyPatch(ops); err != nil {
			if d.String() != before {
				t.Fatalf("failed patch changed the document: %s", patch)
			}
			return
		}
		if !json.Valid(d.Bytes()) {
			t.Fatalf("invalid document after %s", patch)
		}
	})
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
