package main

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/tabularium-orbis/choros/holidays"
)

type holidayReport struct {
	AsOf             time.Time
	ExpiryMonths     int
	CountryCount     int
	SubdivisionCount int
	Expiring         []expiringCalendar
	Provisional      []provisionalEntry
}

type expiringCalendar struct {
	Code    string
	MaxYear int
}

type provisionalEntry struct {
	Calendar string
	Date     string
	Name     string
	Kind     string // "holiday" or "makeup_workday"
}

type holidayDiff struct {
	AddedCalendars     []calendarSummary
	RemovedCalendars   []calendarSummary
	CalendarChanges    []calendarDiff
	BusinessDayImpacts int
}

type calendarSummary struct {
	Code     string
	MinYear  int
	MaxYear  int
	Holidays int
}

type calendarDiff struct {
	Code           string
	WeekendBefore  []string
	WeekendAfter   []string
	SourcesChanged bool
	AddedYears     []int
	RemovedYears   []int
	Added          []holiday
	Removed        []holiday
	Changed        []holidayChange
	AddedMakeup    []makeupWorkday
	RemovedMakeup  []makeupWorkday
	ChangedMakeup  []makeupChange
}

type holidayChange struct {
	Date   string
	Fields []string
}

type makeupChange struct {
	Date   string
	Fields []string
}

// loadCalendars reads schema-v2 holiday calendars from either a holidays.json
// file or a choros-data-*.tar.gz release archive.
func loadCalendars(filePath string) ([]calendar, error) {
	if strings.HasSuffix(filePath, ".tar.gz") || strings.HasSuffix(filePath, ".tgz") {
		return loadCalendarsFromArchive(filePath)
	}
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("export: read %s: %w", filePath, err)
	}
	return decodeCalendars(filePath, raw)
}

func loadCalendarsFromArchive(archivePath string) ([]calendar, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return nil, fmt.Errorf("export: open %s: %w", archivePath, err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("export: gzip %s: %w", archivePath, err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	var manifestRaw, holidaysRaw []byte
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("export: tar %s: %w", archivePath, err)
		}
		switch path.Base(hdr.Name) {
		case "manifest.json":
			manifestRaw, err = io.ReadAll(tr)
			if err != nil {
				return nil, fmt.Errorf("export: read manifest.json from %s: %w", archivePath, err)
			}
		case "holidays.json":
			holidaysRaw, err = io.ReadAll(tr)
			if err != nil {
				return nil, fmt.Errorf("export: read holidays.json from %s: %w", archivePath, err)
			}
		}
	}
	if len(manifestRaw) > 0 {
		var m struct {
			SchemaVersion int `json:"schema_version"`
		}
		if err := json.Unmarshal(manifestRaw, &m); err != nil {
			return nil, fmt.Errorf("export: decode manifest.json from %s: %w", archivePath, err)
		}
		if m.SchemaVersion > schemaVersion {
			return nil, fmt.Errorf("export: %s has unsupported schema_version %d (max %d)", archivePath, m.SchemaVersion, schemaVersion)
		}
	}
	if len(holidaysRaw) == 0 {
		return nil, fmt.Errorf("export: %s does not contain holidays.json", archivePath)
	}
	return decodeCalendars(archivePath+":holidays.json", holidaysRaw)
}

func decodeCalendars(source string, raw []byte) ([]calendar, error) {
	var cals []calendar
	if err := json.Unmarshal(raw, &cals); err != nil {
		return nil, fmt.Errorf("export: decode %s: %w", source, err)
	}
	return cals, nil
}

