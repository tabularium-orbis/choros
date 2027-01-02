package holidays_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestGreeceAndMexicoSectorClosures(t *testing.T) {
	tests := []struct {
		country choros.Alpha2
		year    int
		kind    holidays.Type
		status  holidays.Status
		want    []string
	}{
		{choros.GR, 2026, holidays.Government, holidays.Calculated, []string{"2026-02-23", "2026-04-10", "2026-04-11", "2026-06-01"}},
		// Holy Saturday 2027 falls on May 1, which stays National.
		{choros.GR, 2027, holidays.Government, holidays.Calculated, []string{"2027-03-15", "2027-04-30", "2027-06-21"}},
		{choros.MX, 2026, holidays.Bank, holidays.Confirmed, []string{"2026-04-02", "2026-04-03", "2026-11-02", "2026-12-12"}},
		{choros.MX, 2027, holidays.Bank, holidays.Confirmed, []string{"2027-03-25", "2027-03-26", "2027-11-02", "2027-12-12"}},
		{choros.MX, 2028, holidays.Bank, holidays.Calculated, []string{"2028-04-13", "2028-04-14", "2028-11-02", "2028-12-12"}},
	}
	for _, tt := range tests {
		var got []string
		for _, h := range holidays.ForCountry(tt.country).Holidays(tt.year) {
			if h.Type == holidays.National {
				continue
			}
			if h.Type != tt.kind || h.Status != tt.status || h.Note == "" || h.EnglishName() == h.Name {
				t.Errorf("%s %d: unexpected entry %+v", tt.country, tt.year, h)
			}
			got = append(got, h.Date.Format(time.DateOnly))
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s %d: got %v, want %v", tt.country, tt.year, got, tt.want)
		}
	}

	mayDay, ok := holidays.ForCountry(choros.GR).HolidayOn(time.Date(2027, 5, 1, 0, 0, 0, 0, time.UTC))
	if !ok || mayDay.Type != holidays.National || !strings.Contains(mayDay.Note, "Μεγάλο Σάββατο") {
		t.Errorf("GR 2027-05-01: %+v, %v", mayDay, ok)
	}
}
