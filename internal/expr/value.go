package expr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Kind is the JSON type of a Value.
type Kind uint8

// The kinds of a Value. Undefined is a value that is not there, such as an expression property that is not set.
const (
	KindUndefined Kind = iota
	KindNull
	KindBool
	KindString
	KindNumber
	KindObject
	KindArray
)

// Value is an argument or result of an expression: a JSON value with the coercion rules of ExpressionValue in
// Altinn.App.Core. Numbers are float64, as in .NET and the frontend. An object or array is kept as compact JSON
// text. The zero Value is Undefined.
type Value struct {
	s    string
	n    float64
	kind Kind
	b    bool
}

// Undefined, Null, True and False are the values without content.
var (
	Undefined = Value{}
	Null      = Value{kind: KindNull}
	True      = Value{kind: KindBool, b: true}
	False     = Value{kind: KindBool}
)

// Bool returns a boolean value.
func Bool(b bool) Value { return Value{kind: KindBool, b: b} }

// String returns a string value.
func String(s string) Value { return Value{kind: KindString, s: s} }

// Number returns a number value.
func Number(n float64) Value { return Value{kind: KindNumber, n: n} }

// FromJSON reads any JSON value. Numbers become float64; an object or array is kept as compact JSON.
func FromJSON(data []byte) (Value, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return Undefined, fmt.Errorf("expr: empty JSON value")
	}
	switch data[0] {
	case '{', '[':
		if !json.Valid(data) {
			return Undefined, fmt.Errorf("expr: invalid JSON value")
		}
		var buf bytes.Buffer
		if err := json.Compact(&buf, data); err != nil {
			return Undefined, fmt.Errorf("expr: invalid JSON value: %w", err)
		}
		kind := KindObject
		if data[0] == '[' {
			kind = KindArray
		}
		return Value{kind: kind, s: buf.String()}, nil
	case '"':
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return Undefined, fmt.Errorf("expr: invalid JSON string: %w", err)
		}
		return String(s), nil
	}
	switch string(data) {
	case "null":
		return Null, nil
	case "true":
		return True, nil
	case "false":
		return False, nil
	}
	if !json.Valid(data) {
		return Undefined, fmt.Errorf("expr: invalid JSON value")
	}
	return Number(parseJSONNumber(string(data))), nil
}

// parseJSONNumber reads a JSON number as .NET GetDouble does: a number out of range is an infinity.
func parseJSONNumber(text string) float64 {
	f, _ := strconv.ParseFloat(text, 64)
	return f
}

// Kind is the JSON type of the value.
func (v Value) Kind() Kind { return v.kind }

// IsNull reports whether the value is Null or Undefined.
func (v Value) IsNull() bool { return v.kind == KindNull || v.kind == KindUndefined }

// AsBool returns the value of a boolean.
func (v Value) AsBool() (value, ok bool) { return v.b, v.kind == KindBool }

// AsString returns the value of a string.
func (v Value) AsString() (string, bool) {
	if v.kind != KindString {
		return "", false
	}
	return v.s, true
}

// AsNumber returns the value of a number.
func (v Value) AsNumber() (float64, bool) { return v.n, v.kind == KindNumber }

// KindName is the name .NET's JsonValueKind has for the value, which error messages use: Undefined, Null, True,
// False, String, Number, Object or Array.
func (v Value) KindName() string {
	switch v.kind {
	case KindNull:
		return "Null"
	case KindBool:
		if v.b {
			return "True"
		}
		return "False"
	case KindString:
		return "String"
	case KindNumber:
		return "Number"
	case KindObject:
		return "Object"
	case KindArray:
		return "Array"
	}
	return "Undefined"
}

// JSON is the value as JSON text, with a number written as .NET writes a double (see FormatNumber). Undefined
// gives "undefined", and NaN and the infinities their .NET names, so the result is for messages; MarshalJSON
// gives JSON that can always be read back.
func (v Value) JSON() string {
	switch v.kind {
	case KindNull:
		return "null"
	case KindBool:
		return strconv.FormatBool(v.b)
	case KindString:
		return quote(v.s)
	case KindNumber:
		return FormatNumber(v.n)
	case KindObject, KindArray:
		return v.s
	}
	return "undefined"
}

// String is JSON, so that fmt prints a Value as error messages quote it.
func (v Value) String() string { return v.JSON() }

