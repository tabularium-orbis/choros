package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestUruguayDates(t *testing.T) {
	paid := []string{"01-01", "05-01", "07-18", "08-25", "12-25"}
	optional := map[int][]string{
		2026: {"01-06", "02-16", "02-17", "03-30", "03-31", "04-01", "04-02", "04-03", "04-04", "04-05", "04-19", "05-18", "06-19", "10-12", "11-02"},
		2027: {"01-06", "02-08", "02-09", "03-22", "03-23", "03-24", "03-25", "03-26", "03-27", "03-28", "04-19", "05-17", "06-19", "10-11", "11-02"},
		2028: {"01-06", "02-28", "02-29", "04-10", "04-11", "04-12", "04-13", "04-14", "04-15", "04-16", "04-17", "05-22", "06-19", "10-16", "11-02"},
		2029: {"01-06", "02-12", "02-13", "03-26", "03-27", "03-28", "03-29", "03-30", "03-31", "04-01", "04-23", "05-21", "06-19", "10-15", "11-02"},
		2030: {"01-06", "03-04", "03-05", "04-15", "04-16", "04-17", "04-18", "04-19", "04-20", "04-21", "04-22", "05-18", "06-19", "10-12", "11-02"},
	}
	if got := holidays.Coverage(choros.UY); !slices.Equal(got, []int{2026, 2027, 2028, 2029, 2030}) {
		t.Fatalf("UY coverage = %v", got)
	}
	for year, wantOptional := range optional {
		wantPaid := paid
		if year == 2030 {
			wantPaid = []string{"01-01", "03-01", "05-01", "07-18", "08-25", "12-25"}
		}
		got := map[holidays.Type][]string{}
		for _, h := range holidays.ByCountry(choros.UY, year) {
			got[h.Type] = append(got[h.Type], h.Date.Format("01-02"))
			if h.Status != holidays.Calculated {
				t.Errorf("UY %s status = %q", h.Date.Format(time.DateOnly), h.Status)
			}
			if h.EnglishName() == h.Name {
				t.Errorf("UY %q lacks English translation", h.Name)
			}
		}
		if !slices.Equal(got[holidays.National], wantPaid) {
			t.Errorf("UY %d paid holidays = %v, want %v", year, got[holidays.National], wantPaid)
		}
		if !slices.Equal(got[holidays.Optional], wantOptional) {
			t.Errorf("UY %d optional holidays = %v, want %v", year, got[holidays.Optional], wantOptional)
		}
	}
}

// Only three holidays move, and only from Tuesday through Friday.
func TestUruguayTransfers(t *testing.T) {
	want := map[int][]string{
		2026: nil,
		2027: {"05-17", "10-11"},
		2028: {"04-17", "05-22", "10-16"},
		2029: {"04-23", "05-21", "10-15"},
		2030: {"04-22"},
	}
	for year, dates := range want {
		var got []string
		for _, h := range holidays.ByCountry(choros.UY, year) {
			if h.Observed {
				got = append(got, h.Date.Format("01-02"))
			}
		}
		if !slices.Equal(got, dates) {
			t.Errorf("UY %d transferred holidays = %v, want %v", year, got, dates)
		}
	}
}
