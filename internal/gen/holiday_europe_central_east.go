package main

import (
	"fmt"
	"slices"
	"time"
)

// Czech Republic statutory holidays under Act No. 245/2000 Coll. (13 days, no weekend substitution).
func czechia(year int) []event {
	r := rules{year, easterSunday(year), "CZ-245"}
	return []event{
		r.fixed("01-01", "Den obnovy samostatného českého státu"),
		r.easterDay(-2, "Velký pátek"),
		r.easterDay(1, "Velikonoční pondělí"),
		r.fixed("05-01", "Svátek práce"),
		r.fixed("05-08", "Den vítězství"),
		r.fixed("07-05", "Den slovanských věrozvěstů Cyrila a Metoděje"),
		r.fixed("07-06", "Den upálení mistra Jana Husa"),
		r.fixed("09-28", "Den české státnosti"),
		r.fixed("10-28", "Den vzniku samostatného československého státu"),
		r.fixed("11-17", "Den boje za svobodu a demokracii"),
		r.fixed("12-24", "Štědrý den"),
		r.fixed("12-25", "1. svátek vánoční"),
		r.fixed("12-26", "2. svátek vánoční"),
	}
}

// Hungary statutory public holidays under Act I of 2012 § 102(1), including
// December 24 (Szenteste) added permanently by Act LXXII of 2026 (effective 2026-11-14).
// A yearly decree can also swap a weekday for a Saturday; see makeupWorkdays.
func hungary(year int) []event {
	r := rules{year, easterSunday(year), "HU-MT"}
	out := []event{
		r.fixed("01-01", "Újév"),
		r.fixed("03-15", "Nemzeti ünnep"),
		r.easterDay(-2, "Nagypéntek"),
		r.easterDay(1, "Húsvéthétfő"),
		r.fixed("05-01", "A munka ünnepe"),
		r.easterDay(50, "Pünkösdhétfő"),
		r.fixed("08-20", "Az államalapítás ünnepe"),
		r.fixed("10-23", "Az 1956-os forradalom ünnepe"),
		r.fixed("11-01", "Mindenszentek"),
		r.fixed("12-24", "Szenteste"),
		r.fixed("12-25", "Karácsony"),
		r.fixed("12-26", "Karácsony másnapja"),
	}
	if year == 2026 {
		for _, rest := range hungaryRestDays2026 {
			e := r.decreed(rest.date, "Pihenőnap", "HU-10-25", false)
			e.kind, e.note = "Government", rest.note
			out = append(out, e)
		}
	}
	return mergeSameDate(out)
}

// hungaryRestDays2026 are the weekdays that 10/2025. (IV. 30.) NGM rendelet, § 2
// swaps for a Saturday. 4/2026. (XI. 13.) SZCSM rendelet repealed point c, which
// swapped December 24 for December 12, when December 24 became a public holiday.
var hungaryRestDays2026 = []struct{ date, note string }{
	{"2026-01-02", "2026. január 10., szombat munkanap; 2026. január 2., péntek pihenőnap"},
	{"2026-08-21", "2026. augusztus 8., szombat munkanap; 2026. augusztus 21., péntek pihenőnap"},
}

