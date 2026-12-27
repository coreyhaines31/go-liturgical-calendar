package churchyear

import (
	"testing"
	"time"
)

func dayOn(text string) Day { return must(Describe(must(ParseDate(text)))) }

func TestSundayAndWeekdayNames(t *testing.T) {
	for _, c := range []struct{ date, want string }{
		{"2026-11-29", "First Sunday of Advent"},
		{"2026-12-13", "Third Sunday of Advent"},
		{"2026-12-24", "Thursday of the Fourth Week of Advent"},
		{"2026-12-25", "Christmas Day"},
		{"2026-12-26", "Second Day in the Octave of Christmas"},
		{"2026-12-27", "Holy Family"},
		{"2027-01-01", "Solemnity of Mary, Mother of God"},
		{"2027-01-03", "Second Sunday after Christmas"},
		{"2027-01-04", "Monday of Christmastide"},
		{"2027-01-06", "Epiphany of the Lord"},
		{"2027-01-08", "Friday after Epiphany"},
		{"2026-01-12", "Monday of the First Week in Ordinary Time"},
		{"2026-01-18", "Second Sunday in Ordinary Time"},
		{"2026-02-17", "Tuesday of the Sixth Week in Ordinary Time"},
		{"2026-02-18", "Ash Wednesday"},
		{"2026-02-19", "Thursday after Ash Wednesday"},
		{"2026-02-22", "First Sunday of Lent"},
		{"2026-03-15", "Fourth Sunday of Lent"},
		{"2026-03-29", "Palm Sunday"},
		{"2026-04-01", "Wednesday of Holy Week"},
		{"2026-04-02", "Maundy Thursday"},
		{"2026-04-05", "Easter Sunday"},
		{"2026-04-06", "Monday in the Octave of Easter"},
		{"2026-04-12", "Second Sunday of Easter"},
		{"2026-04-21", "Tuesday of the Third Week of Easter"},
		{"2026-05-14", "Ascension of the Lord"},
		{"2026-05-17", "Seventh Sunday of Easter"},
		{"2026-05-24", "Pentecost"},
		{"2026-05-31", "Trinity Sunday"},
		{"2026-11-22", "Christ the King"},
		{"2026-11-28", "Saturday of the Thirty-fourth Week in Ordinary Time"},
	} {
		if got := dayOn(c.date).Name; got != c.want {
			t.Errorf("%s: name = %q, want %q", c.date, got, c.want)
		}
	}
}

func TestOrdinaryTimeResumesAfterPentecostSoTheLastWeekIsThe34th(t *testing.T) {
	// 2026: weeks 1 to 6 before Lent, then week 8 from the Monday after Pentecost.
	if w := dayOn("2026-05-25").Week; w != 8 {
		t.Errorf("2026-05-25 week = %d, want 8", w)
	}
	if n := dayOn("2026-06-07").Name; n != "Tenth Sunday in Ordinary Time" {
		t.Errorf("2026-06-07 name = %q", n)
	}
	// 2024 had Easter on March 31 and Pentecost on May 19.
	if w := dayOn("2024-05-20").Week; w != 7 {
		t.Errorf("2024-05-20 week = %d, want 7", w)
	}
	if w := dayOn("2024-11-24").Week; w != 34 {
		t.Errorf("2024-11-24 week = %d, want 34", w)
	}
	// Every Ordinary Time day of 2000 to 2100 is in weeks 1 to 34, and the
	// Saturday before Advent Sunday is always in week 34.
	for year := 2000; year <= 2100; year++ {
		first := ymd(year, 1, 1)
		for k := 0; k < 365; k++ {
			day := must(Describe(first.Plus(k)))
			if day.Season == SeasonOrdinaryTime && (day.Week < 1 || day.Week > 34) {
				t.Fatalf("%v is in week %d of Ordinary Time", day.Date, day.Week)
			}
		}
		eve := must(AdventSunday(year)).Minus(1)
		if w := must(Describe(eve)).Week; w != 34 {
			t.Fatalf("%v is in week %d, want 34", eve, w)
		}
	}
}

func TestColorsOfDays(t *testing.T) {
	for _, c := range []struct {
		date       string
		color, alt Color
	}{
		{"2026-12-13", Violet, Rose},
		{"2026-03-15", Violet, Rose},
		{"2026-03-22", Violet, NoColor},
		{"2026-03-29", Red, NoColor},
		{"2026-04-03", Red, NoColor},
		{"2026-04-04", NoColor, NoColor},
		{"2026-05-24", Red, NoColor},
		{"2026-05-31", White, NoColor},
		{"2026-07-14", Green, NoColor},
		{"2026-12-29", White, NoColor},
	} {
		day := dayOn(c.date)
		if day.Color != c.color || day.AltColor != c.alt {
			t.Errorf("%s: color %q alt %q, want %q alt %q", c.date, day.Color, day.AltColor, c.color, c.alt)
		}
	}
}

func TestWeeksCelebrationsAndCyclesOfADay(t *testing.T) {
	g := dayOn("2026-12-13")
	if g.Season != SeasonAdvent || g.Week != 3 || g.Weekday != time.Sunday {
		t.Errorf("Gaudete: season %v week %d weekday %v", g.Season, g.Week, g.Weekday)
	}
	if g.LiturgicalYear != 2027 || g.SundayCycle != "B" || g.WeekdayCycle != "I" {
		t.Errorf("Gaudete: year %d cycles %s %s", g.LiturgicalYear, g.SundayCycle, g.WeekdayCycle)
	}
	if e := dayOn("2026-04-05"); e.Celebration != "easter" || e.Week != 1 {
		t.Errorf("Easter: celebration %q week %d", e.Celebration, e.Week)
	}
	for _, date := range []string{"2026-05-24", "2026-02-20", "2026-12-25"} {
		if w := dayOn(date).Week; w != 0 {
			t.Errorf("%s week = %d, want 0", date, w)
		}
	}
	if c := dayOn("2026-12-25").Celebration; c != "christmas" {
		t.Errorf("2026-12-25 celebration = %q", c)
	}
	if c := dayOn("2026-07-14").Celebration; c != "" {
		t.Errorf("2026-07-14 celebration = %q", c)
	}
	leap := dayOn("2024-02-29")
	if leap.Name != "Thursday of the Second Week of Lent" || leap.SundayCycle != "B" {
		t.Errorf("2024-02-29: %q cycle %s", leap.Name, leap.SundayCycle)
	}
	if _, err := Describe(ymd(1582, 12, 31)); err == nil {
		t.Error("Describe(1582-12-31) succeeded")
	}
}

func TestOrdinalWords(t *testing.T) {
	for n, want := range map[int]string{
		1: "First", 12: "Twelfth", 20: "Twentieth", 21: "Twenty-first", 30: "Thirtieth", 34: "Thirty-fourth",
	} {
		if got := Ordinal(n); got != want {
			t.Errorf("Ordinal(%d) = %q, want %q", n, got, want)
		}
	}
}
