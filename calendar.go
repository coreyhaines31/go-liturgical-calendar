// The Western church year: its seasons, liturgical colors, principal movable and
// fixed celebrations, and the Sunday (A, B, C) and weekday (I, II) cycles.
//
// Conventions follow the post-1969 Roman Rite General Roman Calendar, which the
// Revised Common Lectionary used by many Anglican and Lutheran churches shares
// for these dates: Epiphany is kept on January 6, the Baptism of the Lord on the
// Sunday after it, and the Ascension on the Thursday 39 days after Easter (none
// of them moved to a Sunday).

package churchyear

import "time"

// Season is a season of the church year.
type Season int

// The seasons of the church year.
const (
	SeasonAdvent Season = iota
	SeasonChristmas
	SeasonOrdinaryTime
	SeasonLent
	SeasonTriduum
	SeasonEaster
)

// Name returns the season's display name, such as "Ordinary Time".
func (s Season) Name() string {
	switch s {
	case SeasonAdvent:
		return "Advent"
	case SeasonChristmas:
		return "Christmastide"
	case SeasonOrdinaryTime:
		return "Ordinary Time"
	case SeasonLent:
		return "Lent"
	case SeasonTriduum:
		return "Paschal Triduum"
	case SeasonEaster:
		return "Eastertide"
	}
	return ""
}

// Key returns a stable lowercase key for the season, such as "ordinary_time".
func (s Season) Key() string {
	switch s {
	case SeasonAdvent:
		return "advent"
	case SeasonChristmas:
		return "christmas"
	case SeasonOrdinaryTime:
		return "ordinary_time"
	case SeasonLent:
		return "lent"
	case SeasonTriduum:
		return "triduum"
	case SeasonEaster:
		return "easter"
	}
	return ""
}

// String returns the season's display name.
func (s Season) String() string { return s.Name() }

// Color returns the season's color, or NoColor for the Triduum, whose three days
// each have their own.
func (s Season) Color() Color {
	switch s {
	case SeasonAdvent, SeasonLent:
		return Violet
	case SeasonChristmas, SeasonEaster:
		return White
	case SeasonOrdinaryTime:
		return Green
	}
	return NoColor
}

// Color is a liturgical color, as named in the Roman Missal's General
// Instruction (no. 346). The zero value, NoColor, means no single color applies.
type Color int

// The liturgical colors.
const (
	NoColor Color = iota
	White
	Red
	Green
	Violet
	Rose
)

// Name returns the color's lowercase name, such as "violet", or "" for NoColor.
func (c Color) Name() string {
	switch c {
	case White:
		return "white"
	case Red:
		return "red"
	case Green:
		return "green"
	case Violet:
		return "violet"
	case Rose:
		return "rose"
	}
	return ""
}

// String returns the color's lowercase name.
func (c Color) String() string { return c.Name() }

// Celebration is one dated celebration of the church year. Color is NoColor when
// no single color applies (Holy Saturday has no Mass by day).
type Celebration struct {
	Key   string
	Name  string
	Date  Date
	Color Color
}

// SeasonSpan is one season's run of days, both ends included.
type SeasonSpan struct {
	Season Season
	Start  Date
	End    Date
}

// ChurchYear is everything the package computes for one calendar year.
type ChurchYear struct {
	// Year is the calendar year, January 1 to December 31.
	Year int
	// Easter is Western (Gregorian) Easter Sunday.
	Easter Date
	// OrthodoxEaster is Eastern Orthodox Easter Sunday, as a Gregorian date.
	OrthodoxEaster Date
	// Celebrations are the principal celebrations in the calendar year, in date order.
	Celebrations []Celebration
	// Seasons cover January 1 to December 31, in order. The first and last are
	// clipped to the calendar year; Christmastide carries over into the next year.
	Seasons []SeasonSpan
	// LiturgicalYear is the liturgical year in progress on January 1 (it began
	// the previous Advent).
	LiturgicalYear int
	// SundayCycle is its Sunday lectionary cycle: "A", "B" or "C".
	SundayCycle string
	// WeekdayCycle is its weekday lectionary cycle: "I" or "II".
	WeekdayCycle string
	// NextSundayCycle is the Sunday cycle that begins on this year's Advent Sunday.
	NextSundayCycle string
}

