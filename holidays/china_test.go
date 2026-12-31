package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestChinaCalendar(t *testing.T) {
	if got := holidays.Coverage(choros.CN); !slices.Equal(got, []int{2026, 2027}) {
		t.Fatalf("CN coverage = %v", got)
	}
	wantMakeup := map[int][]string{
		2026: {"2026-01-04", "2026-02-14", "2026-02-28", "2026-05-09", "2026-09-20", "2026-10-10"},
		2027: {"2027-01-31", "2027-02-14", "2027-05-08", "2027-09-26", "2027-10-09"},
	}
	wantHolidayCount := map[int]int{
		2026: 33, // 3 + 9 + 3 + 5 + 3 + 3 + 7
		2027: 29, // 3 + 9 + 3 + 5 + 1 + 1 + 7
	}
	for _, year := range []int{2026, 2027} {
		all := holidays.ByCountry(choros.CN, year)
		if len(all) != wantHolidayCount[year] {
			t.Errorf("CN %d holidays = %d, want %d", year, len(all), wantHolidayCount[year])
		}
		for _, h := range all {
			if h.Type != holidays.National || h.Status != holidays.Confirmed {
				t.Errorf("CN %s type=%q status=%q", h.Date.Format(time.DateOnly), h.Type, h.Status)
			}
			if h.EnglishName() == h.Name {
				t.Errorf("CN %q lacks English translation", h.Name)
			}
		}
		var gotMakeup []string
		for _, m := range holidays.MakeupWorkdays(choros.CN, year) {
			gotMakeup = append(gotMakeup, m.Date.Format(time.DateOnly))
			if open, err := holidays.IsBusinessDay(choros.CN, m.Date); err != nil || !open {
				t.Errorf("CN make-up workday %s IsBusinessDay = %v, %v", m.Date.Format(time.DateOnly), open, err)
			}
		}
		if !slices.Equal(gotMakeup, wantMakeup[year]) {
			t.Errorf("CN %d make-up workdays = %v, want %v", year, gotMakeup, wantMakeup[year])
		}
	}
}
