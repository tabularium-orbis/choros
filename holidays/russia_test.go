package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestRussiaCalendar(t *testing.T) {
	if got := holidays.Coverage(choros.RU); !slices.Equal(got, []int{2026, 2027}) {
		t.Fatalf("RU coverage = %v", got)
	}
	wantObserved := map[int][]string{
		2026: {"2026-01-09", "2026-03-09", "2026-05-11", "2026-12-31"},
		2027: {"2027-02-22", "2027-05-03", "2027-05-10", "2027-06-14", "2027-11-05", "2027-12-31"},
	}
	for _, year := range []int{2026, 2027} {
		all := holidays.ByCountry(choros.RU, year)
		var observed []string
		for _, h := range all {
			if h.Type != holidays.National || h.Status != holidays.Confirmed {
				t.Errorf("RU %s type=%q status=%q", h.Date.Format(time.DateOnly), h.Type, h.Status)
			}
			if h.EnglishName() == h.Name {
				t.Errorf("RU %q lacks English translation", h.Name)
			}
			if h.Observed {
				observed = append(observed, h.Date.Format(time.DateOnly))
			}
		}
		if !slices.Equal(observed, wantObserved[year]) {
			t.Errorf("RU %d observed = %v, want %v", year, observed, wantObserved[year])
		}
	}
	if got := holidays.MakeupWorkdays(choros.RU, 2026); len(got) != 0 {
		t.Errorf("RU 2026 make-up workdays = %+v, want none", got)
	}
	got2027 := holidays.MakeupWorkdays(choros.RU, 2027)
	if len(got2027) != 1 || got2027[0].Date.Format(time.DateOnly) != "2027-02-20" {
		t.Fatalf("RU 2027 make-up workdays = %+v, want [2027-02-20]", got2027)
	}
	if open, err := holidays.IsBusinessDay(choros.RU, got2027[0].Date); err != nil || !open {
		t.Errorf("RU 2027-02-20 IsBusinessDay = %v, %v", open, err)
	}
}
