package schemavalidation

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/dlclark/regexp2"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// matchTimeout bounds one pattern match, since regexp2 backtracks and the value is user input. regexp2 checks it
// against a clock that ticks every 100 ms, so a runaway match stops up to 200 ms later (measured: 200 ms in all).
const matchTimeout = 100 * time.Millisecond

// newRegexpEngine returns the engine that compiles the schema's "pattern" and "patternProperties". warn is
// called, at compile time, for a pattern that is not checked. The patterns it compiles have no time budget.
func newRegexpEngine(warn func(pattern string, err error)) jsonschema.RegexpEngine {
	return newBudgetedEngine(warn, nil)
}

// newBudgetedEngine is newRegexpEngine with patterns that charge their matches to the budget in ref, when it has
// one.
//
// Patterns are written for the browser, where Ajv runs them as JavaScript RegExp without the u flag, so they are
// compiled with regexp2 in ECMAScript mode and matched against the value's UTF-16 code units. A pattern regexp2
// cannot compile is reported to warn and matches every value, so that the schema still compiles. A match that
// exceeds matchTimeout is not a match.
//
// jsonschema runs the engine twice per pattern: when it validates the schema against the meta-schema (format
// "regex") and when it compiles it. warn is called only the first time.
func newBudgetedEngine(warn func(pattern string, err error), ref *budgetRef) jsonschema.RegexpEngine {
	var (
		mu     sync.Mutex
		warned = map[string]bool{}
	)
	return func(pattern string) (jsonschema.Regexp, error) {
		re, err := compileECMAScript(pattern)
		if err == nil {
			re.budget = ref
		}
		if err != nil {
			mu.Lock()
			first := !warned[pattern]
			// The bound only matters if format "regex" is asserted on data, where every value is a pattern.
			if first && len(warned) < maxWarned {
				warned[pattern] = true
			}
			mu.Unlock()
			if first && warn != nil {
				warn(pattern, err)
			}
			return matchAll(pattern), nil
		}
		return re, nil
	}
}

// maxWarned bounds the patterns an engine remembers having warned about.
const maxWarned = 1000

// ecmaRegexp is a compiled pattern. It is safe for concurrent use: regexp2 keeps per-match state in runners it
// pools under a mutex.
type ecmaRegexp struct {
	re      *regexp2.Regexp
	pattern string
	budget  *budgetRef // nil for no budget
}

func compileECMAScript(pattern string) (re *ecmaRegexp, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("regexp2 panicked: %v", r)
		}
	}()
	c, err := regexp2.Compile(utf16Pattern(pattern), regexp2.ECMAScript)
	if err != nil {
		return nil, err
	}
	c.MatchTimeout = matchTimeout
	return &ecmaRegexp{re: c, pattern: pattern}, nil
}

// MatchString reports whether the pattern matches somewhere in s. A match that times out reports false. Once the
// budget of the validation is spent, s is not matched and counts as a match, so that it gets no issue.
func (r *ecmaRegexp) MatchString(s string) bool {
	if b := r.budget.current(); b != nil && b.spent() {
		b.skipped++
		return true
	}
	ok, err := r.re.MatchRunes(utf16Units(s))
	return err == nil && ok
}

func (r *ecmaRegexp) String() string { return r.pattern }

// budget is the time one validation may spend matching patterns: until deadline, and while ctx is not done.
type budget struct {
	ctx      context.Context
	deadline time.Time
	cause    error // why it is spent, nil before
	skipped  int   // values not matched because it is spent
}

func (b *budget) spent() bool {
	if b.cause != nil {
		return true
	}
	if b.ctx.Err() != nil {
		b.cause = context.Cause(b.ctx)
	} else if !time.Now().Before(b.deadline) {
		b.cause = ErrPatternBudget
	}
	return b.cause != nil
}

// budgetRef holds the budget of the validation that uses a compiled schema. A compiled schema serves one
// validation at a time, so it needs no lock.
type budgetRef struct{ b *budget }

func (r *budgetRef) current() *budget {
	if r == nil {
		return nil
	}
	return r.b
}

// matchAll stands in for a pattern that could not be compiled.
type matchAll string

func (matchAll) MatchString(string) bool { return true }

func (m matchAll) String() string { return string(m) }

// utf16Units returns s as UTF-16 code units, one rune each, which is how JavaScript sees a string: a character
// outside the Basic Multilingual Plane is two units, so "." and "{n}" count it twice.
func utf16Units(s string) []rune {
	n := 0
	for _, c := range s {
		n++
		if c > 0xFFFF {
			n++
		}
	}
	units := make([]rune, 0, n)
	for _, c := range s {
		if c > 0xFFFF {
			hi, lo := utf16.EncodeRune(c)
			units = append(units, hi, lo)
			continue
		}
		units = append(units, c)
	}
	return units
}

// utf16Pattern writes each character outside the Basic Multilingual Plane as two \u escapes, so that the pattern
// sees the same code units as utf16Units gives the input. A backslash before such a character escapes only its
// first unit, as in JavaScript without the u flag.
func utf16Pattern(pattern string) string {
	if !strings.ContainsFunc(pattern, func(c rune) bool { return c > 0xFFFF }) {
		return pattern
	}
	var b strings.Builder
	escaped := false
	for _, c := range pattern {
		if c > 0xFFFF {
			hi, lo := utf16.EncodeRune(c)
			if !escaped {
				b.WriteByte('\\')
			}
			fmt.Fprintf(&b, "u%04X\\u%04X", hi, lo)
			escaped = false
			continue
		}
		b.WriteRune(c)
		escaped = c == '\\' && !escaped
	}
	return b.String()
}
