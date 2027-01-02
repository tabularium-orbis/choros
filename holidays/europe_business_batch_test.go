package holidays_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestSerbiaMonacoLiechtenstein(t *testing.T) {
	t.Run("RS", func(t *testing.T) {
		cal := holidays.ForCountry(choros.RS)
		if !slices.Equal(cal.Coverage(), []int{2026, 2027, 2028, 2029, 2030}) {
			t.Fatalf("RS coverage = %v", cal.Coverage())
		}
		for _, year := range cal.Coverage() {
			for _, h := range cal.Holidays(year) {
				if h.EnglishName() == h.Name {
					t.Fatalf("RS %d missing English name for %q", year, h.Name)
				}
			}
		}
		// 2026: Feb 15 is Sunday, Feb 16 is Monday (Statehood Day) -> Tue Feb 17 observed.
		hFeb17, ok := cal.HolidayOn(time.Date(2026, 2, 17, 0, 0, 0, 0, time.UTC))
		if !ok || !hFeb17.Observed || hFeb17.EnglishName() != "Statehood Day" {
			t.Fatalf("RS 2026-02-17 = %+v, %v", hFeb17, ok)
		}
		// 2027: May 2 is Sunday (Praznik rada + Vaskrs), May 3 is Easter Monday -> Tue May 4 observed.
		hMay2, ok := cal.HolidayOn(time.Date(2027, 5, 2, 0, 0, 0, 0, time.UTC))
		if !ok || !strings.Contains(hMay2.Note, "Vaskrs") {
			t.Fatalf("RS 2027-05-02 = %+v, %v; want merged note with Vaskrs", hMay2, ok)
		}
		hMay4, ok := cal.HolidayOn(time.Date(2027, 5, 4, 0, 0, 0, 0, time.UTC))
		if !ok || !hMay4.Observed || hMay4.EnglishName() != "Labour Day" {
			t.Fatalf("RS 2027-05-04 = %+v, %v", hMay4, ok)
		}
	})

	t.Run("MC", func(t *testing.T) {
		cal := holidays.ForCountry(choros.MC)
		if !slices.Equal(cal.Coverage(), []int{2026, 2027, 2028, 2029, 2030}) {
			t.Fatalf("MC coverage = %v", cal.Coverage())
		}
		for _, year := range cal.Coverage() {
			for _, h := range cal.Holidays(year) {
				if h.EnglishName() == h.Name {
					t.Fatalf("MC %d missing English name for %q", year, h.Name)
				}
			}
		}
		// Art. 2 Sunday -> Monday transfers: 2026-11-01->02, 2027-08-15->16, 2028-11-19->20.
		for _, date := range []string{"2026-11-02", "2027-08-16", "2028-11-20"} {
			d, _ := time.Parse(time.DateOnly, date)
			h, ok := cal.HolidayOn(d)
			if !ok || !h.Observed {
				t.Fatalf("MC %s = %+v, %v; want Observed", date, h, ok)
			}
		}
		// Sainte Dévote (Jan 27) and Immaculate Conception (Dec 8) do not transfer.
		if !cal.IsHoliday(time.Date(2026, 1, 27, 0, 0, 0, 0, time.UTC)) {
			t.Fatal("MC missing Sainte Dévote 2026-01-27")
		}
	})

	t.Run("LI", func(t *testing.T) {
		cal := holidays.ForCountry(choros.LI)
		if !slices.Equal(cal.Coverage(), []int{2026, 2027, 2028, 2029, 2030}) {
			t.Fatalf("LI coverage = %v", cal.Coverage())
		}
		for _, year := range cal.Coverage() {
			list := cal.Holidays(year)
			if len(list) != 20 {
				t.Fatalf("LI %d count = %d, want 20 (15 National + 5 Government)", year, len(list))
			}
			for _, h := range list {
				if h.EnglishName() == h.Name {
					t.Fatalf("LI %d missing English name for %q", year, h.Name)
				}
			}
		}
		// Government closure days count in IsHoliday and skip business days.
		for _, date := range []string{"2026-01-02", "2026-02-17", "2026-04-03", "2026-12-24", "2026-12-31"} {
			d, _ := time.Parse(time.DateOnly, date)
			h, ok := cal.HolidayOn(d)
			if !ok || h.Type != holidays.Government {
				t.Fatalf("LI %s = %+v, %v; want Government", date, h, ok)
			}
			if !cal.IsHoliday(d) {
				t.Fatalf("LI %s: expected IsHoliday=true", date)
			}
		}
	})
}
