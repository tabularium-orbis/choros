package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Korea's 2026-2030 statutory public holidays use the official lunar calendar
// dates published by KASI and substitute-holiday rules in Presidential Decree.
func korea(year int) []event {
	type holiday struct {
		date, name, note string
		eligible         bool
		sundayOnly       bool
	}

	lunar := map[int]struct{ seollal, buddha, chuseok string }{
		2026: {"02-17", "05-24", "09-25"},
		2027: {"02-07", "05-13", "09-15"},
		2028: {"01-27", "05-02", "10-03"},
		2029: {"02-13", "05-20", "09-22"},
		2030: {"02-03", "05-09", "09-12"},
	}
	dates, ok := lunar[year]
	if !ok {
		return nil
	}
	lunarSource, lunarStatus := "KR-KASI", "Calculated"
	if year == 2026 || year == 2027 {
		lunarSource, lunarStatus = fmt.Sprintf("KR-%d", year), "Confirmed"
	}
	var base []holiday
	add := func(date, name string, eligible bool) {
		base = append(base, holiday{date: date, name: name, eligible: eligible})
	}
	add("01-01", "신정", false)
	add("03-01", "삼일절", true)
	add("05-01", "노동절", true)
	add("05-05", "어린이날", true)
	add("06-06", "현충일", false)
	add("07-17", "제헌절", true)
	add("08-15", "광복절", true)
	add("10-03", "개천절", true)
	add("10-09", "한글날", true)
	add("12-25", "기독탄신일", true)
	add(dates.buddha, "부처님오신날", true)
	// Seollal and Chuseok are three-day spans. Only Sunday or a weekday
	// overlap triggers a substitute; Saturday alone does not.
	for _, span := range []struct{ date, name string }{{dates.seollal, "설날 연휴"}, {dates.chuseok, "추석 연휴"}} {
		center, _ := time.Parse("2006-01-02", fmt.Sprintf("%d-%s", year, span.date))
		for offset := -1; offset <= 1; offset++ {
			day := center.AddDate(0, 0, offset)
			base = append(base, holiday{date: day.Format("01-02"), name: span.name, sundayOnly: true})
		}
	}
	// Add the statutory election holidays that have a scheduled date in this
	// coverage window: local elections in 2026/2030 and the general election in 2028.
	if date := map[int]string{2026: "06-03", 2028: "04-12", 2030: "06-12"}[year]; date != "" {
		base = append(base, holiday{date: date, name: "선거일"})
	}

	out := make([]event, 0, len(base)+8)
	// Determine all collisions before generating substitutes, so an overlap
	// holiday can trigger even when it is not a weekend.
	byDate := make(map[string][]holiday)
	for _, h := range base {
		byDate[fmt.Sprintf("%d-%s", year, h.date)] = append(byDate[fmt.Sprintf("%d-%s", year, h.date)], h)
		eventSource, eventStatus := "KR-ACT", "Confirmed"
		if h.name == "노동절" {
			eventSource = "KR-LAB"
		}
		if h.name == "부처님오신날" || h.name == "설날 연휴" || h.name == "추석 연휴" || h.name == "선거일" {
			eventSource, eventStatus = lunarSource, lunarStatus
		}
		if h.name == "선거일" && year == 2030 {
			eventSource, eventStatus = "KR-ELECT", "Calculated"
		}
		out = append(out, event{date: fmt.Sprintf("%d-%s", year, h.date), kind: "National", name: h.name, source: eventSource, status: eventStatus})
	}
	seen := make(map[string]string)
	triggers := make(map[string]string)
	for _, h := range base {
		date, _ := time.Parse("2006-01-02", fmt.Sprintf("%d-%s", year, h.date))
		trigger := false
		if h.eligible {
			trigger = date.Weekday() == time.Saturday || date.Weekday() == time.Sunday || (date.Weekday() != time.Saturday && date.Weekday() != time.Sunday && len(byDate[date.Format("2006-01-02")]) > 1)
		} else if h.sundayOnly {
			trigger = date.Weekday() == time.Sunday || (date.Weekday() != time.Saturday && date.Weekday() != time.Sunday && len(byDate[date.Format("2006-01-02")]) > 1)
		}
		if !trigger {
			continue
		}
		key := date.Format("2006-01-02")
		if previous := triggers[key]; previous == "" {
			triggers[key] = h.name
		} else if !strings.Contains(previous, h.name) {
			triggers[key] = previous + "; " + h.name
		}
	}
	for _, key := range slices.Sorted(maps.Keys(triggers)) {
		underlying := triggers[key]
		date, _ := time.Parse("2006-01-02", key)
		candidate := date.AddDate(0, 0, 1)
		for candidate.Weekday() == time.Saturday || candidate.Weekday() == time.Sunday || len(byDate[candidate.Format("2006-01-02")]) > 0 || seen[candidate.Format("2006-01-02")] != "" {
			candidate = candidate.AddDate(0, 0, 1)
		}
		seen[candidate.Format("2006-01-02")] = underlying
	}
	for date, underlying := range seen {
		out = append(out, event{date: date, kind: "National", name: "대체공휴일", note: underlying, source: "KR-DEC", observed: true, status: "Calculated"})
	}
	return mergeSameDate(out)
}

