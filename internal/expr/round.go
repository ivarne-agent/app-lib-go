package expr

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// maxRoundPrecision bounds the decimal places of round. .NET accepts up to 999,999,999 and writes them all; a
// double has at most 1074 decimal places that are not zero, so more only pads with zeros.
const maxRoundPrecision = 10_000

func round(args []Value) (Value, error) {
	if len(args) < 1 || len(args) > 2 {
		return Undefined, typeError(fmt.Sprintf("Expected 1-2 argument(s), got %d", len(args)), "round", args)
	}
	number, err := numericArgOrZero(args[0])
	if err != nil {
		return Undefined, err
	}
	precision := int32(0)
	if len(args) == 2 {
		p, err := numericArgOrZero(args[1])
		if err != nil {
			return Undefined, err
		}
		precision = toInt32(p)
	}
	s, err := formatN(number, precision)
	if err != nil {
		return Undefined, err
	}
	return String(s), nil
}

// formatN is .NET number.ToString("N<precision>", CultureInfo.InvariantCulture): the exact binary value rounded
// half to even to precision decimal places, with "," between groups of three digits and "-" for a negative
// number, also for -0 and for a negative number that rounds to 0.
//
// A negative precision makes "N-1" a custom format of literal characters, which .NET writes as it is, after
// "-" for a negative number. A precision above 999,999,999 is a .NET FormatException. Above maxRoundPrecision
// the function fails, where .NET would write the zeros.
func formatN(f float64, precision int32) (string, error) {
	switch {
	case math.IsNaN(f):
		return "NaN", nil
	case math.IsInf(f, 1):
		return "Infinity", nil
	case math.IsInf(f, -1):
		return "-Infinity", nil
	}
	sign := ""
	if math.Signbit(f) {
		sign = "-"
	}
	if precision < 0 {
		return sign + "N" + strconv.Itoa(int(precision)), nil
	}
	if precision > 999_999_999 {
		return "", newError("Format specifier was invalid.")
	}
	if precision > maxRoundPrecision {
		return "", newError(fmt.Sprintf("Expected at most %d decimal places, got %d", maxRoundPrecision, precision))
	}
	// strconv rounds the exact binary value, and an exact tie to even, as .NET does.
	text := strconv.FormatFloat(math.Abs(f), 'f', int(precision), 64)
	intPart, fracPart, hasFrac := strings.Cut(text, ".")
	var b strings.Builder
	b.WriteString(sign)
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if hasFrac {
		b.WriteByte('.')
		b.WriteString(fracPart)
	}
	return b.String(), nil
}
