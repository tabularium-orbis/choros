package holidays_test

import (
	"errors"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/preferences"
)

func civil(month time.Month, day int) time.Time {
	return time.Date(2026, month, day, 0, 0, 0, 0, time.UTC)
}

func TestHungaryMakeupWorkdays(t *testing.T) {
	got := holidays.MakeupWorkdays(choros.HU, 2026)
	if len(got) != 2 || !got[0].Date.Equal(civil(1, 10)) || !got[1].Date.Equal(civil(8, 8)) {
		t.Fatalf("make-up workdays = %+v", got)
	}
	for _, m := range got {
		if m.Country != choros.HU || m.Subdivision != "" || m.Note == "" || m.Source == "" || m.Status != holidays.Confirmed {
			t.Errorf("incomplete entry %+v", m)
		}
	}
	for _, d := range []time.Time{civil(1, 2), civil(8, 21)} {
		h, ok := holidays.HolidayOn(choros.HU, d)
		if !ok || h.Type != holidays.Government || h.Status != holidays.Confirmed || h.EnglishName() != "Rest Day" {
			t.Errorf("rest day = %+v, %v", h, ok)
		}
	}
	// The December 12 swap was repealed.
	if holidays.IsMakeupWorkday(choros.HU, civil(12, 12)) {
		t.Error("December 12 is a make-up workday")
	}
	if holidays.MakeupWorkdays(choros.HU, 2027) != nil || holidays.MakeupWorkdays(choros.BR, 2026) != nil ||
		holidays.MakeupWorkdays("ZZ", 2026) != nil || holidays.MakeupWorkdays(choros.HU, 1900) != nil ||
		holidays.IsMakeupWorkday(choros.BR, civil(1, 10)) {
		t.Error("unexpected make-up workdays")
	}
}

func TestMakeupWorkdayArithmetic(t *testing.T) {
	budapest := time.FixedZone("CET", 3600)
	saturday := time.Date(2026, 1, 10, 0, 30, 0, 0, budapest)
	if open, err := holidays.IsBusinessDay(choros.HU, saturday); err != nil || !open {
		t.Errorf("January 10 = %v, %v", open, err)
	}
	if preferences.IsBusinessDay(choros.HU, saturday) {
		t.Error("preferences must know only weekends")
	}
	friday := time.Date(2026, 1, 9, 17, 45, 0, 0, budapest)
	next, err := holidays.NextBusinessDay(choros.HU, friday)
	if want := time.Date(2026, 1, 10, 17, 45, 0, 0, budapest); err != nil || !next.Equal(want) {
		t.Errorf("next = %v, %v, want %v", next, err, want)
	}
	// The same sources as the national calendar, including the decree.
	cited := false
	for _, s := range holidays.Sources(choros.HU) {
		cited = cited || s.URL == holidays.MakeupWorkdays(choros.HU, 2026)[0].Source
	}
	if !cited {
		t.Error("decree is not in Sources")
	}
}

// Every calendar with make-up workdays must agree with a day-by-day count
// from its published lists, in both directions.
func TestMakeupWorkdaysMatchDayCount(t *testing.T) {
	c := holidays.ForCountry(choros.HU)
	open := func(d time.Time) bool {
		return (!preferences.IsWeekend(choros.HU, d) || c.IsMakeupWorkday(d)) && !c.IsHoliday(d)
	}
	start := civil(1, 1)
	count := 0
	var days []time.Time
	for d := start; d.Year() == 2026; d = d.AddDate(0, 0, 1) {
		if got, err := c.BusinessDaysBetween(start, d); err != nil || got != count {
			t.Fatalf("between %s = %d, %v, want %d", d.Format(time.DateOnly), got, err, count)
		}
		if got, err := c.BusinessDaysBetween(d, start); err != nil || got != -count {
			t.Fatalf("reversed %s = %d, %v, want %d", d.Format(time.DateOnly), got, err, -count)
		}
		if open(d) {
			count++
			days = append(days, d)
		}
	}
	if count != 252 {
		t.Errorf("working days in 2026 = %d, want 252", count)
	}
	for i, d := range days {
		if got, err := c.AddBusinessDays(days[0], i); err != nil || !got.Equal(d) {
			t.Fatalf("add %d = %v, %v, want %v", i, got, err, d)
		}
		last := days[len(days)-1]
		if got, err := c.AddBusinessDays(last, i-len(days)+1); err != nil || !got.Equal(d) {
			t.Fatalf("subtract to %v = %v, %v", d, got, err)
		}
	}
	if _, err := c.AddBusinessDays(civil(1, 10), -10); !errors.Is(err, holidays.ErrNoCoverage) {
		t.Errorf("uncovered year error = %v", err)
	}
}