// MarshalJSON implements json.Marshaler. Undefined is written as null; NaN and the infinities are an error.
func (v Value) MarshalJSON() ([]byte, error) {
	switch v.kind {
	case KindUndefined:
		return []byte("null"), nil
	case KindNumber:
		if math.IsNaN(v.n) || math.IsInf(v.n, 0) {
			return nil, fmt.Errorf("expr: %s cannot be written as JSON", FormatNumber(v.n))
		}
	}
	return []byte(v.JSON()), nil
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *Value) UnmarshalJSON(data []byte) error {
	parsed, err := FromJSON(data)
	if err != nil {
		return err
	}
	*v = parsed
	return nil
}

// Text is the value as text for a user (.NET ToStringForText): a string as it is, anything else as JSON. ok is
// false for Null.
func (v Value) Text() (text string, ok bool) {
	switch v.kind {
	case KindNull:
		return "", false
	case KindString:
		return v.s, true
	}
	return v.JSON(), true
}

// EqualsString is the text the equals function and the string functions compare (.NET ToStringForEquals). ok is
// false when the value counts as null: Null, Undefined and the string "null" in any casing. The strings "true"
// and "false" in any casing give the lowercase text, so they equal the booleans.
func (v Value) EqualsString() (text string, ok bool) {
	switch v.kind {
	case KindNull, KindUndefined:
		return "", false
	case KindBool:
		return strconv.FormatBool(v.b), true
	case KindString:
		switch {
		case equalFoldASCII(v.s, "true"):
			return "true", true
		case equalFoldASCII(v.s, "false"):
			return "false", true
		case equalFoldASCII(v.s, "null"):
			return "", false
		}
		return v.s, true
	case KindNumber:
		return FormatNumber(v.n), true
	}
	return v.s, true
}

// equalFoldASCII compares s with a lowercase ASCII word, ignoring the case of ASCII letters only, as .NET
// OrdinalIgnoreCase does for these words: the long s (U+017F) and the Kelvin sign (U+212A) are not s and k.
func equalFoldASCII(s, lower string) bool {
	if len(s) != len(lower) {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != lower[i] {
			return false
		}
	}
	return true
}

// BoolLoose converts to a boolean with the loose rules of .NET ToBoolLoose: Null is false; "true", "false", "1"
// and "0" and the numbers 1 and 0 (also as a string that ParseNumber reads) are booleans. ok is false for
// anything else, Undefined included.
func (v Value) BoolLoose() (value, ok bool) {
	switch v.kind {
	case KindNull:
		return false, true
	case KindBool:
		return v.b, true
	case KindString:
		switch v.s {
		case "true", "1":
			return true, true
		case "false", "0":
			return false, true
		}
		if n, isNumber := ParseNumber(v.s); isNumber {
			return numberAsBool(n)
		}
	case KindNumber:
		return numberAsBool(v.n)
	}
	return false, false
}

func numberAsBool(n float64) (value, ok bool) {
	switch n {
	case 1:
		return true, true
	case 0:
		return false, true
	}
	return false, false
}

var numberPattern = regexp.MustCompile(`^[-+]?[0-9]*\.?[0-9]+([eE][-+]?[0-9]+)?$`)

// ParseNumber reads a number from a string the way the expression functions do: surrounding whitespace is
// ignored, and the rest must be digits with an optional sign, decimal point and exponent. A thousands separator
// or a decimal comma makes it not a number.
func ParseNumber(s string) (float64, bool) {
	trimmed := strings.TrimFunc(s, unicode.IsSpace)
	if !numberPattern.MatchString(trimmed) {
		return 0, false
	}
	f, err := strconv.ParseFloat(trimmed, 64)
	if err != nil && math.IsInf(f, 0) {
		// .NET double.TryParse gives an infinity for a number out of range.
		return f, true
	}
	return f, err == nil
}

// FormatNumber writes a number as .NET double.ToString does with the invariant culture: the shortest digits that
// read back to the same number, in plain notation when the decimal exponent is from -4 to 16, and otherwise as
// 1.5E+17 or 1E-05.
func FormatNumber(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	}
	sci := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, expText, _ := strings.Cut(sci, "e")
	exp, _ := strconv.Atoi(expText)
	if exp >= -4 && exp < 17 {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	sign := "+"
	if exp < 0 {
		sign = "-"
		exp = -exp
	}
	return fmt.Sprintf("%sE%s%02d", mantissa, sign, exp)
}

// quote writes a string as JSON the way .NET does with relaxed escaping: only the quote, the backslash and
// control characters are escaped.
func quote(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return strconv.Quote(s)
	}
	return strings.TrimSuffix(buf.String(), "\n")
}
