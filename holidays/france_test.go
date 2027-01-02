package holidays_test

import (
	"testing"
	"time"

	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/subdivision"
)

func TestFranceRegionalDays(t *testing.T) {
	alsaceMoselle := map[string]string{
		"2026-04-03": "Vendredi saint", "2026-12-26": "2ème jour de Noël",
		"2027-03-26": "Vendredi saint", "2027-12-26": "2ème jour de Noël",
	}
	abolition := func(day string) map[string]string {
		return map[string]string{"2026-" + day: "Abolition de l'esclavage", "2027-" + day: "Abolition de l'esclavage"}
	}
	want := map[subdivision.Code]map[string]string{
		"FR-57": alsaceMoselle, "FR-67": alsaceMoselle, "FR-68": alsaceMoselle, "FR-6AE": alsaceMoselle,
		"FR-971": abolition("05-27"), "FR-972": abolition("05-22"), "FR-973": abolition("06-10"),
		"FR-974": abolition("12-20"), "FR-976": abolition("04-27"), "FR-BL": abolition("10-09"), "FR-MF": abolition("05-27"),
	}
	national := holidays.ForCountry("FR")
	for code, extras := range want {
		cal := holidays.ForSubdivision(code)
		if cal.HasCoverage(2025) || !cal.HasCoverage(2026) || !cal.HasCoverage(2031) {
			t.Errorf("%s coverage is not 2026–2031", code)
		}
		for _, year := range []int{2026, 2027} {
			for _, h := range national.Holidays(year) {
				if got, ok := cal.HolidayOn(h.Date); !ok || got.Name != h.Name {
					t.Errorf("%s lacks national holiday %s", code, h.Date.Format(time.DateOnly))
				}
			}
			found := 0
			for _, h := range cal.Holidays(year) {
				if h.Type != holidays.Regional {
					continue
				}
				found++
				date := h.Date.Format(time.DateOnly)
				if extras[date] != h.Name || h.Status != holidays.Calculated || !cal.IsHoliday(h.Date) || h.EnglishName() == h.Name {
					t.Errorf("%s unexpected regional holiday %+v", code, h)
				}
			}
			if found != len(extras)/2 {
				t.Errorf("%s %d has %d regional holidays, want %d", code, year, found, len(extras)/2)
			}
		}
	}
}

func TestFranceRegionalDayOnNationalHoliday(t *testing.T) {
	// Ascension 2031 falls on Martinique's abolition day.
	h, ok := holidays.ForSubdivision("FR-972").HolidayOn(time.Date(2031, 5, 22, 0, 0, 0, 0, time.UTC))
	if !ok || h.Name != "Ascension" || h.Type != holidays.National || h.Note != "Abolition de l'esclavage" {
		t.Errorf("FR-972 2031-05-22 = %+v, %t", h, ok)
	}
}