// Russia statutory non-working holidays under Labor Code Art. 112, plus
// transferred rest days decreed for 2026 (Decree No. 1466 of 2025-09-24) and
// 2027 (Decree No. 1187 of 2026-09-17). Working Saturdays live in makeupWorkdays.
func russia(year int) []event {
	if year != 2026 && year != 2027 {
		return nil
	}
	r := rules{year, time.Time{}, "RU-112"}
	fixed := []struct {
		mmdd, name string
	}{
		{"01-01", "Новогодние каникулы"},
		{"01-02", "Новогодние каникулы"},
		{"01-03", "Новогодние каникулы"},
		{"01-04", "Новогодние каникулы"},
		{"01-05", "Новогодние каникулы"},
		{"01-06", "Новогодние каникулы"},
		{"01-07", "Рождество Христово"},
		{"01-08", "Новогодние каникулы"},
		{"02-23", "День защитника Отечества"},
		{"03-08", "Международный женский день"},
		{"05-01", "Праздник Весны и Труда"},
		{"05-09", "День Победы"},
		{"06-12", "День России"},
		{"11-04", "День народного единства"},
	}
	out := make([]event, 0, len(fixed)+6)
	for _, f := range fixed {
		e := r.fixed(f.mmdd, f.name)
		e.status = "Confirmed"
		out = append(out, e)
	}
	switch year {
	case 2026:
		// Automatic Art. 112 weekend transfers (Mar 8 Sun -> Mar 9 Mon, May 9 Sat -> May 11 Mon)
		out = append(out,
			event{date: "2026-03-09", kind: "National", name: "Международный женский день", source: "RU-112", observed: true, status: "Confirmed"},
			event{date: "2026-05-11", kind: "National", name: "День Победы", source: "RU-112", observed: true, status: "Confirmed"},
			// Decree No. 1466 transfers (Jan 3 Sat -> Jan 9 Fri, Jan 4 Sun -> Dec 31 Thu)
			event{date: "2026-01-09", kind: "National", name: "Перенос выходного дня", note: "Постановление Правительства РФ № 1466: с субботы 3 января на пятницу 9 января", source: "RU-2026", observed: true, status: "Confirmed"},
			event{date: "2026-12-31", kind: "National", name: "Перенос выходного дня", note: "Постановление Правительства РФ № 1466: с воскресенья 4 января на четверг 31 декабря", source: "RU-2026", observed: true, status: "Confirmed"},
		)
	case 2027:
		// Automatic Art. 112 weekend transfers (May 1 Sat -> May 3 Mon, May 9 Sun -> May 10 Mon, Jun 12 Sat -> Jun 14 Mon)
		out = append(out,
			event{date: "2027-05-03", kind: "National", name: "Праздник Весны и Труда", source: "RU-112", observed: true, status: "Confirmed"},
			event{date: "2027-05-10", kind: "National", name: "День Победы", source: "RU-112", observed: true, status: "Confirmed"},
			event{date: "2027-06-14", kind: "National", name: "День России", source: "RU-112", observed: true, status: "Confirmed"},
			// Decree No. 1187 transfers (Feb 20 Sat -> Feb 22 Mon, Jan 2 Sat -> Nov 5 Fri, Jan 3 Sun -> Dec 31 Fri)
			event{date: "2027-02-22", kind: "National", name: "Перенос выходного дня", note: "Постановление Правительства РФ № 1187: с субботы 20 февраля на понедельник 22 февраля", source: "RU-2027", observed: true, status: "Confirmed"},
			event{date: "2027-11-05", kind: "National", name: "Перенос выходного дня", note: "Постановление Правительства РФ № 1187: с субботы 2 января на пятницу 5 ноября", source: "RU-2027", observed: true, status: "Confirmed"},
			event{date: "2027-12-31", kind: "National", name: "Перенос выходного дня", note: "Постановление Правительства РФ № 1187: с воскресенья 3 января на пятницу 31 декабря", source: "RU-2027", observed: true, status: "Confirmed"},
		)
	}
	return mergeSameDate(out)
}

// Romania statutory public holidays under Labour Code (Law 53/2003) Art. 139.
// When Orthodox Easter/Pentecost coincides with a fixed holiday (e.g. June 1 in 2026),
// both names are preserved on the single civil-date entry via Note.
func romania(year int) []event {
	r := rules{year, orthodoxEasterSunday(year), "RO-CM"}
	return mergeSameDate([]event{
		r.fixed("01-01", "Anul Nou"),
		r.fixed("01-02", "A doua zi de Anul Nou"),
		r.fixed("01-06", "Boboteaza"),
		r.fixed("01-07", "Sfântul Ioan Botezătorul"),
		r.fixed("01-24", "Ziua Unirii Principatelor Române"),
		r.easterDay(-2, "Vinerea Mare"),
		r.easterDay(0, "Paștele"),
		r.easterDay(1, "A doua zi de Paște"),
		r.fixed("05-01", "Ziua Muncii"),
		r.easterDay(49, "Rusaliile"),
		r.easterDay(50, "A doua zi de Rusalii"),
		r.fixed("06-01", "Ziua Copilului"),
		r.fixed("08-15", "Adormirea Maicii Domnului"),
		r.fixed("11-30", "Sfântul Andrei"),
		r.fixed("12-01", "Ziua Națională"),
		r.fixed("12-25", "Crăciunul"),
		r.fixed("12-26", "A doua zi de Crăciun"),
	})
}

