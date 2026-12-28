package holidays_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestIndiaDates(t *testing.T) {
	want := map[int][]string{
		2026: {"01-26", "03-04", "03-21", "03-26", "03-31", "04-03", "05-01", "05-28", "06-26", "08-15", "08-26", "09-04", "10-02", "10-20", "11-08", "11-24", "12-25"},
		2027: {"01-26", "03-10", "03-23", "03-26", "04-15", "04-19", "05-17", "05-20", "06-16", "08-15", "08-25", "10-02", "10-09", "10-29", "11-14", "12-25"},
	}
	if got := holidays.Coverage(choros.IN); !slices.Equal(got, []int{2026, 2027}) {
		t.Fatalf("IN coverage = %v", got)
	}
	for year, dates := range want {
		if got := sortedDates(choros.IN, year); !slices.Equal(got, dates) {
			t.Errorf("IN %d dates = %v, want %v", year, got, dates)
		}
	}
	for _, year := range []int{2028, 2029, 2030} {
		if got := holidays.ByCountry(choros.IN, year); got != nil {
			t.Errorf("IN %d holidays = %v, want nil", year, got)
		}
	}
}

func TestIndiaTypes(t *testing.T) {
	wantCounts := map[int]map[holidays.Type]int{
		2026: {holidays.National: 3, holidays.Government: 14},
		// Milad-un-Nabi coincides with Independence Day and is preserved in Note.
		2027: {holidays.National: 3, holidays.Government: 13},
	}
	for year, want := range wantCounts {
		counts := map[holidays.Type]int{}
		for _, h := range holidays.ByCountry(choros.IN, year) {
			counts[h.Type]++
			if h.Status != holidays.Confirmed {
				t.Errorf("IN %d %s status = %q", year, h.Name, h.Status)
			}
		}
		for kind, count := range want {
			if counts[kind] != count {
				t.Errorf("IN %d %s count = %d, want %d", year, kind, counts[kind], count)
			}
		}
	}
	for _, date := range []string{"2026-02-15", "2027-02-11"} {
		d, _ := time.Parse(time.DateOnly, date)
		if _, ok := holidays.HolidayOn(choros.IN, d); ok {
			t.Errorf("IN includes restricted holiday on %s", date)
		}
	}
}

func TestIndiaNotes(t *testing.T) {
	byDate := map[string]holidays.Holiday{}
	for _, year := range []int{2026, 2027} {
		for _, h := range holidays.ByCountry(choros.IN, year) {
			date := h.Date.Format(time.DateOnly)
			byDate[date] = h
		}
	}
	for _, date := range []string{"2026-03-04", "2026-03-26", "2026-09-04", "2027-03-23", "2027-04-15", "2027-08-25"} {
		if !strings.Contains(byDate[date].Note, "12-day optional pool") || !strings.Contains(byDate[date].Note, "vary by state") {
			t.Errorf("IN %s selection note = %q", date, byDate[date].Note)
		}
	}
	for _, date := range []string{"2026-03-21", "2026-05-28", "2026-06-26", "2026-08-26", "2027-03-10", "2027-05-17", "2027-06-16", "2027-08-15"} {
		if !strings.Contains(byDate[date].Note, "moon sighting") {
			t.Errorf("IN %s lunar note = %q", date, byDate[date].Note)
		}
	}
	if !strings.Contains(byDate["2026-05-28"].Note, "May 27") {
		t.Errorf("IN 2026 Id-ul-Zuha revision note = %q", byDate["2026-05-28"].Note)
	}
	if !strings.Contains(byDate["2027-08-15"].Note, "Milad-un-Nabi") {
		t.Errorf("IN 2027 coinciding holiday note = %q", byDate["2027-08-15"].Note)
	}
}

func TestIndiaEnglishNames(t *testing.T) {
	for _, year := range holidays.Coverage(choros.IN) {
		for _, h := range holidays.ByCountry(choros.IN, year) {
			if h.EnglishName() == "" {
				t.Errorf("IN %s %q has empty EnglishName", h.Date.Format(time.DateOnly), h.Name)
			}
		}
	}
}
