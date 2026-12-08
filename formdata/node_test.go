package formdata

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestRoundTripKeepsOrderAndNumbers(t *testing.T) {
	in := `{"z":1,"a":[1.0,2.50,1e3,-0,0.1e-5,12345678901234567890123.5e10,1E+2],"m":{"y":null,"x":true,"w":false},"s":"he said \"hi\"\n\t\u0001 é 日本 \\ /"}`
	want := `{"z":1,"a":[1.0,2.50,1e3,-0,0.1e-5,12345678901234567890123.5e10,1E+2],"m":{"y":null,"x":true,"w":false},"s":"he said \"hi\"\n\t\u0001 é 日本 \\ /"}`
	d := mustDoc(t, in)
	if got := d.String(); got != want {
		t.Errorf("round trip:\n got %s\nwant %s", got, want)
	}
	// whitespace is dropped, the order stays
	d = mustDoc(t, "{ \"b\" : 1 ,\n \"a\" : [ ] , \"c\":{ } }")
	if got := d.String(); got != `{"b":1,"a":[],"c":{}}` {
		t.Errorf("got %s", got)
	}
	// the output is valid JSON for encoding/json
	if !json.Valid(d.Bytes()) {
		t.Error("invalid output")
	}
}

func TestEscapesAreDecoded(t *testing.T) {
	d := mustDoc(t, `{"kå":"æ😀\/"}`)
	if got := d.String(); got != "{\"kå\":\"æ😀/\"}" {
		t.Errorf("got %s", got)
	}
	if err := d.Set("/s", "a\x00b\x1f "); err != nil {
		t.Fatal(err)
	}
	if got := d.String(); !strings.Contains(got, `"a\u0000b\u001f`) || !json.Valid([]byte(got)) {
		t.Errorf("got %s", got)
	}
}

func TestEqual(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{`{"a":1,"b":2}`, `{"b":2,"a":1}`, true},
		{`{"a":1}`, `{"a":1.0}`, true},
		{`{"a":1}`, `{"a":1e0}`, true},
		{`{"a":100}`, `{"a":1e2}`, true},
		{`{"a":0}`, `{"a":-0.0}`, true},
		{`{"a":1}`, `{"a":"1"}`, false},
		{`{"a":1}`, `{"a":2}`, false},
		{`{"a":null}`, `{}`, false},
		{`{"a":[1,2]}`, `{"a":[2,1]}`, false},
		{`{"a":[1,2]}`, `{"a":[1,2,3]}`, false},
		{`{"a":{"b":[{"c":true}]}}`, `{"a":{"b":[{"c":true}]}}`, true},
		{`{"a":true}`, `{"a":false}`, false},
		{`{"a":"x"}`, `{"a":"y"}`, false},
		{`{"a":{}}`, `{"a":[]}`, false},
		{`{"a":1,"b":2}`, `{"a":1,"c":2}`, false},
		{`{"a":1e999}`, `{"a":1e999}`, true},
		{`{"a":1e999}`, `{"a":1e998}`, false},
	}
	for _, tt := range tests {
		if got := mustDoc(t, tt.a).Equal(mustDoc(t, tt.b)); got != tt.want {
			t.Errorf("Equal(%s, %s) = %v", tt.a, tt.b, got)
		}
	}
}

func TestNumberHelpers(t *testing.T) {
	good := []string{"0", "-0", "1", "-1.5", "10", "1e5", "1E-5", "0.5e+10", "123456789012345678901234567890"}
	bad := []string{"", "-", "01", "1.", ".5", "1e", "1e+", "+1", "0x1", "1_0", " 1", "1e1000000", "NaN", "1e1001", "00"}
	for _, s := range good {
		if _, ok := scanNumber(s); !ok {
			t.Errorf("scanNumber(%q) failed", s)
		}
	}
	for _, s := range bad {
		if _, ok := scanNumber(s); ok {
			t.Errorf("scanNumber(%q) succeeded", s)
		}
	}
	ints := map[string]struct {
		v  int64
		ok bool
	}{
		"0": {0, true}, "-0": {0, true}, "12": {12, true}, "12.0": {12, true}, "1.2e1": {12, true}, "1200e-2": {12, true},
		"1.5": {0, false}, "9223372036854775807": {9223372036854775807, true}, "9223372036854775808": {0, false},
		"-9223372036854775808": {-9223372036854775808, true}, "1e30": {0, false}, "0e5": {0, true}, "100": {100, true},
	}
	for s, want := range ints {
		n, _ := scanNumber(s)
		if v, ok := n.integer(); v != want.v || ok != want.ok {
			t.Errorf("integer(%q) = %d, %v; want %d, %v", s, v, ok, want.v, want.ok)
		}
	}
	floats := map[float64]string{0: "0", 1: "1", 0.1: "0.1", 1e21: "1e+21", 1e-7: "1e-7", 123456.789: "123456.789", -2.5: "-2.5"}
	for f, want := range floats {
		if got, ok := formatFloat(f); !ok || got != want {
			t.Errorf("formatFloat(%v) = %q, want %q", f, got, want)
		}
	}
	if _, ok := formatFloat(nan()); ok {
		t.Error("formatFloat(NaN)")
	}
}

