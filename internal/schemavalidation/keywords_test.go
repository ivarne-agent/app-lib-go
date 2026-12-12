package schemavalidation

import (
	"fmt"
	"testing"

	"altinn.studio/app-lib-go/formdata"
)

// TestFormatsMatchAjv runs format values through a schema {"field": {type, format}} and compares the verdict with
// the frontend's (ajv 8.20.0, ajv-formats 3.0.1, ajv-formats-draft2019 1.6.1, the options of createValidator and
// the filter of deriveSchemaValidations). The first rows are the table of SchemaValidation.test.tsx in the app
// frontend; the rest probe the edges. ajv is the verdict Node gave for each row.
func TestFormatsMatchAjv(t *testing.T) {
	tests := []struct {
		format, typ, value string
		ajv                bool
	}{
		{"date", "string", `"2020-01-01"`, true},
		{"date", "string", `"1985-04-12T23:20:50.52Z"`, false},
		{"date", "string", `"asdfasdf"`, false},
		{"date-time", "string", `"2020-01-01"`, false},
		{"date-time", "string", `"1985-04-12T23:20:50.52Z"`, true},
		{"date-time", "string", `"asdfasdf"`, false},
		{"time", "string", `"23:20:50.52Z"`, true},
		{"time", "string", `"2020-01-01"`, false},
		{"time", "string", `"1985-04-12T23:20:50.52Z"`, false},
		{"time", "string", `"asdfasdf"`, false},
		{"duration", "string", `"P3Y6M4DT12H30M5S"`, true},
		{"duration", "string", `"P23DT23H"`, true},
		{"duration", "string", `"P3Y6M4DT12H30M5"`, false},
		{"duration", "string", `"asdfasdf"`, false},
		{"email", "string", `"test@gmail.com"`, true},
		{"email", "string", `"æøå@gmail.com"`, false},
		{"email", "string", `"asdfasdf"`, false},
		{"idn-email", "string", `"test@gmail.com"`, true},
		{"idn-email", "string", `"æøå@gmail.com"`, true},
		{"idn-email", "string", `"asdfasdf"`, false},
		{"hostname", "string", `"altinn.no"`, true},
		{"hostname", "string", `"altinnæøå.no."`, false},
		{"hostname", "string", `"altinn/studio"`, false},
		{"idn-hostname", "string", `"altinn.no"`, true},
		{"idn-hostname", "string", `"altinnæøå.no."`, true},
		{"idn-hostname", "string", `"altinn/studio"`, false},
		{"ipv4", "string", `"192.168.10.101"`, true},
		{"ipv4", "string", `"192.168.10.999"`, false},
		{"ipv4", "string", `"asdfasdf"`, false},
		{"ipv6", "string", `"2001:0db8:85a3:0000:0000:8a2e:0370:7334"`, true},
		{"ipv6", "string", `"2001:0db8:85a3::8a2e:0370:7334"`, true},
		{"ipv6", "string", `"2001:0db8:85a3::8a2e:0370:733m"`, false},
		{"ipv6", "string", `"asdfasdf"`, false},
		{"uuid", "string", `"123e4567-e89b-12d3-a456-426614174000"`, true},
		{"uuid", "string", `"123e4567-e89b-12d3-a456-42661417400g"`, false},
		{"uuid", "string", `"asdfasdf"`, false},
		{"uri", "string", `"http://altinn.no"`, true},
		{"uri", "string", `"http://altinn.no/æøå"`, false},
		{"uri", "string", `"#/hei"`, false},
		{"uri", "string", `"asdfasdf"`, false},
		{"uri-reference", "string", `"http://altinn.no"`, true},
		{"uri-reference", "string", `"#/hei"`, true},
		{"uri-reference", "string", `"%%"`, false},
		{"uri-reference", "string", `"#/æøå"`, false},
		{"iri", "string", `"http://altinn.no/æøå"`, true},
		{"iri", "string", `"asdfasdf"`, false},
		{"iri-reference", "string", `"http://altinn.no/æøå"`, true},
		{"iri-reference", "string", `"#/æøå"`, true},
		{"iri-reference", "string", `"javascript:;"`, false},
		{"uri-template", "string", `"http://{org}.apps.altinn.no/{org}/{app}"`, true},
		{"uri-template", "string", `"http://altinn.no/"`, true},
		{"uri-template", "string", `"htt%p://altinn.no"`, false},
		{"json-pointer", "string", `"/foo/bar"`, true},
		{"json-pointer", "string", `"0"`, false},
		{"json-pointer", "string", `"1/a~1b"`, false},
		{"relative-json-pointer", "string", `"/foo/bar"`, false},
		{"relative-json-pointer", "string", `"0"`, true},
		{"relative-json-pointer", "string", `"1/a~1b"`, true},
		{"regex", "string", `"^\\d{4}-\\d{2}-\\d{2}$"`, true},
		{"regex", "string", `"^\\d{4}-\\d{2}-(\\d{2}$"`, false},
		{"time", "string", `"23:20:50"`, false},
		{"time", "string", `"23:20:50+0100"`, true},
		{"time", "string", `"23:20:50+01"`, true},
		{"time", "string", `"23:59:60Z"`, true},
		{"time", "string", `"22:59:60-01:00"`, true},
		{"time", "string", `"23:59:60+01:00"`, false},
		{"time", "string", `"12:00:00z"`, true},
		{"time", "string", `"24:00:00Z"`, false},
		{"date-time", "string", `"2020-01-01 10:00:00Z"`, true},
		{"date-time", "string", `"2020-01-01t10:00:00z"`, true},
		{"date-time", "string", `"2020-02-30T10:00:00Z"`, false},
		{"date-time", "string", `"2020-01-01T10:00:00"`, false},
		{"date-time", "string", `"2020-01-01T10:00:00+0100"`, true},
		{"date", "string", `"2020-02-29"`, true},
		{"date", "string", `"2019-02-29"`, false},
		{"date", "string", `"2020-1-01"`, false},
		{"email", "string", `"a@localhost"`, false},
		{"email", "string", `"\"a b\"@x.no"`, false},
		{"email", "string", `"a@[127.0.0.1]"`, false},
		{"email", "string", `"a..b@x.no"`, false},
		{"uuid", "string", `"urn:uuid:123e4567-e89b-12d3-a456-426614174000"`, true},
		{"duration", "string", `"P1W2D"`, true},
		{"duration", "string", `"P1.5Y"`, true},
		{"duration", "string", `"PT"`, false},
		{"duration", "string", `"P"`, false},
		{"duration", "string", `"PT1H"`, true},
		{"uri", "string", `"http://altinn.no/a b"`, false},
		{"uri", "string", `"mailto:a@b.no"`, true},
		{"hostname", "string", `"-a.no"`, false},
		{"hostname", "string", `"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.no"`, false},
		{"idn-email", "string", `"test@localhost"`, false},
		{"idn-email", "string", `"a@b.c"`, false},
		{"idn-email", "string", `"\"a b\"@x.no"`, true},
		{"idn-email", "string", `"a@[IPv6:::1]"`, true},
		{"iri", "string", `"http://altinn.no/#x"`, false},
		{"iri", "string", `"HTTP://altinn.no"`, true},
		{"iri", "string", `"foo://x"`, false},
		{"iri-reference", "string", `"foo:bar"`, false},
		{"iri-reference", "string", `"//x/y"`, true},
		{"year", "string", `"2020"`, true},
		{"year", "string", `"20201"`, false},
		{"year-month", "string", `"2020-13"`, false},
		{"year-month", "string", `"2020-12"`, true},
		{"regex", "string", `"a\\Z"`, false},
		{"regex", "string", `"(?<n>a)\\k<n>"`, true},
		{"regex", "string", `"(?=a)b"`, true},
		{"int32", "integer", `2147483648`, false},
		{"int32", "integer", `2147483647`, true},
		{"int32", "number", `1.5`, false},
		{"unknown-format", "string", `"anything"`, true},
	}
	// knownDifferences are rows ("format value") where Go and the frontend disagree; none at the moment.
	knownDifferences := map[string]string{}
	for _, tt := range tests {
		t.Run(tt.format+" "+tt.value, func(t *testing.T) {
			got := formatValid(t, tt.format, tt.typ, tt.value)
			if why, ok := knownDifferences[tt.format+" "+tt.value]; ok {
				if got == tt.ajv {
					t.Errorf("listed as a known difference (%s), but Go now agrees with Ajv", why)
				}
				return
			}
			if got != tt.ajv {
				t.Errorf("valid = %v, Ajv says %v", got, tt.ajv)
			}
		})
	}
	// The frontend table's rows for "", null and a missing value: valid for every format.
	for _, f := range []string{"date", "date-time", "time", "duration", "email", "idn-email", "hostname", "idn-hostname",
		"ipv4", "ipv6", "uuid", "uri", "uri-reference", "iri", "iri-reference", "uri-template", "json-pointer",
		"relative-json-pointer", "regex"} {
		for _, v := range []string{`""`, `null`, ``} {
			if !formatValid(t, f, "string", v) {
				t.Errorf("%s %q: not valid", f, v)
			}
		}
	}
}

