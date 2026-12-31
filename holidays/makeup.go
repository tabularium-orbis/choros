package holidays

import (
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/preferences"
	"github.com/tabularium-orbis/choros/subdivision"
)

// MakeupWorkday is a weekend date that the publisher turned into a working
// day, usually in exchange for a day off next to a holiday. Date is a civil
// date represented by midnight UTC, not a local instant. Note keeps the
// publisher's wording in the source language, such as the day off it makes up for.
type MakeupWorkday struct {
	Date        time.Time        `json:"date"`
	Country     choros.Alpha2    `json:"country"`
	Subdivision subdivision.Code `json:"subdivision,omitempty"`
	Note        string           `json:"note,omitempty"`
	Source      string           `json:"source"`
	Status      Status           `json:"status"`
}

func (m makeupEntry) date() time.Time {
	return time.Date(m.year, m.month, m.day, 0, 0, 0, 0, time.UTC)
}

func (c Calendar) makeupEntries() []makeupEntry {
	entries, _ := makeupWorkdays.Get(c.area)
	return entries
}

// MakeupWorkdays returns the published make-up workdays of year in date order.
// It returns nil outside Coverage and for calendars that have none. A later
// year can lack them only because its schedule is not published yet.
func (c Calendar) MakeupWorkdays(year int) []MakeupWorkday {
	var out []MakeupWorkday
	for _, m := range c.makeupEntries() {
		if m.year != year {
			continue
		}
		s, _ := sources.Get(m.source)
		out = append(out, MakeupWorkday{
			Date:        m.date(),
			Country:     s.Country,
			Subdivision: c.region,
			Note:        m.note,
			Source:      s.URL,
			Status:      Confirmed,
		})
	}
	return out
}

// IsMakeupWorkday reports whether the local date of t is a published make-up
// workday in c. It returns false outside Coverage.
func (c Calendar) IsMakeupWorkday(t time.Time) bool {
	year, month, day := t.Date()
	for _, m := range c.makeupEntries() {
		if m.year == year && m.month == month && m.day == day {
			return true
		}
	}
	return false
}

// nextOpenDay moves t by step, 1 or -1, to the nearest day that is not a
// weekend or is a make-up workday. It does not check holidays.
func (c Calendar) nextOpenDay(t time.Time, step int) time.Time {
	next := preferences.AddBusinessDays(c.country, t, step)
	if len(c.makeupEntries()) == 0 {
		return next
	}
	// Only weekend dates lie between t and next.
	end := civilDate(next)
	for days := step; ; days += step {
		d := t.AddDate(0, 0, days)
		if !civilDate(d).Before(end) && step > 0 || !civilDate(d).After(end) && step < 0 {
			return next
		}
		if c.IsMakeupWorkday(d) {
			return d
		}
	}
}

// MakeupWorkdays returns the published make-up workdays of country's national
// calendar in date order. See [Calendar.MakeupWorkdays].
func MakeupWorkdays(country choros.Alpha2, year int) []MakeupWorkday {
	return ForCountry(country).MakeupWorkdays(year)
}

// IsMakeupWorkday reports whether the local date of t is a published make-up
// workday in country's national calendar. See [Calendar.IsMakeupWorkday].
func IsMakeupWorkday(country choros.Alpha2, t time.Time) bool {
	return ForCountry(country).IsMakeupWorkday(t)
}