// Taiwan's national holidays and compensatory days are included only for
// years with a published DGPA calendar. Indigenous ceremonial leave is
// ethnicity-specific and is not part of the national calendar.
func taiwan(year int) []event {
	var entries []event
	switch year {
	case 2026:
		entries = []event{
			{"01-01", "", "National", "中華民國開國紀念日", "", "TW-2026", false, "Confirmed"},
			{"02-15", "", "National", "小年夜", "", "TW-2026", false, "Confirmed"},
			{"02-16", "", "National", "除夕及春節", "", "TW-2026", false, "Confirmed"},
			{"02-17", "", "National", "除夕及春節", "", "TW-2026", false, "Confirmed"},
			{"02-18", "", "National", "除夕及春節", "", "TW-2026", false, "Confirmed"},
			{"02-19", "", "National", "除夕及春節", "", "TW-2026", false, "Confirmed"},
			{"02-20", "", "National", "小年夜", "Compensatory day for 小年夜.", "TW-2026", true, "Confirmed"},
			{"02-27", "", "National", "和平紀念日", "Compensatory day for 和平紀念日.", "TW-2026", true, "Confirmed"},
			{"02-28", "", "National", "和平紀念日", "", "TW-2026", false, "Confirmed"},
			{"04-03", "", "National", "兒童節", "Compensatory day for 兒童節.", "TW-2026", true, "Confirmed"},
			{"04-04", "", "National", "兒童節", "", "TW-2026", false, "Confirmed"},
			{"04-05", "", "National", "清明節", "", "TW-2026", false, "Confirmed"},
			{"04-06", "", "National", "清明節", "Compensatory day for 清明節.", "TW-2026", true, "Confirmed"},
			{"05-01", "", "National", "勞動節", "", "TW-2026", false, "Confirmed"},
			{"06-19", "", "National", "端午節", "", "TW-2026", false, "Confirmed"},
			{"09-25", "", "National", "中秋節", "", "TW-2026", false, "Confirmed"},
			{"09-28", "", "National", "孔子誕辰紀念日／教師節", "", "TW-2026", false, "Confirmed"},
			{"10-09", "", "National", "國慶日", "Compensatory day for 國慶日.", "TW-2026", true, "Confirmed"},
			{"10-10", "", "National", "國慶日", "", "TW-2026", false, "Confirmed"},
			{"10-25", "", "National", "臺灣光復暨金門古寧頭大捷紀念日", "", "TW-2026", false, "Confirmed"},
			{"10-26", "", "National", "臺灣光復暨金門古寧頭大捷紀念日", "Compensatory day for 臺灣光復暨金門古寧頭大捷紀念日.", "TW-2026", true, "Confirmed"},
			{"12-25", "", "National", "行憲紀念日", "", "TW-2026", false, "Confirmed"},
		}
	case 2027:
		entries = []event{
			{"01-01", "", "National", "中華民國開國紀念日", "", "TW-2027", false, "Confirmed"},
			{"02-04", "", "National", "小年夜", "", "TW-2027", false, "Confirmed"},
			{"02-05", "", "National", "除夕及春節", "", "TW-2027", false, "Confirmed"},
			{"02-06", "", "National", "除夕及春節", "", "TW-2027", false, "Confirmed"},
			{"02-07", "", "National", "除夕及春節", "", "TW-2027", false, "Confirmed"},
			{"02-08", "", "National", "除夕及春節", "", "TW-2027", false, "Confirmed"},
			{"02-09", "", "National", "除夕及春節", "Compensatory day for 除夕及春節.", "TW-2027", true, "Confirmed"},
			{"02-10", "", "National", "除夕及春節", "Compensatory day for 除夕及春節.", "TW-2027", true, "Confirmed"},
			{"02-28", "", "National", "和平紀念日", "", "TW-2027", false, "Confirmed"},
			{"03-01", "", "National", "和平紀念日", "Compensatory day for 和平紀念日.", "TW-2027", true, "Confirmed"},
			{"04-04", "", "National", "兒童節", "", "TW-2027", false, "Confirmed"},
			{"04-05", "", "National", "清明節", "", "TW-2027", false, "Confirmed"},
			{"04-06", "", "National", "兒童節", "Compensatory day for 兒童節.", "TW-2027", true, "Confirmed"},
			{"04-30", "", "National", "勞動節", "Compensatory day for 勞動節.", "TW-2027", true, "Confirmed"},
			{"05-01", "", "National", "勞動節", "", "TW-2027", false, "Confirmed"},
			{"06-09", "", "National", "端午節", "", "TW-2027", false, "Confirmed"},
			{"09-15", "", "National", "中秋節", "", "TW-2027", false, "Confirmed"},
			{"09-28", "", "National", "孔子誕辰紀念日／教師節", "", "TW-2027", false, "Confirmed"},
			{"10-10", "", "National", "國慶日", "", "TW-2027", false, "Confirmed"},
			{"10-11", "", "National", "國慶日", "Compensatory day for 國慶日.", "TW-2027", true, "Confirmed"},
			{"10-25", "", "National", "臺灣光復暨金門古寧頭大捷紀念日", "", "TW-2027", false, "Confirmed"},
			{"12-24", "", "National", "行憲紀念日", "Compensatory day for 行憲紀念日.", "TW-2027", true, "Confirmed"},
			{"12-25", "", "National", "行憲紀念日", "", "TW-2027", false, "Confirmed"},
			{"12-31", "", "National", "中華民國開國紀念日", "Compensatory day for 中華民國開國紀念日.", "TW-2027", true, "Confirmed"},
		}
	default:
		return nil
	}
	out := make([]event, 0, len(entries))
	for _, e := range entries {
		e.date = fmt.Sprintf("%d-%s", year, e.date)
		out = append(out, e)
	}
	return mergeSameDate(out)
}

