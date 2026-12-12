package datefmt

import (
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// dotnetToken maps an LDML token to the .NET custom format that UnicodeDateTimeTokenConverter.ToDotnetToken gives
// it. A token that is not here is copied literally.
var dotnetToken = map[string]string{
	"G": "gg", "GG": "gg", "GGG": "gg", "GGGG": "gg", "GGGGG": "gg",
	"y": "yyyy", "yy": "yyyy", "yyy": "yyyy", "yyyy": "yyyy",
	"u": "yyyy", "uu": "yyyy", "uuu": "yyy", "uuuu": "yyyy",
	"M": "MM", "MM": "MM", "MMM": "MMM", "MMMM": "MMMM",
	"d": "dd", "dd": "dd",
	"E": "ddd", "EE": "ddd", "EEE": "ddd", "EEEE": "dddd", "EEEEE": "ddd",
	"a": "tt",
	"h": "hh", "hh": "hh", "H": "HH", "HH": "HH",
	"m": "mm", "mm": "mm",
	"s": "ss", "ss": "ss",
	"S": "ff", "SS": "ff", "SSS": "fff",
}

// Format writes t with an LDML pattern in a language; an empty pattern is the default of the language.
func Format(t time.Time, pattern, language string) string {
	if pattern == "" {
		switch language {
		case "nb", "nn":
			pattern = "dd.MM.yyyy"
		default:
			pattern = "M/d/yy"
		}
	}
	c := cultureOf(language)
	var sb strings.Builder
	for i := 0; i < len(pattern); {
		// The longest run of one repeated byte. A multi-byte character never forms a token, so bytes are enough.
		j := i + 1
		for j < len(pattern) && pattern[j] == pattern[i] {
			j++
		}
		token := pattern[i:j]
		i = j
		dn, ok := dotnetToken[token]
		if !ok {
			sb.WriteString(token)
			continue
		}
		converted := formatDotnet(t, dn, c)
		switch {
		case token == "a" && (language == "nb" || language == "nn"):
			// .NET quirk: 12:00-12:59 is a.m.
			converted = "a.m."
			if t.Hour() > 12 {
				converted = "p.m."
			}
		case token == "a":
			converted = "AM"
			if t.Hour() > 12 {
				converted = "PM"
			}
		case token == "EEEEE":
			if r, _ := utf8.DecodeRuneInString(converted); converted != "" {
				converted = string(unicode.ToUpper(r))
			}
		case token == "yy":
			if len(converted) > 2 {
				converted = converted[len(converted)-2:]
			}
		case token == "S":
			if converted != "" {
				converted = converted[:1]
			}
		case len(token) == 1 && len(dn) > 1:
			// A single LDML letter means no leading zeros. .NET uses TrimStart('0'), which gives "" for a zero
			// hour, minute or second; this package deliberately gives "0" instead.
			converted = strings.TrimLeft(converted, "0")
			if converted == "" {
				converted = "0"
			}
		case token == "GGGG":
			switch language {
			case "nb", "nn":
				converted = pick(t.Year() > 0, "etter Kristus", "før Kristus")
			default:
				converted = pick(t.Year() > 0, "Anno Domini", "Before Christ")
			}
		case token == "GGGGG" && language == "en":
			converted = pick(t.Year() > 0, "A", "B")
		}
		if dn == "ddd" {
			// LDML day names have no trailing period, .NET abbreviated ones may.
			converted = strings.TrimRight(converted, ".")
		}
		sb.WriteString(converted)
	}
	return sb.String()
}

// formatDotnet formats t with one .NET custom format token in a culture.
func formatDotnet(t time.Time, dn string, c *culture) string {
	switch dn {
	case "gg":
		return pick(t.Year() > 0, c.era, c.eraBC)
	case "yyyy":
		return pad(t.Year(), 4)
	case "yyy":
		return pad(t.Year(), 3)
	case "MM":
		return pad(int(t.Month()), 2)
	case "MMM":
		return c.monthsAbbr[t.Month()-1]
	case "MMMM":
		return c.months[t.Month()-1]
	case "dd":
		return pad(t.Day(), 2)
	case "ddd":
		return c.daysAbbr[t.Weekday()]
	case "dddd":
		return c.days[t.Weekday()]
	case "hh":
		h := t.Hour() % 12
		if h == 0 {
			h = 12
		}
		return pad(h, 2)
	case "HH":
		return pad(t.Hour(), 2)
	case "mm":
		return pad(t.Minute(), 2)
	case "ss":
		return pad(t.Second(), 2)
	case "ff":
		return pad(t.Nanosecond()/10_000_000, 2)
	case "fff":
		return pad(t.Nanosecond()/1_000_000, 3)
	}
	return "" // tt: replaced by the caller
}

// pad writes n with at least width digits, as .NET does for a number token.
func pad(n, width int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.Itoa(n)
	if len(s) < width {
		s = strings.Repeat("0", width-len(s)) + s
	}
	if neg {
		s = "-" + s
	}
	return s
}

func pick(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
