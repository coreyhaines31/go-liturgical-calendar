package churchyear

import (
	"errors"
	"testing"
	"time"
)

// ymd builds a date without validation, for expected values in tests.
func ymd(year, month, day int) Date { return Date{year, month, day} }

// must returns v, panicking (and so failing the test) when err is not nil.
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestLeapYearsFollowTheGregorianCenturyRule(t *testing.T) {
	for _, y := range []int{2024, 2000, 1600} {
		if !IsLeapYear(y) {
			t.Errorf("IsLeapYear(%d) = false, want true", y)
		}
	}
	for _, y := range []int{2026, 1900, 2100} {
		if IsLeapYear(y) {
			t.Errorf("IsLeapYear(%d) = true, want false", y)
		}
	}
	for _, c := range []struct{ year, want int }{{2024, 29}, {2100, 28}, {2000, 29}} {
		if got := DaysInMonth(c.year, 2); got != c.want {
			t.Errorf("DaysInMonth(%d, 2) = %d, want %d", c.year, got, c.want)
		}
	}
}

func TestDaysAndWeekdaysRoundTrip(t *testing.T) {
	if wd := must(NewDate(1970, 1, 1)).Weekday(); wd != time.Thursday {
		t.Errorf("1970-01-01 is %v, want Thursday", wd)
	}
	if wd := must(NewDate(2026, 12, 25)).Weekday(); wd != time.Friday {
		t.Errorf("2026-12-25 is %v, want Friday", wd)
	}
	if wd := must(NewDate(2026, 12, 27)).Weekday(); wd != time.Sunday {
		t.Errorf("2026-12-27 is %v, want Sunday", wd)
	}
	leap := ymd(2024, 2, 29)
	if got := FromDays(leap.Days()); got != leap {
		t.Errorf("FromDays round trip = %v, want %v", got, leap)
	}
	checks := []struct{ got, want Date }{
		{ymd(2024, 2, 28).Plus(1), ymd(2024, 2, 29)},
		{ymd(2026, 2, 28).Plus(1), ymd(2026, 3, 1)},
		{ymd(2027, 1, 1).Minus(1), ymd(2026, 12, 31)},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("got %v, want %v", c.got, c.want)
		}
	}
	if s := ymd(2026, 12, 5).ISO(); s != "2026-12-05" {
		t.Errorf("ISO = %q", s)
	}
}

func TestParsingAcceptsRealDatesOnly(t *testing.T) {
	for _, c := range []struct {
		in   string
		want Date
	}{{"2026-12-25", ymd(2026, 12, 25)}, {"2024-02-29", ymd(2024, 2, 29)}, {"2000-02-29", ymd(2000, 2, 29)}} {
		if got := must(ParseDate(c.in)); got != c.want {
			t.Errorf("ParseDate(%q) = %v, want %v", c.in, got, c.want)
		}
	}
	for _, bad := range []string{"2026-02-29", "2100-02-29", "2026-13-01", "2026-00-10", "2026-04-31", "2026-01-00",
		"2026-1-5", "26-01-05", "2026/01/05", "abcd-ef-gh", "2026-01-0x", "", "2026-01-05-",
		"+026-01-05", "1582-12-31", "2026-12-25T00:00"} {
		if d, err := ParseDate(bad); err == nil {
			t.Errorf("ParseDate(%q) = %v, want an error", bad, d)
		}
	}
	_, err := ParseDate("2026-02-29")
	var bad *BadDateError
	if !errors.As(err, &bad) || bad.Message != "day 29 is not in February 2026, which has 28 days" {
		t.Errorf("ParseDate(2026-02-29) error = %v", err)
	}
}

func TestParsingYearsChecksTheRange(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{{"2026", 2026}, {"1583", 1583}, {"9999", 9999}} {
		if got := must(ParseYear(c.in)); got != c.want {
			t.Errorf("ParseYear(%q) = %d, want %d", c.in, got, c.want)
		}
	}
	for _, bad := range []string{"1582", "0000", "26", "20266", "20x6", "", "-2026", " 2026"} {
		if y, err := ParseYear(bad); err == nil {
			t.Errorf("ParseYear(%q) = %d, want an error", bad, y)
		}
	}
	if _, err := NewDate(10000, 1, 1); err == nil {
		t.Error("NewDate(10000, 1, 1) succeeded, want an error")
	}
}
