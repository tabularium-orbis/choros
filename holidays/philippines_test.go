package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

type reviewedHolidayExpectation struct {
	date, english string
	status        holidays.Status
	kind          holidays.Type
	observed      bool
	note, source  string
}

func assertReviewedCalendar(t *testing.T, country choros.Alpha2, want map[int][]reviewedHolidayExpectation) {
	t.Helper()
	sourceURLs := map[string]string{
		"PH-1006":        "https://pco.gov.ph/wp-content/uploads/2025/09/20250903-PROC-1006-FRM.pdf.pdf",
		"PH-1189":        "https://pco.gov.ph/wp-content/uploads/2026/03/20260312-PROC-1189-FRM_.pdf",
		"PH-1264":        "https://pco.gov.ph/wp-content/uploads/2026/05/20260521-PROC-1264-FRM.pdf",
		"PH-1427":        "https://omcrs.nia.gov.ph/?q=system%2Ffiles%2Fmc%2F2026_110.pdf",
		"TH-BOT-2026":    "https://www.bot.or.th/content/dam/bot/fipcs/documents/FPG/2568/ThaiPDF/25680162.pdf",
		"TH-BOT-2027":    "https://www.bot.or.th/content/dam/bot/fipcs/documents/FPG/2569/ThaiPDF/25690175.pdf",
		"TH-BOT-CREM":    "https://www.bot.or.th/content/dam/bot/fipcs/documents/FPG/2569/ThaiPDF/25690238.pdf",
		"TH-MFA-2026":    "https://image.mfa.go.th/mfa/0/mkKfL2iULZ/March_2026/March_2026.pdf",
		"TH-PLOUGH-2026": "https://www.thaigov.go.th/th/news/163361",
		"TH-TAT-2027":    "https://www.thailandtravel.or.jp/common/pdf/thailand-schedule2027.pdf",
	}
	wantYears := []int{2026, 2027}
	if got := holidays.Coverage(country); !slices.Equal(got, wantYears) {
		t.Fatalf("%s coverage = %v, want %v", country, got, wantYears)
	}
	for _, year := range wantYears {
		got := holidays.ByCountry(country, year)
		wantRows := want[year]
		if len(got) != len(wantRows) {
			t.Fatalf("%s %d has %d holidays, want %d", country, year, len(got), len(wantRows))
		}
		for i, h := range got {
			actual := reviewedHolidayExpectation{
				date: h.Date.Format(time.DateOnly), english: h.EnglishName(), status: h.Status,
				kind: h.Type, observed: h.Observed, note: h.Note, source: h.Source,
			}
			expected := wantRows[i]
			expected.source = sourceURLs[expected.source]
			if actual != expected {
				t.Errorf("%s %d holiday %d = %+v, want %+v", country, year, i, actual, expected)
			}
		}
	}
}

func TestPhilippinesCalendar(t *testing.T) {
	const philippinesEidEstimateNote = "Estimated date, matching the 2027 calendars of Singapore and Indonesia; the official date awaits a proclamation after moon sighting."
	want := map[int][]reviewedHolidayExpectation{
		2026: {
			{date: "2026-01-01", english: "New Year's Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-02-17", english: "Chinese New Year", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-03-20", english: "Eid al-Fitr", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1189"},
			{date: "2026-04-02", english: "Maundy Thursday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-04-03", english: "Good Friday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-04-04", english: "Black Saturday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-04-09", english: "Day of Valor", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-05-01", english: "Labor Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-05-27", english: "Eid al-Adha", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1264"},
			{date: "2026-06-12", english: "Independence Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-08-21", english: "Ninoy Aquino Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-08-31", english: "National Heroes Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-11-01", english: "All Saints' Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-11-02", english: "All Souls' Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-11-30", english: "Bonifacio Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-12-08", english: "Feast of the Immaculate Conception of Mary", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-12-24", english: "Christmas Eve", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-12-25", english: "Christmas Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-12-30", english: "Rizal Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
			{date: "2026-12-31", english: "Last Day of the Year", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1006"},
		},
		2027: {
			{date: "2027-01-01", english: "New Year's Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-02-06", english: "Chinese New Year", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-03-10", english: "Eid al-Fitr", status: holidays.Provisional, kind: holidays.National, observed: false, note: "Estimated date, matching the 2027 calendars of Singapore and Indonesia; the official date awaits a proclamation after moon sighting.", source: "PH-1427"},
			{date: "2027-03-25", english: "Maundy Thursday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-03-26", english: "Good Friday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-03-27", english: "Black Saturday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-04-09", english: "Day of Valor", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-05-01", english: "Labor Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-05-17", english: "Eid al-Adha", status: holidays.Provisional, kind: holidays.National, observed: false, note: "Estimated date, matching the 2027 calendars of Singapore and Indonesia; the official date awaits a proclamation after moon sighting.", source: "PH-1427"},
			{date: "2027-06-12", english: "Independence Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-08-21", english: "Ninoy Aquino Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-08-30", english: "National Heroes Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-11-01", english: "All Saints' Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-11-02", english: "All Souls' Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-11-30", english: "Bonifacio Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-12-08", english: "Feast of the Immaculate Conception of Mary", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-12-24", english: "Christmas Eve", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-12-25", english: "Christmas Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-12-30", english: "Rizal Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
			{date: "2027-12-31", english: "Last Day of the Year", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "PH-1427"},
		},
	}
	assertReviewedCalendar(t, choros.PH, want)
}
