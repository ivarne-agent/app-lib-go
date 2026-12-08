package jsonenum

import "testing"

func TestDecode(t *testing.T) {
	names := map[string]int{"person": 1, "organisation": 2}
	for in, want := range map[string]int{`1`: 1, ` 2 `: 2, `"3"`: 3, `"Person"`: 1, `"ORGANISATION"`: 2} {
		if got, err := Decode([]byte(in), "party type", names); err != nil || got != want {
			t.Errorf("Decode(%s) = %d, %v, want %d", in, got, err, want)
		}
	}
	for _, in := range []string{`"nope"`, `true`, `{}`, `"`, ``} {
		if _, err := Decode([]byte(in), "party type", names); err == nil {
			t.Errorf("Decode(%s): want an error", in)
		}
	}
	if _, err := Decode([]byte(`"x"`), "party type", names); err == nil || err.Error() != `unknown party type "x"` {
		t.Errorf("error text: %v", err)
	}
}
