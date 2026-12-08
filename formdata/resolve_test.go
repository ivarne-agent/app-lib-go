package formdata

import (
	"errors"
	"math"
	"testing"
)

// TestResolveAddIndexToPath ports TestAddIndexToPath of the .NET source generator tests
// (Altinn.App.SourceGenerator.Integration.Tests/UnitTest/TestAddIndexToPath.cs). The .NET function returns null
// where this one returns an error; the error kind says why.
func TestResolveAddIndexToPath(t *testing.T) {
	tests := []struct {
		path    string
		rows    []int
		want    string
		wantErr error
	}{
		{path: "skjemainnhold", rows: []int{214}, want: "skjemainnhold[214]"},
		{path: "skjemainnhold.navn", rows: []int{214, 33}, want: "skjemainnhold[214].navn"}, // surplus index ignored
		{path: "skjemainnhold.alder", rows: []int{214}, want: "skjemainnhold[214].alder"},
		{path: "skjemainnhold.finnes-ikke", rows: []int{214, 1}, wantErr: ErrNotInSchema},
		{path: "skjemainnhold.adresse.gate", rows: []int{math.MaxInt32}, want: "skjemainnhold[2147483647].adresse.gate"},
		{path: "skjemainnhold.tidligere-adresse.gate", rows: []int{0, 4}, want: "skjemainnhold[0].tidligere-adresse[4].gate"},
		{path: "skjemainnhold.tidligere-adresse", rows: []int{0, 4}, want: "skjemainnhold[0].tidligere-adresse[4]"},
		{path: "skjemainnhold.tidligere-adresse[6]", rows: []int{0, 4}, want: "skjemainnhold[0].tidligere-adresse[6]"},
		// an explicit index ends the use of the context indexes
		{path: "skjemainnhold[6].tidligere-adresse", rows: []int{0, 4}, want: "skjemainnhold[6].tidligere-adresse"},
		{path: "skjemainnhold[6].tidligere-adresse.gate", rows: []int{0, 4}, wantErr: ErrNoRowIndex},
		{path: "skjemainnhold", rows: nil, want: "skjemainnhold"}, // the whole list
		{path: "skjemainnhold.navn", rows: nil, wantErr: ErrNoRowIndex},
		{path: "", want: ""}, // .NET: null. The root is a path here
		{path: "eierAdresse.gate", rows: []int{3}, want: "eierAdresse.gate"},
		{path: "eierAdresse[0]", wantErr: ErrNotList}, // .NET: DataModelException "Index on non indexable property"
		{path: "eierAdresse[0].gate", wantErr: ErrNotList},
		{path: "skjemainnhold[1].navn[0]", wantErr: ErrNotList},
		{path: "skjemainnhold[-1].navn", wantErr: ErrPathSyntax}, // .NET: DataModelException
	}

	for _, empty := range []bool{true, false} {
		name := "schema only"
		if !empty {
			name = "schema and data"
		}
		t.Run(name, func(t *testing.T) {
			d := mustDoc(t, `{}`, WithSchema(mustSchema(t, skjemaSchema)))
			if !empty {
				d = skjema(t, false)
			}
			for _, tt := range tests {
				got, err := d.Resolve(tt.path, tt.rows...)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Resolve(%q, %v) = %v, %v; want error %v", tt.path, tt.rows, got, err, tt.wantErr)
					}
					continue
				}
				if err != nil {
					t.Errorf("Resolve(%q, %v): %v", tt.path, tt.rows, err)
					continue
				}
				if s := got.String(); s != tt.want {
					t.Errorf("Resolve(%q, %v) = %q, want %q", tt.path, tt.rows, s, tt.want)
				}
			}
		})
	}
}

func TestResolveNegativeContextIndexMatchesNothing(t *testing.T) {
	d := skjema(t, false)
	p, err := d.Resolve("skjemainnhold.alder", -1)
	if err != nil {
		t.Fatal(err)
	}
	if p.Pointer() != "/skjemainnhold/-1/alder" {
		t.Errorf("got %s", p.Pointer())
	}
	if v := d.Get("skjemainnhold.alder", -1); v.Exists() || v.Err() != nil {
		t.Errorf("Get with a negative row = %#v", v)
	}
}

// Without a schema the lists are found from the data; a list that does not exist yet cannot be told from an
// object, so only explicit indexes work on it.
func TestResolveWithoutSchema(t *testing.T) {
	d := mustDoc(t, skjemaData)
	p, err := d.Resolve("skjemainnhold.tidligere-adresse.gate", 1, 0)
	if err != nil || p.String() != "skjemainnhold[1].tidligere-adresse[0].gate" {
		t.Errorf("= %v, %v", p, err)
	}
	if _, err := d.Resolve("skjemainnhold.navn"); !errors.Is(err, ErrNoRowIndex) {
		t.Errorf("list without an index: %v", err)
	}
	if _, err := d.Resolve("eierAdresse[1]"); !errors.Is(err, ErrNotList) {
		t.Errorf("index on an object: %v", err)
	}
	p, err = d.Resolve("unknown.x", 5)
	if err != nil || p.String() != "unknown.x" {
		t.Errorf("unknown path without schema = %v, %v", p, err)
	}
}

func TestResolvePointerTokens(t *testing.T) {
	withSchema := skjema(t, false)
	data := mustDoc(t, `{"a":{"0":"zero"},"l":[{"0":1}]}`)
	empty := mustDoc(t, `{}`)
	emptyWithSchema := mustDoc(t, `{}`, WithSchema(mustSchema(t, skjemaSchema)))

	tests := []struct {
		name    string
		d       *Document
		ptr     string
		want    string // pointer spelling of the resolved path, and whether the tokens are indexes
		wantIdx []bool
		wantErr error
	}{
		{"array in data", withSchema, "/skjemainnhold/1/navn", "/skjemainnhold/1/navn", []bool{false, true, false}, nil},
		{"object key that looks like a number", data, "/a/0", "/a/0", []bool{false, false}, nil},
		{"row object with numeric key", data, "/l/0/0", "/l/0/0", []bool{false, true, false}, nil},
		{"decided by the schema, no data", emptyWithSchema, "/skjemainnhold/3/navn", "/skjemainnhold/3/navn", []bool{false, true, false}, nil},
		{"undecidable", empty, "/x/0", "", nil, ErrAmbiguous},
		{"append to a list", withSchema, "/skjemainnhold/-", "/skjemainnhold/-", []bool{false, false}, nil},
		{"append in the middle", withSchema, "/skjemainnhold/-/navn", "", nil, ErrPathSyntax},
		{"append to an object is the key -", mustDoc(t, `{"o":{"-":1}}`), "/o/-", "/o/-", []bool{false, false}, nil},
		{"token on a scalar", withSchema, "/skjemanummer/0", "", nil, ErrNotContainer},
		{"unknown property", withSchema, "/skjemainnhold/0/finnes", "", nil, ErrNotInSchema},
		{"index on an object", withSchema, "/eierAdresse/0", "", nil, ErrNotInSchema},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := tt.d.Resolve(tt.ptr)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := p.Pointer(); got != tt.want {
				t.Errorf("Pointer() = %q, want %q", got, tt.want)
			}
			for i, s := range p.segs {
				if isIdx := s.kind == segIdx; isIdx != tt.wantIdx[i] {
					t.Errorf("segment %d: index = %v, want %v", i, isIdx, tt.wantIdx[i])
				}
			}
		})
	}
}

func TestErrNotContainerMessage(t *testing.T) {
	if got := ErrNotContainer.Error(); got != "not an object or list" {
		t.Errorf("message = %q", got)
	}
}
