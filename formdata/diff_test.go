package formdata

import (
	"reflect"
	"testing"
)

func TestChangedPaths(t *testing.T) {
	tests := []struct {
		name       string
		prev, next string
		want       []string // pointers
	}{
		{"same", `{"a":1}`, `{"a":1}`, nil},
		{"order and number spelling are not changes", `{"a":1,"b":2.0}`, `{"b":2,"a":1.0}`, nil},
		{"scalar", `{"a":1,"b":2}`, `{"a":1,"b":3}`, []string{"/b"}},
		{"added property", `{"a":1}`, `{"a":1,"b":2}`, []string{"/b"}},
		{"removed property", `{"a":1,"b":2}`, `{"a":1}`, []string{"/b"}},
		{"missing to null", `{}`, `{"a":null}`, []string{"/a"}},
		{"null to value", `{"a":null}`, `{"a":"x"}`, []string{"/a"}},
		{"type change reported at the property", `{"a":{"x":1}}`, `{"a":[1]}`, []string{"/a"}},
		{"nested", `{"o":{"p":{"q":1,"r":2}}}`, `{"o":{"p":{"q":1,"r":3}}}`, []string{"/o/p/r"}},
		{"added object is one path", `{}`, `{"o":{"x":1,"y":2}}`, []string{"/o"}},
		{"row field", `{"l":[{"a":1},{"a":2}]}`, `{"l":[{"a":1},{"a":3}]}`, []string{"/l/1/a"}},
		{"added row", `{"l":[{"a":1}]}`, `{"l":[{"a":1},{"a":2}]}`, []string{"/l/1"}},
		{"added rows", `{"l":[]}`, `{"l":[1,2]}`, []string{"/l/0", "/l/1"}},
		{"removed last row", `{"l":[1,2,3]}`, `{"l":[1,2]}`, []string{"/l/2"}},
		{"deleted first row: rows are compared by position", `{"l":[{"a":1},{"a":2}]}`, `{"l":[{"a":2}]}`, []string{"/l/0/a", "/l/1"}},
		{"row set to null", `{"l":[{"a":1}]}`, `{"l":[null]}`, []string{"/l/0"}},
		{"string list item", `{"t":["a","b"]}`, `{"t":["a","c"]}`, []string{"/t/1"}},
		{"several, in prev order then new", `{"a":1,"b":2}`, `{"b":3,"a":2,"c":1}`, []string{"/a", "/b", "/c"}},
		{"bool", `{"a":true}`, `{"a":false}`, []string{"/a"}},
		{"string to number", `{"a":"1"}`, `{"a":1}`, []string{"/a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ChangedPaths(mustDoc(t, tt.prev), mustDoc(t, tt.next))
			var ptrs []string
			for _, p := range got {
				ptrs = append(ptrs, p.Pointer())
			}
			if !reflect.DeepEqual(ptrs, tt.want) {
				t.Errorf("got %v, want %v", ptrs, tt.want)
			}
		})
	}
}

// The usual use: clone, apply the patch and the hooks, then ask what changed.
func TestChangedPathsAfterPatchAndSet(t *testing.T) {
	d := skjema(t, false)
	prev := d.Clone()
	if err := d.ApplyPatch(parseOps(t, `[{"op":"replace","path":"/skjemainnhold/0/navn","value":"Ola"}]`)); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("skjemainnhold.alder", 44, 0); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range ChangedPaths(prev, d) {
		s, _ := p.Dotted()
		got = append(got, s)
	}
	if want := []string{"skjemainnhold[0].navn", "skjemainnhold[0].alder"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestChangedPathsConcreteRowsOverlapDottedQuery(t *testing.T) {
	changed := ChangedPaths(mustDoc(t, `{"a":[{"b":1}]}`), mustDoc(t, `{"a":[{"b":2}]}`))
	q, _ := Parse("a.b")
	if len(changed) != 1 || !q.Overlaps(changed[0]) {
		t.Errorf("changed = %v", changed)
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
