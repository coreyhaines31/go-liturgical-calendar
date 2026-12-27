// Command churchyear prints a year's church calendar, or what the church year
// says about one date.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	churchyear "github.com/coreyhaines31/go-liturgical-calendar"
)

const version = "0.1.0"

// usage is printed as is by --help: like the Blood version, it has no final newline.
const usage = `Usage: churchyear [--json] <year>
       churchyear [--json] --date <YYYY-MM-DD>

Computes the Western church year (Roman Rite conventions, shared by the Revised
Common Lectionary) for a year from 1583 to 9999, or describes one date.

  <year>               Easter, Orthodox Easter, the principal celebrations and the
                       seasons of that calendar year, with their colors and cycles
  --date <YYYY-MM-DD>  The season, day name, week, color and cycles of one date
                       (a bare YYYY-MM-DD argument works too)

Options:
  --json        Print the result as JSON
  -h, --help    Show this help
  --version     Show the version

Exit status: 0 on success, 1 for a date or year that does not exist or is out
of range, 2 for a usage error.`

// kind is what the command line asked for.
type kind int

const (
	kindYear kind = iota
	kindDay
	kindHelp
	kindVersion
	// kindUsage is arguments the command does not understand: exit status 2.
	kindUsage
	// kindInvalid is a well-formed request for a date or year that does not
	// exist or is out of range: exit status 1.
	kindInvalid
)

// command is a parsed command line.
type command struct {
	kind    kind
	year    int
	date    churchyear.Date
	json    bool
	message string
}

func usageError(message string) command { return command{kind: kindUsage, message: message} }

func invalid(err error) command { return command{kind: kindInvalid, message: err.Error()} }

func looksLikeDate(a string) bool { return len(a) >= 8 && strings.Contains(a, "-") }

// parseArgs parses command-line arguments (without the program name).
func parseArgs(args []string) command {
	asJSON := false
	dateText, yearText := "", ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			return command{kind: kindHelp}
		case a == "--version":
			return command{kind: kindVersion}
		case a == "--json":
			asJSON = true
		case a == "--date" || strings.HasPrefix(a, "--date="):
			value, inline := strings.CutPrefix(a, "--date=")
			if !inline {
				if i+1 >= len(args) {
					return usageError("--date needs a YYYY-MM-DD date")
				}
				i++
				value = args[i]
			}
			if dateText != "" || yearText != "" {
				return usageError("give one year or one date")
			}
			if value == "" {
				return usageError("--date needs a YYYY-MM-DD date")
			}
			dateText = value
		case strings.HasPrefix(a, "-") && len(a) > 1:
			return usageError("unknown option " + a)
		case dateText != "" || yearText != "":
			return usageError("give one year or one date")
		case looksLikeDate(a):
			dateText = a
		default:
			yearText = a
		}
	}
	if dateText != "" {
		date, err := churchyear.ParseDate(dateText)
		if err != nil {
			return invalid(err)
		}
		return command{kind: kindDay, date: date, json: asJSON}
	}
	if yearText == "" {
		return usageError("missing a year or --date")
	}
	year, err := churchyear.ParseYear(yearText)
	if err != nil {
		return invalid(err)
	}
	return command{kind: kindYear, year: year, json: asJSON}
}

func pad(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

func colorText(c *string) string {
	if c == nil {
		return "(no single color)"
	}
	return *c
}

// renderYear returns the plain-text calendar for a year.
func renderYear(rep churchyear.YearReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Church year %d (Western; Roman Rite conventions)\n\n", rep.Year)
	fmt.Fprintf(&b, "Liturgical year %d: Sunday cycle %s, weekday cycle %s (began %s)\n",
		rep.LiturgicalYear, rep.SundayCycle, rep.WeekdayCycle, rep.LiturgicalYearStart)
	fmt.Fprintf(&b, "Liturgical year %d: Sunday cycle %s, begins on Advent Sunday\n\n",
		rep.NextLiturgicalYear, rep.NextSundayCycle)
	fmt.Fprintf(&b, "Easter:          %s\n", rep.Easter)
	fmt.Fprintf(&b, "Orthodox Easter: %s (Julian computus, given as a Gregorian date)\n\n", rep.OrthodoxEaster)
	b.WriteString("Celebrations\n")
	for _, c := range rep.Celebrations {
		fmt.Fprintf(&b, "  %s  %s  %s %s\n", c.Date, c.Weekday[:3], pad(c.Name, 34), colorText(c.Color))
	}
	b.WriteString("\nSeasons\n")
	for _, s := range rep.Seasons {
		fmt.Fprintf(&b, "  %s to %s  %s %s\n", s.Start, s.End, pad(s.Name, 16), colorText(s.Color))
	}
	return b.String()
}

// renderDay returns the plain-text description of one date.
func renderDay(rep churchyear.DayReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (%s)\n", rep.Date, rep.Weekday)
	fmt.Fprintf(&b, "  Name:     %s\n", rep.Name)
	fmt.Fprintf(&b, "  Season:   %s\n", rep.SeasonName)
	if rep.Week != nil {
		fmt.Fprintf(&b, "  Week:     %d\n", *rep.Week)
	}
	color := colorText(rep.Color)
	if rep.AltColor != nil {
		color += " (or " + *rep.AltColor + ")"
	}
	fmt.Fprintf(&b, "  Color:    %s\n", color)
	fmt.Fprintf(&b, "  Year:     liturgical year %d, Sunday cycle %s, weekday cycle %s\n",
		rep.LiturgicalYear, rep.SundayCycle, rep.WeekdayCycle)
	return b.String()
}

// encodeJSON returns v as indented JSON followed by a newline.
func encodeJSON(v any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		// The reports hold only strings, numbers and nil pointers.
		panic(err)
	}
	return buf.String()
}

// run returns the standard output, standard error and exit status for a parsed command.
func run(cmd command) (stdout, stderr string, code int) {
	switch cmd.kind {
	case kindHelp:
		return usage, "", 0
	case kindVersion:
		return "churchyear " + version + "\n", "", 0
	case kindUsage:
		return "", "churchyear: " + cmd.message + "\n" + usage + "\n", 2
	case kindInvalid:
		return "", "churchyear: " + cmd.message + "\n", 1
	case kindYear:
		rep, err := churchyear.NewYearReport(cmd.year)
		if err != nil {
			return "", failure(err), 1
		}
		if cmd.json {
			return encodeJSON(rep), "", 0
		}
		return renderYear(rep), "", 0
	default:
		rep, err := churchyear.NewDayReport(cmd.date)
		if err != nil {
			return "", failure(err), 1
		}
		if cmd.json {
			return encodeJSON(rep), "", 0
		}
		return renderDay(rep), "", 0
	}
}

func failure(err error) string { return "churchyear: " + err.Error() + "\n" }

func main() {
	stdout, stderr, code := run(parseArgs(os.Args[1:]))
	os.Stdout.WriteString(stdout)
	if stderr != "" {
		os.Stderr.WriteString(strings.TrimSpace(stderr) + "\n")
	}
	os.Exit(code)
}
