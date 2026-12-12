package schemavalidation

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// TestRegexpMatchesJavaScript checks the engine against JavaScript. js is new RegExp(pattern).test(input) in
// Node 24, the RegExp Ajv builds without the u flag. want differs from js only where the difference is known and
// not handled.
func TestRegexpMatchesJavaScript(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		js      bool
		want    bool
	}{
		// Designer and real-world patterns.
		{`^[0-9]{11}$`, "12345678901", true, true},
		{`^[0-9]{11}$`, "1234567890", false, false},
		{`^[0-9]{11}$`, "1234567890a", false, false},
		{`^[0-9]{11}$`, "12345678901\n", false, false},
		{`^\d{4}$`, "0150", true, true},
		{`^\d{4}$`, "015", false, false},
		{`^\d{4}$`, "١٢٣٤", false, false}, // Arabic-Indic digits
		{`^\d{4}$`, "0150\n", false, false},
		{`^[A-ZÆØÅ][a-zæøå]+$`, "Ærlig", true, true},
		{`^[A-ZÆØÅ][a-zæøå]+$`, "Østby", true, true},
		{`^[A-ZÆØÅ][a-zæøå]+$`, "ærlig", false, false},
		{`^[A-ZÆØÅ][a-zæøå]+$`, "Erlig\n", false, false},
		{`^[A-ZÆØÅ][a-zæøå]+$`, "Émile", false, false},
		{`^(?=.*[A-Z])(?=.*\d).{8,}$`, "Passw0rdX", true, true},
		{`^(?=.*[A-Z])(?=.*\d).{8,}$`, "password1", false, false},
		{`^(?=.*[A-Z])(?=.*\d).{8,}$`, "Pw0", false, false},
		{`^(?=.*[A-Z])(?=.*\d).{8,}$`, "Ab1\nefghij", false, false},
		{`(?=(?:^[0-9]{3}$)$)^[-+]?[0-9]+(?:[.,]0+)?$`, "123", true, true},
		{`(?=(?:^[0-9]{3}$)$)^[-+]?[0-9]+(?:[.,]0+)?$`, "1234", false, false},
		{`(?=(?:^[0-9]{3}$)$)^[-+]?[0-9]+(?:[.,]0+)?$`, "12a", false, false},
		{`(?=(?:^[0-9]{3}$)$)^[-+]?[0-9]+(?:[.,]0+)?$`, "123\n", false, false},
		{`^(?!000)\d{3}$`, "001", true, true},
		{`^(?!000)\d{3}$`, "000", false, false},
		{`^(\w)\1$`, "aa", true, true},
		{`^(\w)\1$`, "ab", false, false},
		{`^(\w)\1$`, "ææ", false, false},
		{`(?<=NO)\d{9}$`, "NO123456789", true, true},
		{`(?<=NO)\d{9}$`, "SE123456789", false, false},
		{`^\d+(?<!0)$`, "120", false, false},
		{`^\d+(?<!0)$`, "121", true, true},
		{`^(?<y>\d{4})-\k<y>$`, "2020-2020", true, true},
		{`^(?<y>\d{4})-\k<y>$`, "2020-2021", false, false},
		{`^\S+@\S+\.\S+$`, "ola@nordmann.no", true, true},
		{`^\S+@\S+\.\S+$`, "ola nordmann.no", false, false},

		// A pattern searches; it is not implicitly anchored.
		{`[0-9]`, "abc1", true, true},
		{`\d`, "abc", false, false},
		{``, "anything", true, true},

		// Anchors and line terminators.
		{`abc$`, "abc\n", false, false},
		{`abc$`, "abc\r\n", false, false},
		{`^abc`, "x\nabc", false, false},
		{`^.$`, "\n", false, false},
		{`^.$`, "\r", false, false},
		{`^.$`, "\u0085", true, true},
		{`^.$`, "\u2028", false, true}, // regexp2: "." excludes only \n and \r
		{`^.$`, "\u2029", false, true},

		// Classes.
		{`^\w+$`, "abc_19", true, true},
		{`^\w+$`, "æøå", false, false},
		{`^\W$`, "æ", true, true},
		{`^\D$`, "١", true, true},
		{`^\s$`, " ", true, true},
		{`^\s$`, "\t", true, true},
		{`^\s$`, "\v", true, true},
		{`^\s$`, "\u00a0", true, true},
		{`^\s$`, "\ufeff", true, true},
		{`^\s$`, "\u2028", true, true},
		{`^\s$`, "\u3000", true, true},
		{`^\s$`, "\u0085", false, false},
		{`^\s$`, "\u180e", false, false},
		{`^[^]$`, "\n", true, true},
		{`^[]$`, "x", false, false},
		{`^[\b]$`, "\b", true, true},
		{`^[\d-x]$`, "-", true, true},

		// Escapes.
		{`^æ$`, "æ", true, true},
		{`^\u{e6}$`, "æ", false, false}, // u{e6}: "u" repeated 230 times
		{`^\u{2}$`, "uu", true, true},
		{`^\x41$`, "A", true, true},
		{`^\x{2}$`, "xx", true, true},
		{`^a\/b$`, "a/b", true, true},
		{`^[a\-z]$`, "-", true, true},
		{`^[a\-z]$`, "b", false, false},
		{`^a\-b$`, "a-b", true, true},
		{`^\cJ$`, "\n", true, true},
		{`^\0$`, "\x00", true, true},
		{`^\q$`, "q", true, true},
		{`^\8$`, "8", true, true},
		{`^(a)\2$`, "a\x02", true, true},
		{`^\1(a)$`, "a", true, true},
		{`\k<x>`, "k<x>", true, true},
		{`^\Q.\E$`, "Q.E", true, true},

		// Braces that are not quantifiers are literals.
		{`^a{$`, "a{", true, true},
		{`^a{1$`, "a{1", true, true},
		{`^a{,2}$`, "a{,2}", true, true},
		{`^}$`, "}", true, true},
		{`^]$`, "]", true, true},

		{`^(?i:abc)$`, "ABC", true, true},

		// Strings are UTF-16: a character outside the Basic Multilingual Plane is two units.
		{`^.$`, "😀", false, false},
		{`^..$`, "😀", true, true},
		{`^.{2}$`, "😀", true, true},
		{`^.{1,3}$`, "😀😀", false, false},
		{`^😀$`, "😀", true, true},
		{`^[^a]$`, "😀", false, false},
		{`^[^a]+$`, "😀", true, true},
		{`^😀$`, "😀", true, true},
		{`^[😀]$`, "😀", false, false},
		{`^[😀]{2}$`, "😀", true, true},
		{`^[^😀]$`, "😀", false, false},
		{`^\😀$`, "😀", true, true},
		{`^\\😀$`, `\😀`, true, true},

		// Known differences, not handled.
		{`\bfoo\b`, "æfooæ", true, false}, // regexp2: \b and \B use Unicode word characters
		{`\Bé`, "aé", false, true},
		{`^\p{L}+$`, "abc", false, true}, // regexp2: \p{...} is a Unicode class, in JavaScript "p{...}"
		{`^\p{L}+$`, "p{L}", true, false},
		{`\Aabc\z`, "abc", false, true}, // regexp2: .NET anchors \A, \z, \Z, \G
		{`^\Aabc$`, "Aabc", true, false},
		{`^\e$`, "e", true, false}, // regexp2: escape character
		{`^\a$`, "a", true, false}, // regexp2: bell
		{`^\c$`, `\c`, true, false},
		{`^(?:(a)|b)*\1$`, "ab", true, false}, // regexp2: a capture survives later repetitions
	}
	engine := newRegexpEngine(func(pattern string, err error) {
		t.Errorf("warn(%q, %v)", pattern, err)
	})
	for _, tt := range tests {
		re, err := engine(tt.pattern)
		if err != nil {
			t.Fatalf("engine(%q): %v", tt.pattern, err)
		}
		if got := re.MatchString(tt.input); got != tt.want {
			t.Errorf("%q.MatchString(%q) = %v, want %v (JavaScript: %v)", tt.pattern, tt.input, got, tt.want, tt.js)
		}
		if re.String() != tt.pattern {
			t.Errorf("String() = %q, want %q", re.String(), tt.pattern)
		}
	}
}