// Bulgaria statutory public holidays under Labour Code Art. 154.
// Under Art. 154(2), when a non-Easter public holiday falls on Saturday or Sunday,
// the next free working day(s) become substitute holidays (Observed: true).
// Nov 1 (Day of the National Awakeners) applies only to educational institutions.
func bulgaria(year int) []event {
	easter := orthodoxEasterSunday(year)
	fixed := []struct {
		d    time.Time
		name string
	}{
		{time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC), "Нова година"},
		{time.Date(year, time.March, 3, 0, 0, 0, 0, time.UTC), "Ден на Освобождението на България от османско иго"},
		{time.Date(year, time.May, 1, 0, 0, 0, 0, time.UTC), "Ден на труда"},
		{time.Date(year, time.May, 6, 0, 0, 0, 0, time.UTC), "Гергьовден"},
		{time.Date(year, time.May, 24, 0, 0, 0, 0, time.UTC), "Ден на светите братя Кирил и Методий"},
		{time.Date(year, time.September, 6, 0, 0, 0, 0, time.UTC), "Ден на Съединението"},
		{time.Date(year, time.September, 22, 0, 0, 0, 0, time.UTC), "Ден на Независимостта на България"},
		{time.Date(year, time.December, 24, 0, 0, 0, 0, time.UTC), "Бъдни вечер"},
		{time.Date(year, time.December, 25, 0, 0, 0, 0, time.UTC), "Рождество Христово"},
		{time.Date(year, time.December, 26, 0, 0, 0, 0, time.UTC), "Рождество Христово (втори ден)"},
	}
	raw := []event{
		{date: easter.AddDate(0, 0, -2).Format(time.DateOnly), kind: "National", source: "BG-LC", name: "Велики петък", status: "Calculated"},
		{date: easter.AddDate(0, 0, -1).Format(time.DateOnly), kind: "National", source: "BG-LC", name: "Велика събота", status: "Calculated"},
		{date: easter.Format(time.DateOnly), kind: "National", source: "BG-LC", name: "Великден", status: "Calculated"},
		{date: easter.AddDate(0, 0, 1).Format(time.DateOnly), kind: "National", source: "BG-LC", name: "Великден (втори ден)", status: "Calculated"},
	}
	occupied := make(map[string]bool, len(fixed)+len(raw)+4)
	for _, e := range raw {
		occupied[e.date] = true
	}
	for _, f := range fixed {
		ds := f.d.Format(time.DateOnly)
		occupied[ds] = true
		raw = append(raw, event{date: ds, kind: "National", source: "BG-LC", name: f.name, status: "Calculated"})
	}
	for _, f := range fixed {
		if f.d.Weekday() != time.Saturday && f.d.Weekday() != time.Sunday {
			continue
		}
		sub := f.d.AddDate(0, 0, 1)
		for sub.Weekday() == time.Saturday || sub.Weekday() == time.Sunday || occupied[sub.Format(time.DateOnly)] {
			sub = sub.AddDate(0, 0, 1)
		}
		ds := sub.Format(time.DateOnly)
		occupied[ds] = true
		raw = append(raw, event{date: ds, kind: "National", source: "BG-LC", name: f.name, observed: true, status: "Calculated"})
	}
	return mergeSameDate(raw)
}

