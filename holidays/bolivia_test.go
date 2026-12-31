package holidays_test

import (
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

// August 6, 2028 is a Sunday, so August 7 is a holiday too.
func TestBoliviaDates(t *testing.T) {
	dates := map[int][]string{
		2026: {"01-01", "01-02", "01-23", "02-16", "02-17", "04-03", "05-01", "06-04", "06-05", "06-22", "08-06", "08-07", "11-02", "12-25"},
		2027: {"01-01", "01-22", "02-08", "02-09", "03-26", "05-01", "05-27", "06-21", "08-06", "11-02", "12-25"},
		2028: {"01-01", "01-22", "02-28", "02-29", "04-14", "05-01", "06-15", "06-21", "08-06", "08-07", "11-02", "12-25"},
		2029: {"01-01", "01-22", "02-12", "02-13", "03-30", "05-01", "05-31", "06-21", "08-06", "11-02", "12-25"},
		2030: {"01-01", "01-22", "03-04", "03-05", "04-19", "05-01", "06-20", "06-21", "08-06", "11-02", "12-25"},
	}
	observed := map[int][]string{
		2026: {"01-23", "06-22"},
		2028: {"08-07"},
	}
	// Set by decree for 2026 only; later years are calculated from statute.
	confirmed := []string{"01-02", "01-23", "06-05", "06-22", "08-07"}
	if got := holidays.Coverage(choros.BO); !slices.Equal(got, []int{2026, 2027, 2028, 2029, 2030}) {
		t.Fatalf("BO coverage = %v", got)
	}
	for year, want := range dates {
		var all, moved, decreed []string
		for _, h := range holidays.ByCountry(choros.BO, year) {
			day := h.Date.Format("01-02")
			all = append(all, day)
			if h.Observed {
				moved = append(moved, day)
			}
			if h.Status == holidays.Confirmed {
				decreed = append(decreed, day)
			}
			if h.Type != holidays.National {
				t.Errorf("BO %d-%s type = %q", year, day, h.Type)
			}
			if h.EnglishName() == h.Name && h.Name != "Corpus Christi" {
				t.Errorf("BO %q lacks English translation", h.Name)
			}
		}
		if !slices.Equal(all, want) {
			t.Errorf("BO %d holidays = %v, want %v", year, all, want)
		}
		if !slices.Equal(moved, observed[year]) {
			t.Errorf("BO %d observed holidays = %v, want %v", year, moved, observed[year])
		}
		var wantDecreed []string
		if year == 2026 {
			wantDecreed = confirmed
		}
		if !slices.Equal(decreed, wantDecreed) {
			t.Errorf("BO %d confirmed holidays = %v, want %v", year, decreed, wantDecreed)
		}
	}
}
