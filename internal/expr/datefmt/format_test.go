package datefmt

import (
	"testing"
	"time"
)

func TestFormat(t *testing.T) {
	// 2023-03-04 is a Saturday.
	sat := time.Date(2023, 3, 4, 5, 6, 7, 120_000_000, time.UTC)
	midnight := time.Date(2023, 3, 4, 0, 0, 0, 0, time.UTC)
	noon := time.Date(2023, 3, 4, 12, 30, 0, 0, time.UTC)
	afternoon := time.Date(2023, 3, 4, 13, 0, 0, 0, time.UTC)
	tue := time.Date(2023, 3, 7, 0, 0, 0, 0, time.UTC)
	mon := time.Date(2023, 3, 6, 0, 0, 0, 0, time.UTC)
	year5 := time.Date(5, 1, 2, 0, 0, 0, 0, time.UTC)
	frac := time.Date(2023, 3, 4, 0, 0, 0, 129_999_999, time.UTC)

	tests := []struct {
		t        time.Time
		pattern  string
		language string
		want     string
	}{
		// Default patterns.
		{sat, "", "nb", "04.03.2023"},
		{sat, "", "nn", "04.03.2023"},
		{sat, "", "en", "3/4/23"},
		{sat, "", "", "3/4/23"},
		{sat, "", "nb-NO", "3/4/23"},

		// Numbers.
		{sat, "y", "nb", "2023"},
		{sat, "yy", "nb", "23"},
		{sat, "uuu", "nb", "2023"},
		{year5, "y", "nb", "5"},
		{year5, "yy", "nb", "05"},
		{year5, "yyy", "nb", "0005"},
		{year5, "yyyy", "nb", "0005"},
		{year5, "u", "nb", "5"},
		{year5, "uuu", "nb", "005"},
		{sat, "M MM d dd", "nb", "3 03 4 04"},
		{sat, "H HH h hh m mm s ss", "nb", "5 05 5 05 6 06 7 07"},
		{afternoon, "H h hh", "nb", "13 1 01"},
		{midnight, "h hh", "nb", "12 12"},
		{noon, "h hh", "nb", "12 12"},
		// Deliberate difference: .NET gives "" for a zero hour, minute or second.
		{midnight, "H:m:s", "nb", "0:0:0"},
		{midnight, "HH:mm:ss", "nb", "00:00:00"},
		{sat, "S SS SSS", "nb", "1 12 120"},
		{frac, "S SS SSS", "nb", "1 12 129"},
		{midnight, "S SS SSS", "nb", "0 00 000"},

		// AM/PM, with the .NET quirk that 12:xx is AM.
		{sat, "a", "en", "AM"},
		{noon, "a", "en", "AM"},
		{afternoon, "a", "en", "PM"},
		{noon, "a", "nb", "a.m."},
		{afternoon, "a", "nn", "p.m."},
		{afternoon, "a", "nb-NO", "PM"},
		{afternoon, "a", "", "PM"},

		// Names.
		{sat, "MMM MMMM", "en", "Mar March"},
		{sat, "MMM MMMM", "nb", "mar mars"},
		{sat, "MMM MMMM", "nn", "mar mars"},
		{sat, "E EE EEE EEEE EEEEE", "en", "Sat Sat Sat Saturday S"},
		{sat, "E EE EEE EEEE EEEEE", "nb", "lør lør lør lørdag L"},
		{sat, "E EE EEE EEEE EEEEE", "nn", "lau lau lau laurdag L"},
		{tue, "E EEEE EEEEE", "nb", "tir tirsdag T"},
		{tue, "E EEEE EEEEE", "nn", "tys tysdag T"},
		{mon, "E EEEE EEEEE", "nn", "mån måndag M"},
		{sat, "E MMM", "nb-NO", "lør mar"},
		{sat, "E MMMM", "de", "Sat March"},

		// Eras.
		{sat, "G GG GGG GGGG GGGGG", "en", "AD AD AD Anno Domini A"},
		{sat, "G GG GGG GGGG GGGGG", "nb", "e.Kr. e.Kr. e.Kr. etter Kristus e.Kr."},
		{sat, "G GG GGG GGGG GGGGG", "nn", "e.Kr. e.Kr. e.Kr. etter Kristus e.Kr."},
		{sat, "G GGGG GGGGG", "", "A.D. Anno Domini A.D."},
		{sat, "G GGGG GGGGG", "en-US", "AD Anno Domini AD"},
		{sat, "G GGGG", "nb-NO", "e.Kr. Anno Domini"},

		// Unknown runs are copied literally, and there is no quoting.
		{sat, "yyyyy MMMMM ddd SSSS EEEEEE hhh", "en", "yyyyy MMMMM ddd SSSS EEEEEE hhh"},
		{sat, "dd 'at' HH", "en", "04 'AMt' 05"},
		{sat, "d. MMMM – yyyy, kl. HH.mm", "nb", "4. mars – 2023, kl. 05.06"},
		{sat, "ææ øø", "nb", "ææ øø"},
		{sat, "x", "nb", "x"},

		// Only the fields are read, not the zone.
		{time.Date(2023, 3, 4, 23, 30, 0, 0, time.FixedZone("", -3600)), "yyyy-MM-dd HH:mm", "nb", "2023-03-04 23:30"},

		// The shared test with an offset, converted to UTC by the caller.
		{time.Date(1937, 1, 1, 11, 40, 27, 870_000_000, time.UTC), "G yyyy-MM-dd EEEE HH:mm:ss.SSS a", "nb",
			"e.Kr. 1937-01-01 fredag 11:40:27.870 a.m."},
	}
	for _, tt := range tests {
		if got := Format(tt.t, tt.pattern, tt.language); got != tt.want {
			t.Errorf("Format(%v, %q, %q) = %q, want %q", tt.t, tt.pattern, tt.language, got, tt.want)
		}
	}
}

