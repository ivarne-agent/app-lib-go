package datefmt

import (
	"math"
	"regexp"
	"strings"
	"time"
)

// ParseError is the error of Parse. Its message is the .NET one.
type ParseError struct {
	Input string
	// Recognized is true when the text has the right shape but is not a valid date or time.
	Recognized bool
}

func (e *ParseError) Error() string {
	if e.Recognized {
		return `Unable to parse date "` + e.Input + `": Format was recognized, but the date/time is invalid`
	}
	return `Unable to parse date "` + e.Input + `": Unknown format`
}

// dateRe is the .NET DateVerificationRegex with groups for the fields. In Go, $ is the end of the text.
var dateRe = regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2})(?:[ Tt]([0-9]{2}):([0-9]{2})(?::([0-9]{2})(?:\.([0-9]{1,9}))?)?([Zz]|[+-][0-9]{2}:[0-9]{2})?)?$`)

const ticksPerSecond = 10_000_000

var (
	minTime = time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	maxTime = time.Date(9999, 12, 31, 23, 59, 59, 999_999_900, time.UTC)
)

// Parse reads a date or timestamp in the formats the .NET backend accepts. hasZone reports whether the text had
// an offset or Z. Without one, t is in UTC with the wall clock of the text. With one, t is in a fixed zone with
// that offset. The error message is the .NET one.
func Parse(s string) (t time.Time, hasZone bool, err error) {
	// .NET $ also matches before a final "\n", and the .NET parser skips the white space.
	m := dateRe.FindStringSubmatch(strings.TrimSuffix(s, "\n"))
	if m == nil {
		return time.Time{}, false, &ParseError{Input: s}
	}
	invalid := &ParseError{Input: s, Recognized: true}
	hasZone = m[8] != ""

	year, month, day := digits(m[1]), digits(m[2]), digits(m[3])
	hour, minute, second := digits(m[4]), digits(m[5]), digits(m[6])
	if year < 1 || month < 1 || month > 12 || day < 1 || day > daysIn(year, month) ||
		hour > 23 || minute > 59 || second > 59 {
		return time.Time{}, false, invalid
	}

	offset := 0
	if hasZone && m[8] != "Z" && m[8] != "z" {
		oh, om := digits(m[8][1:3]), digits(m[8][4:6])
		if om > 59 {
			return time.Time{}, false, invalid
		}
		offset = (oh*60 + om) * 60
		if m[8][0] == '-' {
			offset = -offset
		}
		if offset > 14*3600 || offset < -14*3600 {
			return time.Time{}, false, invalid
		}
	}

	// The wall clock of the text, as UTC.
	local := time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC)
	local = local.Add(time.Duration(fractionTicks(m[7])) * 100)
	utc := local.Add(-time.Duration(offset) * time.Second)
	if local.Before(minTime) || local.After(maxTime) || utc.Before(minTime) || utc.After(maxTime) {
		return time.Time{}, false, invalid
	}
	if !hasZone {
		return local, false, nil
	}
	return utc.In(time.FixedZone("", offset)), true, nil
}

// fractionTicks converts the digits after the decimal point to 100 ns ticks the way .NET does: it sums the
// digits as a double (DateTimeParse.ParseFraction) and rounds fraction*TicksPerSecond half to even (Math.Round).
func fractionTicks(frac string) int64 {
	var result float64
	base := 0.1
	for i := 0; i < len(frac); i++ {
		// The explicit conversion keeps the compiler from fusing the multiply and the add, which .NET does not do.
		result += float64(float64(frac[i]-'0') * base)
		base *= 0.1
	}
	return int64(math.RoundToEven(result * ticksPerSecond))
}

// digits reads a string of ASCII digits; the regex has checked them.
func digits(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n
}

func daysIn(year, month int) int {
	switch month {
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}
