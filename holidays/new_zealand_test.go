package holidays_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/subdivision"
)

// The 2026 and 2027 dates are the ones Employment New Zealand publishes.
func TestNewZealandAnniversaryDays(t *testing.T) {
	const (
		auckland   = "2026-01-26 2027-02-01 2028-01-31 2029-01-29"
		wellington = "2026-01-19 2027-01-25 2028-01-24 2029-01-22"
		nelson     = "2026-02-02 2027-02-01 2028-01-31 2029-01-29"
	)
	want := map[subdivision.Code]string{
		"NZ-AUK": auckland, "NZ-NTL": auckland, "NZ-WKO": auckland, "NZ-BOP": auckland, "NZ-GIS": auckland,
		"NZ-WGN": wellington, "NZ-MWT": wellington,
		"NZ-NSN": nelson, "NZ-TAS": nelson,
		"NZ-TKI": "2026-03-09 2027-03-08 2028-03-13 2029-03-12",
		"NZ-HKB": "2026-10-23 2027-10-22 2028-10-20 2029-10-19",
		"NZ-MBH": "2026-11-02 2027-11-01 2028-10-30 2029-10-29",
		"NZ-CAN": "2026-11-13 2027-11-12 2028-11-17 2029-11-16",
		"NZ-WTC": "2026-11-30 2027-11-29 2028-12-04 2029-12-03",
		"NZ-OTA": "2026-03-23 2027-03-22 2028-03-20 2029-03-26",
		"NZ-STL": "2026-04-07 2027-03-30 2028-04-18 2029-04-03",
		"NZ-CIT": "2026-11-30 2027-11-29 2028-11-27 2029-12-03",
	}
	national := holidays.ForCountry("NZ")
	for code, dates := range want {
		cal := holidays.ForSubdivision(code)
		var got []string
		for year := 2026; year <= 2029; year++ {
			for _, h := range national.Holidays(year) {
				if _, ok := cal.HolidayOn(h.Date); !ok {
					t.Errorf("%s lacks national holiday %s", code, h.Date.Format(time.DateOnly))
				}
			}
			for _, h := range cal.Holidays(year) {
				if h.Type == holidays.Regional {
					got = append(got, h.Date.Format(time.DateOnly))
					if h.Status != holidays.Calculated || !cal.IsHoliday(h.Date) {
						t.Errorf("%s unexpected anniversary %+v", code, h)
					}
				}
			}
		}
		if !slices.Equal(got, strings.Fields(dates)) {
			t.Errorf("%s anniversaries = %v, want %s", code, got, dates)
		}
	}
}

func TestNewZealandPartRegionDays(t *testing.T) {
	for code, dates := range map[subdivision.Code]string{
		"NZ-CAN": "2026-09-28 2027-09-27 2028-09-25 2029-09-24",
		"NZ-WTC": "2026-02-02 2027-02-01 2028-01-31 2029-01-29",
	} {
		cal := holidays.ForSubdivision(code)
		for date := range strings.FieldsSeq(dates) {
			d, _ := time.Parse(time.DateOnly, date)
			h, ok := cal.HolidayOn(d)
			if !ok || h.Type != holidays.Optional || h.Note == "" || cal.IsHoliday(d) {
				t.Errorf("%s %s = %+v, %t; want an optional day with a note", code, date, h, ok)
			}
		}
	}
}
