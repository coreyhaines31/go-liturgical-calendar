package churchyear

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestYearReportOf1583StartsTheLiturgicalYearIn1582(t *testing.T) {
	// 1582-10-15, the first Gregorian day, was a Friday, so 1582-12-24 (70 days
	// later) was too, and Advent Sunday fell 21 days before Sunday 1582-12-19.
	if got := must(NewYearReport(1583)).LiturgicalYearStart; got != "1582-11-28" {
		t.Errorf("1583 liturgical year starts %s, want 1582-11-28", got)
	}
	if _, err := NewYearReport(1582); err == nil {
		t.Error("NewYearReport(1582) succeeded")
	}
}

func TestDayReportEncodesMissingValuesAsNull(t *testing.T) {
	data, err := json.Marshal(must(NewDayReport(ymd(2026, 4, 4))))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"celebration":"holy_saturday"`, `"week":null`, `"color":null`, `"alt_color":null`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("Holy Saturday report %s lacks %s", data, want)
		}
	}
	data, _ = json.Marshal(must(NewDayReport(ymd(2026, 7, 14))))
	if !strings.Contains(string(data), `"celebration":null`) || !strings.Contains(string(data), `"week":15`) {
		t.Errorf("2026-07-14 report = %s", data)
	}
}
