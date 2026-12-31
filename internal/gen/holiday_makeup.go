package main

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/preferences"
)

// makeupWorkday is a weekend date that a published decree or schedule turns
// into a working day.
type makeupWorkday struct{ date, note, source string }

// makeupWorkdays lists the published make-up workdays of each calendar by area.
// They are never calculated: a year without a decree has none.
var makeupWorkdays = map[string][]makeupWorkday{
	"HU": {
		{"2026-01-10", hungaryRestDays2026[0].note, "HU-10-25"},
		{"2026-08-08", hungaryRestDays2026[1].note, "HU-10-25"},
	},
}

// emitMakeupWorkdays writes the make-up workdays of areas, sorted by area and date.
// Each one must be a weekend date in a covered year that is not already a day off.
func emitMakeupWorkdays(b *bytes.Buffer, areas map[string][]makeupWorkday, byArea map[string]map[int][]event, allSources map[string]calendarSource) error {
	b.WriteString("\nvar makeupWorkdays = table.Table[string, []makeupEntry]{\n")
	for _, area := range sortedMapKeys(areas) {
		days := slices.Clone(areas[area])
		slices.SortFunc(days, func(a, b makeupWorkday) int { return strings.Compare(a.date, b.date) })
		fmt.Fprintf(b, "{Key:%q, Value:[]makeupEntry{\n", area)
		for i, m := range days {
			d, err := time.Parse(time.DateOnly, m.date)
			if err != nil {
				return fmt.Errorf("make-up workday in %s: %w", area, err)
			}
			entries := byArea[area][d.Year()]
			switch {
			case allSources[m.source].country != area[:2]:
				err = fmt.Errorf("invalid source %q", m.source)
			case i > 0 && days[i-1].date == m.date:
				err = fmt.Errorf("duplicate date")
			case len(entries) == 0:
				err = fmt.Errorf("year is not covered")
			case !preferences.IsWeekend(choros.Alpha2(area[:2]), d):
				err = fmt.Errorf("not a weekend date")
			case slices.ContainsFunc(entries, func(e event) bool { return e.date == m.date && e.kind != "Optional" }):
				err = fmt.Errorf("date is a holiday")
			}
			if err != nil {
				return fmt.Errorf("make-up workday %s in %s: %w", m.date, area, err)
			}
			fmt.Fprintf(b, "{%d,%d,%d,%q,%q},\n", d.Year(), d.Month(), d.Day(), m.note, m.source)
		}
		b.WriteString("}},\n")
	}
	b.WriteString("}\n")
	return nil
}