func TestRegexpUncompilablePatternMatchesEverything(t *testing.T) {
	for _, pattern := range []string{
		`([a-z]`,
		`[z-a]`,
		`a**`,
		`(?P<n>a)`, // RE2 syntax; JavaScript rejects it too
		`[😀-😂]`,    // a range from a low to a high surrogate without the u flag
	} {
		t.Run(pattern, func(t *testing.T) {
			var warned []string
			engine := newRegexpEngine(func(p string, err error) {
				if err == nil {
					t.Errorf("warn(%q) without an error", p)
				}
				warned = append(warned, p)
			})
			re, err := engine(pattern)
			if err != nil {
				t.Fatalf("engine: %v", err)
			}
			if _, err := engine(pattern); err != nil { // as jsonschema does after the meta-schema check
				t.Fatalf("engine: %v", err)
			}
			if len(warned) != 1 || warned[0] != pattern {
				t.Errorf("warned %q, want [%q]", warned, pattern)
			}
			for _, s := range []string{"", "abc", "([a-z]"} {
				if !re.MatchString(s) {
					t.Errorf("MatchString(%q) = false", s)
				}
			}
			if re.String() != pattern {
				t.Errorf("String() = %q", re.String())
			}
		})
	}
}

func TestRegexpNilWarn(t *testing.T) {
	re, err := newRegexpEngine(nil)(`([a-z]`)
	if err != nil || !re.MatchString("x") {
		t.Fatalf("got %v, %v", re, err)
	}
}

