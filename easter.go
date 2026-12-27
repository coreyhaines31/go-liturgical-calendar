package churchyear

// Easter returns Western (Gregorian) Easter Sunday for year, by the Anonymous
// Gregorian algorithm as given by Meeus, "Astronomical Algorithms" (1991), after
// Jones (1876) and Butcher (1876).
func Easter(year int) (Date, error) {
	if err := CheckYear(year); err != nil {
		return Date{}, err
	}
	a := year % 19
	b, c := year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	// (32 + 2e + 2i - h - k) mod 7, shifted by 35 to stay non-negative:
	// h is at most 29 and k at most 3.
	l := (32 + 2*e + 2*i + 35 - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l + 114 - 7*m
	return Date{year, n / 31, n%31 + 1}, nil
}

// JulianEaster returns the Julian-calendar date of Orthodox Easter Sunday for
// year, by Meeus's Julian algorithm. The result is a Julian date: convert it
// with JulianToGregorian.
func JulianEaster(year int) (Date, error) {
	if err := CheckYear(year); err != nil {
		return Date{}, err
	}
	a, b, c := year%4, year%7, year%19
	d := (19*c + 15) % 30
	// (2a + 4b - d + 34) mod 7, shifted by 35 to stay non-negative: d is at most 29.
	e := (2*a + 4*b + 35 - d + 34) % 7
	n := d + e + 114
	return Date{year, n / 31, n%31 + 1}, nil
}

// JulianToGregorian converts a Julian-calendar date to the Gregorian calendar.
// j is read as a Julian date even though Date is otherwise Gregorian.
func JulianToGregorian(j Date) Date {
	// Days since 1 March of year 0 in the Julian calendar, shifted by the gap
	// between the two calendars' day counts at that epoch (2 days).
	y := j.Year
	if j.Month <= 2 {
		y--
	}
	mp := (j.Month + 9) % 12
	julianDays := 365*y + y/4 + (153*mp+2)/5 + j.Day - 1
	return FromDays(julianDays - 2)
}

// OrthodoxEaster returns Eastern Orthodox Easter Sunday (Pascha) for year, as a
// Gregorian (civil) date.
func OrthodoxEaster(year int) (Date, error) {
	j, err := JulianEaster(year)
	if err != nil {
		return Date{}, err
	}
	return JulianToGregorian(j), nil
}
