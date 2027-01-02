package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros/holidays"
)

func TestAnalyzeHolidays(t *testing.T) {
	cals := []calendar{
		{
			Code:    "BR",
			Country: "BR",
			Years: []calendarYear{
				{Year: 2026},
				{Year: 2027},
			},
		},
		{
			Code:        "BR-SP",
			Country:     "BR",
			Subdivision: "BR-SP",
			Years: []calendarYear{
				{Year: 2027},
			},
		},
		{
			Code:    "PH",
			Country: "PH",
			Years: []calendarYear{
				{
					Year: 2027,
					Holidays: []holiday{
						{Date: "2027-03-10", Name: "Eid'l Fitr", Type: holidays.National, Status: holidays.Provisional},
					},
				},
			},
		},
		{
			Code:    "US",
			Country: "US",
			Years: []calendarYear{
				{Year: 2026},
				{Year: 2030},
			},
		},
	}

	asOf := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	rep := analyzeHolidays(cals, asOf, 12)
	if rep.CountryCount != 3 || rep.SubdivisionCount != 1 {
		t.Fatalf("counts = %d countries, %d subdivisions; want 3, 1", rep.CountryCount, rep.SubdivisionCount)
	}
	if len(rep.Expiring) != 3 {
		t.Fatalf("Expiring = %+v, want 3 calendars (BR, BR-SP, PH)", rep.Expiring)
	}
	if len(rep.Provisional) != 1 || rep.Provisional[0].Calendar != "PH" || rep.Provisional[0].Date != "2027-03-10" {
		t.Fatalf("Provisional = %+v, want PH 2027-03-10", rep.Provisional)
	}

	text := formatHolidayReport(rep)
	for _, want := range []string{
		"## Holiday coverage report (2027-01-02)",
		"3 countries, 1 subdivisions",
		"Ends 2027: BR, PH, BR-* (1)",
		"`PH` 2027-03-10: Eid'l Fitr",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("report missing %q:\n%s", want, text)
		}
	}
}

func TestDiffCalendars(t *testing.T) {
	before := []calendar{
		{
			Code:    "GR",
			Country: "GR",
			Years: []calendarYear{
				{
					Year: 2026,
					Holidays: []holiday{
						{Date: "2026-01-01", Name: "Πρωτοχρονιά", Type: holidays.National, Status: holidays.Calculated},
						{Date: "2026-03-25", Name: "Ευαγγελισμός", Type: holidays.National, Status: holidays.Provisional},
					},
				},
			},
		},
		{
			Code:    "OLD",
			Country: "XX",
			Years:   []calendarYear{{Year: 2026}},
		},
	}
	after := []calendar{
		{
			Code:    "GR",
			Country: "GR",
			Years: []calendarYear{
				{
					Year: 2026,
					Holidays: []holiday{
						{Date: "2026-01-01", Name: "Πρωτοχρονιά", Type: holidays.National, Status: holidays.Calculated},
						{Date: "2026-02-23", Name: "Καθαρά Δευτέρα", Type: holidays.Government, Status: holidays.Calculated},
						{Date: "2026-03-25", Name: "Ευαγγελισμός", Type: holidays.National, Status: holidays.Confirmed},
					},
					MakeupWorkdays: []makeupWorkday{
						{Date: "2026-05-09", Status: holidays.Confirmed},
					},
				},
				{Year: 2027},
			},
		},
		{
			Code:    "NEW",
			Country: "YY",
			Years:   []calendarYear{{Year: 2026}, {Year: 2027}},
		},
	}

	diff := diffCalendars(before, after)
	if len(diff.AddedCalendars) != 1 || diff.AddedCalendars[0].Code != "NEW" {
		t.Fatalf("AddedCalendars = %+v", diff.AddedCalendars)
	}
	if len(diff.RemovedCalendars) != 1 || diff.RemovedCalendars[0].Code != "OLD" {
		t.Fatalf("RemovedCalendars = %+v", diff.RemovedCalendars)
	}
	if len(diff.CalendarChanges) != 1 || diff.CalendarChanges[0].Code != "GR" {
		t.Fatalf("CalendarChanges = %+v", diff.CalendarChanges)
	}
	// +1 for added Government holiday, +1 for added make-up workday.
	if diff.BusinessDayImpacts != 2 {
		t.Fatalf("BusinessDayImpacts = %d, want 2", diff.BusinessDayImpacts)
	}

	text := formatHolidayDiff(diff)
	for _, want := range []string{
		"Calendars added: 1, removed: 1, modified: 1",
		"business-day impacts (non-optional holidays & make-up workdays): 2",
		"`NEW`: 2026–2027",
		"`OLD`: 2026–2026",
		"Added coverage years: [2027]",
		"+ 2026-02-23 [government, calculated] Καθαρά Δευτέρα",
		"~ 2026-03-25 (status: provisional -> confirmed)",
		"+ make-up workday 2026-05-09 [confirmed]",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("diff missing %q:\n%s", want, text)
		}
	}
}

func TestLoadCalendarsArchiveAndReportRoundTrip(t *testing.T) {
	dir := t.TempDir()
	archivePath, err := run(filepath.Join("..", ".."), "v1.20270102.0", dir)
	if err != nil {
		t.Fatalf("run export: %v", err)
	}

	var buf bytes.Buffer
	if err := runReports(&buf, true, archivePath, "", "2027-01-02", 12); err != nil {
		t.Fatalf("runReports: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "No holiday calendar changes.") {
		t.Fatalf("expected identical archive diff to report no changes:\n%s", out)
	}
	if !strings.Contains(out, "## Holiday coverage report (2027-01-02)") {
		t.Fatalf("expected coverage report section:\n%s", out)
	}
}
