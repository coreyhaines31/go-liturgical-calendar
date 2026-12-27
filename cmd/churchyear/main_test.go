package main

import (
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	churchyear "github.com/coreyhaines31/go-liturgical-calendar"
)

func TestCommandLineArguments(t *testing.T) {
	christmas := churchyear.Date{Year: 2026, Month: 12, Day: 25}
	for _, c := range []struct {
		args []string
		want command
	}{
		{[]string{"2026"}, command{kind: kindYear, year: 2026}},
		{[]string{"--json", "2027"}, command{kind: kindYear, year: 2027, json: true}},
		{[]string{"2027", "--json"}, command{kind: kindYear, year: 2027, json: true}},
		{[]string{"--date", "2026-12-25"}, command{kind: kindDay, date: christmas}},
		{[]string{"--date=2026-12-25", "--json"}, command{kind: kindDay, date: christmas, json: true}},
		{[]string{"2026-12-25"}, command{kind: kindDay, date: christmas}},
		{[]string{"-h"}, command{kind: kindHelp}},
		{[]string{"2026", "--help"}, command{kind: kindHelp}},
		{[]string{"--version"}, command{kind: kindVersion}},
	} {
		if got := parseArgs(c.args); got != c.want {
			t.Errorf("parseArgs(%q) = %+v, want %+v", c.args, got, c.want)
		}
	}
	for _, c := range []struct {
		args []string
		want kind
	}{
		{nil, kindUsage},
		{[]string{"--json"}, kindUsage},
		{[]string{"--date"}, kindUsage},
		{[]string{"--date="}, kindUsage},
		{[]string{"--nope", "2026"}, kindUsage},
		{[]string{"2026", "2027"}, kindUsage},
		{[]string{"--date", "2026-12-25", "2026"}, kindUsage},
		{[]string{"--date", "2026-02-30"}, kindInvalid},
		{[]string{"1582"}, kindInvalid},
		{[]string{"twenty"}, kindInvalid},
	} {
		if got := parseArgs(c.args); got.kind != c.want {
			t.Errorf("parseArgs(%q) = %+v, want kind %d", c.args, got, c.want)
		}
	}
}

func TestExitStatusAndStreams(t *testing.T) {
	out, errText, code := run(parseArgs([]string{"2026"}))
	if code != 0 || errText != "" {
		t.Fatalf("2026: code %d, stderr %q", code, errText)
	}
	for _, want := range []string{
		"  2026-04-05  Sun  Easter Sunday",
		"  2026-11-29  Sun  First Sunday of Advent",
		"Orthodox Easter: 2026-04-12",
		"Sunday cycle A, weekday cycle II (began 2025-11-30)",
		"  2026-02-18 to 2026-04-01  Lent             violet",
		"  2026-04-04  Sat  Holy Saturday                      (no single color)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("2026 output lacks %q", want)
		}
	}
	badOut, badErr, badCode := run(parseArgs([]string{"--date", "2026-02-29"}))
	if badCode != 1 || badOut != "" || !strings.Contains(badErr, "day 29 is not in February 2026") {
		t.Errorf("2026-02-29: code %d, stdout %q, stderr %q", badCode, badOut, badErr)
	}
	_, usageErr, usageCode := run(parseArgs([]string{"--bogus"}))
	if usageCode != 2 || !strings.Contains(usageErr, "unknown option --bogus") || !strings.Contains(usageErr, "Usage:") {
		t.Errorf("--bogus: code %d, stderr %q", usageCode, usageErr)
	}
	help, _, helpCode := run(command{kind: kindHelp})
	if helpCode != 0 || !strings.Contains(help, "--json") {
		t.Errorf("help: code %d, %q", helpCode, help)
	}
}