func analyzeHolidays(cals []calendar, asOf time.Time, expiryMonths int) holidayReport {
	asOf = asOf.UTC()
	cutoff := time.Date(asOf.Year(), asOf.Month(), asOf.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, expiryMonths, 0)

	rep := holidayReport{
		AsOf:         asOf,
		ExpiryMonths: expiryMonths,
	}
	for _, cal := range cals {
		if cal.Subdivision == "" {
			rep.CountryCount++
		} else {
			rep.SubdivisionCount++
		}
		maxYear := 0
		for _, y := range cal.Years {
			if y.Year > maxYear {
				maxYear = y.Year
			}
			for _, h := range y.Holidays {
				if h.Status == holidays.Provisional {
					rep.Provisional = append(rep.Provisional, provisionalEntry{
						Calendar: cal.Code,
						Date:     h.Date,
						Name:     h.Name,
						Kind:     "holiday",
					})
				}
			}
			for _, m := range y.MakeupWorkdays {
				if m.Status == holidays.Provisional {
					rep.Provisional = append(rep.Provisional, provisionalEntry{
						Calendar: cal.Code,
						Date:     m.Date,
						Name:     m.Note,
						Kind:     "makeup_workday",
					})
				}
			}
		}
		if maxYear > 0 {
			end := time.Date(maxYear, time.December, 31, 0, 0, 0, 0, time.UTC)
			if !end.After(cutoff) {
				rep.Expiring = append(rep.Expiring, expiringCalendar{
					Code:    cal.Code,
					MaxYear: maxYear,
				})
			}
		}
	}

	slices.SortFunc(rep.Expiring, func(a, b expiringCalendar) int {
		if a.MaxYear != b.MaxYear {
			return a.MaxYear - b.MaxYear
		}
		return strings.Compare(a.Code, b.Code)
	})
	slices.SortFunc(rep.Provisional, func(a, b provisionalEntry) int {
		if c := strings.Compare(a.Calendar, b.Calendar); c != 0 {
			return c
		}
		if c := strings.Compare(a.Date, b.Date); c != 0 {
			return c
		}
		return strings.Compare(a.Kind, b.Kind)
	})
	return rep
}

func formatHolidayReport(rep holidayReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Holiday coverage report (%s)\n\n", rep.AsOf.Format(time.DateOnly))
	fmt.Fprintf(&b, "- Calendars: %d countries, %d subdivisions\n", rep.CountryCount, rep.SubdivisionCount)
	fmt.Fprintf(&b, "- Expiring within %d months: %d calendars\n", rep.ExpiryMonths, len(rep.Expiring))
	fmt.Fprintf(&b, "- Provisional entries: %d\n", len(rep.Provisional))

	if len(rep.Expiring) > 0 {
		b.WriteString("\n### Coverage expiring soon\n\n")
		// Group by max year and collapse subdivision groups under "<CC>-* (N)".
		byYear := map[int][]expiringCalendar{}
		var years []int
		for _, e := range rep.Expiring {
			if _, ok := byYear[e.MaxYear]; !ok {
				years = append(years, e.MaxYear)
			}
			byYear[e.MaxYear] = append(byYear[e.MaxYear], e)
		}
		slices.Sort(years)
		for _, year := range years {
			var countries []string
			subCounts := map[string]int{}
			var subParents []string
			for _, e := range byYear[year] {
				if parent, _, hasSub := strings.Cut(e.Code, "-"); hasSub {
					if _, ok := subCounts[parent]; !ok {
						subParents = append(subParents, parent)
					}
					subCounts[parent]++
				} else {
					countries = append(countries, e.Code)
				}
			}
			slices.Sort(subParents)
			parts := append([]string(nil), countries...)
			for _, parent := range subParents {
				parts = append(parts, fmt.Sprintf("%s-* (%d)", parent, subCounts[parent]))
			}
			fmt.Fprintf(&b, "- Ends %d: %s\n", year, strings.Join(parts, ", "))
		}
	}

	if len(rep.Provisional) > 0 {
		b.WriteString("\n### Provisional dates\n\n")
		for _, p := range rep.Provisional {
			if p.Kind == "makeup_workday" {
				fmt.Fprintf(&b, "- `%s` %s (make-up workday): %s\n", p.Calendar, p.Date, p.Name)
			} else {
				fmt.Fprintf(&b, "- `%s` %s: %s\n", p.Calendar, p.Date, p.Name)
			}
		}
	}
	return b.String()
}