func TestParseDepthLimit(t *testing.T) {
	deep := strings.Repeat(`[`, 200) + strings.Repeat(`]`, 200)
	if _, err := ParseDocument([]byte(`{"a":` + deep + `}`)); err != nil {
		t.Errorf("depth 200: %v", err)
	}
	// Deep input must not overflow the stack in clone, equal, marshal or the shape check
	d := mustDoc(t, `{"a":`+deep+`}`)
	_ = d.Clone().Equal(d)
	_ = d.Bytes()
	_ = ChangedPaths(d, d.Clone())
	_ = d.InitializeRowIDs()
}

func FuzzDocumentRoundTrip(f *testing.F) {
	for _, s := range []string{`{}`, `{"a":1}`, `{"a":[1,{"b":null}],"c":"d"}`, `{"a":1e5,"b":-0.0}`, `{"a":"é\ud800"}`, `{"a":{"a":{}}}`, `[`, `{"a":1,"a":2}`, "{\"a\":\"\xff\"}"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		d, err := ParseDocument(data)
		if err != nil {
			return
		}
		out := d.Bytes()
		if !json.Valid(out) {
			t.Fatalf("invalid output %q for %q", out, data)
		}
		// Parsing the output gives an equal document with byte-identical output.
		d2, err := ParseDocument(out)
		if err != nil {
			t.Fatalf("output does not parse: %v: %q", err, out)
		}
		if !bytes.Equal(d2.Bytes(), out) {
			t.Fatalf("not stable: %q -> %q", out, d2.Bytes())
		}
		if !d.Equal(d2) || !d.Equal(d.Clone()) {
			t.Fatalf("Equal failed for %q", out)
		}
		// encoding/json agrees on the value
		var a, b any
		if err := json.Unmarshal(out, &a); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &b); err == nil {
			ja, _ := json.Marshal(a)
			jb, _ := json.Marshal(b)
			if !bytes.Equal(ja, jb) {
				t.Fatalf("value differs from encoding/json: %s vs %s", ja, jb)
			}
		}
		// None of the whole-document operations panics
		d.InitializeRowIDs()
		d.RemoveRowIDs()
		_ = ChangedPaths(d, d2)
		if got := ChangedPaths(d, d2); len(got) != 0 {
			t.Fatalf("a document differs from itself: %v", got)
		}
	})
}

func FuzzPathOperations(f *testing.F) {
	for _, s := range []string{"a", "a.b[1]", "/a/0/b", "/a/-", "a[", "", "/", "list[0].name", "x.y.z"} {
		f.Add(s, "v")
	}
	f.Fuzz(func(t *testing.T, path, val string) {
		d := mustDoc(t, skjemaData, WithSchema(mustSchema(t, skjemaSchema)))
		loose := mustDoc(t, skjemaData)
		for _, doc := range []*Document{d, loose} {
			_ = doc.Get(path)
			_ = doc.Get(path, 1, 0)
			_, _ = doc.Resolve(path, 0, 1)
			_ = doc.Set(path, val)
			_, _ = doc.AddRow(path, val)
			_ = doc.Remove(path, DeleteRow)
			_, _ = doc.Rows(path)
			_, _ = doc.RowCount(path, 1)
			if !json.Valid(doc.Bytes()) {
				t.Fatalf("invalid document after operations on %q", path)
			}
		}
		// Set, AddRow and Remove never make a document that does not fit its schema.
		if errs := d.CheckShape(); len(errs) != 0 {
			t.Fatalf("operations on %q produced shape errors: %v", path, errs)
		}
	})
}

func TestLargeObjectsStayLinear(t *testing.T) {
	var b strings.Builder
	b.WriteByte('{')
	for i := 0; i < 50000; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `"key%d":1`, i)
	}
	b.WriteByte('}')
	d := mustDoc(t, b.String())
	c := d.Clone()
	if !d.Equal(c) || len(ChangedPaths(d, c)) != 0 { // quadratic with a linear lookup: minutes
		t.Error("clone differs")
	}
}