// Greece mandatory statutory public holidays under Law 4808/2021 Art. 60, plus
// the days on which only public services must close under Law 1157/1981.
func greece(year int) []event {
	r := rules{year, orthodoxEasterSunday(year), "GR-4808"}
	public := func(offset int, name string) event {
		e := r.easterDay(offset, name)
		e.kind, e.source = "Government", "GR-1157"
		e.note = "Public-service holiday; not mandatory for private employers."
		return e
	}
	return mergeSameDate([]event{
		r.fixed("01-01", "Πρωτοχρονιά"),
		r.fixed("01-06", "Θεοφάνεια"),
		r.fixed("03-25", "25η Μαρτίου"),
		r.easterDay(1, "Δευτέρα του Πάσχα"),
		r.fixed("05-01", "Πρωτομαγιά"),
		r.fixed("08-15", "Κοίμηση της Θεοτόκου"),
		r.fixed("10-28", "28η Οκτωβρίου"),
		r.fixed("12-25", "Χριστούγεννα"),
		r.fixed("12-26", "Επόμενη των Χριστουγέννων"),
		public(-48, "Καθαρά Δευτέρα"),
		public(-2, "Μεγάλη Παρασκευή"),
		public(-1, "Μεγάλο Σάββατο"), // May 1 in 2027
		public(50, "Δευτέρα του Αγίου Πνεύματος"),
	})
}

// Cyprus bank holidays, as published by the Central Bank of Cyprus for 2026 to
// 2028 and calculated from the same dates afterwards. Its notes list the holidays
// that fall on a weekend without a substitute date.
//
// Easter Tuesday is a Bank entry because the securities regulator, for one, does not observe it. The bank
// schedule omits Christmas Eve, which some public bodies observe. The published
// label for both April 1 and October 28 is "Εθνική Γιορτή", so those two entries
// use their dates as names to stay distinct.
func cyprus(year int) []event {
	source, status := "CY-CBC", "Calculated"
	if year >= 2026 && year <= 2028 {
		source, status = fmt.Sprintf("CY-%d", year), "Confirmed"
	}
	r := rules{year, orthodoxEasterSunday(year), source}
	easterTuesday := r.easterDay(2, "Τρίτη της Διακαινησίμου")
	easterTuesday.kind = "Bank"
	out := []event{
		r.fixed("01-01", "Πρωτοχρονιά"),
		r.fixed("01-06", "Ημέρα των Θεοφανίων"),
		r.easterDay(-48, "Καθαρά Δευτέρα"),
		r.fixed("03-25", "Ημέρα της Ελληνικής Ανεξαρτησίας"),
		r.fixed("04-01", "1η Απριλίου"),
		r.easterDay(-2, "Μεγάλη Παρασκευή"),
		r.easterDay(1, "Δευτέρα της Διακαινησίμου"),
		easterTuesday,
		r.fixed("05-01", "Πρωτομαγιά"),
		r.easterDay(50, "Δευτέρα του Αγίου Πνεύματος"),
		r.fixed("08-15", "Κοίμηση της Θεοτόκου"),
		r.fixed("10-01", "Ημέρα της Κυπριακής Ανεξαρτησίας"),
		r.fixed("10-28", "28η Οκτωβρίου"),
		r.fixed("12-25", "Χριστούγεννα"),
		r.fixed("12-26", "Επομένη Χριστουγέννων"),
	}
	for i := range out {
		out[i].status = status
	}
	return mergeSameDate(out)
}

