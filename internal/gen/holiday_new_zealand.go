package main

import "time"

// nzRegions maps each region to the provincial anniversary most of it observes.
// The days follow 19th-century provinces, so some regions are split.
var nzRegions = map[string]string{
	"NZ-AUK": "Auckland",
	"NZ-BOP": "Auckland",
	"NZ-CAN": "Canterbury",
	"NZ-CIT": "Chatham Islands",
	"NZ-GIS": "Auckland",
	"NZ-HKB": "Hawke's Bay",
	"NZ-MBH": "Marlborough",
	"NZ-MWT": "Wellington",
	"NZ-NSN": "Nelson",
	"NZ-NTL": "Auckland",
	"NZ-OTA": "Otago",
	"NZ-STL": "Southland",
	"NZ-TAS": "Nelson",
	"NZ-TKI": "Taranaki",
	"NZ-WGN": "Wellington",
	"NZ-WKO": "Auckland",
	"NZ-WTC": "Westland",
}

// nzNearestMonday returns the Monday closest to a date, the usual rule for
// provincial anniversaries.
func nzNearestMonday(year int, month time.Month, day int) time.Time {
	d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	offset := (int(d.Weekday()) + 6) % 7 // days since Monday
	if offset > 3 {
		offset -= 7
	}
	return d.AddDate(0, 0, -offset)
}

// nzAnniversary returns the observed date of a provincial anniversary.
func nzAnniversary(province string, year int) time.Time {
	labourDay := auNth(year, time.October, time.Monday, 4)
	switch province {
	case "Auckland":
		return nzNearestMonday(year, time.January, 29)
	case "Canterbury": // Christchurch Show Day
		return auNth(year, time.November, time.Tuesday, 1).AddDate(0, 0, 10)
	case "Chatham Islands":
		return nzNearestMonday(year, time.November, 30)
	case "Hawke's Bay":
		return labourDay.AddDate(0, 0, -3)
	case "Marlborough":
		return labourDay.AddDate(0, 0, 7)
	case "Nelson":
		return nzNearestMonday(year, time.February, 1)
	case "Otago":
		return nzNearestMonday(year, time.March, 23)
	case "South Canterbury": // Dominion Day
		return auNth(year, time.September, time.Monday, 4)
	case "Southland":
		return easterSunday(year).AddDate(0, 0, 2)
	case "Taranaki":
		return auNth(year, time.March, time.Monday, 2)
	case "Wellington":
		return nzNearestMonday(year, time.January, 22)
	case "Westland":
		return nzNearestMonday(year, time.December, 1)
	}
	panic("unknown New Zealand province " + province)
}

// newZealandRegionExtras returns the anniversary days of a region. A day that
// only a smaller part of the region observes is Optional, with a note.
func newZealandRegionExtras(code string, year int) []event {
	day := func(province, kind, note, source string) event {
		return event{
			date: nzAnniversary(province, year).Format(time.DateOnly), kind: kind,
			name: province + " Anniversary Day", note: note, source: source, status: "Calculated",
		}
	}
	province := nzRegions[code]
	switch code {
	case "NZ-CAN":
		return []event{
			day(province, "Regional", "Christchurch Show Day; northern and central Canterbury", "NZ-EMP"),
			day("South Canterbury", "Optional", "Dominion Day; South Canterbury only", "NZ-EMP"),
		}
	case "NZ-OTA":
		return []event{day(province, "Regional", "No single day applies across Otago; the observed day can differ by agreement or practice", "NZ-EMP")}
	case "NZ-WTC":
		return []event{
			day(province, "Regional", "Observance varies within Westland; Buller observes Nelson Anniversary Day", "NZ-EMP"),
			day("Nelson", "Optional", "Buller only", "NZ-GOVT"),
		}
	}
	return []event{day(province, "Regional", "", "NZ-GOVT")}
}
