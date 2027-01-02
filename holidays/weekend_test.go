package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/subdivision"
)

// The US, GB and NZ calendars list both the weekend date of a holiday and its
// substitute day.
func TestWeekendHolidayDates(t *testing.T) {
	common := []string{"2021-12-25", "2021-12-26", "2022-01-01", "2022-12-25", "2023-01-01", "2026-12-26", "2027-12-25", "2027-12-26", "2028-01-01"}
	with := func(extra ...string) []string {
		dates := slices.Concat(common, extra)
		slices.Sort(dates)
		return dates
	}
	for _, tt := range []struct {
		name string
		cal  holidays.Calendar
		want []string
	}{
		{"US", holidays.ForCountry("US"), []string{"2026-07-04", "2027-06-19", "2027-07-04", "2027-12-25", "2028-01-01", "2028-11-11", "2029-11-11"}},
		{"NZ", holidays.ForCountry("NZ"), []string{"2026-04-25", "2026-12-26", "2027-01-02", "2027-02-06", "2027-04-25", "2027-12-25", "2027-12-26", "2028-01-01", "2028-01-02", "2028-02-06"}},
		{"GB", holidays.ForCountry("GB"), common},
		{"GB-ENG", holidays.ForSubdivision("GB-ENG"), common},
		{"GB-WLS", holidays.ForSubdivision("GB-WLS"), common},
		{"GB-SCT", holidays.ForSubdivision("GB-SCT"), with("2021-01-02", "2022-01-02", "2024-11-30", "2025-11-30", "2027-01-02", "2028-01-02")},
		{"GB-NIR", holidays.ForSubdivision("GB-NIR"), with("2024-03-17", "2025-07-12", "2026-07-12", "2029-03-17")},
	} {
		var got []string
		for _, year := range tt.cal.Coverage() {
			for _, h := range tt.cal.Holidays(year) {
				if wd := h.Date.Weekday(); wd != time.Saturday && wd != time.Sunday {
					continue
				}
				got = append(got, h.Date.Format(time.DateOnly))
				if h.Observed || h.Status != holidays.Calculated || !tt.cal.IsHoliday(h.Date) {
					t.Errorf("%s: unexpected entry %+v", tt.name, h)
				}
			}
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s weekend dates:\n got %v\nwant %v", tt.name, got, tt.want)
		}
	}
}

func TestSubstituteDaysRemain(t *testing.T) {
	for code, dates := range map[subdivision.Code][]string{
		"GB-ENG": {"2026-12-28", "2027-12-27", "2027-12-28", "2028-01-03"},
		"GB-SCT": {"2023-01-02", "2023-01-03", "2028-01-04"},
	} {
		for _, date := range dates {
			d, err := time.Parse(time.DateOnly, date)
			if err != nil {
				t.Fatal(err)
			}
			if h, ok := holidays.ForSubdivision(code).HolidayOn(d); !ok || !h.Observed || h.Status != holidays.Confirmed {
				t.Errorf("%s %s: %+v, %v", code, date, h, ok)
			}
		}
	}
}