func diffCalendars(before, after []calendar) holidayDiff {
	beforeMap := make(map[string]calendar, len(before))
	for _, c := range before {
		beforeMap[c.Code] = c
	}
	afterMap := make(map[string]calendar, len(after))
	for _, c := range after {
		afterMap[c.Code] = c
	}

	var codes []string
	seen := make(map[string]struct{}, len(before)+len(after))
	for code := range beforeMap {
		seen[code] = struct{}{}
		codes = append(codes, code)
	}
	for code := range afterMap {
		if _, ok := seen[code]; !ok {
			codes = append(codes, code)
		}
	}
	slices.Sort(codes)

	var out holidayDiff
	for _, code := range codes {
		bCal, inBefore := beforeMap[code]
		aCal, inAfter := afterMap[code]
		switch {
		case !inBefore && inAfter:
			out.AddedCalendars = append(out.AddedCalendars, summarizeCalendar(aCal))
		case inBefore && !inAfter:
			out.RemovedCalendars = append(out.RemovedCalendars, summarizeCalendar(bCal))
		default:
			cd, impacts := diffSingleCalendar(bCal, aCal)
			if !cd.isEmpty() {
				out.CalendarChanges = append(out.CalendarChanges, cd)
				out.BusinessDayImpacts += impacts
			}
		}
	}
	return out
}

func summarizeCalendar(cal calendar) calendarSummary {
	s := calendarSummary{Code: cal.Code}
	for i, y := range cal.Years {
		if i == 0 || y.Year < s.MinYear {
			s.MinYear = y.Year
		}
		if i == 0 || y.Year > s.MaxYear {
			s.MaxYear = y.Year
		}
		s.Holidays += len(y.Holidays)
	}
	return s
}

func (c calendarDiff) isEmpty() bool {
	return len(c.WeekendBefore) == 0 &&
		len(c.WeekendAfter) == 0 &&
		!c.SourcesChanged &&
		len(c.AddedYears) == 0 &&
		len(c.RemovedYears) == 0 &&
		len(c.Added) == 0 &&
		len(c.Removed) == 0 &&
		len(c.Changed) == 0 &&
		len(c.AddedMakeup) == 0 &&
		len(c.RemovedMakeup) == 0 &&
		len(c.ChangedMakeup) == 0
}

func weekendSet(days []string) map[time.Weekday]bool {
	set := make(map[time.Weekday]bool, len(days))
	for _, day := range days {
		switch strings.ToLower(day) {
		case "sunday":
			set[time.Sunday] = true
		case "monday":
			set[time.Monday] = true
		case "tuesday":
			set[time.Tuesday] = true
		case "wednesday":
			set[time.Wednesday] = true
		case "thursday":
			set[time.Thursday] = true
		case "friday":
			set[time.Friday] = true
		case "saturday":
			set[time.Saturday] = true
		}
	}
	return set
}

func isWeekdayHoliday(date string, wk map[time.Weekday]bool) bool {
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return true
	}
	return !wk[d.Weekday()]
}

