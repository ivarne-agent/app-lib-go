package datefmt

import "strings"

// culture holds the names .NET with ICU gives a token formatted on its own: stand-alone month and weekday names
// (not genitive) and the abbreviated era. Weekdays start on Sunday.
type culture struct {
	months, monthsAbbr [12]string
	days, daysAbbr     [7]string
	era, eraBC         string
}

var nb = &culture{
	months: [12]string{"januar", "februar", "mars", "april", "mai", "juni",
		"juli", "august", "september", "oktober", "november", "desember"},
	monthsAbbr: [12]string{"jan", "feb", "mar", "apr", "mai", "jun", "jul", "aug", "sep", "okt", "nov", "des"},
	days:       [7]string{"søndag", "mandag", "tirsdag", "onsdag", "torsdag", "fredag", "lørdag"},
	daysAbbr:   [7]string{"søn.", "man.", "tir.", "ons.", "tor.", "fre.", "lør."},
	era:        "e.Kr.",
	eraBC:      "f.Kr.",
}

var nn = &culture{
	months: [12]string{"januar", "februar", "mars", "april", "mai", "juni",
		"juli", "august", "september", "oktober", "november", "desember"},
	monthsAbbr: [12]string{"jan", "feb", "mar", "apr", "mai", "jun", "jul", "aug", "sep", "okt", "nov", "des"},
	days:       [7]string{"søndag", "måndag", "tysdag", "onsdag", "torsdag", "fredag", "laurdag"},
	daysAbbr:   [7]string{"søn", "mån", "tys", "ons", "tor", "fre", "lau"},
	era:        "e.Kr.",
	eraBC:      "f.Kr.",
}

var en = &culture{
	months: [12]string{"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December"},
	monthsAbbr: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
	days:       [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
	daysAbbr:   [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
	era:        "AD",
	eraBC:      "BC",
}

// invariant is the .NET invariant culture, used for every other language.
var invariant = &culture{
	months:     en.months,
	monthsAbbr: en.monthsAbbr,
	days:       en.days,
	daysAbbr:   en.daysAbbr,
	era:        "A.D.",
	eraBC:      "B.C.",
}

// cultureOf picks the names for a language tag by its primary subtag, as .NET CultureInfo does for nb-NO or EN.
func cultureOf(language string) *culture {
	primary, _, _ := strings.Cut(language, "-")
	primary, _, _ = strings.Cut(primary, "_")
	switch strings.ToLower(primary) {
	case "nb", "no":
		return nb
	case "nn":
		return nn
	case "en":
		return en
	}
	return invariant
}