// Turkey national public holidays under Law 2429 and Law 6752. Religious
// holidays use the official Diyanet dates; eve dates are optional half-days.
func turkey(year int) []event {
	fixed := func(date, name, source string) event {
		return event{date: fmt.Sprintf("%d-%s", year, date), kind: "National", source: source, name: name, status: "Calculated"}
	}
	eid := func(date, name string) event {
		return event{date: fmt.Sprintf("%d-%s", year, date), kind: "National", source: "TR-DIY", name: name, status: "Confirmed"}
	}
	eve := func(date, name string) event {
		return event{date: fmt.Sprintf("%d-%s", year, date), kind: "Optional", source: "TR-2429", name: name, note: "Half-day holiday starting at 13:00 under Law 2429.", status: "Confirmed"}
	}

	// Dates are the Arife and bayram days from Diyanet's annual lists.
	ramazan := map[int]string{2026: "03-19", 2027: "03-08", 2028: "02-25", 2029: "02-13", 2030: "02-03"}[year]
	kurban := map[int]string{2026: "05-26", 2027: "05-15", 2028: "05-04", 2029: "04-23", 2030: "04-12"}[year]
	if ramazan == "" || kurban == "" {
		return nil
	}
	out := []event{
		fixed("01-01", "Yılbaşı", "TR-2429"),
		fixed("04-23", "Ulusal Egemenlik ve Çocuk Bayramı", "TR-2429"),
		fixed("05-01", "Emek ve Dayanışma Günü", "TR-2429"),
		fixed("05-19", "Atatürk’ü Anma, Gençlik ve Spor Bayramı", "TR-2429"),
		fixed("07-15", "Demokrasi ve Millî Birlik Günü", "TR-6752"),
		fixed("08-30", "Zafer Bayramı", "TR-2429"),
		fixed("10-29", "Cumhuriyet Bayramı", "TR-2429"),
		eve("10-28", "Cumhuriyet Bayramı Arifesi"),
		eve(ramazan, "Ramazan Bayramı Arifesi"),
		eve(kurban, "Kurban Bayramı Arifesi"),
	}
	for day := range 3 {
		date, _ := time.Parse(time.DateOnly, fmt.Sprintf("%d-%s", year, ramazan))
		out = append(out, eid(date.AddDate(0, 0, day+1).Format("01-02"), "Ramazan Bayramı"))
	}
	for day := range 4 {
		date, _ := time.Parse(time.DateOnly, fmt.Sprintf("%d-%s", year, kurban))
		out = append(out, eid(date.AddDate(0, 0, day+1).Format("01-02"), "Kurban Bayramı"))
	}
	return mergeSameDate(out)
}

// Malta national and public holidays under the National Holidays and Other Public
// Holidays Act (Cap. 252), articles 2, 3 and 5 and the Schedule. A holiday on a
// weekend adds a day of leave under article 6(c), without a substitute date.
func malta(year int) []event {
	r := rules{year, easterSunday(year), "MT-252"}
	return mergeSameDate([]event{
		r.fixed("01-01", "L-Ewwel tas-Sena"),
		r.fixed("02-10", "Il-Festa tan-Nawfraġju ta' San Pawl"),
		r.fixed("03-19", "Il-Festa ta' San Ġużepp"),
		r.easterDay(-2, "Il-Ġimgħa l-Kbira"),
		r.fixed("03-31", "Jum il-Ħelsien"),
		r.fixed("05-01", "Jum il-Ħaddiem"),
		r.fixed("06-07", "Sette Giugno"),
		r.fixed("06-29", "Il-Festa ta' San Pietru u San Pawl"),
		r.fixed("08-15", "Il-Festa ta' Santa Marija"),
		r.fixed("09-08", "Jum il-Vittorja"),
		r.fixed("09-21", "Jum l-Indipendenza"),
		r.fixed("12-08", "Il-Festa tal-Immakulata Kunċizzjoni"),
		r.fixed("12-13", "Jum ir-Repubblika"),
		r.fixed("12-25", "Il-Milied"),
	})
}

// Croatia statutory public holidays under Act NN 110/2019 (14 non-working days).
func croatia(year int) []event {
	r := rules{year, easterSunday(year), "HR-110"}
	return mergeSameDate([]event{
		r.fixed("01-01", "Nova godina"),
		r.fixed("01-06", "Bogojavljenje"),
		r.easterDay(0, "Uskrs"),
		r.easterDay(1, "Uskrsni ponedjeljak"),
		r.fixed("05-01", "Praznik rada"),
		r.fixed("05-30", "Dan državnosti"),
		r.easterDay(60, "Tijelovo"),
		r.fixed("06-22", "Dan antifašističke borbe"),
		r.fixed("08-05", "Dan pobjede i domovinske zahvalnosti"),
		r.fixed("08-15", "Velika Gospa"),
		r.fixed("11-01", "Svi sveti"),
		r.fixed("11-18", "Dan sjećanja na žrtve Domovinskog rata"),
		r.fixed("12-25", "Božić"),
		r.fixed("12-26", "Sveti Stjepan"),
	})
}