// India models DoPT Annexure-I gazetted holidays for central offices. The
// Delhi/New Delhi selection is used as a consistent national travel baseline.
func india(year int) []event {
	type holiday struct {
		date, name, note string
		national         bool
	}
	var entries []holiday
	switch year {
	case 2026:
		entries = []holiday{
			{"01-26", "Republic Day", "", true},
			{"03-04", "Holi", "Selected by DoPT for Delhi/New Delhi from the 12-day optional pool; selections vary by state outside Delhi.", false},
			{"03-21", "Id-ul-Fitr", "Islamic lunar date subject to moon sighting; dates may be revised by the relevant authorities.", false},
			{"03-26", "Ram Navami", "Selected by DoPT for Delhi/New Delhi from the 12-day optional pool; selections vary by state outside Delhi.", false},
			{"03-31", "Mahavir Jayanti", "", false},
			{"04-03", "Good Friday", "", false},
			{"05-01", "Budha Purnima", "", false},
			{"05-28", "Id-ul-Zuha (Bakrid)", "Islamic lunar date subject to moon sighting; DoPT revised Delhi/New Delhi from May 27 to May 28, 2026.", false},
			{"06-26", "Muharram", "Islamic lunar date subject to moon sighting; dates may be revised by the relevant authorities.", false},
			{"08-15", "Independence Day", "", true},
			{"08-26", "Milad-un-Nabi or Id-e-Milad (Birthday of Prophet Mohammad)", "Islamic lunar date subject to moon sighting; dates may be revised by the relevant authorities.", false},
			{"09-04", "Janmashtami", "Selected by DoPT for Delhi/New Delhi from the 12-day optional pool; selections vary by state outside Delhi.", false},
			{"10-02", "Mahatma Gandhi's Birthday", "", true},
			{"10-20", "Dussehra", "", false},
			{"11-08", "Diwali (Deepavali)", "", false},
			{"11-24", "Guru Nanak's Birthday", "", false},
			{"12-25", "Christmas Day", "", false},
		}
	case 2027:
		entries = []holiday{
			{"01-26", "Republic Day", "", true},
			{"03-10", "Id-ul-Fitr", "Islamic lunar date subject to moon sighting; dates may be revised by the relevant authorities.", false},
			{"03-23", "Holi", "Selected by DoPT for Delhi/New Delhi from the 12-day optional pool; selections vary by state outside Delhi.", false},
			{"03-26", "Good Friday", "", false},
			{"04-15", "Ram Navami", "Selected by DoPT for Delhi/New Delhi from the 12-day optional pool; selections vary by state outside Delhi.", false},
			{"04-19", "Mahavir Jayanti", "", false},
			{"05-17", "Id-ul-Zuha (Bakrid)", "Islamic lunar date subject to moon sighting; dates may be revised by the relevant authorities.", false},
			{"05-20", "Budha Purnima", "", false},
			{"06-16", "Muharram", "Islamic lunar date subject to moon sighting; dates may be revised by the relevant authorities.", false},
			{"08-15", "Independence Day", "Coincides with Milad-un-Nabi or Id-e-Milad (Prophet Mohammad's Birthday), an Islamic lunar date subject to moon sighting.", true},
			{"08-25", "Janmashtami (Vaishnav)", "Selected by DoPT for Delhi/New Delhi from the 12-day optional pool; selections vary by state outside Delhi.", false},
			{"10-02", "Mahatma Gandhi's Birthday", "", true},
			{"10-09", "Dussehra (Vijaya Dashmi)", "", false},
			{"10-29", "Diwali (Deepavali)", "", false},
			{"11-14", "Guru Nanak's Birthday", "", false},
			{"12-25", "Christmas Day", "", false},
		}
	default:
		return nil
	}
	out := make([]event, 0, len(entries))
	for _, h := range entries {
		kind, source := "Government", fmt.Sprintf("IN-%d", year)
		if h.national {
			kind = "National"
		}
		if year == 2026 && h.name == "Id-ul-Zuha (Bakrid)" {
			source = "IN-ZUHA"
		}
		out = append(out, event{date: fmt.Sprintf("%d-%s", year, h.date), kind: kind, name: h.name, note: h.note, source: source, status: "Confirmed"})
	}
	return mergeSameDate(out)
}

