package formdata

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestCompletionOnParseAndNew(t *testing.T) {
	sc := mustSchema(t, skjemaSchema)
	d := mustDoc(t, `{"skjemainnhold":[{"navn":"a"},null],"eierAdresse":{"gate":"g"}}`, WithSchema(sc))
	want := `{"skjemainnhold":[{"navn":"a","alder":null,"deltar":null,"belop":null,"adresse":null,"tidligere-adresse":null,"withListOfInt":null},null],"eierAdresse":{"gate":"g","postnummer":null,"poststed":null,"tags":null},"skjemanummer":null,"skjemaversjon":null}`
	if got := d.String(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got := New(WithSchema(sc)).String(); got != `{"skjemanummer":null,"skjemaversjon":null,"skjemainnhold":null,"eierAdresse":null}` {
		t.Errorf("New: %s", got)
	}
	// idempotent
	before := d.String()
	d.completeAll()
	if d.String() != before {
		t.Errorf("not idempotent: %s", d)
	}
	// no schema: nothing is added
	if got := mustDoc(t, `{"a":1}`).String(); got != `{"a":1}` {
		t.Errorf("without schema: %s", got)
	}
	// UnmarshalJSON keeps the schema and completes
	if err := d.UnmarshalJSON([]byte(`{"skjemanummer":"1"}`)); err != nil || !strings.Contains(d.String(), `"eierAdresse":null`) {
		t.Errorf("UnmarshalJSON: %v %s", err, d)
	}
}

func TestCompletionOnSetAndAddRow(t *testing.T) {
	d := mustDoc(t, `{}`, WithSchema(mustSchema(t, skjemaSchema)))
	p, err := d.AddRow("skjemainnhold", map[string]any{"navn": "x"})
	if err != nil {
		t.Fatal(err)
	}
	if v := d.Get(p.String() + ".alder"); !v.IsNull() {
		t.Errorf("row not completed: %s", d)
	}
	if err := d.Set("skjemainnhold[0].adresse.gate", "g"); err != nil {
		t.Fatal(err)
	}
	if v := d.Get("skjemainnhold[0].adresse.postnummer"); !v.IsNull() {
		t.Errorf("created object not completed: %s", d)
	}
	if errs := d.CheckShape(); len(errs) != 0 {
		t.Errorf("shape: %v", errs)
	}
}

func TestAttachSchema(t *testing.T) {
	sc := mustSchema(t, skjemaSchema)
	d := mustDoc(t, `{"skjemanummer":"1","skjemainnhold":[{"alder":"12"}]}`)
	if err := d.AttachSchema(sc); err != nil {
		t.Fatal(err)
	}
	if d.Schema() != sc {
		t.Error("schema not attached")
	}
	if v, ok := d.Get("skjemainnhold[0].alder").AsInt(); !ok || v != 12 {
		t.Errorf("not coerced: %s", d)
	}
	if !d.Get("eierAdresse").IsNull() || !d.Get("skjemainnhold[0].navn").IsNull() {
		t.Errorf("not completed: %s", d)
	}
	if err := d.AttachSchema(sc); err != nil {
		t.Errorf("same schema again: %v", err)
	}
	other := mustSchema(t, `{"type":"object","properties":{"x":{"type":"string"}}}`)
	if err := d.AttachSchema(other); err == nil || !strings.Contains(err.Error(), "already has the schema") {
		t.Errorf("other schema: %v", err)
	}
	if err := d.AttachSchema(nil); err == nil {
		t.Error("nil schema accepted")
	}

	bad := mustDoc(t, `{"skjemanummer":5}`)
	before := bad.String()
	if err := bad.AttachSchema(sc); !errors.Is(err, ErrType) {
		t.Errorf("wrong type: %v", err)
	}
	if bad.Schema() != nil || bad.String() != before {
		t.Errorf("a failed attach changed the document: %s", bad)
	}
	unk := mustDoc(t, `{"skjemanumer":"1"}`)
	if err := unk.AttachSchema(sc); !errors.Is(err, ErrNotInSchema) || !strings.Contains(err.Error(), "skjemanummer") {
		t.Errorf("unknown property: %v", err)
	}
}

func TestConfigure(t *testing.T) {
	var got []error
	d := New(WithSchema(mustSchema(t, skjemaSchema)))
	d.Configure(WithStrict(true), WithReport(func(err error) { got = append(got, err) }), WithSchema(nil))
	if d.Schema() == nil {
		t.Fatal("Configure replaced the schema")
	}
	if d.Get("nope").Err() == nil {
		t.Error("not strict")
	}
	_, _ = d.Get("skjemanummer").AsInt()
	if len(got) != 1 {
		t.Errorf("reports = %v", got)
	}
}

func TestValueStringer(t *testing.T) {
	d := mustDoc(t, `{"s":"Ola","n":42,"f":1.50,"b":true,"z":null,"o":{"a":1},"l":[1,"x"]}`)
	tests := []struct{ path, want string }{
		{"s", `"Ola"`}, {"n", "42"}, {"f", "1.50"}, {"b", "true"}, {"z", "null"},
		{"o", `{"a":1}`}, {"l", `[1,"x"]`}, {"missing", "<missing>"},
	}
	for _, tt := range tests {
		v := d.Get(tt.path)
		for _, got := range []string{fmt.Sprint(v), fmt.Sprintf("%v", v), fmt.Sprintf("%s", v), v.String()} {
			if got != tt.want {
				t.Errorf("%s: printed %q, want %q", tt.path, got, tt.want)
			}
		}
	}
	if got := fmt.Sprintf("%v", d.Get("a[")); !strings.HasPrefix(got, "<error: ") {
		t.Errorf("error read printed %q", got)
	}
	var _ fmt.Stringer = Value{}
}

// FuzzAttachSchema: a document that AttachSchema accepts is complete, passes CheckShape, and stays as it is when
// completed again; one it refuses is unchanged.
func FuzzAttachSchema(f *testing.F) {
	sc := mustSchema(f, skjemaSchema)
	f.Add(skjemaData)
	f.Add(`{}`)
	f.Add(`{"skjemainnhold":[{"alder":"5"},null,{"adresse":{"gate":"g"}}]}`)
	f.Add(`{"skjemanummer":3}`)
	f.Fuzz(func(t *testing.T, data string) {
		d, err := ParseDocument([]byte(data))
		if err != nil {
			return
		}
		before := d.String()
		if err := d.AttachSchema(sc); err != nil {
			if d.Schema() != nil || d.String() != before {
				t.Fatalf("a failed attach changed the document: %s -> %s", before, d)
			}
			return
		}
		if errs := d.CheckShape(); len(errs) != 0 {
			t.Fatalf("attached document fails CheckShape: %v\n%s", errs, d)
		}
		done := d.String()
		d.completeAll()
		if d.String() != done {
			t.Fatalf("completion is not idempotent: %s -> %s", done, d)
		}
	})
}
