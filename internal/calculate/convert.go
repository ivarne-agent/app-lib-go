package calculate

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/internal/expr"
)

// maxDecimal is the largest magnitude a .NET decimal holds; a number beyond it cannot be stored in a number field.
const maxDecimal = 79228162514264337593543950335.0

// convert gives the JSON text of v converted to the type t, as ExpressionValue.TryDeserialize converts a result to
// the type of a property of the .NET model, or false when it cannot be. item says that the value is an item of a
// list, where null is refused for numbers and booleans that cannot be null. A nil type, or one the schema does not
// constrain, takes the value as it is.
func convert(v node, t *formdata.Type, item bool) (string, bool) {
	if t == nil || t.Kind() == formdata.KindAny {
		var b strings.Builder
		v.encode(&b)
		return b.String(), true
	}
	if v.kind == kNull {
		if item && nonNullableScalar(t) {
			return "", false
		}
		return "null", true
	}
	switch t.Kind() {
	case formdata.KindString:
		switch v.kind {
		case kString:
			return quote(v.s), true
		case kNumber:
			return quote(expr.FormatNumber(v.num)), true
		case kBool:
			return quote(strconv.FormatBool(v.b)), true
		}
	case formdata.KindNumber, formdata.KindInteger:
		f := v.num
		switch v.kind {
		case kNumber:
		case kString:
			var ok bool
			if f, ok = expr.ParseNumber(v.s); !ok {
				return "", false
			}
		default:
			return "", false
		}
		return numberText(f, t.Kind() == formdata.KindInteger)
	case formdata.KindBoolean:
		var b, ok bool
		switch v.kind {
		case kBool:
			b, ok = v.b, true
		case kNumber:
			b, ok = expr.Number(v.num).BoolLoose()
		case kString:
			b, ok = expr.String(v.s).BoolLoose()
		}
		if ok {
			return strconv.FormatBool(b), true
		}
	case formdata.KindArray:
		if v.kind != kArray {
			return "", false
		}
		var b strings.Builder
		b.WriteByte('[')
		for i, it := range v.items {
			text, ok := convert(it, t.Elem(), true)
			if !ok {
				return "", false
			}
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(text)
		}
		b.WriteByte(']')
		return b.String(), true
	}
	// An object field takes only null here: an object result is merged property by property, and a list item
	// that reaches this is not an object.
	return "", false
}

// numberText is a number as a number field stores it: in an integer field only a whole number in the range of a
// long, in a number field the shortest text that reads back as the same double (ExpressionValue.DoubleToDecimal).
func numberText(f float64, integer bool) (string, bool) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "", false
	}
	if integer {
		if f != math.Trunc(f) || f < -(1<<63) || f >= 1<<63 {
			return "", false
		}
		return strconv.FormatFloat(f, 'f', -1, 64), true
	}
	if math.Abs(f) > maxDecimal {
		return "", false
	}
	d, ok := formdata.DecimalFromFloat(f)
	if !ok {
		return "", false
	}
	return d.String(), true
}

// nonNullableScalar is a number or boolean type that cannot be null: an item of such a list is a .NET value type.
func nonNullableScalar(t *formdata.Type) bool {
	switch t.Kind() {
	case formdata.KindInteger, formdata.KindNumber, formdata.KindBoolean:
		return !t.Nullable()
	}
	return false
}

func quote(s string) string {
	q, _ := json.Marshal(s)
	return string(q)
}
