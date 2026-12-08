package formdata

import (
	"fmt"
	"strconv"
	"strings"
)

// Value is the result of a read. A path with nothing at it, a null and a present value are three different
// states: Exists, IsNull and everything else. Value is small and is passed by value.
//
// The typed readers return (value, ok) and ok is false when the value is missing, null or of another kind. When
// the document is strict they also fail on a schema type mismatch (Int on a string property); since they cannot
// carry the error, it goes to the function given with WithReport.
type Value struct {
	d    *Document
	n    *node
	path Path
	typ  *Type
	err  error
}

// Err is the error of the read: an unparsable path, a row index on something that is not a list, and, in a strict
// document, a path the schema does not have. It is nil for a path that is merely missing.
func (v Value) Err() error { return v.err }

// Path is the concrete path that was read, with the row indexes of the context added. It is the path as given
// when the read failed.
func (v Value) Path() Path { return v.path }

// Exists reports whether there is a value, null included.
func (v Value) Exists() bool { return v.n != nil }

// IsNull reports whether the value is present and null.
func (v Value) IsNull() bool { return v.n != nil && v.n.kind == kNull }

// IsEmpty reports whether the value is missing, null or the empty string.
func (v Value) IsEmpty() bool {
	return v.n == nil || v.n.kind == kNull || v.n.kind == kString && v.n.s == ""
}

// IsObject and IsArray report the shape of the value.
func (v Value) IsObject() bool { return v.n != nil && v.n.kind == kObject }

// IsArray reports whether the value is a list.
func (v Value) IsArray() bool { return v.n != nil && v.n.kind == kArray }

// Len is the number of rows of a list or properties of an object, and 0 for anything else.
func (v Value) Len() int {
	switch {
	case v.n == nil:
		return 0
	case v.n.kind == kArray:
		return len(v.n.arr)
	case v.n.kind == kObject:
		return len(v.n.obj)
	}
	return 0
}

// JSON returns the value as compact JSON, or nil when it is missing.
func (v Value) JSON() []byte {
	if v.n == nil {
		return nil
	}
	return v.n.appendJSON(nil)
}

// fits reports a mismatch between a reader and the schema type in a strict document.
func (v Value) fits(reader string, want ...Kind) bool {
	if v.d == nil || !v.d.strictOn() || !v.typ.known() {
		return true
	}
	for _, k := range want {
		if v.typ.kind == k {
			return true
		}
	}
	v.d.violation(&PathError{
		Kind:     ErrType,
		Path:     v.path.String(),
		DataType: v.d.dataType(),
		Msg:      fmt.Sprintf("read with %s, but the schema type is %s", reader, v.typ.kind),
	})
	return false
}

// String returns the value of a string.
func (v Value) String() (string, bool) {
	if !v.fits("String", KindString) || v.n == nil || v.n.kind != kString {
		return "", false
	}
	return v.n.s, true
}

// Bool returns the value of a boolean.
func (v Value) Bool() (bool, bool) {
	if !v.fits("Bool", KindBoolean) || v.n == nil || v.n.kind != kBool {
		return false, false
	}
	return v.n.b, true
}

// Number returns the source text of a number, exactly as it is stored, such as "1.50".
func (v Value) Number() (string, bool) {
	if !v.fits("Number", KindInteger, KindNumber) || v.n == nil || v.n.kind != kNumber {
		return "", false
	}
	return v.n.s, true
}

// Int returns a number that is a whole number in the range of int64; 12, 12.0 and 1.2e1 all read as 12.
func (v Value) Int() (int64, bool) {
	if !v.fits("Int", KindInteger, KindNumber) || v.n == nil || v.n.kind != kNumber {
		return 0, false
	}
	n, ok := scanNumber(v.n.s)
	if !ok {
		return 0, false
	}
	return n.integer()
}

// Float returns the nearest float64 of a number. It is false when the number is out of range.
func (v Value) Float() (float64, bool) {
	if !v.fits("Float", KindInteger, KindNumber) || v.n == nil || v.n.kind != kNumber {
		return 0, false
	}
	f, err := strconv.ParseFloat(v.n.s, 64)
	return f, err == nil && !(f > 1.7976931348623157e308 || f < -1.7976931348623157e308)
}

// Decimal returns a number exactly. It is false for a number with an exponent beyond +-1000.
func (v Value) Decimal() (Decimal, bool) {
	if !v.fits("Decimal", KindInteger, KindNumber) || v.n == nil || v.n.kind != kNumber {
		return Decimal{}, false
	}
	return ParseDecimal(v.n.s)
}

// Text renders a scalar as text, for fields such as dataValues: a string as it is, a number as its source text,
// a boolean as "true" or "false". Missing, null, objects and lists give "". The result does not depend on any
// locale.
func (v Value) Text() string {
	if v.n == nil {
		return ""
	}
	switch v.n.kind {
	case kString, kNumber:
		return v.n.s
	case kBool:
		return strconv.FormatBool(v.n.b)
	}
	return ""
}

// GoString helps when a Value is printed in a failing test.
func (v Value) GoString() string {
	var b strings.Builder
	b.WriteString("Value{")
	switch {
	case v.err != nil:
		b.WriteString("err: " + v.err.Error())
	case v.n == nil:
		b.WriteString("missing")
	default:
		b.Write(v.JSON())
	}
	b.WriteString("}")
	return b.String()
}
