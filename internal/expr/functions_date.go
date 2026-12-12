package expr

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"altinn.studio/app-lib-go/internal/expr/datefmt"
)

func (ev *evaluator) formatDate(args []Value) (Value, error) {
	if len(args) < 1 || len(args) > 2 {
		return Undefined, newError(fmt.Sprintf("Expected 1-2 argument(s), got %d", len(args)))
	}
	d, err := dateArg(args[0])
	if err != nil || d == nil {
		return Null, err
	}
	t := d.t
	if d.hasZone {
		if loc := ev.src.TimeZone(); loc != nil {
			t = clampYear(t.In(loc))
		}
	}
	pattern := ""
	if len(args) == 2 {
		pattern, _ = args[1].EqualsString()
	}
	return String(datefmt.Format(t, pattern, ev.src.Language())), nil
}

// clampYear gives the value .NET TimeZoneInfo.ConvertTime gives when the converted time is outside years
// 0001-9999: DateTimeOffset.MinValue or MaxValue, with offset 0.
func clampYear(t time.Time) time.Time {
	if t.Year() < 1 {
		return time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	if t.Year() > 9999 {
		return time.Date(9999, 12, 31, 23, 59, 59, 999999900, time.UTC)
	}
	return t
}

type date struct {
	t       time.Time
	hasZone bool
}

// dateArg reads an argument of formatDate or a date comparison (.NET PrepareDateArg). Null and a string of
// white space give nil.
func dateArg(v Value) (*date, error) {
	var s string
	switch v.Kind() {
	case KindString:
		s, _ = v.AsString()
	case KindNull:
		return nil, nil
	default:
		return nil, newError(fmt.Sprintf("Date expressions only accept strings or null, got %s of type %s", v.JSON(), v.KindName()))
	}
	if strings.TrimFunc(s, unicode.IsSpace) == "" {
		return nil, nil
	}
	t, hasZone, err := datefmt.Parse(s)
	if err != nil {
		return nil, newError(err.Error())
	}
	return &date{t: t, hasZone: hasZone}, nil
}

// compareDates runs isBefore, isAfter, isBeforeEq and isAfterEq: false when a date is null, an error when only
// one has a zone.
func compareDates(a, b Value, cmp func(c int) bool) (bool, error) {
	da, err := dateArg(a)
	if err != nil {
		return false, err
	}
	db, err := dateArg(b)
	if err != nil {
		return false, err
	}
	if da == nil || db == nil {
		return false, nil
	}
	if da.hasZone != db.hasZone {
		return false, typeError("Can not compare timestamps with timezone info against timestamps without timezone info", "compare", []Value{a, b})
	}
	return cmp(da.t.Compare(db.t)), nil
}

func isSameDay(a, b Value) (bool, error) {
	da, err := dateArg(a)
	if err != nil {
		return false, err
	}
	db, err := dateArg(b)
	if err != nil {
		return false, err
	}
	if da == nil || db == nil {
		return false, nil
	}
	args := []Value{a, String("isSameDay"), b}
	if da.hasZone != db.hasZone {
		return false, typeError("Can not compare timestamps where only one specify timezone", "compare", args)
	}
	_, aOffset := da.t.Zone()
	_, bOffset := db.t.Zone()
	if aOffset != bOffset {
		return false, typeError("Can not figure out if timestamps in different timezones are in the same day", "compare", args)
	}
	ay, am, ad := da.t.Date()
	by, bm, bd := db.t.Date()
	return ay == by && am == bm && ad == bd, nil
}

func compare(args []Value) (Value, error) {
	var a, b Value
	var op string
	negate := false
	switch len(args) {
	case 3:
		s, ok := args[1].AsString()
		if !ok {
			return Undefined, typeError(fmt.Sprintf("Expected 3-4 argument(s), got %d", len(args)), "compare", args)
		}
		a, op, b = args[0], s, args[2]
	case 4:
		notText, ok1 := args[1].AsString()
		s, ok2 := args[2].AsString()
		if !ok1 || !ok2 {
			return Undefined, typeError(fmt.Sprintf("Expected 3-4 argument(s), got %d", len(args)), "compare", args)
		}
		if notText != "not" {
			return Undefined, newError(`Second argument must be "not" when providing 4 arguments in total`)
		}
		a, op, b, negate = args[0], s, args[3], true
	default:
		return Undefined, typeError(fmt.Sprintf("Expected 3-4 argument(s), got %d", len(args)), "compare", args)
	}
	result, err := compareOp(a, op, b)
	if err != nil {
		return Undefined, err
	}
	return Bool(result != negate), nil
}

func compareOp(a Value, op string, b Value) (bool, error) {
	// Every operator but equals is false when an argument is null.
	if op != "equals" && (a.Kind() == KindNull || b.Kind() == KindNull) {
		return false, nil
	}
	pair := []Value{a, b}
	switch op {
	case "equals":
		return equals(pair)
	case "greaterThan":
		return numberComparison(func(x, y float64) bool { return x > y })(pair)
	case "greaterThanEq":
		return numberComparison(func(x, y float64) bool { return x >= y })(pair)
	case "lessThan":
		return numberComparison(func(x, y float64) bool { return x < y })(pair)
	case "lessThanEq":
		return numberComparison(func(x, y float64) bool { return x <= y })(pair)
	case "isBefore":
		return compareDates(a, b, func(c int) bool { return c < 0 })
	case "isAfter":
		return compareDates(a, b, func(c int) bool { return c > 0 })
	case "isBeforeEq":
		return compareDates(a, b, func(c int) bool { return c <= 0 })
	case "isAfterEq":
		return compareDates(a, b, func(c int) bool { return c >= 0 })
	case "isSameDay":
		return isSameDay(a, b)
	}
	return false, newError(fmt.Sprintf(`Invalid operator "%s"`, op))
}
