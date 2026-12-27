// Package churchyear computes Western church-year dates and seasons for any year
// from 1583 to 9999: Easter, Orthodox Easter, the movable and principal fixed
// celebrations, the seasons, the liturgical colors, the Sunday (A, B, C) and
// weekday (I, II) lectionary cycles, and a description of a single date.
//
// It follows post-1969 Roman Rite conventions. Everything is computed with
// integer arithmetic: the package bundles no data, makes no network calls, and
// contains no Bible text and no readings.
package churchyear

import (
	"fmt"
	"strings"
	"time"
)

// MinYear is the first year the package accepts: the Gregorian calendar began
// in October 1582, so 1583 is the first full year its computus applies to.
const MinYear = 1583

// MaxYear is the last year the package accepts, so every date prints as four digits.
const MaxYear = 9999

// Date is a date in the proleptic Gregorian calendar. Build one with NewDate or
// ParseDate so it is valid.
type Date struct {
	Year  int
	Month int
	Day   int
}

// BadDateError reports a date, year, or argument the package cannot use.
type BadDateError struct {
	Message string
}

func (e *BadDateError) Error() string { return e.Message }

func badDate(format string, args ...any) error {
	return &BadDateError{Message: fmt.Sprintf(format, args...)}
}

// IsLeapYear reports whether year is a Gregorian leap year: every fourth year,
// except centuries not divisible by 400.
func IsLeapYear(year int) bool {
	return year%4 == 0 && year%100 != 0 || year%400 == 0
}

// DaysInMonth returns the number of days in month (1 to 12) of year, or 0 for a
// month out of range.
func DaysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if IsLeapYear(year) {
			return 29
		}
		return 28
	}
	return 0
}

// CheckYear returns a *BadDateError unless year is between MinYear and MaxYear.
func CheckYear(year int) error {
	if year < MinYear || year > MaxYear {
		return badDate("year %d is outside %d to %d", year, MinYear, MaxYear)
	}
	return nil
}

// NewDate builds a date, failing when the year is out of range or the month or
// day does not exist.
func NewDate(year, month, day int) (Date, error) {
	if err := CheckYear(year); err != nil {
		return Date{}, err
	}
	if month < 1 || month > 12 {
		return Date{}, badDate("month %d is not 1 to 12", month)
	}
	if last := DaysInMonth(year, month); day < 1 || day > last {
		return Date{}, badDate("day %d is not in %s %d, which has %d days", day, time.Month(month), year, last)
	}
	return Date{year, month, day}, nil
}

// digits parses s as an unsigned decimal number, reporting false if s is empty
// or holds anything but ASCII digits.
func digits(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// ParseDate parses an ISO 8601 calendar date written YYYY-MM-DD, such as 2026-12-25.
func ParseDate(input string) (Date, error) {
	parts := strings.Split(input, "-")
	if len(parts) != 3 || len(parts[0]) != 4 || len(parts[1]) != 2 || len(parts[2]) != 2 {
		return Date{}, badDate(`"%s" is not a YYYY-MM-DD date`, input)
	}
	var n [3]int
	for i, what := range [3]string{"year", "month", "day"} {
		v, ok := digits(parts[i])
		if !ok {
			return Date{}, badDate(`"%s" has a non-digit %s`, input, what)
		}
		n[i] = v
	}
	return NewDate(n[0], n[1], n[2])
}

// ParseYear parses a four-digit year such as 2026 and checks it is in range.
func ParseYear(input string) (int, error) {
	year, ok := digits(input)
	if len(input) != 4 || !ok {
		return 0, badDate(`"%s" is not a four-digit year`, input)
	}
	if err := CheckYear(year); err != nil {
		return 0, err
	}
	return year, nil
}

// ISO returns the date as YYYY-MM-DD.
func (d Date) ISO() string { return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day) }

// String returns the date as YYYY-MM-DD.
func (d Date) String() string { return d.ISO() }

// Days returns the number of days since 1 March of year 0 in the proleptic
// Gregorian calendar (years start in March so the leap day falls last).
func (d Date) Days() int {
	y := d.Year
	if d.Month <= 2 {
		y--
	}
	mp := (d.Month + 9) % 12
	return 365*y + y/4 - y/100 + y/400 + (153*mp+2)/5 + d.Day - 1
}

// FromDays returns the date n days after 1 March of year 0; the inverse of Date.Days.
func FromDays(n int) Date {
	era := n / 146097
	doe := n - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	day := doy - (153*mp+2)/5 + 1
	month := mp + 3
	if mp >= 10 {
		month = mp - 9
	}
	year := yoe + era*400
	if month <= 2 {
		year++
	}
	return Date{year, month, day}
}

// Plus returns the date n days later.
func (d Date) Plus(n int) Date { return FromDays(d.Days() + n) }

// Minus returns the date n days earlier.
func (d Date) Minus(n int) Date { return FromDays(d.Days() - n) }

// DaysBetween returns the number of days from a to b; negative when b is earlier.
func DaysBetween(a, b Date) int { return b.Days() - a.Days() }

// Before reports whether d falls before e.
func (d Date) Before(e Date) bool { return d.Days() < e.Days() }

// Weekday returns the day of the week.
func (d Date) Weekday() time.Weekday { return time.Weekday((d.Days() + 3) % 7) }

// SundayOnOrBefore returns the last Sunday on or before d.
func (d Date) SundayOnOrBefore() Date { return d.Minus(int(d.Weekday())) }

// SundayAfter returns the first Sunday strictly after d.
func (d Date) SundayAfter() Date { return d.Plus(7 - int(d.Weekday())) }