func TestTheDayReportAsTextAndJSON(t *testing.T) {
	text, _, code := run(parseArgs([]string{"--date", "2026-12-13"}))
	want := `2026-12-13 (Sunday)
  Name:     Third Sunday of Advent
  Season:   Advent
  Week:     3
  Color:    violet (or rose)
  Year:     liturgical year 2027, Sunday cycle B, weekday cycle I
`
	if code != 0 || text != want {
		t.Errorf("--date 2026-12-13: code %d, got\n%s", code, text)
	}
	out, _, _ := run(parseArgs([]string{"--json", "--date", "2026-12-13"}))
	var rep churchyear.DayReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Name != "Third Sunday of Advent" || rep.Season != "advent" || rep.Week == nil || *rep.Week != 3 {
		t.Errorf("day report = %+v", rep)
	}
	if rep.Color == nil || *rep.Color != "violet" || rep.AltColor == nil || *rep.AltColor != "rose" || rep.Celebration != nil {
		t.Errorf("day report colors = %+v", rep)
	}
	if rep.LiturgicalYear != 2027 || rep.SundayCycle != "B" {
		t.Errorf("day report cycles = %+v", rep)
	}
	sat, _, _ := run(parseArgs([]string{"--json", "2026-04-04"}))
	if !strings.Contains(sat, `"color": null`) {
		t.Errorf("Holy Saturday JSON lacks a null color:\n%s", sat)
	}
}

func TestTheYearReportAsJSON(t *testing.T) {
	out, _, code := run(parseArgs([]string{"--json", "2027"}))
	if code != 0 {
		t.Fatalf("code %d", code)
	}
	var rep churchyear.YearReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Year != 2027 || rep.Easter != "2027-03-28" || rep.OrthodoxEaster != "2027-05-02" {
		t.Errorf("year report = %+v", rep)
	}
	if rep.SundayCycle != "B" || rep.NextSundayCycle != "C" || rep.LiturgicalYearStart != "2026-11-29" {
		t.Errorf("year report cycles = %+v", rep)
	}
	if len(rep.Seasons) != 8 || rep.Seasons[2].Season != "lent" || rep.Seasons[2].Start != "2027-02-10" {
		t.Errorf("year report seasons = %+v", rep.Seasons)
	}
	found := false
	for _, c := range rep.Celebrations {
		if c.Key == "pentecost" {
			found = c.Date == "2027-05-16" && c.Color != nil && *c.Color == "red" && c.Weekday == "Sunday"
		}
	}
	if !found {
		t.Error("Pentecost 2027 is missing or wrong")
	}
	// The top-level keys appear in the documented order.
	var keys []string
	dec := json.NewDecoder(strings.NewReader(out))
	dec.Token()
	for dec.More() {
		tok, _ := dec.Token()
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		dec.Decode(&skip)
	}
	wantKeys := "year liturgical_year liturgical_year_start sunday_cycle weekday_cycle next_liturgical_year next_sunday_cycle easter orthodox_easter celebrations seasons"
	if got := strings.Join(keys, " "); got != wantKeys {
		t.Errorf("keys = %s", got)
	}
}

// TestTheBinaryExitsWithTheDocumentedStatus builds the command and runs it, so
// main's stream handling and os.Exit are covered too.
func TestTheBinaryExitsWithTheDocumentedStatus(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	bin := filepath.Join(t.TempDir(), "churchyear")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	for _, c := range []struct {
		args       []string
		code       int
		stdout     string
		stderrLine string
	}{
		{[]string{"2026"}, 0, "Church year 2026", ""},
		{[]string{"--version"}, 0, "churchyear 0.1.0\n", ""},
		{[]string{"--help"}, 0, "Usage: churchyear", ""},
		{[]string{"2026-02-29"}, 1, "", "churchyear: day 29 is not in February 2026, which has 28 days"},
		{[]string{"1582"}, 1, "", "churchyear: year 1582 is outside 1583 to 9999"},
		{[]string{"nonsense"}, 1, "", `churchyear: "nonsense" is not a four-digit year`},
		{[]string{"--bogus"}, 2, "", "churchyear: unknown option --bogus"},
		{nil, 2, "", "churchyear: missing a year or --date"},
	} {
		cmd := exec.Command(bin, c.args...)
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		code := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != c.code {
			t.Errorf("churchyear %q exited %d, want %d", c.args, code, c.code)
		}
		if !strings.HasPrefix(stdout.String(), c.stdout) || (c.stdout == "" && stdout.Len() != 0) {
			t.Errorf("churchyear %q stdout = %q", c.args, stdout.String())
		}
		if first, _, _ := strings.Cut(stderr.String(), "\n"); first != c.stderrLine {
			t.Errorf("churchyear %q stderr = %q", c.args, stderr.String())
		}
		if c.code == 2 && !strings.HasSuffix(stderr.String(), "2 for a usage error.\n") {
			t.Errorf("churchyear %q stderr does not end with the usage text: %q", c.args, stderr.String())
		}
	}
}