// Slovenia statutory work-free public holidays under ZPDPD (15 days).
func slovenia(year int) []event {
	r := rules{year, easterSunday(year), "SI-ZPDPD"}
	return mergeSameDate([]event{
		r.fixed("01-01", "Novo leto"),
		r.fixed("01-02", "Novo leto (2. dan)"),
		r.fixed("02-08", "Prešernov dan"),
		r.easterDay(0, "Velikonočna nedelja"),
		r.easterDay(1, "Velikonočni ponedeljek"),
		r.fixed("04-27", "Dan upora proti okupatorju"),
		r.fixed("05-01", "Praznik dela"),
		r.fixed("05-02", "Praznik dela (2. dan)"),
		r.easterDay(49, "Binkošti"),
		r.fixed("06-25", "Dan državnosti"),
		r.fixed("08-15", "Marijino vnebovzetje"),
		r.fixed("10-31", "Dan reformacije"),
		r.fixed("11-01", "Dan spomina na mrtve"),
		r.fixed("12-25", "Božič"),
		r.fixed("12-26", "Dan samostojnosti in enotnosti"),
	})
}

// Slovakia statutory non-working holidays under Act No. 241/1993 Coll. as amended.
// Sep 1 (Constitution Day) and Nov 17 (Freedom and Democracy Day) are working state
// holidays; May 8 and Sep 15 were temporarily converted to working days for 2026 only.
func slovakia(year int) []event {
	r := rules{year, easterSunday(year), "SK-241"}
	raw := []event{
		r.fixed("01-01", "Deň vzniku Slovenskej republiky"),
		r.fixed("01-06", "Zjavenie Pána"),
		r.easterDay(-2, "Veľký piatok"),
		r.easterDay(1, "Veľkonočný pondelok"),
		r.fixed("05-01", "Sviatok práce"),
		r.fixed("07-05", "Sviatok svätého Cyrila a Metoda"),
		r.fixed("08-29", "Výročie SNP"),
		r.fixed("11-01", "Sviatok všetkých svätých"),
		r.fixed("12-24", "Štedrý deň"),
		r.fixed("12-25", "Prvý sviatok vianočný"),
		r.fixed("12-26", "Druhý sviatok vianočný"),
	}
	if year != 2026 {
		raw = append(raw,
			r.fixed("05-08", "Deň víťazstva nad fašizmom"),
			r.fixed("09-15", "Sedembolestná Panna Mária"),
		)
	}
	return mergeSameDate(raw)
}

// serbia follows Zakon o državnim i drugim praznicima u Republici Srbiji.
// Under Art. 3a, when a state holiday falls on a Sunday, the first following
// working day is also non-working (religious holidays do not shift).
func serbia(year int) []event {
	r := rules{year, orthodoxEasterSunday(year), "RS-ZDP"}
	state := []event{
		r.fixed("01-01", "Nova godina"),
		r.fixed("01-02", "Nova godina"),
		r.fixed("02-15", "Sretenje – Dan državnosti Srbije"),
		r.fixed("02-16", "Sretenje – Dan državnosti Srbije"),
		r.fixed("05-01", "Praznik rada"),
		r.fixed("05-02", "Praznik rada"),
		r.fixed("11-11", "Dan primirja u Prvom svetskom ratu"),
	}
	religious := []event{
		r.fixed("01-07", "Božić"),
		r.easterDay(-2, "Veliki petak"),
		r.easterDay(-1, "Velika subota"),
		r.easterDay(0, "Vaskrs"),
		r.easterDay(1, "Vaskršnji ponedeljak"),
	}
	out := append(slices.Clone(state), religious...)
	occupied := make(map[string]bool, len(out)+4)
	for _, e := range out {
		occupied[e.date] = true
	}
	for _, e := range state {
		d, _ := time.Parse(time.DateOnly, e.date)
		if d.Weekday() != time.Sunday {
			continue
		}
		for {
			d = d.AddDate(0, 0, 1)
			date := d.Format(time.DateOnly)
			if d.Weekday() != time.Sunday && !occupied[date] {
				occupied[date] = true
				sub := e
				sub.date = date
				sub.observed = true
				out = append(out, sub)
				break
			}
		}
	}
	return mergeSameDate(out)
}