func diffSingleCalendar(before, after calendar) (calendarDiff, int) {
	cd := calendarDiff{Code: after.Code}
	impacts := 0

	if !slices.Equal(before.Weekend, after.Weekend) {
		cd.WeekendBefore = slices.Clone(before.Weekend)
		cd.WeekendAfter = slices.Clone(after.Weekend)
		impacts++
	}
	if !slices.Equal(before.Sources, after.Sources) {
		cd.SourcesChanged = true
	}

	bWeekend := weekendSet(before.Weekend)
	aWeekend := weekendSet(after.Weekend)

	bYears := make(map[int]calendarYear, len(before.Years))
	for _, y := range before.Years {
		bYears[y.Year] = y
	}
	aYears := make(map[int]calendarYear, len(after.Years))
	for _, y := range after.Years {
		aYears[y.Year] = y
	}

	var allYears []int
	seenYear := make(map[int]struct{}, len(before.Years)+len(after.Years))
	for y := range bYears {
		seenYear[y] = struct{}{}
		allYears = append(allYears, y)
	}
	for y := range aYears {
		if _, ok := seenYear[y]; !ok {
			allYears = append(allYears, y)
		}
	}
	slices.Sort(allYears)

	for _, year := range allYears {
		by, inB := bYears[year]
		ay, inA := aYears[year]
		if !inB && inA {
			cd.AddedYears = append(cd.AddedYears, year)
			continue
		}
		if inB && !inA {
			cd.RemovedYears = append(cd.RemovedYears, year)
			continue
		}

		bHol := make(map[string]holiday, len(by.Holidays))
		for _, h := range by.Holidays {
			bHol[h.Date] = h
		}
		aHol := make(map[string]holiday, len(ay.Holidays))
		for _, h := range ay.Holidays {
			aHol[h.Date] = h
		}
		for _, date := range sortedUnionKeys(bHol, aHol) {
			bh, okB := bHol[date]
			ah, okA := aHol[date]
			switch {
			case !okB && okA:
				cd.Added = append(cd.Added, ah)
				if ah.Type != holidays.Optional && isWeekdayHoliday(date, aWeekend) {
					impacts++
				}
			case okB && !okA:
				cd.Removed = append(cd.Removed, bh)
				if bh.Type != holidays.Optional && isWeekdayHoliday(date, bWeekend) {
					impacts++
				}
			default:
				if fields := diffHolidayFields(bh, ah); len(fields) > 0 {
					cd.Changed = append(cd.Changed, holidayChange{Date: date, Fields: fields})
					if (bh.Type != holidays.Optional) != (ah.Type != holidays.Optional) && isWeekdayHoliday(date, aWeekend) {
						impacts++
					}
				}
			}
		}

		bMk := make(map[string]makeupWorkday, len(by.MakeupWorkdays))
		for _, m := range by.MakeupWorkdays {
			bMk[m.Date] = m
		}
		aMk := make(map[string]makeupWorkday, len(ay.MakeupWorkdays))
		for _, m := range ay.MakeupWorkdays {
			aMk[m.Date] = m
		}
		for _, date := range sortedUnionKeys(bMk, aMk) {
			bm, okB := bMk[date]
			am, okA := aMk[date]
			switch {
			case !okB && okA:
				cd.AddedMakeup = append(cd.AddedMakeup, am)
				impacts++
			case okB && !okA:
				cd.RemovedMakeup = append(cd.RemovedMakeup, bm)
				impacts++
			default:
				if fields := diffMakeupFields(bm, am); len(fields) > 0 {
					cd.ChangedMakeup = append(cd.ChangedMakeup, makeupChange{Date: date, Fields: fields})
				}
			}
		}
	}

	return cd, impacts
}