// Indonesia publishes national holidays and collective leave by annual decree.
// Religious dates and collective leave are included only for published years.
func indonesia(year int) []event {
	var national, leave []event
	switch year {
	case 2026:
		national = []event{
			{"01-01", "", "National", "Tahun Baru 2026 Masehi", "", "ID-2026", false, "Confirmed"},
			{"01-16", "", "National", "Isra Mikraj Nabi Muhammad S.A.W.", "", "ID-2026", false, "Confirmed"},
			{"02-17", "", "National", "Tahun Baru Imlek 2577 Kongzili", "", "ID-2026", false, "Confirmed"},
			{"03-19", "", "National", "Hari Suci Nyepi (Tahun Baru Saka 1948)", "", "ID-2026", false, "Confirmed"},
			{"03-21", "", "National", "Idul Fitri 1447 Hijriah", "", "ID-2026", false, "Confirmed"},
			{"03-22", "", "National", "Idul Fitri 1447 Hijriah", "", "ID-2026", false, "Confirmed"},
			{"04-03", "", "National", "Wafat Yesus Kristus", "", "ID-2026", false, "Confirmed"},
			{"04-05", "", "National", "Kebangkitan Yesus Kristus (Paskah)", "", "ID-2026", false, "Confirmed"},
			{"05-01", "", "National", "Hari Buruh Internasional", "", "ID-2026", false, "Confirmed"},
			{"05-14", "", "National", "Kenaikan Yesus Kristus", "", "ID-2026", false, "Confirmed"},
			{"05-27", "", "National", "Idul Adha 1447 Hijriah", "", "ID-2026", false, "Confirmed"},
			{"05-31", "", "National", "Hari Raya Waisak 2570 BE", "", "ID-2026", false, "Confirmed"},
			{"06-01", "", "National", "Hari Lahir Pancasila", "", "ID-2026", false, "Confirmed"},
			{"06-16", "", "National", "1 Muharam Tahun Baru Islam 1448 Hijriah", "", "ID-2026", false, "Confirmed"},
			{"08-17", "", "National", "Proklamasi Kemerdekaan", "", "ID-2026", false, "Confirmed"},
			{"08-25", "", "National", "Maulid Nabi Muhammad S.A.W.", "", "ID-2026", false, "Confirmed"},
			{"12-25", "", "National", "Kelahiran Yesus Kristus", "", "ID-2026", false, "Confirmed"},
		}
		leave = []event{
			{"02-16", "", "Optional", "Cuti Bersama Tahun Baru Imlek 2577 Kongzili", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"03-18", "", "Optional", "Cuti Bersama Hari Suci Nyepi (Tahun Baru Saka 1948)", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"03-20", "", "Optional", "Cuti Bersama Idul Fitri 1447 Hijriah", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"03-23", "", "Optional", "Cuti Bersama Idul Fitri 1447 Hijriah", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"03-24", "", "Optional", "Cuti Bersama Idul Fitri 1447 Hijriah", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"05-15", "", "Optional", "Cuti Bersama Kenaikan Yesus Kristus", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"05-28", "", "Optional", "Cuti Bersama Idul Adha 1447 Hijriah", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"12-24", "", "Optional", "Cuti Bersama Kelahiran Yesus Kristus", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
		}
	case 2027:
		national = []event{
			{"01-01", "", "National", "Tahun Baru 2027 Masehi", "", "ID-2027", false, "Confirmed"},
			{"01-05", "", "National", "Isra Mikraj Nabi Muhammad S.A.W. 1448 Hijriah", "", "ID-2027", false, "Confirmed"},
			{"02-06", "", "National", "Tahun Baru Imlek 2578 Kongzili", "", "ID-2027", false, "Confirmed"},
			{"03-08", "", "National", "Hari Suci Nyepi (Tahun Baru Saka 1949)", "", "ID-2027", false, "Confirmed"},
			{"03-10", "", "National", "Idul Fitri 1448 Hijriah", "", "ID-2027", false, "Confirmed"},
			{"03-11", "", "National", "Idul Fitri 1448 Hijriah", "", "ID-2027", false, "Confirmed"},
			{"03-26", "", "National", "Wafat Yesus Kristus", "", "ID-2027", false, "Confirmed"},
			{"03-28", "", "National", "Kebangkitan Yesus Kristus (Paskah)", "", "ID-2027", false, "Confirmed"},
			{"05-01", "", "National", "Hari Buruh Internasional", "", "ID-2027", false, "Confirmed"},
			{"05-06", "", "National", "Kenaikan Yesus Kristus", "", "ID-2027", false, "Confirmed"},
			{"05-17", "", "National", "Idul Adha 1448 Hijriah", "", "ID-2027", false, "Confirmed"},
			{"05-20", "", "National", "Hari Raya Waisak 2571 BE", "", "ID-2027", false, "Confirmed"},
			{"06-01", "", "National", "Hari Lahir Pancasila", "", "ID-2027", false, "Confirmed"},
			{"06-06", "", "National", "1 Muharam Tahun Baru Islam 1449 Hijriah", "", "ID-2027", false, "Confirmed"},
			{"08-15", "", "National", "Maulid Nabi Muhammad S.A.W.", "", "ID-2027", false, "Confirmed"},
			{"08-17", "", "National", "Proklamasi Kemerdekaan", "", "ID-2027", false, "Confirmed"},
			{"12-25", "", "National", "Kelahiran Yesus Kristus", "", "ID-2027", false, "Confirmed"},
			{"12-26", "", "National", "Isra Mikraj Nabi Muhammad S.A.W. 1449 Hijriah", "", "ID-2027", false, "Confirmed"},
		}
		leave = []event{
			{"02-05", "", "Optional", "Cuti Bersama Tahun Baru Imlek 2578 Kongzili", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"03-09", "", "Optional", "Cuti Bersama Idul Fitri 1448 Hijriah", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"03-12", "", "Optional", "Cuti Bersama Idul Fitri 1448 Hijriah", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"03-15", "", "Optional", "Cuti Bersama Idul Fitri 1448 Hijriah", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"03-25", "", "Optional", "Cuti Bersama Wafat Yesus Kristus", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"05-18", "", "Optional", "Cuti Bersama Idul Adha 1448 Hijriah", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"05-19", "", "Optional", "Cuti Bersama Hari Raya Waisak 2571 BE", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"12-24", "", "Optional", "Cuti Bersama Kelahiran Yesus Kristus", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
		}
	default:
		return nil
	}
	out := make([]event, 0, len(national)+len(leave))
	for _, e := range append(national, leave...) {
		e.date = fmt.Sprintf("%d-%s", year, e.date)
		out = append(out, e)
	}
	return mergeSameDate(out)
}

// China's public holiday schedules for 2026 and 2027 come from the annual
// General Office of the State Council notices (国办发明电〔2025〕7号 and
// 国办发明电〔2026〕10号); weekend make-up workdays live in makeupWorkdays.
func china(year int) []event {
	type span struct {
		start, end string
		name       string
	}
	var source string
	var spans []span
	switch year {
	case 2026:
		source = "CN-2026"
		spans = []span{
			{"01-01", "01-03", "元旦"},
			{"02-15", "02-23", "春节"},
			{"04-04", "04-06", "清明节"},
			{"05-01", "05-05", "劳动节"},
			{"06-19", "06-21", "端午节"},
			{"09-25", "09-27", "中秋节"},
			{"10-01", "10-07", "国庆节"},
		}
	case 2027:
		source = "CN-2027"
		spans = []span{
			{"01-01", "01-03", "元旦"},
			{"02-05", "02-13", "春节"},
			{"04-03", "04-05", "清明节"},
			{"05-01", "05-05", "劳动节"},
			{"06-09", "06-09", "端午节"},
			{"09-15", "09-15", "中秋节"},
			{"10-01", "10-07", "国庆节"},
		}
	default:
		return nil
	}
	var out []event
	for _, s := range spans {
		cur, _ := time.Parse(time.DateOnly, fmt.Sprintf("%d-%s", year, s.start))
		end, _ := time.Parse(time.DateOnly, fmt.Sprintf("%d-%s", year, s.end))
		for !cur.After(end) {
			out = append(out, event{
				date:   cur.Format(time.DateOnly),
				kind:   "National",
				name:   s.name,
				source: source,
				status: "Confirmed",
			})
			cur = cur.AddDate(0, 0, 1)
		}
	}
	return mergeSameDate(out)
}

// Iran's 2026 and 2027 public holidays come from the University of Tehran
// Institute of Geophysics official calendar (1405 and 1406 SH). Fixed Solar
// Hijri dates are Confirmed; 2027 lunar Islamic dates are Calculated because
// they remain subject to official moon sighting.
func iran(year int) []event {
	const lunarNote = "Provisional date from the University of Tehran calendar; subject to official moon sighting."
	add := func(mmdd, name, status, note string) event {
		return event{
			date:   fmt.Sprintf("%d-%s", year, mmdd),
			kind:   "National",
			name:   name,
			note:   note,
			source: "IR-UT",
			status: status,
		}
	}
	switch year {
	case 2026:
		return mergeSameDate([]event{
			add("01-03", "ولادت امام علی", "Confirmed", ""),
			add("01-17", "مبعث رسول اکرم", "Confirmed", ""),
			add("02-04", "ولادت حضرت مهدی", "Confirmed", ""),
			add("02-11", "سالروز پیروزی انقلاب اسلامی", "Confirmed", ""),
			add("03-11", "شهادت حضرت علی", "Confirmed", ""),
			add("03-20", "روز ملی شدن صنعت نفت ایران", "Confirmed", ""),
			add("03-21", "جشن نوروز", "Confirmed", ""),
			add("03-21", "عید سعید فطر", "Confirmed", ""),
			add("03-22", "عید نوروز", "Confirmed", ""),
			add("03-22", "تعطیلات عید سعید فطر", "Confirmed", ""),
			add("03-23", "عید نوروز", "Confirmed", ""),
			add("03-24", "عید نوروز", "Confirmed", ""),
			add("04-01", "روز جمهوری اسلامی ایران", "Confirmed", ""),
			add("04-02", "روز طبیعت", "Confirmed", ""),
			add("04-14", "شهادت امام جعفر صادق", "Confirmed", ""),
			add("05-27", "عید سعید قربان", "Confirmed", ""),
			add("06-04", "رحلت حضرت امام خمینی", "Confirmed", ""),
			add("06-04", "عید سعید غدیر خم", "Confirmed", ""),
			add("06-05", "قیام ۱۵ خرداد", "Confirmed", ""),
			add("06-24", "تاسوعای حسینی", "Confirmed", ""),
			add("06-25", "عاشورای حسینی", "Confirmed", ""),
			add("08-04", "اربعین حسینی", "Confirmed", ""),
			add("08-12", "رحلت رسول اکرم و شهادت امام حسن مجتبی", "Confirmed", ""),
			add("08-13", "شهادت امام رضا", "Confirmed", ""),
			add("08-21", "شهادت امام حسن عسکری", "Confirmed", ""),
			add("08-30", "میلاد رسول اکرم و امام جعفر صادق", "Confirmed", ""),
			add("11-13", "شهادت حضرت فاطمه زهرا", "Confirmed", ""),
			add("12-23", "ولادت امام علی", "Confirmed", ""),
		})
	case 2027:
		return mergeSameDate([]event{
			add("01-06", "مبعث رسول اکرم", "Calculated", lunarNote),
			add("01-24", "ولادت حضرت مهدی", "Calculated", lunarNote),
			add("02-11", "سالروز پیروزی انقلاب اسلامی", "Confirmed", ""),
			add("03-04", "شهادت حضرت علی", "Calculated", lunarNote),
			add("03-07", "عید سعید فطر", "Calculated", lunarNote),
			add("03-08", "تعطیلات عید سعید فطر", "Calculated", lunarNote),
			add("03-20", "روز ملی شدن صنعت نفت ایران", "Confirmed", ""),
			add("03-21", "جشن نوروز", "Confirmed", ""),
			add("03-22", "عید نوروز", "Confirmed", ""),
			add("03-23", "عید نوروز", "Confirmed", ""),
			add("03-24", "عید نوروز", "Confirmed", ""),
			add("04-01", "روز جمهوری اسلامی ایران", "Confirmed", ""),
			add("04-02", "روز طبیعت", "Confirmed", ""),
			add("04-03", "شهادت امام جعفر صادق", "Calculated", lunarNote),
			add("05-17", "عید سعید قربان", "Calculated", lunarNote),
			add("05-25", "عید سعید غدیر خم", "Calculated", lunarNote),
			add("06-04", "رحلت حضرت امام خمینی", "Confirmed", ""),
			add("06-05", "قیام ۱۵ خرداد", "Confirmed", ""),
			add("06-15", "تاسوعای حسینی", "Calculated", lunarNote),
			add("06-16", "عاشورای حسینی", "Calculated", lunarNote),
			add("07-25", "اربعین حسینی", "Calculated", lunarNote),
			add("08-02", "رحلت رسول اکرم و شهادت امام حسن مجتبی", "Calculated", lunarNote),
			add("08-03", "شهادت امام رضا", "Calculated", lunarNote),
			add("08-11", "شهادت امام حسن عسکری", "Calculated", lunarNote),
			add("08-20", "میلاد رسول اکرم و امام جعفر صادق", "Calculated", lunarNote),
			add("11-03", "شهادت حضرت فاطمه زهرا", "Calculated", lunarNote),
			add("12-12", "ولادت امام علی", "Calculated", lunarNote),
			add("12-26", "مبعث رسول اکرم", "Calculated", lunarNote),
		})
	default:
		return nil
	}
}

// Saudi Arabia's private and non-profit sector holidays are fixed by Article 24
// of the Labor Law implementing regulations. Eid al-Fitr leave starts the day
// after Ramadan 29 in the Umm al-Qura calendar, whatever the moon sighting.
// Eid al-Adha leave starts on Arafat Day, which is announced after a sighting,
// so its 2027 dates are Calculated.
func saudiArabia(year int) []event {
	const (
		restNote  = "If this is a worker's weekly rest day, equivalent time off is due before or after the holiday."
		lunarNote = "Provisional date from the Umm al-Qura calendar; subject to official moon sighting."
	)
	var fitr, adha string
	adhaStatus := "Confirmed"
	switch year {
	case 2026:
		fitr, adha = "2026-03-19", "2026-05-26"
	case 2027:
		fitr, adha, adhaStatus = "2027-03-09", "2027-05-15", "Calculated"
	default:
		return nil
	}
	var out []event
	add := func(start string, days int, name, status string) {
		first, _ := time.Parse(time.DateOnly, start)
		for i := range days {
			date := first.AddDate(0, 0, i)
			var notes []string
			if status == "Calculated" {
				notes = append(notes, lunarNote)
			}
			if wd := date.Weekday(); wd == time.Friday || wd == time.Saturday {
				notes = append(notes, restNote)
			}
			out = append(out, event{
				date:   date.Format(time.DateOnly),
				kind:   "National",
				name:   name,
				note:   strings.Join(notes, " "),
				source: "SA-ART24",
				status: status,
			})
		}
	}
	add(fmt.Sprintf("%d-02-22", year), 1, "يوم التأسيس", "Confirmed")
	add(fitr, 4, "إجازة عيد الفطر", "Confirmed")
	add(adha, 4, "إجازة عيد الأضحى", adhaStatus)
	add(fmt.Sprintf("%d-09-23", year), 1, "اليوم الوطني", "Confirmed")
	return out
}
