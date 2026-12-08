package formdata

import (
	"errors"
	"strings"
	"testing"
)

func TestParseDetectsSyntax(t *testing.T) {
	tests := []struct {
		in      string
		dotted  string // "" with wantErr: no dotted spelling
		pointer string
		wantErr bool
	}{
		{in: "", dotted: "", pointer: ""},
		{in: "a", dotted: "a", pointer: "/a"},
		{in: "a.b", dotted: "a.b", pointer: "/a/b"},
		{in: "a.b[2].c", dotted: "a.b[2].c", pointer: "/a/b/2/c"},
		{in: "a[0][1]", dotted: "a[0][1]", pointer: "/a/0/1"},
		{in: "tidligere-adresse[4].gate", dotted: "tidligere-adresse[4].gate", pointer: "/tidligere-adresse/4/gate"},
		{in: "a b.c", dotted: "a b.c", pointer: "/a b/c"},
		{in: "/", dotted: "", pointer: "/", wantErr: true}, // pointer to the property "" (empty name)
		{in: "/a/b", dotted: "a.b", pointer: "/a/b"},       // keys only: no ambiguity
		{in: "/a/-", pointer: "/a/-", wantErr: true},
		{in: "/a~1b/c~0d", dotted: "a/b.c~d", pointer: "/a~1b/c~0d"}, // only a leading "/" is special in dotted
		{in: "//a", pointer: "//a", wantErr: true},                   // empty name, then a
		{in: "/a.b", pointer: "/a.b", wantErr: true},                 // a name with a dot has no dotted spelling
		{in: "/a/2/c", pointer: "/a/2/c", wantErr: true},             // undecided token
		{in: "/a/02", dotted: "a.02", pointer: "/a/02"},              // leading zero: a key, never an index
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			p, err := Parse(tt.in)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.in, err)
			}
			if got := p.Pointer(); got != tt.pointer {
				t.Errorf("Pointer() = %q, want %q", got, tt.pointer)
			}
			got, err := p.Dotted()
			if tt.wantErr != (err != nil) {
				t.Fatalf("Dotted() = %q, %v; wantErr %v", got, err, tt.wantErr)
			}
			if err == nil && got != tt.dotted {
				t.Errorf("Dotted() = %q, want %q", got, tt.dotted)
			}
			if p.String() == "" && tt.in != "" {
				t.Errorf("String() is empty")
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	for _, in := range []string{
		".", "a.", ".a", "a..b", "a[", "a[]", "a[x]", "a[-1]", "a[1", "a]", "[1]", "a[1]b", "a[1]]", "a[ 1]",
		"a[99999999999]", "a.[1]",
		"/a~", "/a~2", "/~", "a/b", // "a/b" is a dotted name containing '/': only a leading '/' is special
	} {
		p, err := Parse(in)
		if in == "a/b" {
			if err != nil {
				t.Errorf("Parse(%q) = %v, want a one-segment dotted path", in, err)
			}
			_ = p
			continue
		}
		if err == nil {
			t.Errorf("Parse(%q) = %#v, want an error", in, p)
			continue
		}
		if !errors.Is(err, ErrPathSyntax) {
			t.Errorf("Parse(%q) error %v does not match ErrPathSyntax", in, err)
		}
	}
	if _, err := ParseDotted("/a"); err == nil {
		t.Error("ParseDotted(\"/a\") succeeded; a name cannot start with '/'")
	}
	if _, err := ParsePointer("a"); err == nil {
		t.Error("ParsePointer(\"a\") succeeded")
	}
}

func TestPointerEscaping(t *testing.T) {
	p, err := ParsePointer("/a~1b/~0c/d~01")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a/b", "~c", "d~1"}
	for i, s := range p.segs {
		if s.key != want[i] {
			t.Errorf("segment %d = %q, want %q", i, s.key, want[i])
		}
	}
	if got := p.Pointer(); got != "/a~1b/~0c/d~01" {
		t.Errorf("round trip = %q", got)
	}
	built := Path{}.Child("a/b").Child("~").Row(3)
	if got := built.Pointer(); got != "/a~1b/~0/3" {
		t.Errorf("built.Pointer() = %q", got)
	}
}

func TestPathBuilders(t *testing.T) {
	root := Path{}
	if !root.IsRoot() || root.Len() != 0 {
		t.Fatal("zero Path is not the root")
	}
	a := root.Child("a")
	b := a.Child("b")
	c := a.Child("c") // must not share storage with b
	if s, _ := b.Dotted(); s != "a.b" {
		t.Errorf("b = %q", s)
	}
	if s, _ := c.Dotted(); s != "a.c" {
		t.Errorf("c = %q", s)
	}
	r := a.Row(2).Child("x")
	if s, _ := r.Dotted(); s != "a[2].x" {
		t.Errorf("row path = %q", s)
	}
	if !r.Parent().Equal(a.Row(2)) {
		t.Errorf("Parent() = %v", r.Parent())
	}
	if !root.Parent().IsRoot() {
		t.Error("Parent of the root is not the root")
	}
	if _, err := root.Row(1).Dotted(); err == nil {
		t.Error("a row index without a property has no dotted spelling")
	}
	if _, err := a.Row(-1).Dotted(); err == nil {
		t.Error("a negative index has no dotted spelling")
	}
	dp, _ := ParseDotted("a.b")
	pp, _ := ParsePointer("/a/b")
	if !dp.Equal(pp) {
		t.Error("dotted and pointer spelling of the same path are not Equal")
	}
	if dp.Equal(a) {
		t.Error("different lengths are Equal")
	}
}

func TestAppendTokenSpelling(t *testing.T) {
	p, _ := ParsePointer("/a/-")
	if _, err := p.Dotted(); err == nil {
		t.Error("'-' has a dotted spelling")
	}
	if got := p.String(); got != "/a/-" {
		t.Errorf("String() = %q", got)
	}
}

func FuzzParsePath(f *testing.F) {
	for _, s := range []string{"", "a.b[2].c", "/a/b/2", "/a~0/b~1", "a[", "[", "]", "/", "//", "a..b", "/~", "a[0][1].b", "\x00", "ø.å[1]"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		p, err := Parse(s)
		if err != nil {
			return
		}
		// A parsed path always has a pointer spelling that parses back to the same path.
		ptr := p.Pointer()
		q, err := ParsePointer(ptr)
		if err != nil {
			t.Fatalf("Pointer() %q of %q does not parse: %v", ptr, s, err)
		}
		if q.Pointer() != ptr {
			t.Fatalf("pointer round trip %q -> %q", ptr, q.Pointer())
		}
		// A dotted spelling, when there is one, parses back to the same path.
		if d, err := p.Dotted(); err == nil {
			r, err := ParseDotted(d)
			if err != nil {
				t.Fatalf("Dotted() %q of %q does not parse: %v", d, s, err)
			}
			if !r.Equal(p) && !strings.HasPrefix(s, "/") {
				t.Fatalf("dotted round trip %q -> %q", s, d)
			}
		}
	})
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
