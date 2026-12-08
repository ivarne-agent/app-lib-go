package formdata

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestCheckShape(t *testing.T) {
	tests := []struct {
		name string
		data string
		want []string // "pointer: message part"
	}{
		{"valid", skjemaData, nil},
		{"empty", `{}`, nil},
		{"string for integer", `{"skjemainnhold":[{"alder":"42"}]}`, []string{"/skjemainnhold/0/alder: expected integer, found string"}},
		{"fraction for integer", `{"skjemainnhold":[{"alder":4.5}]}`, []string{"/skjemainnhold/0/alder: expected integer, found 4.5"}},
		{"integer written as 42.0", `{"skjemainnhold":[{"alder":42.0}]}`, nil},
		{"integer written as 4.2e1", `{"skjemainnhold":[{"alder":4.2e1}]}`, nil},
		{"integer beyond int64", `{"skjemainnhold":[{"alder":99999999999999999999}]}`, []string{"expected integer"}},
		{"number for string", `{"skjemanummer":12}`, []string{"/skjemanummer: expected string, found number"}},
		{"bool for string", `{"skjemanummer":true}`, []string{"/skjemanummer: expected string, found boolean"}},
		{"string for bool", `{"skjemainnhold":[{"deltar":"true"}]}`, []string{"/skjemainnhold/0/deltar: expected boolean, found string"}},
		{"object for list", `{"skjemainnhold":{}}`, []string{"/skjemainnhold: expected list, found object"}},
		{"list for object", `{"eierAdresse":[]}`, []string{"/eierAdresse: expected object, found array"}},
		{"string row", `{"skjemainnhold":["x"]}`, []string{"/skjemainnhold/0: expected object, found string"}},
		{"string in an integer list", `{"skjemainnhold":[{"withListOfInt":[1,"2"]}]}`, []string{"/skjemainnhold/0/withListOfInt/1: expected integer"}},
		{"unknown property", `{"skjemanumer":"1"}`, []string{`/skjemanumer: unknown property "skjemanumer", did you mean "skjemanummer"?`}},
		{"unknown property in a row", `{"skjemainnhold":[{"navn":"x","foo":1}]}`, []string{`/skjemainnhold/0/foo: unknown property "foo"`}},
		{"null where null is fine", `{"skjemanummer":null,"eierAdresse":null,"skjemainnhold":[null,{"belop":null,"adresse":{"poststed":null}}]}`, nil},
		{"null integer property", `{"skjemainnhold":[{"alder":null}]}`, nil},
		{"null boolean property", `{"skjemainnhold":[{"deltar":null}]}`, nil},
		{"null in a list of integers", `{"skjemainnhold":[{"withListOfInt":[1,null]}]}`, []string{"/skjemainnhold/0/withListOfInt/1: null is not allowed for an item of a list of integer"}},
		{"null in a list of strings", `{"skjemainnhold":[{"adresse":{"tags":["a",null]}}]}`, nil},
		{"row id on a row", `{"skjemainnhold":[{"altinnRowId":"7c9e6679-7425-40de-944b-e07fc1f90ae7","navn":"x"}]}`, nil},
		{"row id that is not a string", `{"skjemainnhold":[{"altinnRowId":5}]}`, []string{"/skjemainnhold/0/altinnRowId: expected string, found number"}},
		{"row id on the root", `{"altinnRowId":"x"}`, []string{"unknown property"}},
		{"row id on a nested object", `{"skjemainnhold":[{"adresse":{"altinnRowId":"x"}}]}`, []string{"unknown property"}},
		{"several errors", `{"skjemanummer":1,"skjemaversjon":2}`, []string{"/skjemanummer", "/skjemaversjon"}},
		{"number literal not readable", `{"skjemainnhold":[{"belop":1e5000}]}`, []string{"not a number this runtime can read"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := mustDoc(t, tt.data, WithSchema(mustSchema(t, skjemaSchema)))
			errs := d.CheckShape()
			if len(errs) != len(tt.want) {
				t.Fatalf("errors = %v, want %d", errs, len(tt.want))
			}
			for i, e := range errs {
				if got := e.Path.Pointer() + ": " + e.Message; !strings.Contains(got, tt.want[i]) {
					t.Errorf("error %d = %q, want it to contain %q", i, got, tt.want[i])
				}
				if e.Error() == "" {
					t.Error("empty Error()")
				}
			}
		})
	}
}

func TestCheckShapeUnknownIsAnOption(t *testing.T) {
	data := `{"skjemanumer":"1","skjemainnhold":[{"foo":1,"alder":"x"}]}`
	strict := mustDoc(t, data, WithSchema(mustSchema(t, skjemaSchema)))
	errs := strict.CheckShape()
	if len(errs) != 3 || !errs[0].Unknown || errs[1].Path.Pointer() != "/skjemainnhold/0/foo" || !errs[1].Unknown || errs[2].Unknown {
		t.Errorf("default: %v", errs)
	}
	lax := mustDoc(t, data, WithSchema(mustSchema(t, skjemaSchema)), WithAllowUnknownProperties(true))
	errs = lax.CheckShape()
	if len(errs) != 1 || errs[0].Path.Pointer() != "/skjemainnhold/0/alder" {
		t.Errorf("allowed: %v", errs)
	}
	// the option also covers objects written with Set
	if err := lax.Set("eierAdresse", map[string]any{"gate": "x", "extra": 1}); err != nil {
		t.Errorf("Set with an unknown property while allowed: %v", err)
	}
	if err := strict.Set("eierAdresse", map[string]any{"gate": "x", "extra": 1}); err == nil {
		t.Error("Set with an unknown property while rejected")
	}
}

func TestCheckShapeNoSchemaAndAny(t *testing.T) {
	if errs := mustDoc(t, `{"a":1}`).CheckShape(); errs != nil {
		t.Errorf("no schema: %v", errs)
	}
	s := mustSchema(t, `{"properties":{"free":{},"o":{"type":"object","properties":{"x":{"type":"string"}}}}}`)
	d := mustDoc(t, `{"free":{"anything":[1,"x",null]},"o":{"x":"y"}}`, WithSchema(s))
	if errs := d.CheckShape(); len(errs) != 0 {
		t.Errorf("Any accepts everything: %v", errs)
	}
}

// A patch that writes a wrong type is applied by ApplyPatch and found by CheckShape, as the API layer does it.
func TestPatchThenShapeCheck(t *testing.T) {
	d := skjema(t, false)
	work := d.Clone()
	if err := work.ApplyPatch(parseOps(t, `[{"op":"replace","path":"/skjemainnhold/0/alder","value":"old"}]`)); err != nil {
		t.Fatal(err)
	}
	errs := work.CheckShape()
	if len(errs) != 1 || errs[0].Path.Pointer() != "/skjemainnhold/0/alder" {
		t.Fatalf("errs = %v", errs)
	}
	// the caller keeps the original
	if n, _ := d.Get("skjemainnhold[0].alder").AsInt(); n != 42 {
		t.Error("the original changed")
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
