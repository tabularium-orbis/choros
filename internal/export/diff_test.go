package main

import (
	"bytes"
	"os"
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

func TestDiffEdgeCasesAndFlags(t *testing.T) {
	before := []calendar{
		{
			Code:    "BR",
			Country: "BR",
			Weekend: []string{"saturday", "sunday"},
			Sources: []holidays.Source{{Country: "BR", URL: "https://example.org/v1"}},
			Years: []calendarYear{
				{
					Year: 2026,
					Holidays: []holiday{
						// 2026-01-03 is Saturday (weekend) -> removing should not count as a business-day impact.
						{Date: "2026-01-03", Name: "Sat Holiday", Type: holidays.National, Status: holidays.Confirmed},
						// 2026-05-01 is Friday (weekday) -> Optional -> Bank counts as 1 impact.
						{Date: "2026-05-01", Name: "May Day", Type: holidays.Optional, Status: holidays.Confirmed},
					},
					MakeupWorkdays: []makeupWorkday{
						{Date: "2026-05-09", Status: holidays.Provisional, Note: "old"},
						{Date: "2026-05-16", Status: holidays.Confirmed},
					},
				},
			},
		},
	}
	after := []calendar{
		{
			Code:    "BR",
			Country: "BR",
			Weekend: []string{"friday", "saturday"},
			Sources: []holidays.Source{{Country: "BR", URL: "https://example.org/v2"}},
			Years: []calendarYear{
				{
					Year: 2026,
					Holidays: []holiday{
						// 2026-05-01 is Friday, which is now a weekend in after -> 0 weekday impact!
						{Date: "2026-05-01", Name: "May Day", Type: holidays.Bank, Status: holidays.Confirmed},
					},
					MakeupWorkdays: []makeupWorkday{
						{Date: "2026-05-09", Status: holidays.Confirmed, Note: "new"},
					},
				},
			},
		},
	}

	diff := diffCalendars(before, after)
	// +1 for Weekend change, +1 for removed make-up workday 2026-05-16.
	if diff.BusinessDayImpacts != 2 {
		t.Fatalf("BusinessDayImpacts = %d, want 2", diff.BusinessDayImpacts)
	}
	text := formatHolidayDiff(diff)
	for _, want := range []string{
		"Weekend: [saturday sunday] -> [friday saturday]",
		"Sources updated",
		"- 2026-01-03 [national, confirmed] Sat Holiday",
		"~ 2026-05-01 (type: optional -> bank)",
		"- make-up workday 2026-05-16 [confirmed]",
		"~ make-up workday 2026-05-09 (status: provisional -> confirmed; note: \"old\" -> \"new\")",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("diff missing %q:\n%s", want, text)
		}
	}

	// -after without -diff must error.
	var buf bytes.Buffer
	if err := runReports(&buf, false, "", "after.json", "", 12); err == nil {
		t.Fatal("expected error when -after is set without -diff")
	}

	// -diff + -after + -report reports on the -after target, not the current build.
	dir := t.TempDir()
	beforeFile := filepath.Join(dir, "before.json")
	afterFile := filepath.Join(dir, "after.json")
	bRaw, err := encode(before)
	if err != nil {
		t.Fatal(err)
	}
	aRaw, err := encode(after)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeFile(beforeFile, bRaw); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(afterFile, aRaw); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := runReports(&buf, true, beforeFile, afterFile, "2026-06-01", 12); err != nil {
		t.Fatalf("runReports(-diff -after -report): %v", err)
	}
	if !strings.Contains(buf.String(), "Calendars: 1 countries, 0 subdivisions") {
		t.Fatalf("expected -report to analyze -after target:\n%s", buf.String())
	}

	// Malformed archive returns an error.
	badArchive := filepath.Join(dir, "bad.tar.gz")
	if err := writeFile(badArchive, []byte("not gzip")); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCalendars(badArchive); err == nil {
		t.Fatal("expected error for malformed archive")
	}
}

func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o644)
}
