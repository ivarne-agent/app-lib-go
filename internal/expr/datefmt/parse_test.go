package datefmt

import (
	"errors"
	"testing"
	"time"
)

func TestParseValid(t *testing.T) {
	tests := []struct {
		in      string
		want    string // RFC 3339 with nanoseconds
		hasZone bool
		offset  int
	}{
		{"2023-03-04", "2023-03-04T00:00:00Z", false, 0},
		{"2020-02-29", "2020-02-29T00:00:00Z", false, 0},
		{"2000-02-29", "2000-02-29T00:00:00Z", false, 0},
		{"2023-03-04T05:06", "2023-03-04T05:06:00Z", false, 0},
		{"2023-03-04 05:06:07", "2023-03-04T05:06:07Z", false, 0},
		{"2023-03-04t05:06:07z", "2023-03-04T05:06:07Z", true, 0},
		{"2023-03-04T05:06Z", "2023-03-04T05:06:00Z", true, 0},
		{"2023-03-04T05:06-00:00", "2023-03-04T05:06:00Z", true, 0},
		{"2023-03-04T05:06:07.1234567+01:00", "2023-03-04T05:06:07.1234567+01:00", true, 3600},
		{"1937-01-01T12:00:27.87+00:20", "1937-01-01T12:00:27.87+00:20", true, 1200},
		{"1990-12-31T15:59:50.123-08:00", "1990-12-31T15:59:50.123-08:00", true, -8 * 3600},
		{"2020-01-01T00:00:00+14:00", "2020-01-01T00:00:00+14:00", true, 14 * 3600},
		{"2020-01-01T00:00:00-14:00", "2020-01-01T00:00:00-14:00", true, -14 * 3600},
		// Fractions are 100 ns ticks, rounded half to even like .NET Math.Round.
		{"2020-01-01T00:00:00.12345678", "2020-01-01T00:00:00.1234568Z", false, 0},
		{"2020-01-01T00:00:00.123456749", "2020-01-01T00:00:00.1234567Z", false, 0},
		{"2020-01-01T00:00:00.99999999", "2020-01-01T00:00:01Z", false, 0},
		{"2020-01-01T00:00:00.000000001", "2020-01-01T00:00:00Z", false, 0},
		// The ends of the .NET range, in both the local and the UTC clock.
		{"0001-01-01", "0001-01-01T00:00:00Z", false, 0},
		{"0001-01-01T00:00:00-14:00", "0001-01-01T00:00:00-14:00", true, -14 * 3600},
		{"9999-12-31T23:59:59.9999999Z", "9999-12-31T23:59:59.9999999Z", true, 0},
		{"9999-12-31T23:59:59+01:00", "9999-12-31T23:59:59+01:00", true, 3600},
		// .NET $ matches before a final "\n" and the parser skips it.
		{"2023-03-04\n", "2023-03-04T00:00:00Z", false, 0},
		{"2023-03-04T05:06Z\n", "2023-03-04T05:06:00Z", true, 0},
	}
	for _, tt := range tests {
		got, hasZone, err := Parse(tt.in)
		if err != nil {
			t.Errorf("Parse(%q): %v", tt.in, err)
			continue
		}
		if s := got.Format(time.RFC3339Nano); s != tt.want || hasZone != tt.hasZone {
			t.Errorf("Parse(%q) = %s, %v; want %s, %v", tt.in, s, hasZone, tt.want, tt.hasZone)
		}
		if _, off := got.Zone(); off != tt.offset {
			t.Errorf("Parse(%q) offset %d, want %d", tt.in, off, tt.offset)
		}
		if !hasZone && got.Location() != time.UTC {
			t.Errorf("Parse(%q) location %v, want UTC", tt.in, got.Location())
		}
	}
}

