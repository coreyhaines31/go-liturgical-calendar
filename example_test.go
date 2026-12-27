package churchyear_test

import (
	"errors"
	"fmt"

	churchyear "github.com/coreyhaines31/go-liturgical-calendar"
)

func Example() {
	easter, _ := churchyear.Easter(2026)
	advent, _ := churchyear.AdventSunday(2026)
	d, _ := churchyear.ParseDate("2026-12-13")
	day, _ := churchyear.Describe(d)
	fmt.Println(easter, advent, day.Name)
	fmt.Println(day.Season.Name(), day.Week, day.Color, day.AltColor, day.SundayCycle)
	// Output:
	// 2026-04-05 2026-11-29 Third Sunday of Advent
	// Advent 3 violet rose B
}

func ExampleParseDate() {
	_, err := churchyear.ParseDate("2026-02-29")
	var bad *churchyear.BadDateError
	fmt.Println(errors.As(err, &bad), err)
	// Output:
	// true day 29 is not in February 2026, which has 28 days
}
