package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestCostaRicaEcuadorPanama(t *testing.T) {
	t.Run("CR", func(t *testing.T) {
		cal := holidays.ForCountry(choros.CR)
		if !slices.Equal(cal.Coverage(), []int{2026, 2027, 2028, 2029, 2030}) {
			t.Fatalf("CR coverage = %v", cal.Coverage())
		}
		for _, year := range cal.Coverage() {
			list := cal.Holidays(year)
			if len(list) != 12 {
				t.Fatalf("CR %d count = %d, want 12", year, len(list))
			}
			for _, h := range list {
				if h.EnglishName() == h.Name {
					t.Fatalf("CR %d missing English name for %q", year, h.Name)
				}
			}
		}
		for _, date := range []string{"2026-04-02", "2026-04-03", "2026-04-11", "2026-07-25", "2026-08-31", "2026-12-01"} {
			d, _ := time.Parse(time.DateOnly, date)
			if !cal.IsHoliday(d) {
				t.Fatalf("CR %s: expected IsHoliday=true", date)
			}
		}
		h, ok := cal.HolidayOn(time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC))
		if !ok || h.Note != "Pago no obligatorio" || h.Type != holidays.National {
			t.Fatalf("CR 2026-08-31 = %+v, %v", h, ok)
		}
	})

	t.Run("EC", func(t *testing.T) {
		cal := holidays.ForCountry(choros.EC)
		if !slices.Equal(cal.Coverage(), []int{2026, 2027, 2028, 2029, 2030}) {
			t.Fatalf("EC coverage = %v", cal.Coverage())
		}
		// 2026 has 11 statutory + 1 decreed (2026-04-30) = 12.
		if got := len(cal.Holidays(2026)); got != 12 {
			t.Fatalf("EC 2026 count = %d, want 12", got)
		}
		for _, year := range []int{2027, 2028, 2029, 2030} {
			list := cal.Holidays(year)
			if len(list) != 11 {
				t.Fatalf("EC %d count = %d, want 11", year, len(list))
			}
			for _, h := range list {
				if h.EnglishName() == h.Name {
					t.Fatalf("EC %d missing English name for %q", year, h.Name)
				}
			}
		}
		// 2026 Decreto 354: Thu 2026-04-30 Confirmed.
		hApr30, ok := cal.HolidayOn(time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC))
		if !ok || hApr30.Status != holidays.Confirmed {
			t.Fatalf("EC 2026-04-30 = %+v, %v; want Confirmed", hApr30, ok)
		}
		// 2026-05-24 (Sun) shifts to Mon 2026-05-25.
		hMay25, ok := cal.HolidayOn(time.Date(2026, 5, 25, 0, 0, 0, 0, time.UTC))
		if !ok || !hMay25.Observed {
			t.Fatalf("EC 2026-05-25 = %+v, %v; want Observed", hMay25, ok)
		}
		// 2027 shifts: May 1 (Sat -> Apr 30), Aug 10 (Tue -> Aug 9), Oct 9 (Sat -> Oct 8),
		// Nov 2+3 (Tue+Wed -> Mon Nov 1 + Tue Nov 2), Dec 25 (Sat, immutable).
		for _, date := range []string{"2027-04-30", "2027-08-09", "2027-10-08", "2027-11-01", "2027-11-02", "2027-12-25"} {
			d, _ := time.Parse(time.DateOnly, date)
			if !cal.IsHoliday(d) {
				t.Fatalf("EC %s: expected IsHoliday=true", date)
			}
		}
		// 2028-2030 Nov 2+3 paired shifts:
		// 2028 (Thu+Fri): stay on Nov 2 & Nov 3;
		// 2029 (Fri+Sat): Nov 3 moves to Thu Nov 1;
		// 2030 (Sat+Sun): Nov 2 moves to Fri Nov 1, Nov 3 moves to Mon Nov 4.
		for _, date := range []string{"2028-11-02", "2028-11-03", "2029-11-01", "2029-11-02", "2030-11-01", "2030-11-04"} {
			d, _ := time.Parse(time.DateOnly, date)
			if !cal.IsHoliday(d) {
				t.Fatalf("EC %s: expected IsHoliday=true", date)
			}
		}
	})

	t.Run("PA", func(t *testing.T) {
		cal := holidays.ForCountry(choros.PA)
		if !slices.Equal(cal.Coverage(), []int{2026, 2027, 2028, 2029, 2030}) {
			t.Fatalf("PA coverage = %v", cal.Coverage())
		}
		for _, year := range cal.Coverage() {
			for _, h := range cal.Holidays(year) {
				if h.EnglishName() == h.Name {
					t.Fatalf("PA %d missing English name for %q", year, h.Name)
				}
			}
		}
		// 2026-12-20 is Sunday -> Monday 2026-12-21 observed.
		hDec21, ok := cal.HolidayOn(time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC))
		if !ok || !hDec21.Observed || hDec21.EnglishName() != "National Mourning Day" {
			t.Fatalf("PA 2026-12-21 = %+v, %v", hDec21, ok)
		}
		// 2029-07-01 Presidential Inauguration (Sunday) -> Monday 2029-07-02 observed.
		for _, date := range []string{"2029-07-01", "2029-07-02"} {
			d, _ := time.Parse(time.DateOnly, date)
			if !cal.IsHoliday(d) {
				t.Fatalf("PA %s: expected IsHoliday=true", date)
			}
		}
		hJul2, ok := cal.HolidayOn(time.Date(2029, 7, 2, 0, 0, 0, 0, time.UTC))
		if !ok || !hJul2.Observed || hJul2.EnglishName() != "Presidential Inauguration Day" {
			t.Fatalf("PA 2029-07-02 = %+v, %v", hJul2, ok)
		}
	})
}