func sortedUnionKeys[V any](a, b map[string]V) []string {
	keys := make([]string, 0, len(a)+len(b))
	for k := range a {
		keys = append(keys, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

func diffHolidayFields(before, after holiday) []string {
	var fields []string
	if before.Type != after.Type {
		fields = append(fields, fmt.Sprintf("type: %s -> %s", before.Type, after.Type))
	}
	if before.Status != after.Status {
		fields = append(fields, fmt.Sprintf("status: %s -> %s", before.Status, after.Status))
	}
	if before.Observed != after.Observed {
		fields = append(fields, fmt.Sprintf("observed: %t -> %t", before.Observed, after.Observed))
	}
	if before.Name != after.Name {
		fields = append(fields, fmt.Sprintf("name: %q -> %q", before.Name, after.Name))
	}
	if before.EnglishName != after.EnglishName {
		fields = append(fields, fmt.Sprintf("english_name: %q -> %q", before.EnglishName, after.EnglishName))
	}
	if before.Note != after.Note {
		fields = append(fields, fmt.Sprintf("note: %q -> %q", before.Note, after.Note))
	}
	if before.Source != after.Source {
		fields = append(fields, fmt.Sprintf("source: %s -> %s", before.Source, after.Source))
	}
	return fields
}

func diffMakeupFields(before, after makeupWorkday) []string {
	var fields []string
	if before.Status != after.Status {
		fields = append(fields, fmt.Sprintf("status: %s -> %s", before.Status, after.Status))
	}
	if before.Note != after.Note {
		fields = append(fields, fmt.Sprintf("note: %q -> %q", before.Note, after.Note))
	}
	if before.Source != after.Source {
		fields = append(fields, fmt.Sprintf("source: %s -> %s", before.Source, after.Source))
	}
	return fields
}

func formatHolidayDiff(d holidayDiff) string {
	var b strings.Builder
	b.WriteString("## Holiday export diff\n\n")
	if len(d.AddedCalendars) == 0 && len(d.RemovedCalendars) == 0 && len(d.CalendarChanges) == 0 {
		b.WriteString("No holiday calendar changes.\n")
		return b.String()
	}

	fmt.Fprintf(&b, "- Calendars added: %d, removed: %d, modified: %d\n",
		len(d.AddedCalendars), len(d.RemovedCalendars), len(d.CalendarChanges))
	fmt.Fprintf(&b, "- Existing-calendar business-day impacts (non-optional holidays & make-up workdays): %d\n",
		d.BusinessDayImpacts)

	if len(d.AddedCalendars) > 0 {
		b.WriteString("\n### Added calendars\n\n")
		for _, c := range d.AddedCalendars {
			fmt.Fprintf(&b, "- `%s`: %d–%d (%d holidays)\n", c.Code, c.MinYear, c.MaxYear, c.Holidays)
		}
	}
	if len(d.RemovedCalendars) > 0 {
		b.WriteString("\n### Removed calendars\n\n")
		for _, c := range d.RemovedCalendars {
			fmt.Fprintf(&b, "- `%s`: %d–%d (%d holidays)\n", c.Code, c.MinYear, c.MaxYear, c.Holidays)
		}
	}
	if len(d.CalendarChanges) > 0 {
		b.WriteString("\n### Modified calendars\n\n")
		for _, c := range d.CalendarChanges {
			fmt.Fprintf(&b, "#### `%s`\n", c.Code)
			if len(c.WeekendBefore) > 0 || len(c.WeekendAfter) > 0 {
				fmt.Fprintf(&b, "- Weekend: %v -> %v\n", c.WeekendBefore, c.WeekendAfter)
			}
			if c.SourcesChanged {
				b.WriteString("- Sources updated\n")
			}
			if len(c.AddedYears) > 0 {
				fmt.Fprintf(&b, "- Added coverage years: %v\n", c.AddedYears)
			}
			if len(c.RemovedYears) > 0 {
				fmt.Fprintf(&b, "- Removed coverage years: %v\n", c.RemovedYears)
			}
			for _, h := range c.Added {
				fmt.Fprintf(&b, "- + %s [%s, %s] %s\n", h.Date, h.Type, h.Status, h.Name)
			}
			for _, h := range c.Removed {
				fmt.Fprintf(&b, "- - %s [%s, %s] %s\n", h.Date, h.Type, h.Status, h.Name)
			}
			for _, ch := range c.Changed {
				fmt.Fprintf(&b, "- ~ %s (%s)\n", ch.Date, strings.Join(ch.Fields, "; "))
			}
			for _, m := range c.AddedMakeup {
				fmt.Fprintf(&b, "- + make-up workday %s [%s]\n", m.Date, m.Status)
			}
			for _, m := range c.RemovedMakeup {
				fmt.Fprintf(&b, "- - make-up workday %s [%s]\n", m.Date, m.Status)
			}
			for _, ch := range c.ChangedMakeup {
				fmt.Fprintf(&b, "- ~ make-up workday %s (%s)\n", ch.Date, strings.Join(ch.Fields, "; "))
			}
		}
	}
	return b.String()
}
