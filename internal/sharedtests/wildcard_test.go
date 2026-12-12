package sharedtests

import (
	"testing"
	"unicode"
)

// wildcardMatch reports whether s matches pattern as FluentAssertions' WithMessage does: case-insensitive,
// '*' is any run of characters (also none), '?' is exactly one character, everything else is literal.
func wildcardMatch(pattern, s string) bool {
	p, str := foldRunes(pattern), foldRunes(s)
	pi, si := 0, 0
	star, mark := -1, 0
	for si < len(str) {
		switch {
		case pi < len(p) && p[pi] == '*':
			star, mark = pi, si
			pi++
		case pi < len(p) && (p[pi] == '?' || p[pi] == str[si]):
			pi++
			si++
		case star >= 0:
			mark++
			si = mark
			pi = star + 1
		default:
			return false
		}
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}

// containsMatch matches message against *pattern*, as WithMessage($"*{pattern}*") does.
func containsMatch(pattern, message string) bool {
	return wildcardMatch("*"+pattern+"*", message)
}

// prefixMatch matches message against pattern*, as WithMessage(pattern + "*") does.
func prefixMatch(pattern, message string) bool {
	return wildcardMatch(pattern+"*", message)
}

func foldRunes(s string) []rune {
	r := []rune(s)
	for i, c := range r {
		r[i] = simpleFold(c)
	}
	return r
}

// simpleFold maps a rune to a canonical case so that comparison is case-insensitive.
func simpleFold(r rune) rune {
	low := r
	for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
		if f < low {
			low = f
		}
	}
	return low
}

func TestWildcardMatch(t *testing.T) {
	tests := []struct {
		pattern, s string
		want       bool
	}{
		{"", "", true},
		{"", "a", false},
		{"*", "", true},
		{"*", "anything", true},
		{"abc", "ABC", true},
		{"ABC", "abc", true},
		{"abc", "abcd", false},
		{"abc*", "abcd", true},
		{"*bc", "abc", true},
		{"*bc", "abcd", false},
		{"*b*", "abc", true},
		{"*x*", "abc", false},
		{"a?c", "abc", true},
		{"a?c", "ac", false},
		{"a?c", "abbc", false},
		{"a*b*c", "aXXbYYc", true},
		{"a*b*c", "aXXbYY", false},
		{"**a", "ba", true},
		{"*a*a*", "bab", false},
		{"*a*a*", "baab", true},
		{"a*a", "aba", true},
		{"a*ab", "aab", true},
		{"a*ab", "aaab", true},
		{"a*ab", "aaba", false},
		{"*\n*", "a\nb", true},
		{"*Æ*", "xæx", true},
		{"?", "æ", true},
		{"?", "", false},
		{"a.c", "abc", false},
		{"a(b)", "A(B)", true},
	}
	for _, tc := range tests {
		if got := wildcardMatch(tc.pattern, tc.s); got != tc.want {
			t.Errorf("wildcardMatch(%q, %q) = %v, want %v", tc.pattern, tc.s, got, tc.want)
		}
	}
}

func TestMatchesFailure(t *testing.T) {
	if !containsMatch("Expected", "xx expected yy") {
		t.Error("containsMatch should match anywhere")
	}
	if containsMatch("Expected", "") {
		t.Error("containsMatch should not match an empty message")
	}
	if !containsMatch("", "any error") {
		t.Error("empty pattern matches any error")
	}
	if !prefixMatch("Wrong*thing", "wrong other thing and more") {
		t.Error("prefixMatch should allow wildcards")
	}
	if prefixMatch("thing", "a thing") {
		t.Error("prefixMatch is anchored at the start")
	}
}
