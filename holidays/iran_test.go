package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestIranCalendar(t *testing.T) {
	if got := holidays.Coverage(choros.IR); !slices.Equal(got, []int{2026, 2027}) {
		t.Fatalf("IR coverage = %v", got)
	}
	for _, year := range []int{2026, 2027} {
		all := holidays.ByCountry(choros.IR, year)
		if len(all) == 0 {
			t.Fatalf("IR %d has no holidays", year)
		}
		var calculated int
		for _, h := range all {
			if h.Type != holidays.National {
				t.Errorf("IR %s type=%q", h.Date.Format(time.DateOnly), h.Type)
			}
			if h.EnglishName() == h.Name {
				t.Errorf("IR %q lacks English translation", h.Name)
			}
			if h.Status == holidays.Calculated {
				calculated++
			}
		}
		if year == 2026 && calculated != 0 {
			t.Errorf("IR 2026 has %d calculated holidays, want 0", calculated)
		}
		if year == 2027 && calculated == 0 {
			t.Error("IR 2027 expected provisional lunar holidays marked Calculated")
		}
	}
	// Nowruz + Eid al-Fitr merged on 2026-03-21
	h, ok := holidays.HolidayOn(choros.IR, time.Date(2026, 3, 21, 0, 0, 0, 0, time.UTC))
	if !ok || h.Name != "جشن نوروز" || h.Note != "عید سعید فطر" {
		t.Errorf("IR 2026-03-21 = %+v, %v", h, ok)
	}
}