// TestRegexpInSchema compiles schemas through jsonschema, which also runs the engine when it validates the schema
// against the meta-schema.
func TestRegexpInSchema(t *testing.T) {
	var warned []string
	c := jsonschema.NewCompiler()
	c.UseRegexpEngine(newRegexpEngine(func(p string, _ error) { warned = append(warned, p) }))
	if err := c.AddResource("schema.json", map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"orgnr":  map[string]any{"type": "string", "pattern": `(?=(?:^[0-9]{9}$)$)^\d+$`},
			"broken": map[string]any{"type": "string", "pattern": `([a-z]`},
		},
		"patternProperties": map[string]any{`^x-(?!y)`: map[string]any{"type": "integer"}},
	}); err != nil {
		t.Fatal(err)
	}
	sch, err := c.Compile("schema.json")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if len(warned) != 1 || warned[0] != `([a-z]` {
		t.Errorf("warned %q, want [\"([a-z]\"]", warned)
	}
	tests := []struct {
		doc   map[string]any
		valid bool
	}{
		{map[string]any{"orgnr": "123456789", "broken": "anything"}, true},
		{map[string]any{"orgnr": "12345678"}, false},
		{map[string]any{"orgnr": "123456789\n"}, false},
		{map[string]any{"x-a": "not an integer"}, false},
		{map[string]any{"x-y": "not matched by patternProperties"}, true},
	}
	for _, tt := range tests {
		if err := sch.Validate(tt.doc); (err == nil) != tt.valid {
			t.Errorf("Validate(%v) = %v, want valid %v", tt.doc, err, tt.valid)
		}
	}
}

func TestRegexpCatastrophicBacktrackingTimesOut(t *testing.T) {
	re, err := newRegexpEngine(nil)(`^(a+)+$`)
	if err != nil {
		t.Fatal(err)
	}
	// Without a timeout this takes about 5 s at 26 characters and four times longer for every two more.
	start := time.Now()
	got := re.MatchString(strings.Repeat("a", 40) + "!")
	elapsed := time.Since(start)
	if got {
		t.Error("MatchString = true, want false after the timeout")
	}
	if elapsed > matchTimeout+time.Second {
		t.Errorf("took %v", elapsed)
	}
	if !re.MatchString(strings.Repeat("a", 40)) {
		t.Error("MatchString on a matching value = false")
	}
}

func TestRegexpConcurrentMatch(t *testing.T) {
	re, err := newRegexpEngine(nil)(`^(?=.*[A-Z])(?=.*\d)(\w)\w*\1$`)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for g := range 16 {
		wg.Go(func() {
			for i := range 500 {
				s := fmt.Sprintf("A%d%dA", g, i)
				if !re.MatchString(s) {
					t.Errorf("MatchString(%q) = false", s)
					return
				}
				s = fmt.Sprintf("A%d%dB", g, i)
				if re.MatchString(s) {
					t.Errorf("MatchString(%q) = true", s)
					return
				}
			}
		})
	}
	wg.Wait()
}

func BenchmarkRegexp(b *testing.B) {
	const pattern, input = `^[0-9]{11}$`, "12345678901"
	b.Run("regexp", func(b *testing.B) {
		re := regexp.MustCompile(pattern)
		for b.Loop() {
			re.MatchString(input)
		}
	})
	b.Run("engine", func(b *testing.B) {
		re, _ := newRegexpEngine(nil)(pattern)
		for b.Loop() {
			re.MatchString(input)
		}
	})
	b.Run("engine/lookahead", func(b *testing.B) {
		re, _ := newRegexpEngine(nil)(`(?=(?:^[0-9]{11}$)$)^[-+]?[0-9]+(?:[.,]0+)?$`)
		for b.Loop() {
			re.MatchString(input)
		}
	})
}
