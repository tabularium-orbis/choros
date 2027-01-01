package holidays_test

import (
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestThailandCalendar(t *testing.T) {
	const thailandGovernmentNote = "Government offices only; banks and most private businesses open."
	const thailandLaborNote = "Banks and private employers; not a government holiday."
	want := map[int][]reviewedHolidayExpectation{
		2026: {
			{date: "2026-01-01", english: "New Year's Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-01-02", english: "Additional New Year Public Holiday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-03-03", english: "Makha Bucha Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-04-06", english: "Chakri Memorial Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-04-13", english: "Songkran Festival", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-04-14", english: "Songkran Festival", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-04-15", english: "Songkran Festival", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-05-01", english: "National Labour Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: thailandLaborNote, source: "TH-BOT-2026"},
			{date: "2026-05-04", english: "Coronation Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-05-13", english: "Royal Ploughing Ceremony Day", status: holidays.Confirmed, kind: holidays.Government, observed: false, note: "Government offices only; banks and most private businesses open.", source: "TH-PLOUGH-2026"},
			{date: "2026-05-31", english: "Visakha Bucha Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-06-01", english: "Substitution for Visakha Bucha Day", status: holidays.Confirmed, kind: holidays.National, observed: true, note: "", source: "TH-BOT-2026"},
			{date: "2026-06-03", english: "H.M. Queen Suthida's Birthday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-07-28", english: "H.M. King Maha Vajiralongkorn's Birthday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-07-29", english: "Asalha Bucha Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-07-30", english: "Khao Phansa (Beginning of Buddhist Lent)", status: holidays.Confirmed, kind: holidays.Government, observed: false, note: "Government offices only; banks and most private businesses open.", source: "TH-MFA-2026"},
			{date: "2026-08-12", english: "Queen Sirikit the Queen Mother's Birthday Anniversary and National Mother's Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-10-13", english: "King Bhumibol Adulyadej the Great Memorial Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-10-23", english: "King Chulalongkorn the Great Memorial Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-12-05", english: "King Bhumibol Adulyadej the Great's Birthday Anniversary, National Day and Father's Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-12-07", english: "Substitution for King Bhumibol Adulyadej the Great's Birthday Anniversary, National Day and Father's Day", status: holidays.Confirmed, kind: holidays.National, observed: true, note: "", source: "TH-BOT-2026"},
			{date: "2026-12-10", english: "Constitution Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
			{date: "2026-12-16", english: "Special Public Holiday for the Royal Cremation of Queen Sirikit the Queen Mother", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-CREM"},
			{date: "2026-12-31", english: "New Year's Eve", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2026"},
		},
		2027: {
			{date: "2027-01-01", english: "New Year's Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-02-21", english: "Makha Bucha Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-02-22", english: "Substitution for Makha Bucha Day", status: holidays.Confirmed, kind: holidays.National, observed: true, note: "", source: "TH-BOT-2027"},
			{date: "2027-04-06", english: "Chakri Memorial Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-04-13", english: "Songkran Festival", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-04-14", english: "Songkran Festival", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-04-15", english: "Songkran Festival", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-05-01", english: "National Labour Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: thailandLaborNote, source: "TH-BOT-2027"},
			{date: "2027-05-03", english: "Substitution for National Labour Day", status: holidays.Confirmed, kind: holidays.Bank, observed: true, note: "Substitute for banks, and for private employees whose weekly rest day is Saturday; not a government holiday.", source: "TH-BOT-2027"},
			{date: "2027-05-04", english: "Coronation Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-05-10", english: "Royal Ploughing Ceremony Day", status: holidays.Provisional, kind: holidays.Government, observed: false, note: "Government offices only; date awaits official confirmation.", source: "TH-TAT-2027"},
			{date: "2027-05-20", english: "Visakha Bucha Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-06-03", english: "H.M. Queen Suthida's Birthday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-07-18", english: "Asalha Bucha Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-07-19", english: "Khao Phansa (Beginning of Buddhist Lent)", status: holidays.Provisional, kind: holidays.Government, observed: false, note: "Government offices; awaits official confirmation. Banks close on this date for the Asalha Bucha substitute (confirmed).", source: "TH-TAT-2027"},
			{date: "2027-07-20", english: "Substitution for Asalha Bucha Day", status: holidays.Provisional, kind: holidays.Government, observed: true, note: "Government offices only; awaits official confirmation. Banks observe the substitute on July 19.", source: "TH-TAT-2027"},
			{date: "2027-07-28", english: "H.M. King Maha Vajiralongkorn's Birthday", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-08-12", english: "Queen Sirikit the Queen Mother's Birthday Anniversary and National Mother's Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-10-13", english: "King Bhumibol Adulyadej the Great Memorial Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-10-23", english: "King Chulalongkorn the Great Memorial Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-10-25", english: "Substitution for King Chulalongkorn the Great Memorial Day", status: holidays.Confirmed, kind: holidays.National, observed: true, note: "", source: "TH-BOT-2027"},
			{date: "2027-12-05", english: "King Bhumibol Adulyadej the Great's Birthday Anniversary, National Day and Father's Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-12-06", english: "Substitution for King Bhumibol Adulyadej the Great's Birthday Anniversary, National Day and Father's Day", status: holidays.Confirmed, kind: holidays.National, observed: true, note: "", source: "TH-BOT-2027"},
			{date: "2027-12-10", english: "Constitution Day", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
			{date: "2027-12-31", english: "New Year's Eve", status: holidays.Confirmed, kind: holidays.National, observed: false, note: "", source: "TH-BOT-2027"},
		},
	}
	assertReviewedCalendar(t, choros.TH, want)
}

func TestThailandGovernmentDayIsNotBusinessDay(t *testing.T) {
	calendar := holidays.ForCountry(choros.TH)
	date := time.Date(2027, time.May, 10, 0, 0, 0, 0, time.UTC)
	isBusinessDay, err := calendar.IsBusinessDay(date)
	if err != nil {
		t.Fatal(err)
	}
	if isBusinessDay {
		t.Fatal("2027-05-10 is a business day, want the government holiday to be non-working")
	}
}
