package holidays_test

import (
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestParaguayDates(t *testing.T) {
	dates := map[int][]string{
		2026: {"01-01", "03-02", "04-02", "04-03", "05-01", "05-14", "05-15", "06-12", "06-22", "06-30", "08-15", "09-28", "12-07", "12-08", "12-25"},
		2027: {"01-01", "03-01", "03-25", "03-26", "05-01", "05-14", "05-15", "06-12", "06-20", "08-15", "09-29", "12-08", "12-25"},
		2028: {"01-01", "03-01", "04-13", "04-14", "05-01", "05-14", "05-15", "06-12", "06-20", "08-15", "09-29", "12-08", "12-25"},
		2029: {"01-01", "03-01", "03-29", "03-30", "05-01", "05-14", "05-15", "06-12", "06-20", "08-15", "09-29", "12-08", "12-25"},
		2030: {"01-01", "03-01", "04-18", "04-19", "05-01", "05-14", "05-15", "06-12", "06-20", "08-15", "09-29", "12-08", "12-25"},
	}
	observed := map[int][]string{
		2026: {"03-02", "06-22", "09-28"},
	}
	// Set by decree for 2026 only; later years are calculated from statute.
	confirmed := []string{"03-02", "06-22", "06-30", "09-28", "12-07"}
	if got := holidays.Coverage(choros.PY); !slices.Equal(got, []int{2026, 2027, 2028, 2029, 2030}) {
		t.Fatalf("PY coverage = %v", got)
	}
	for year, want := range dates {
		var all, moved, decreed []string
		for _, h := range holidays.ByCountry(choros.PY, year) {
			day := h.Date.Format("01-02")
			all = append(all, day)
			if h.Observed {
				moved = append(moved, day)
			}
			if h.Status == holidays.Confirmed {
				decreed = append(decreed, day)
			}
			if h.Type != holidays.National {
				t.Errorf("PY %d-%s type = %q", year, day, h.Type)
			}
			if h.EnglishName() == h.Name {
				t.Errorf("PY %q lacks English translation", h.Name)
			}
		}
		if !slices.Equal(all, want) {
			t.Errorf("PY %d holidays = %v, want %v", year, all, want)
		}
		if !slices.Equal(moved, observed[year]) {
			t.Errorf("PY %d observed holidays = %v, want %v", year, moved, observed[year])
		}
		var wantDecreed []string
		if year == 2026 {
			wantDecreed = confirmed
		}
		if !slices.Equal(decreed, wantDecreed) {
			t.Errorf("PY %d confirmed holidays = %v, want %v", year, decreed, wantDecreed)
		}
	}
}
