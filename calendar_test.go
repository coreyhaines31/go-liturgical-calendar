package churchyear

import (
	"testing"
	"time"
)

// dateCase pairs a computed date with the expected one.
type dateCase struct {
	name string
	got  Date
	want Date
}

func checkDates(t *testing.T, cases []dateCase) {
	t.Helper()
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestAdventSundayIsTheFourthSundayBeforeChristmas(t *testing.T) {
	checkDates(t, []dateCase{
		{"AdventSunday(2026)", must(AdventSunday(2026)), ymd(2026, 11, 29)},
		{"AdventSunday(2025)", must(AdventSunday(2025)), ymd(2025, 11, 30)},
		{"AdventSunday(2027)", must(AdventSunday(2027)), ymd(2027, 11, 28)},
		{"AdventSunday(2022)", must(AdventSunday(2022)), ymd(2022, 11, 27)},
		// Christmas Day on a Monday puts Advent Sunday on December 3, its latest date.
		{"AdventSunday(2023)", must(AdventSunday(2023)), ymd(2023, 12, 3)},
		// Christmas Day on a Sunday: the Sunday before is the Fourth Sunday of Advent.
		{"AdventSunday(2022)+21", must(AdventSunday(2022)).Plus(21), ymd(2022, 12, 18)},
	})
}

func TestAdventSundayIsTheSundayNearestStAndrewsDayInEveryYear(t *testing.T) {
	for year := MinYear; year <= MaxYear; year++ {
		a := must(AdventSunday(year))
		gap := DaysBetween(ymd(year, 11, 30), a)
		toChristmas := DaysBetween(a, ymd(year, 12, 25))
		if a.Weekday() != time.Sunday || gap < -3 || gap > 3 || toChristmas < 22 || toChristmas > 28 {
			t.Fatalf("AdventSunday(%d) = %v", year, a)
		}
	}
}

func TestAshWednesdayIs46DaysBeforeEasterAcrossLeapDays(t *testing.T) {
	checkDates(t, []dateCase{
		{"AshWednesday(2024)", must(AshWednesday(2024)), ymd(2024, 2, 14)},
		{"AshWednesday(2025)", must(AshWednesday(2025)), ymd(2025, 3, 5)},
		{"AshWednesday(2026)", must(AshWednesday(2026)), ymd(2026, 2, 18)},
		{"AshWednesday(2027)", must(AshWednesday(2027)), ymd(2027, 2, 10)},
		{"AshWednesday(2038)", must(AshWednesday(2038)), ymd(2038, 3, 10)},
		// Easter 2008 was March 23, so Ash Wednesday counted back over February 29.
		{"AshWednesday(2008)", must(AshWednesday(2008)), ymd(2008, 2, 6)},
		// 2100 is not a leap year; 2000 was.
		{"AshWednesday(2100)", must(AshWednesday(2100)), ymd(2100, 2, 10)},
		{"AshWednesday(2000)", must(AshWednesday(2000)), ymd(2000, 3, 8)},
	})
	if wd := must(AshWednesday(2026)).Weekday(); wd != time.Wednesday {
		t.Errorf("Ash Wednesday 2026 is a %v", wd)
	}
}

func TestPentecostAndTheOtherDaysThatFollowEaster(t *testing.T) {
	checkDates(t, []dateCase{
		{"Pentecost(2024)", must(Pentecost(2024)), ymd(2024, 5, 19)},
		{"Pentecost(2025)", must(Pentecost(2025)), ymd(2025, 6, 8)},
		{"Pentecost(2026)", must(Pentecost(2026)), ymd(2026, 5, 24)},
		{"Pentecost(2027)", must(Pentecost(2027)), ymd(2027, 5, 16)},
		{"Pentecost(2038)", must(Pentecost(2038)), ymd(2038, 6, 13)},
		{"Ascension(2026)", must(Ascension(2026)), ymd(2026, 5, 14)},
		{"TrinitySunday(2026)", must(TrinitySunday(2026)), ymd(2026, 5, 31)},
		{"PalmSunday(2026)", must(PalmSunday(2026)), ymd(2026, 3, 29)},
		{"MaundyThursday(2026)", must(MaundyThursday(2026)), ymd(2026, 4, 2)},
		{"GoodFriday(2026)", must(GoodFriday(2026)), ymd(2026, 4, 3)},
		{"HolySaturday(2026)", must(HolySaturday(2026)), ymd(2026, 4, 4)},
	})
	if wd := must(Ascension(2026)).Weekday(); wd != time.Thursday {
		t.Errorf("Ascension 2026 is a %v", wd)
	}
}

func TestChristmasEpiphanyBaptismHolyFamilyAndChristTheKing(t *testing.T) {
	checkDates(t, []dateCase{
		{"Christmas(2026)", must(Christmas(2026)), ymd(2026, 12, 25)},
		{"Epiphany(2026)", must(Epiphany(2026)), ymd(2026, 1, 6)},
		{"BaptismOfTheLord(2026)", must(BaptismOfTheLord(2026)), ymd(2026, 1, 11)},
		// January 6 on a Sunday: the Baptism is the next Sunday, not the same day.
		{"BaptismOfTheLord(2019)", must(BaptismOfTheLord(2019)), ymd(2019, 1, 13)},
		{"BaptismOfTheLord(2024)", must(BaptismOfTheLord(2024)), ymd(2024, 1, 7)},
		{"HolyFamily(2026)", must(HolyFamily(2026)), ymd(2026, 12, 27)},
		{"HolyFamily(2022)", must(HolyFamily(2022)), ymd(2022, 12, 30)},
		{"ChristTheKing(2026)", must(ChristTheKing(2026)), ymd(2026, 11, 22)},
	})
}

func TestSeasonsCoverEachYearWithoutGaps(t *testing.T) {
	for year := MinYear; year <= MaxYear; year++ {
		spans := must(Seasons(year))
		if spans[0].Start != ymd(year, 1, 1) || spans[len(spans)-1].End != ymd(year, 12, 31) {
			t.Fatalf("%d: seasons run %v to %v", year, spans[0].Start, spans[len(spans)-1].End)
		}
		for i := 1; i < len(spans); i++ {
			if spans[i].Start != spans[i-1].End.Plus(1) || spans[i].End.Before(spans[i].Start) {
				t.Fatalf("%d: season %d runs %v to %v after %v", year, i, spans[i].Start, spans[i].End, spans[i-1].End)
			}
		}
	}
}

func TestSeasonBoundariesIn2026AndEarly2027(t *testing.T) {
	cases := []struct {
		date Date
		want Season
	}{
		{ymd(2026, 1, 1), SeasonChristmas},
		{ymd(2026, 1, 11), SeasonChristmas},
		{ymd(2026, 1, 12), SeasonOrdinaryTime},
		{ymd(2026, 2, 17), SeasonOrdinaryTime},
		{ymd(2026, 2, 18), SeasonLent},
		{ymd(2026, 4, 1), SeasonLent},
		{ymd(2026, 4, 2), SeasonTriduum},
		{ymd(2026, 4, 4), SeasonTriduum},
		{ymd(2026, 4, 5), SeasonEaster},
		{ymd(2026, 5, 24), SeasonEaster},
		{ymd(2026, 5, 25), SeasonOrdinaryTime},
		{ymd(2026, 11, 28), SeasonOrdinaryTime},
		{ymd(2026, 11, 29), SeasonAdvent},
		{ymd(2026, 12, 24), SeasonAdvent},
		{ymd(2026, 12, 25), SeasonChristmas},
		{ymd(2027, 1, 10), SeasonChristmas},
		{ymd(2027, 1, 11), SeasonOrdinaryTime},
		// Leap day 2024 falls in Lent (Ash Wednesday was February 14).
		{ymd(2024, 2, 29), SeasonLent},
	}
	for _, c := range cases {
		if got := must(SeasonOf(c.date)); got != c.want {
			t.Errorf("SeasonOf(%v) = %v, want %v", c.date, got, c.want)
		}
	}
}

func TestSundayAndWeekdayCycles(t *testing.T) {
	if SundayCycle(2026) != "A" || SundayCycle(2027) != "B" || SundayCycle(2025) != "C" {
		t.Error("wrong Sunday cycles for 2025 to 2027")
	}
	if WeekdayCycle(2026) != "II" || WeekdayCycle(2027) != "I" {
		t.Error("wrong weekday cycles for 2026 and 2027")
	}
	for _, c := range []struct {
		date Date
		want int
	}{{ymd(2026, 11, 28), 2026}, {ymd(2026, 11, 29), 2027}, {ymd(2026, 12, 31), 2027}} {
		if got := must(LiturgicalYear(c.date)); got != c.want {
			t.Errorf("LiturgicalYear(%v) = %d, want %d", c.date, got, c.want)
		}
	}
	cy := must(ForYear(2026))
	if cy.SundayCycle != "A" || cy.WeekdayCycle != "II" || cy.NextSundayCycle != "B" {
		t.Errorf("ForYear(2026) cycles = %s %s %s", cy.SundayCycle, cy.WeekdayCycle, cy.NextSundayCycle)
	}
	if cy.Easter != ymd(2026, 4, 5) || cy.OrthodoxEaster != ymd(2026, 4, 12) {
		t.Errorf("ForYear(2026) Easter = %v, Orthodox %v", cy.Easter, cy.OrthodoxEaster)
	}
}

func TestCelebrationsAreInDateOrderWithTheirColors(t *testing.T) {
	cs := must(Celebrations(2026))
	for i := 1; i < len(cs); i++ {
		if !cs[i-1].Date.Before(cs[i].Date) {
			t.Errorf("%s (%v) is not before %s (%v)", cs[i-1].Key, cs[i-1].Date, cs[i].Key, cs[i].Date)
		}
	}
	want := map[string]Color{"pentecost": Red, "holy_saturday": NoColor, "ash_wednesday": Violet}
	for _, c := range cs {
		if w, ok := want[c.Key]; ok && c.Color != w {
			t.Errorf("%s color = %q, want %q", c.Key, c.Color, w)
		}
	}
	// Christmas on a Sunday: Holy Family falls on Friday December 30, still after Christmas.
	late := must(Celebrations(2022))
	if last := late[len(late)-1]; last.Key != "holy_family" || last.Date != ymd(2022, 12, 30) {
		t.Errorf("last celebration of 2022 = %s on %v", last.Key, last.Date)
	}
}

func TestSeasonsHaveTheirColors(t *testing.T) {
	for s, want := range map[Season]Color{
		SeasonAdvent: Violet, SeasonChristmas: White, SeasonOrdinaryTime: Green,
		SeasonLent: Violet, SeasonTriduum: NoColor, SeasonEaster: White,
	} {
		if got := s.Color(); got != want {
			t.Errorf("%v color = %q, want %q", s, got, want)
		}
	}
	if SeasonOrdinaryTime.Key() != "ordinary_time" || Violet.Name() != "violet" {
		t.Error("wrong season key or color name")
	}
}

func TestYearsOutOfRangeAreRefused(t *testing.T) {
	for _, year := range []int{MinYear - 1, MaxYear + 1} {
		if _, err := ForYear(year); err == nil {
			t.Errorf("ForYear(%d) succeeded", year)
		}
		if _, err := AdventSunday(year); err == nil {
			t.Errorf("AdventSunday(%d) succeeded", year)
		}
		if _, err := SeasonOf(ymd(year, 6, 1)); err == nil {
			t.Errorf("SeasonOf(%d-06-01) succeeded", year)
		}
	}
}
