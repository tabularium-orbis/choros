package holidays_test

import (
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestDenmarkSwedenJapanBankClosures(t *testing.T) {
	t.Run("DK", func(t *testing.T) {
		cal := holidays.ForCountry(choros.DK)
		// 2026: Ascension is Thu May 14, so Banklukkedag is Fri May 15.
		for _, tc := range []struct {
			date    string
			english string
		}{
			{"2026-05-15", "Day after Ascension Day"},
			{"2026-06-05", "Constitution Day"},
			{"2026-12-24", "Christmas Eve"},
			{"2026-12-31", "New Year's Eve"},
			{"2027-05-07", "Day after Ascension Day"},
		} {
			d, _ := time.Parse(time.DateOnly, tc.date)
			h, ok := cal.HolidayOn(d)
			if !ok || h.Type != holidays.Bank || h.Status != holidays.Calculated || h.EnglishName() != tc.english {
				t.Fatalf("DK %s: got (%+v, %v), want Bank/Calculated/%q", tc.date, h, ok, tc.english)
			}
			if !cal.IsHoliday(d) {
				t.Fatalf("DK %s: expected IsHoliday=true", tc.date)
			}
		}
		// 2028: June 5 is both Whit Monday (National) and Constitution Day (Bank).
		if len(cal.Holidays(2028)) != 13 {
			t.Fatalf("DK 2028 count = %d, want 13 (June 5 coincides with Whit Monday)", len(cal.Holidays(2028)))
		}
		d2028, _ := time.Parse(time.DateOnly, "2028-06-05")
		h2028, ok := cal.HolidayOn(d2028)
		if !ok || h2028.Type != holidays.National || !strings.Contains(h2028.Note, "Grundlovsdag") {
			t.Fatalf("DK 2028-06-05: got %+v, want National with Grundlovsdag note", h2028)
		}
		// Business day after Thu 2026-05-14 (Ascension) skips Fri May 15 (Bank) and weekend -> Mon May 18.
		next, err := cal.NextBusinessDay(time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC))
		if err != nil || next.Format(time.DateOnly) != "2026-05-18" {
			t.Fatalf("DK NextBusinessDay(2026-05-14) = %v, %v; want 2026-05-18", next, err)
		}
	})

	t.Run("SE", func(t *testing.T) {
		cal := holidays.ForCountry(choros.SE)
		for _, tc := range []struct {
			date    string
			english string
		}{
			{"2026-06-19", "Midsummer Eve"},
			{"2026-12-24", "Christmas Eve"},
			{"2026-12-31", "New Year's Eve"},
			{"2027-06-25", "Midsummer Eve"},
		} {
			d, _ := time.Parse(time.DateOnly, tc.date)
			h, ok := cal.HolidayOn(d)
			if !ok || h.Type != holidays.Bank || h.Status != holidays.Calculated || h.EnglishName() != tc.english {
				t.Fatalf("SE %s: got (%+v, %v), want Bank/Calculated/%q", tc.date, h, ok, tc.english)
			}
			if !cal.IsHoliday(d) {
				t.Fatalf("SE %s: expected IsHoliday=true", tc.date)
			}
		}
		// Business day after Thu 2026-06-18 skips Fri Jun 19 (Midsummer Eve) and weekend -> Mon Jun 22.
		next, err := cal.NextBusinessDay(time.Date(2026, 6, 18, 0, 0, 0, 0, time.UTC))
		if err != nil || next.Format(time.DateOnly) != "2026-06-22" {
			t.Fatalf("SE NextBusinessDay(2026-06-18) = %v, %v; want 2026-06-22", next, err)
		}
	})

	t.Run("JP", func(t *testing.T) {
		cal := holidays.ForCountry(choros.JP)
		for _, date := range []string{"2026-01-02", "2026-01-03", "2026-12-31", "2027-01-02", "2027-01-03", "2027-12-31"} {
			d, _ := time.Parse(time.DateOnly, date)
			h, ok := cal.HolidayOn(d)
			if !ok || h.Type != holidays.Bank || h.Status != holidays.Calculated || h.EnglishName() != "Bank Holiday" {
				t.Fatalf("JP %s: got (%+v, %v), want Bank/Calculated/Bank Holiday", date, h, ok)
			}
			if !cal.IsHoliday(d) {
				t.Fatalf("JP %s: expected IsHoliday=true", date)
			}
		}
		// 2023-01-02 is already a National substitute holiday for Sunday 2023-01-01.
		d2023, _ := time.Parse(time.DateOnly, "2023-01-02")
		h2023, ok := cal.HolidayOn(d2023)
		if !ok || h2023.Type != holidays.National || !h2023.Observed {
			t.Fatalf("JP 2023-01-02: got %+v, want National Observed substitute holiday", h2023)
		}
		// Business day after Wed 2026-12-30 skips Thu Dec 31 (Bank), Fri Jan 1 (National), Sat Jan 2, Sun Jan 3 -> Mon Jan 4.
		next, err := cal.NextBusinessDay(time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC))
		if err != nil || next.Format(time.DateOnly) != "2027-01-04" {
			t.Fatalf("JP NextBusinessDay(2026-12-30) = %v, %v; want 2027-01-04", next, err)
		}
	})
}
