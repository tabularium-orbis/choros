package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestSaudiArabiaCalendar(t *testing.T) {
	if got := holidays.Coverage(choros.SA); !slices.Equal(got, []int{2026, 2027}) {
		t.Fatalf("SA coverage = %v", got)
	}
	want := map[int][]string{
		2026: {
			"02-22 Founding Day confirmed",
			"03-19 Eid al-Fitr Holiday confirmed", "03-20 Eid al-Fitr Holiday confirmed",
			"03-21 Eid al-Fitr Holiday confirmed", "03-22 Eid al-Fitr Holiday confirmed",
			"05-26 Eid al-Adha Holiday confirmed", "05-27 Eid al-Adha Holiday confirmed",
			"05-28 Eid al-Adha Holiday confirmed", "05-29 Eid al-Adha Holiday confirmed",
			"09-23 National Day confirmed",
		},
		2027: {
			"02-22 Founding Day confirmed",
			"03-09 Eid al-Fitr Holiday confirmed", "03-10 Eid al-Fitr Holiday confirmed",
			"03-11 Eid al-Fitr Holiday confirmed", "03-12 Eid al-Fitr Holiday confirmed",
			"05-15 Eid al-Adha Holiday calculated", "05-16 Eid al-Adha Holiday calculated",
			"05-17 Eid al-Adha Holiday calculated", "05-18 Eid al-Adha Holiday calculated",
			"09-23 National Day confirmed",
		},
	}
	for year, days := range want {
		var got []string
		for _, h := range holidays.ByCountry(choros.SA, year) {
			got = append(got, h.Date.Format("01-02")+" "+h.EnglishName()+" "+string(h.Status))
			if h.Type != holidays.National || h.Observed {
				t.Errorf("SA %s type=%q observed=%v", h.Date.Format(time.DateOnly), h.Type, h.Observed)
			}
			wd := h.Date.Weekday()
			wantNote := h.Status == holidays.Calculated || wd == time.Friday || wd == time.Saturday
			if (h.Note != "") != wantNote {
				t.Errorf("SA %s note = %q", h.Date.Format(time.DateOnly), h.Note)
			}
		}
		if !slices.Equal(got, days) {
			t.Errorf("SA %d = %v, want %v", year, got, days)
		}
	}
}
