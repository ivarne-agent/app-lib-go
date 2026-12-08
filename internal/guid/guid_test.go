package guid

import "testing"

func TestValid(t *testing.T) {
	for s, want := range map[string]bool{
		"142452aa-6047-484c-93b7-1aef8d777c31":  true,
		"142452AA-6047-484C-93B7-1AEF8D777C31":  true,
		"142452aa-6047-484c-93b7-1aef8d777c3":   false, // too short
		"142452aa-6047-484c-93b7-1aef8d777c311": false, // too long
		"142452aa-6047-484c-93b7-1aef8d777c3g":  false, // not hex
		"142452aa604-7484c-93b7-1aef8d777c31x":  false, // dashes in the wrong place
		"":                                      false,
		"142452aa-6047-484c-93b7-1aef8d777c3é":  false,
	} {
		if got := Valid(s); got != want {
			t.Errorf("Valid(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestNew(t *testing.T) {
	a, b := New(), New()
	if !Valid(a) || a == b || a[14] != '4' {
		t.Errorf("New() = %q, %q", a, b)
	}
}
