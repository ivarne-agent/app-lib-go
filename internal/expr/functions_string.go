package expr

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// The string functions work on the text of EqualsString. They compare ordinally, where .NET compares with the
// invariant culture; the two differ only for characters that the invariant culture ignores or treats as equal,
// such as a soft hyphen or a letter followed by a combining accent.
//
// Lengths and indexes count UTF-16 code units, as .NET and JavaScript do, so an emoji counts as 2. A slice that
// would split a surrogate pair gives U+FFFD for the lone half, since a Go string cannot hold one.

func concat(args []Value) (Value, error) {
	var b strings.Builder
	for _, arg := range args {
		s, _ := arg.EqualsString()
		b.WriteString(s)
	}
	return String(b.String()), nil
}

func twoStrings(args []Value) (a, b string, ok bool) {
	a, aok := args[0].EqualsString()
	b, bok := args[1].EqualsString()
	return a, b, aok && bok
}

func contains(args []Value) (bool, error) {
	if len(args) != 2 {
		return false, newError(fmt.Sprintf("Expected 2 argument(s), got %d", len(args)))
	}
	a, b, ok := twoStrings(args)
	return ok && strings.Contains(a, b), nil
}

func endsWith(args []Value) (bool, error) {
	if len(args) != 2 {
		return false, typeError("Expected 2 argument(s)", "endsWith", args)
	}
	a, b, ok := twoStrings(args)
	return ok && strings.HasSuffix(a, b), nil
}

func startsWith(args []Value) (bool, error) {
	if len(args) != 2 {
		return false, typeError("Expected 2 argument(s)", "startsWith", args)
	}
	a, b, ok := twoStrings(args)
	return ok && strings.HasPrefix(a, b), nil
}

func commaContains(args []Value) (bool, error) {
	if len(args) != 2 {
		return false, typeError("expect 2 arguments", "commaContains", args)
	}
	list, item, ok := twoStrings(args)
	if !ok {
		return false, nil
	}
	for part := range strings.SplitSeq(list, ",") {
		if strings.TrimFunc(part, unicode.IsSpace) == item {
			return true, nil
		}
	}
	return false, nil
}

func stringLength(args []Value) (Value, error) {
	if len(args) != 1 {
		return Undefined, typeError("1 argument", "stringLength", args)
	}
	s, _ := args[0].EqualsString()
	return Number(float64(utf16Len(s))), nil
}

func stringIndexOf(args []Value) (Value, error) {
	if len(args) != 2 {
		return Undefined, newError(fmt.Sprintf("Expected 2 arguments, got %d", len(args)))
	}
	a, b, ok := twoStrings(args)
	if !ok {
		return Null, nil
	}
	i := strings.Index(a, b)
	if i < 0 {
		return Null, nil
	}
	return Number(float64(utf16Len(a[:i]))), nil
}

// maxReplaceBytes limits the result of stringReplace. The result grows with the product of the input sizes, and
// running out of memory in Go ends the whole process instead of one request.
const maxReplaceBytes = 10 << 20

func stringReplace(args []Value) (Value, error) {
	if len(args) != 3 {
		return Undefined, newError(fmt.Sprintf("Expected 3 arguments, got %d", len(args)))
	}
	subject, sok := args[0].EqualsString()
	search, searchOK := args[1].EqualsString()
	replacement, _ := args[2].EqualsString()
	if !sok || !searchOK || subject == "" || search == "" {
		return Null, nil
	}
	size := len(subject) + strings.Count(subject, search)*(len(replacement)-len(search))
	if size > maxReplaceBytes {
		return Undefined, newError(fmt.Sprintf("stringReplace result of %d bytes is larger than the limit of %d bytes", size, maxReplaceBytes))
	}
	return String(strings.ReplaceAll(subject, search, replacement)), nil
}

func stringSlice(args []Value) (Value, error) {
	if len(args) < 2 || len(args) > 3 {
		return Undefined, newError(fmt.Sprintf("Expected 2-3 arguments, got %d", len(args)))
	}
	subject, subjectOK := args[0].EqualsString()
	start, startOK, err := numericArg(args[1])
	if err != nil {
		return Undefined, err
	}
	hasEnd := len(args) == 3
	end, endOK := 0.0, false
	if hasEnd {
		end, endOK, err = numericArg(args[2])
		if err != nil {
			return Undefined, err
		}
	}
	if !startOK || (hasEnd && !endOK) {
		return Undefined, newError("Start/end index cannot be null (if you used an expression like stringIndexOf here, make sure to guard against null)")
	}
	if !subjectOK {
		return Null, nil
	}
	units := utf16.Encode([]rune(subject))
	n := float64(len(units))
	// The arithmetic is in float64 and the casts truncate, as in .NET; math.Min and math.Max keep NaN as
	// Math.Min and Math.Max do, and a NaN index is 0.
	if start < 0 {
		start = n + start
	}
	start = math.Max(0, math.Min(n, start))
	from := int(toInt32(start))
	if !hasEnd {
		return String(string(utf16.Decode(units[from:]))), nil
	}
	if end < 0 {
		end = n + end
	}
	end = math.Max(0, math.Min(n, end))
	length := int(toInt32(end - start))
	if length < 0 {
		return Undefined, newError(fmt.Sprintf("length ('%d') must be a non-negative value. (Parameter 'length')\nActual value was %d.", length, length))
	}
	if from+length > len(units) {
		return Undefined, newError("Index and length must refer to a location within the string. (Parameter 'length')")
	}
	return String(string(utf16.Decode(units[from : from+length]))), nil
}

// utf16Len is the length of s in UTF-16 code units. An invalid UTF-8 byte counts as one unit, as U+FFFD.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// toUpper and toLower map a character as .NET ToUpperInvariant and ToLowerInvariant do. They are Go's simple
// case mapping, except that .NET leaves the dotted capital I (U+0130) and the dotless i (U+0131) as they are.
func toUpper(r rune) rune {
	if r == '\u0131' {
		return r
	}
	return unicode.ToUpper(r)
}

func toLower(r rune) rune {
	if r == '\u0130' {
		return r
	}
	return unicode.ToLower(r)
}

func oneString(args []Value) (string, bool, error) {
	if len(args) != 1 {
		return "", false, newError(fmt.Sprintf("Expected 1 argument, got %d", len(args)))
	}
	s, ok := args[0].EqualsString()
	return s, ok, nil
}

func upperCase(args []Value) (Value, error) {
	return mapString(args, func(s string) string { return strings.Map(toUpper, s) })
}

func lowerCase(args []Value) (Value, error) {
	return mapString(args, func(s string) string { return strings.Map(toLower, s) })
}

func upperCaseFirst(args []Value) (Value, error) {
	return mapString(args, func(s string) string { return mapFirst(s, toUpper) })
}

func lowerCaseFirst(args []Value) (Value, error) {
	return mapString(args, func(s string) string { return mapFirst(s, toLower) })
}

func mapString(args []Value, f func(string) string) (Value, error) {
	s, ok, err := oneString(args)
	if err != nil {
		return Undefined, err
	}
	if !ok {
		return Null, nil
	}
	return String(f(s)), nil
}

// mapFirst maps the first UTF-16 code unit. When the first character is outside the Basic Multilingual Plane, its
// first code unit is half a surrogate pair, which .NET leaves as it is.
func mapFirst(s string, f func(rune) rune) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 || r >= 0x10000 || (r == utf8.RuneError && size == 1) {
		return s
	}
	return string(f(r)) + s[size:]
}
