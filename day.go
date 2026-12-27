package churchyear

import "time"

// Day is what the church year says about one date.
type Day struct {
	Date    Date
	Weekday time.Weekday
	Season  Season
	// Name is the name of the day, such as "Third Sunday of Advent", "Tuesday of
	// the Second Week of Lent" or "Pentecost".
	Name string
	// Celebration is the key of the principal celebration on this date, such as
	// "easter", or "".
	Celebration string
	// Week is the week of the season, counted the Roman way (Ordinary Time runs
	// 1 to 34); 0 in Christmastide, the Triduum, on Pentecost, and the days from
	// Ash Wednesday to the following Saturday.
	Week int
	// Color is the liturgical color, or NoColor where no single color applies
	// (Holy Saturday).
	Color Color
	// AltColor is a permitted alternative color: Rose on the Third Sunday of
	// Advent and the Fourth Sunday of Lent, NoColor otherwise.
	AltColor Color
	// LiturgicalYear is the liturgical year the date belongs to, named for the
	// calendar year it ends in.
	LiturgicalYear int
	SundayCycle    string
	WeekdayCycle   string
}

var (
	ordinalUnits = [...]string{"", "First", "Second", "Third", "Fourth", "Fifth", "Sixth", "Seventh", "Eighth", "Ninth"}
	ordinalLower = [...]string{"", "first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth"}
	ordinalTeens = [...]string{"Tenth", "Eleventh", "Twelfth", "Thirteenth", "Fourteenth", "Fifteenth", "Sixteenth", "Seventeenth", "Eighteenth", "Nineteenth"}
)

// Ordinal returns an English ordinal word from 1 to 39, such as "Thirty-fourth".
func Ordinal(n int) string {
	switch {
	case n < 10:
		return ordinalUnits[n]
	case n < 20:
		return ordinalTeens[n-10]
	case n == 20:
		return "Twentieth"
	case n%10 == 0:
		return "Thirtieth"
	case n < 30:
		return "Twenty-" + ordinalLower[n%10]
	}
	return "Thirty-" + ordinalLower[n%10]
}

func weeksSince(from, to Date) int { return (to.Days() - from.Days()) / 7 }

// Describe returns the season, day name, week, colors and cycles of d.
func Describe(d Date) (Day, error) {
	if err := CheckYear(d.Year); err != nil {
		return Day{}, err
	}
	year := d.Year
	season := seasonOf(d)
	wd := d.Weekday()
	wdName := wd.String()
	sunday := d.SundayOnOrBefore()
	e, _ := Easter(year)
	ly := liturgicalYear(d)
	day := Day{
		Date:           d,
		Weekday:        wd,
		Season:         season,
		Color:          season.Color(),
		LiturgicalYear: ly,
		SundayCycle:    SundayCycle(ly),
		WeekdayCycle:   WeekdayCycle(ly),
	}
	switch season {
	case SeasonAdvent:
		day.Week = weeksSince(adventSunday(year), sunday) + 1
		if wd == time.Sunday {
			day.Name = Ordinal(day.Week) + " Sunday of Advent"
			if day.Week == 3 {
				day.AltColor = Rose
			}
		} else {
			day.Name = wdName + " of the " + Ordinal(day.Week) + " Week of Advent"
		}
	case SeasonChristmas:
		switch {
		case d.Month == 12 && d.Day > 25:
			day.Name = Ordinal(d.Day-24) + " Day in the Octave of Christmas"
		case d.Month == 1 && d.Day < 6 && wd == time.Sunday:
			day.Name = "Second Sunday after Christmas"
		case d.Month == 1 && d.Day < 6:
			day.Name = wdName + " of Christmastide"
		case d.Month == 1:
			day.Name = wdName + " after Epiphany"
		}
	case SeasonOrdinaryTime:
		if d.Before(e) {
			day.Week = weeksSince(baptismOfTheLord(year), sunday) + 1
		} else {
			day.Week = 34 - weeksSince(sunday, christTheKing(year))
		}
		if wd == time.Sunday {
			day.Name = Ordinal(day.Week) + " Sunday in Ordinary Time"
		} else {
			day.Name = wdName + " of the " + Ordinal(day.Week) + " Week in Ordinary Time"
		}
	case SeasonLent:
		firstSunday := e.Minus(42)
		if d.Before(firstSunday) {
			day.Name = wdName + " after Ash Wednesday"
			break
		}
		day.Week = weeksSince(firstSunday, sunday) + 1
		switch {
		case day.Week == 6:
			day.Name = wdName + " of Holy Week"
		case wd == time.Sunday:
			day.Name = Ordinal(day.Week) + " Sunday of Lent"
			if day.Week == 4 {
				day.AltColor = Rose
			}
		default:
			day.Name = wdName + " of the " + Ordinal(day.Week) + " Week of Lent"
		}
	case SeasonEaster:
		// Pentecost closes Eastertide on its fiftieth day and starts no week of its own.
		if d != e.Plus(49) {
			day.Week = weeksSince(e, sunday) + 1
		}
		switch {
		case day.Week == 1:
			day.Name = wdName + " in the Octave of Easter"
		case wd == time.Sunday:
			day.Name = Ordinal(day.Week) + " Sunday of Easter"
		default:
			day.Name = wdName + " of the " + Ordinal(day.Week) + " Week of Easter"
		}
	}
	// A principal celebration on this date names the day and sets its color.
	for _, c := range celebrations(year) {
		if c.Date == d {
			day.Name = c.Name
			day.Celebration = c.Key
			day.Color = c.Color
		}
	}
	return day, nil
}