// checked runs f for year once the year is known to be in range.
func checked(year int, f func(int) Date) (Date, error) {
	if err := CheckYear(year); err != nil {
		return Date{}, err
	}
	return f(year), nil
}

// fromEaster returns the date offset days from Easter in year.
func fromEaster(year, offset int) (Date, error) {
	e, err := Easter(year)
	if err != nil {
		return Date{}, err
	}
	return e.Plus(offset), nil
}

// The unchecked forms below assume year is in range.

func christmas(year int) Date        { return Date{year, 12, 25} }
func epiphany(year int) Date         { return Date{year, 1, 6} }
func baptismOfTheLord(year int) Date { return epiphany(year).SundayAfter() }
func adventSunday(year int) Date     { return Date{year, 12, 24}.SundayOnOrBefore().Minus(21) }
func christTheKing(year int) Date    { return adventSunday(year).Minus(7) }
func holyFamily(year int) Date {
	if c := christmas(year); c.Weekday() != time.Sunday {
		return c.SundayAfter()
	}
	return Date{year, 12, 30}
}

// Christmas returns Christmas Day, December 25.
func Christmas(year int) (Date, error) { return checked(year, christmas) }

// Epiphany returns the Epiphany of the Lord, kept on January 6.
func Epiphany(year int) (Date, error) { return checked(year, epiphany) }

// BaptismOfTheLord returns the first Sunday after January 6 (January 7 to 13).
func BaptismOfTheLord(year int) (Date, error) { return checked(year, baptismOfTheLord) }

// AshWednesday returns the day 46 days before Easter.
func AshWednesday(year int) (Date, error) { return fromEaster(year, -46) }

// PalmSunday returns the Sunday before Easter.
func PalmSunday(year int) (Date, error) { return fromEaster(year, -7) }

// MaundyThursday returns Maundy (Holy) Thursday, three days before Easter.
func MaundyThursday(year int) (Date, error) { return fromEaster(year, -3) }

// GoodFriday returns the Friday two days before Easter.
func GoodFriday(year int) (Date, error) { return fromEaster(year, -2) }

// HolySaturday returns the day before Easter.
func HolySaturday(year int) (Date, error) { return fromEaster(year, -1) }

// Ascension returns the Ascension of the Lord, the Thursday 39 days after Easter.
func Ascension(year int) (Date, error) { return fromEaster(year, 39) }

// Pentecost returns the Sunday 49 days after Easter.
func Pentecost(year int) (Date, error) { return fromEaster(year, 49) }

// TrinitySunday returns the Sunday after Pentecost.
func TrinitySunday(year int) (Date, error) { return fromEaster(year, 56) }

// AdventSunday returns the First Sunday of Advent: the fourth Sunday before
// Christmas Day, which is also the Sunday nearest St Andrew's Day (November 30),
// from November 27 to December 3.
func AdventSunday(year int) (Date, error) { return checked(year, adventSunday) }

// ChristTheKing returns the last Sunday before Advent.
func ChristTheKing(year int) (Date, error) { return checked(year, christTheKing) }

// HolyFamily returns the Sunday between December 26 and 31, or December 30 when
// Christmas Day is a Sunday and there is none.
func HolyFamily(year int) (Date, error) { return checked(year, holyFamily) }

// SundayCycle returns the Sunday lectionary cycle for a liturgical year (named
// for the calendar year it ends in): "A" when the year leaves remainder 1 when
// divided by 3, "B" for 2, "C" for 0.
func SundayCycle(liturgicalYear int) string {
	switch liturgicalYear % 3 {
	case 1:
		return "A"
	case 2:
		return "B"
	}
	return "C"
}

// WeekdayCycle returns the weekday lectionary cycle for a liturgical year: "I"
// in odd years, "II" in even ones.
func WeekdayCycle(liturgicalYear int) string {
	if liturgicalYear%2 == 1 {
		return "I"
	}
	return "II"
}

