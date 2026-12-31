package holidays_test

import (
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

// The dates are those of the gazetted lists on gov.hk.
func TestHongKongDates(t *testing.T) {
	want := map[int][]string{
		2026: {"01-01", "02-17", "02-18", "02-19", "04-03", "04-04", "04-06", "04-07", "05-01", "05-25", "06-19", "07-01", "09-26", "10-01", "10-19", "12-25", "12-26"},
		2027: {"01-01", "02-06", "02-08", "02-09", "03-26", "03-27", "03-29", "04-05", "05-01", "05-13", "06-09", "07-01", "09-16", "10-01", "10-08", "12-25", "12-27"},
	}
	substitutes := map[int][]string{
		2026: {"04-06", "04-07", "05-25", "10-19"},
		2027: {"02-09"},
	}
	for year, dates := range want {
		if got := sortedDates(choros.HK, year); !slices.Equal(got, dates) {
			t.Errorf("HK %d dates = %v, want %v", year, got, dates)
		}
		var observed []string
		for _, h := range holidays.ByCountry(choros.HK, year) {
			if h.Type != holidays.National {
				t.Errorf("HK %v type = %q", h, h.Type)
			}
			if h.Observed {
				observed = append(observed, h.Date.Format("01-02"))
			}
		}
		if !slices.Equal(observed, substitutes[year]) {
			t.Errorf("HK %d substitutes = %v, want %v", year, observed, substitutes[year])
		}
	}
}