// formatValid validates {"field": value} (no field when value is empty) and reports whether there is no issue.
func formatValid(t *testing.T, format, typ, value string) bool {
	t.Helper()
	v, err := Compile("formats.schema.json", []byte(fmt.Sprintf(`{"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object", "properties": {"field": {"type": %q, "format": %q}}}`, typ, format)))
	if err != nil {
		t.Fatal(err)
	}
	data := `{}`
	if value != "" {
		data = `{"field": ` + value + `}`
	}
	doc, err := formdata.ParseDocument([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	issues := v.Validate(doc, "nb")
	for _, is := range issues {
		if is.Field != "field" || (is.Code != "format" && is.Code != "type") {
			t.Errorf("unexpected issue %+v", is)
		}
	}
	return len(issues) == 0
}

func TestPunycode(t *testing.T) {
	// want is punycode.toASCII in Node 24
	tests := []struct{ in, want string }{
		{"altinnæøå.no.", "xn--altinn-nuah6n.no."},
		{"bücher.example", "xn--bcher-kva.example"},
		{"münchen", "xn--mnchen-3ya"},
		{"ascii.no", "ascii.no"},
	}
	for _, tt := range tests {
		got, ok := toASCII(tt.in)
		if !ok || got != tt.want {
			t.Errorf("toASCII(%q) = %q, %v; want %q", tt.in, got, ok, tt.want)
		}
	}
}

func TestCountDigits(t *testing.T) {
	tests := []struct {
		text    string
		integer bool
		want    int
	}{
		{"12345", true, 5},
		{"-12345", true, 5},
		{"12.0", true, 2},
		{"1.5e3", true, 4},
		{"12.50", false, 4},
		{"0.5", false, 2},
		{"-0.001", false, 4},
		{"1e2", false, 3},
		{"12", false, 2},
	}
	for _, tt := range tests {
		if got := countDigits(tt.text, tt.integer); got != tt.want {
			t.Errorf("countDigits(%q, %v) = %d, want %d", tt.text, tt.integer, got, tt.want)
		}
	}
}

func TestStripJSONC(t *testing.T) {
	tests := []struct{ in, want string }{
		{`{"a": 1}`, `{"a": 1}`},
		{"{\n// c\n\"a\": 1, /* x */ \"b\": [1,2,],\n}", "{\n\n\"a\": 1,   \"b\": [1,2]\n}"},
		{`{"a": "// not a comment, /* nor this */,]"}`, `{"a": "// not a comment, /* nor this */,]"}`},
		{`{"a": "\"//"}`, `{"a": "\"//"}`},
		{`{"a": 1 /* open`, `{"a": 1 /* open`},
	}
	for _, tt := range tests {
		if got := string(stripJSONC([]byte(tt.in))); got != tt.want {
			t.Errorf("stripJSONC(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestZAnchor(t *testing.T) {
	for s, want := range map[string]bool{`a\Z`: true, `\Z`: false, `a\\Z`: false, `^a$`: false} {
		if got := zAnchor(s); got != want {
			t.Errorf("zAnchor(%q) = %v, want %v", s, got, want)
		}
	}
}