// LiturgicalYear returns the liturgical year d belongs to, named for the
// calendar year it ends in: a date on or after Advent Sunday belongs to the next year.
func LiturgicalYear(d Date) (int, error) {
	if err := CheckYear(d.Year); err != nil {
		return 0, err
	}
	return liturgicalYear(d), nil
}

func liturgicalYear(d Date) int {
	if d.Before(adventSunday(d.Year)) {
		return d.Year
	}
	return d.Year + 1
}

// Celebrations returns the principal celebrations of a calendar year, in date order.
func Celebrations(year int) ([]Celebration, error) {
	if err := CheckYear(year); err != nil {
		return nil, err
	}
	return celebrations(year), nil
}

func celebrations(year int) []Celebration {
	e, _ := Easter(year)
	return []Celebration{
		{"mary_mother_of_god", "Solemnity of Mary, Mother of God", Date{year, 1, 1}, White},
		{"epiphany", "Epiphany of the Lord", epiphany(year), White},
		{"baptism_of_the_lord", "Baptism of the Lord", baptismOfTheLord(year), White},
		{"ash_wednesday", "Ash Wednesday", e.Minus(46), Violet},
		{"palm_sunday", "Palm Sunday", e.Minus(7), Red},
		{"maundy_thursday", "Maundy Thursday", e.Minus(3), White},
		{"good_friday", "Good Friday", e.Minus(2), Red},
		{"holy_saturday", "Holy Saturday", e.Minus(1), NoColor},
		{"easter", "Easter Sunday", e, White},
		{"ascension", "Ascension of the Lord", e.Plus(39), White},
		{"pentecost", "Pentecost", e.Plus(49), Red},
		{"trinity_sunday", "Trinity Sunday", e.Plus(56), White},
		{"christ_the_king", "Christ the King", christTheKing(year), White},
		{"advent_sunday", "First Sunday of Advent", adventSunday(year), Violet},
		{"christmas", "Christmas Day", christmas(year), White},
		{"holy_family", "Holy Family", holyFamily(year), White},
	}
}

// Seasons returns the seasons that cover January 1 to December 31 of year, in order.
func Seasons(year int) ([]SeasonSpan, error) {
	if err := CheckYear(year); err != nil {
		return nil, err
	}
	return seasons(year), nil
}

func seasons(year int) []SeasonSpan {
	e, _ := Easter(year)
	ash, pent := e.Minus(46), e.Plus(49)
	baptism := baptismOfTheLord(year)
	advent := adventSunday(year)
	xmas := christmas(year)
	return []SeasonSpan{
		{SeasonChristmas, Date{year, 1, 1}, baptism},
		{SeasonOrdinaryTime, baptism.Plus(1), ash.Minus(1)},
		{SeasonLent, ash, e.Minus(4)},
		{SeasonTriduum, e.Minus(3), e.Minus(1)},
		{SeasonEaster, e, pent},
		{SeasonOrdinaryTime, pent.Plus(1), advent.Minus(1)},
		{SeasonAdvent, advent, xmas.Minus(1)},
		{SeasonChristmas, xmas, Date{year, 12, 31}},
	}
}

// ForYear returns everything the package computes for one calendar year.
func ForYear(year int) (ChurchYear, error) {
	if err := CheckYear(year); err != nil {
		return ChurchYear{}, err
	}
	e, _ := Easter(year)
	o, _ := OrthodoxEaster(year)
	return ChurchYear{
		Year:            year,
		Easter:          e,
		OrthodoxEaster:  o,
		Celebrations:    celebrations(year),
		Seasons:         seasons(year),
		LiturgicalYear:  year,
		SundayCycle:     SundayCycle(year),
		WeekdayCycle:    WeekdayCycle(year),
		NextSundayCycle: SundayCycle(year + 1),
	}, nil
}

// SeasonOf returns the season d falls in.
func SeasonOf(d Date) (Season, error) {
	if err := CheckYear(d.Year); err != nil {
		return 0, err
	}
	return seasonOf(d), nil
}

func seasonOf(d Date) Season {
	for _, span := range seasons(d.Year) {
		if !d.Before(span.Start) && !span.End.Before(d) {
			return span.Season
		}
	}
	return SeasonOrdinaryTime
}