func TestFormatNames(t *testing.T) {
	sunday := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		language                          string
		months, monthsAbbr, days, dayAbbr string
	}{
		{"nb",
			"januar februar mars april mai juni juli august september oktober november desember",
			"jan feb mar apr mai jun jul aug sep okt nov des",
			"søndag mandag tirsdag onsdag torsdag fredag lørdag",
			"søn man tir ons tor fre lør"},
		{"nn",
			"januar februar mars april mai juni juli august september oktober november desember",
			"jan feb mar apr mai jun jul aug sep okt nov des",
			"søndag måndag tysdag onsdag torsdag fredag laurdag",
			"søn mån tys ons tor fre lau"},
		{"en",
			"January February March April May June July August September October November December",
			"Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec",
			"Sunday Monday Tuesday Wednesday Thursday Friday Saturday",
			"Sun Mon Tue Wed Thu Fri Sat"},
	}
	for _, tt := range tests {
		var months, monthsAbbr, days, dayAbbr string
		for i := 0; i < 12; i++ {
			d := sunday.AddDate(0, i, 0)
			months += " " + Format(d, "MMMM", tt.language)
			monthsAbbr += " " + Format(d, "MMM", tt.language)
		}
		for i := 0; i < 7; i++ {
			d := sunday.AddDate(0, 0, i)
			days += " " + Format(d, "EEEE", tt.language)
			dayAbbr += " " + Format(d, "EEE", tt.language)
		}
		for _, c := range []struct{ got, want string }{
			{months[1:], tt.months}, {monthsAbbr[1:], tt.monthsAbbr}, {days[1:], tt.days}, {dayAbbr[1:], tt.dayAbbr},
		} {
			if c.got != c.want {
				t.Errorf("%s: got %q, want %q", tt.language, c.got, c.want)
			}
		}
	}
}

// TestFormatOutOfRange checks that years .NET cannot hold do not panic.
func TestFormatOutOfRange(t *testing.T) {
	pattern := "G GG GGGG GGGGG y yy yyy u uuu M MMM MMMM d E EEEEE a h H m s S SS SSS"
	for _, year := range []int{-12345, -1, 0, 10000, 123456} {
		for _, language := range []string{"nb", "nn", "en", "", "xx"} {
			_ = Format(time.Date(year, 7, 1, 0, 0, 0, 0, time.UTC), pattern, language)
		}
	}
	if got := Format(time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC), "G GGGG GGGGG", "en"); got != "BC Before Christ B" {
		t.Errorf("year 0: %q", got)
	}
}

func FuzzFormat(f *testing.F) {
	f.Add("G yyyy-MM-dd EEEE HH:mm:ss.SSS a", "nb", int64(0))
	f.Add("EEEEE", "en", int64(1<<40))
	f.Fuzz(func(t *testing.T, pattern, language string, sec int64) {
		_ = Format(time.Unix(sec, 0).UTC(), pattern, language)
	})
}