func TestParseErrors(t *testing.T) {
	const unknown = "Unknown format"
	const invalid = "Format was recognized, but the date/time is invalid"
	tests := []struct {
		in   string
		kind string
	}{
		{"", unknown},
		{"2020", unknown},
		{"20230328", unknown},
		{"2023-W01", unknown},
		{"1998-1-20", unknown},
		{"06/19/1963", unknown},
		{" 2020-01-01", unknown},
		{"2020-01-01 ", unknown},
		{"2020-01-01\n\n", unknown},
		{"2020-01-01\r\n", unknown},
		{"2020-01-01T", unknown},
		{"2020-01-01T10", unknown},
		{"2020-01-01T10:00:00.", unknown},
		{"2020-01-01T10:00:00.1234567890", unknown},
		{"2020-01-01T10:00:00+0100", unknown},
		{"2020-01-01T10:00:00+01:00Z", unknown},
		{"2023-01-01-08:00", unknown},
		{"2020-01-01Z", unknown},
		{"２０２０-01-01", unknown},
		{"1963-06-1৪", unknown},
		{"2020-01-01 00/00/00", unknown},
		{"0000-01-01", invalid},
		{"2020-00-01", invalid},
		{"2020-13-01", invalid},
		{"2020-01-00", invalid},
		{"2021-02-29", invalid},
		{"1900-02-29", invalid},
		{"2020-04-31", invalid},
		{"2020-01-01T24:00", invalid},
		{"2020-01-01T23:60", invalid},
		{"2020-01-01T23:59:60", invalid},
		{"1998-12-31T23:59:60Z", invalid},
		{"2020-01-01T00:00:00+14:01", invalid},
		{"2020-01-01T00:00:00-24:00", invalid},
		{"2020-01-01T00:00:00+13:60", invalid},
		{"0001-01-01T00:00:00+00:01", invalid},
		{"9999-12-31T23:59:59-00:01", invalid},
		{"9999-12-31T23:59:59.99999999Z", invalid},
	}
	for _, tt := range tests {
		_, _, err := Parse(tt.in)
		want := `Unable to parse date "` + tt.in + `": ` + tt.kind
		if err == nil || err.Error() != want {
			t.Errorf("Parse(%q) error %v, want %q", tt.in, err, want)
			continue
		}
		var pe *ParseError
		if !errors.As(err, &pe) || pe.Input != tt.in || pe.Recognized != (tt.kind == invalid) {
			t.Errorf("Parse(%q) error %#v", tt.in, err)
		}
	}
}

// TestParseCompareDates checks the date strings of the shared compare-is* tests.
func TestParseCompareDates(t *testing.T) {
	for _, s := range []string{
		"2020-02-29", "2020-02-28", "2020-01-01 00:00:05", "2020-01-01T00:00:00", "2020-01-01 05:08:09",
		"2020-01-01 05:08:09.00", "2020-01-02", "2020-01-01 12:00:00-01:00", "2020-01-01T12:59:59+02:00",
		"2022-02-02T00:00", "2022-02-02T00:00Z", "2022-02-02T00:00+00:00", "2022-02-02T23:59:59",
	} {
		if _, _, err := Parse(s); err != nil {
			t.Errorf("Parse(%q): %v", s, err)
		}
	}
	a, _, _ := Parse("2020-01-01 05:08:09")
	b, _, _ := Parse("2020-01-01 05:08:09.00")
	if !a.Equal(b) {
		t.Errorf("%v != %v", a, b)
	}
	z, _, _ := Parse("2022-02-02T00:00Z")
	o, _, _ := Parse("2022-02-02T00:00+00:00")
	if !z.Equal(o) {
		t.Errorf("%v != %v", z, o)
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"2023-03-04", "2023-03-04T05:06:07.1234567+01:00", "9999-12-31T23:59:59.99999999Z"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got, hasZone, err := Parse(s)
		if err != nil {
			return
		}
		if got.Year() < 1 || got.Year() > 9999 || got.UTC().Year() < 1 || got.UTC().Year() > 9999 {
			t.Errorf("Parse(%q) = %v out of range", s, got)
		}
		_ = Format(got, "G yyyy-MM-dd EEEE HH:mm:ss.SSS a", "nb")
		_ = hasZone
	})
}
