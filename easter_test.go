package churchyear

import (
	"testing"
	"time"
)

func TestWesternEasterMatchesKnownDates(t *testing.T) {
	for _, want := range []Date{
		ymd(2024, 3, 31), ymd(2025, 4, 20), ymd(2026, 4, 5), ymd(2027, 3, 28), ymd(2038, 4, 25),
		ymd(2000, 4, 23), ymd(2008, 3, 23), ymd(2011, 4, 24), ymd(1943, 4, 25), ymd(1583, 4, 10),
		ymd(2100, 3, 28), ymd(2285, 3, 22), ymd(9999, 3, 28),
	} {
		if got := must(Easter(want.Year)); got != want {
			t.Errorf("Easter(%d) = %v, want %v", want.Year, got, want)
		}
	}
}

func TestWesternEasterIsAlwaysASundayFromMarch22ToApril25(t *testing.T) {
	for year := MinYear; year <= MaxYear; year++ {
		e := must(Easter(year))
		if e.Weekday() != time.Sunday || !(e.Month == 3 && e.Day >= 22 || e.Month == 4 && e.Day <= 25) {
			t.Fatalf("Easter(%d) = %v (%v)", year, e, e.Weekday())
		}
	}
}

func TestOrthodoxEasterMatchesKnownDatesInTheGregorianCalendar(t *testing.T) {
	for _, want := range []Date{
		ymd(2024, 5, 5), ymd(2025, 4, 20), ymd(2026, 4, 12), ymd(2027, 5, 2),
		ymd(2028, 4, 16), ymd(2010, 4, 4), ymd(2000, 4, 30), ymd(1900, 4, 22),
	} {
		if got := must(OrthodoxEaster(want.Year)); got != want {
			t.Errorf("OrthodoxEaster(%d) = %v, want %v", want.Year, got, want)
		}
	}
	if got := must(JulianEaster(2026)); got != ymd(2026, 3, 30) {
		t.Errorf("JulianEaster(2026) = %v", got)
	}
	if got := JulianToGregorian(ymd(1582, 10, 5)); got != ymd(1582, 10, 15) {
		t.Errorf("JulianToGregorian(1582-10-05) = %v", got)
	}
	if got := JulianToGregorian(ymd(2100, 2, 29)); got != ymd(2100, 3, 14) {
		t.Errorf("JulianToGregorian(2100-02-29) = %v", got)
	}
}

func TestEasterRejectsYearsOutsideTheGregorianRange(t *testing.T) {
	if _, err := Easter(1582); err == nil {
		t.Error("Easter(1582) succeeded")
	}
	if _, err := Easter(10000); err == nil {
		t.Error("Easter(10000) succeeded")
	}
	if _, err := OrthodoxEaster(0); err == nil {
		t.Error("OrthodoxEaster(0) succeeded")
	}
}
