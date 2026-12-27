package churchyear

// JSON-ready reports of a church year and of one date, with dates as YYYY-MM-DD
// text and seasons and colors as lowercase keys. Encode them with encoding/json.
// A nil pointer field encodes as null.

// CelebrationReport is one celebration in a YearReport.
type CelebrationReport struct {
	Key     string  `json:"key"`
	Name    string  `json:"name"`
	Date    string  `json:"date"`
	Weekday string  `json:"weekday"`
	Color   *string `json:"color"`
}

// SeasonReport is one season in a YearReport.
type SeasonReport struct {
	Season string  `json:"season"`
	Name   string  `json:"name"`
	Start  string  `json:"start"`
	End    string  `json:"end"`
	Color  *string `json:"color"`
}

// YearReport holds a calendar year's dates, seasons and cycles.
type YearReport struct {
	Year                int                 `json:"year"`
	LiturgicalYear      int                 `json:"liturgical_year"`
	LiturgicalYearStart string              `json:"liturgical_year_start"`
	SundayCycle         string              `json:"sunday_cycle"`
	WeekdayCycle        string              `json:"weekday_cycle"`
	NextLiturgicalYear  int                 `json:"next_liturgical_year"`
	NextSundayCycle     string              `json:"next_sunday_cycle"`
	Easter              string              `json:"easter"`
	OrthodoxEaster      string              `json:"orthodox_easter"`
	Celebrations        []CelebrationReport `json:"celebrations"`
	Seasons             []SeasonReport      `json:"seasons"`
}

// DayReport holds one date's season, name, week, colors and cycles.
type DayReport struct {
	Date           string  `json:"date"`
	Weekday        string  `json:"weekday"`
	Season         string  `json:"season"`
	SeasonName     string  `json:"season_name"`
	Name           string  `json:"name"`
	Celebration    *string `json:"celebration"`
	Week           *int    `json:"week"`
	Color          *string `json:"color"`
	AltColor       *string `json:"alt_color"`
	LiturgicalYear int     `json:"liturgical_year"`
	SundayCycle    string  `json:"sunday_cycle"`
	WeekdayCycle   string  `json:"weekday_cycle"`
}

// colorName returns a pointer to the color's name, or nil for NoColor.
func colorName(c Color) *string {
	if c == NoColor {
		return nil
	}
	name := c.Name()
	return &name
}

// NewYearReport returns the report for a calendar year.
func NewYearReport(year int) (YearReport, error) {
	cy, err := ForYear(year)
	if err != nil {
		return YearReport{}, err
	}
	celebrations := make([]CelebrationReport, 0, len(cy.Celebrations))
	for _, c := range cy.Celebrations {
		celebrations = append(celebrations, CelebrationReport{
			Key:     c.Key,
			Name:    c.Name,
			Date:    c.Date.ISO(),
			Weekday: c.Date.Weekday().String(),
			Color:   colorName(c.Color),
		})
	}
	seasons := make([]SeasonReport, 0, len(cy.Seasons))
	for _, s := range cy.Seasons {
		seasons = append(seasons, SeasonReport{
			Season: s.Season.Key(),
			Name:   s.Season.Name(),
			Start:  s.Start.ISO(),
			End:    s.End.ISO(),
			Color:  colorName(s.Season.Color()),
		})
	}
	return YearReport{
		Year:           year,
		LiturgicalYear: cy.LiturgicalYear,
		// The previous Advent Sunday, computed directly so 1583 still has one.
		LiturgicalYearStart: adventSunday(year - 1).ISO(),
		SundayCycle:         cy.SundayCycle,
		WeekdayCycle:        cy.WeekdayCycle,
		NextLiturgicalYear:  year + 1,
		NextSundayCycle:     cy.NextSundayCycle,
		Easter:              cy.Easter.ISO(),
		OrthodoxEaster:      cy.OrthodoxEaster.ISO(),
		Celebrations:        celebrations,
		Seasons:             seasons,
	}, nil
}

// NewDayReport returns the report for one date.
func NewDayReport(d Date) (DayReport, error) {
	day, err := Describe(d)
	if err != nil {
		return DayReport{}, err
	}
	rep := DayReport{
		Date:           d.ISO(),
		Weekday:        day.Weekday.String(),
		Season:         day.Season.Key(),
		SeasonName:     day.Season.Name(),
		Name:           day.Name,
		Color:          colorName(day.Color),
		AltColor:       colorName(day.AltColor),
		LiturgicalYear: day.LiturgicalYear,
		SundayCycle:    day.SundayCycle,
		WeekdayCycle:   day.WeekdayCycle,
	}
	if day.Celebration != "" {
		rep.Celebration = &day.Celebration
	}
	if day.Week != 0 {
		rep.Week = &day.Week
	}
	return rep, nil
}
