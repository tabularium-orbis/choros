package main

import (
	"strings"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/geo"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/historic"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/names"
	"github.com/tabularium-orbis/choros/phone"
	"github.com/tabularium-orbis/choros/preferences"
	"github.com/tabularium-orbis/choros/search"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
	"github.com/tabularium-orbis/choros/travel"
)

// testCase records one call and its result in this module. Want is null when a
// lookup finds nothing. Error is set instead when the call must fail.
type testCase struct {
	Function string `json:"function"`
	Args     []any  `json:"args"`
	Want     any    `json:"want"`
	Error    string `json:"error,omitempty"`
}

const (
	noCoverage    = "no_coverage"
	invalidTag    = "invalid_tag"
	invalidNumber = "invalid_number"
)

type suite []testCase

func (s *suite) add(function string, want any, args ...any) {
	*s = append(*s, testCase{Function: function, Args: args, Want: want})
}

func (s *suite) lookup(function, want string, found bool, args ...any) {
	if found {
		s.add(function, want, args...)
	} else {
		s.add(function, nil, args...)
	}
}

func conformance() []testCase {
	var s suite
	s.countries()
	s.currencies()
	s.subdivisions()
	s.holidays()
	s.timezones()
	s.groups()
	s.locales()
	s.geo()
	s.historic()
	s.preferences()
	s.travel()
	s.phone()
	s.address()
	s.localizedNames()
	s.search()
	return s
}

// codeInputs covers trimming, ASCII case and the non-ASCII letters whose
// Unicode upper case is ASCII: "ß" must not find SS, nor "ı" find IN.
func codeInputs(valid ...string) []string {
	out := []string{"", " ", "ß", "ıN", "ıNR", "ſE", "Z", "ZZ", "ZZZ", "ZZ-ZZ"}
	for _, v := range valid {
		out = append(out, v, strings.ToLower(v), " "+v+"\t", v+"X")
	}
	return out
}

func (s *suite) countries() {
	for _, in := range codeInputs("BR", "SS", "IN", "XK") {
		c, ok := choros.ByAlpha2(choros.Alpha2(in))
		s.lookup("country.by_alpha2", string(c.Alpha2), ok, in)
	}
	for _, in := range codeInputs("BRA", "IND", "XKX") {
		c, ok := choros.ByAlpha3(choros.Alpha3(in))
		s.lookup("country.by_alpha3", string(c.Alpha2), ok, in)
	}
	for _, in := range []string{"076", " 076 ", "76", "", "000", "٠٧٦"} {
		c, ok := choros.ByNumeric(choros.Numeric(in))
		s.lookup("country.by_numeric", string(c.Alpha2), ok, in)
	}
	names := []string{"", " ", "Atlantis", " bRaZiL ", "Turkiye", "TÜRKİYE", "Cote d’Ivoire", "Co\u0302te d'Ivoire", "aland islands"}
	for _, c := range choros.All() {
		names = append(names, c.Name)
		if c.OfficialName != "" {
			names = append(names, c.OfficialName)
		}
		names = append(names, c.Aliases...)
	}
	for _, in := range names {
		c, ok := choros.ByName(in)
		s.lookup("country.by_name", string(c.Alpha2), ok, in)
	}
}

func (s *suite) currencies() {
	for _, in := range codeInputs("BRL", "INR", "HUF") {
		c, ok := currency.ByCode(currency.Code(in))
		s.lookup("currency.by_code", string(c.Code), ok, in)
	}
	for _, in := range []string{"986", " 986 ", "008", "8", "", "000"} {
		c, ok := currency.ByNumeric(in)
		s.lookup("currency.by_numeric", string(c.Code), ok, in)
	}
	names := []string{"", "Galactic Credit", " brazilian REAL "}
	for _, c := range currency.All() {
		names = append(names, c.Name)
	}
	for _, in := range names {
		c, ok := currency.ByName(in)
		s.lookup("currency.by_name", string(c.Code), ok, in)
	}
}

func (s *suite) subdivisions() {
	for _, in := range codeInputs("BR-SP", "SS-EC", "IN-DL", "GB-ENG") {
		sub, ok := subdivision.ByCode(subdivision.Code(in))
		s.lookup("subdivision.by_code", string(sub.Code), ok, in)
	}
	for _, in := range [][2]string{
		{"BR", "Sao Paulo"}, {"br", " SÃO PAULO "}, {"ES", "Cataluña"}, {"ES", "Catalunya"},
		{"ES", "Madrid"}, {"DE", "Bayern"}, {"DE", "São Paulo"}, {"BR", ""}, {"ZZ", "Bayern"},
	} {
		sub, ok := subdivision.ByName(choros.Alpha2(in[0]), in[1])
		s.lookup("subdivision.by_name", string(sub.Code), ok, in[0], in[1])
	}
	for _, in := range []string{"BR", "gb", "ES", "FR", "ZZ", ""} {
		s.add("subdivision.by_country", codes(subdivision.ByCountry(choros.Alpha2(in))), in)
		s.add("subdivision.top_level", codes(subdivision.TopLevel(choros.Alpha2(in))), in)
	}
	for _, in := range []string{"ES-CT", "es-ct", "GB-ENG", "BR-SP", "ZZ-ZZ", ""} {
		s.add("subdivision.children", codes(subdivision.Children(subdivision.Code(in))), in)
	}
	for _, in := range [][2]string{{"US", "State"}, {"US", " state "}, {"US", "Canton"}, {"US", ""}, {"ZZ", "State"}} {
		s.add("subdivision.by_category", codes(subdivision.ByCategory(choros.Alpha2(in[0]), in[1])), in[0], in[1])
	}
}

// codes never returns nil, so an empty list is [] and not null in JSON.
func codes(subs []subdivision.Subdivision) []string {
	out := make([]string, len(subs))
	for i, sub := range subs {
		out[i] = string(sub.Code)
	}
	return out
}

func (s *suite) holidays() {
	for _, c := range supportedCalendars() {
		code, years := c.String(), c.Coverage()
		s.add("holidays.coverage", years, code)
		for _, year := range years {
			// Counts for the whole year check every holiday and weekend.
			s.businessDaysBetween(c, date(year, 1, 1), date(year+1, 1, 1))
			s.makeupWorkdays(c, year)
		}
		first, last := years[0], years[len(years)-1]
		s.businessDay(c, date(first-1, 12, 31))
		s.businessDay(c, date(last+1, 1, 1))
		s.businessDaysBetween(c, date(last, 12, 31), date(last+1, 1, 2))
		s.addBusinessDays(c, date(last, 12, 31), 1)
		s.nextHoliday(c, date(last, 12, 31))
		s.nextHoliday(c, date(last+1, 1, 1))
	}
	for _, code := range []string{"BR", "IN", "US", "TW", "GB-SCT", "DE-BY", "AU-WA"} {
		c := calendarFor(code)
		year := c.Coverage()[0]
		for _, h := range c.Holidays(year) {
			s.add("holidays.is_holiday", c.IsHoliday(h.Date), code, day(h.Date))
			s.businessDay(c, h.Date)
			s.nextHoliday(c, h.Date)
		}
		mid := date(year, 6, 15)
		for _, n := range []int{-100, -5, -1, 0, 1, 5, 100} {
			s.addBusinessDays(c, mid, n)
		}
		s.businessDaysBetween(c, mid, mid)
		s.businessDaysBetween(c, date(year, 12, 1), mid)
	}
	// Sample calendars without make-up workdays, and years outside coverage.
	for _, code := range []string{"BR", "HU", "ZZ"} {
		c := calendarFor(code)
		for _, year := range []int{1900, 2026, 2027} {
			s.add("holidays.makeup_workdays", makeupDates(c, year), code, year)
			s.add("holidays.is_makeup_workday", c.IsMakeupWorkday(date(year, 1, 10)), code, day(date(year, 1, 10)))
		}
	}
	for _, code := range []string{"", "ZZ", "AQ", "ZZ-ZZ"} {
		c := calendarFor(code)
		s.add("holidays.coverage", []int{}, code)
		_, err := c.IsBusinessDay(date(2026, 1, 1))
		s.covered("holidays.is_business_day", nil, err, code, "2026-01-01")
	}
}

// makeupWorkdays records every function around each make-up workday of year.
func (s *suite) makeupWorkdays(c holidays.Calendar, year int) {
	for _, m := range c.MakeupWorkdays(year) {
		for i := -2; i <= 2; i++ {
			d := m.Date.AddDate(0, 0, i)
			s.add("holidays.is_makeup_workday", c.IsMakeupWorkday(d), c.String(), day(d))
			s.businessDay(c, d)
			for _, n := range []int{-5, -1, 0, 1, 5} {
				s.addBusinessDays(c, d, n)
			}
			s.businessDaysBetween(c, m.Date, d)
		}
		s.add("holidays.is_holiday", c.IsHoliday(m.Date), c.String(), day(m.Date))
	}
}

func makeupDates(c holidays.Calendar, year int) []string {
	out := []string{}
	for _, m := range c.MakeupWorkdays(year) {
		out = append(out, day(m.Date))
	}
	return out
}

func (s *suite) businessDay(c holidays.Calendar, t time.Time) {
	got, err := c.IsBusinessDay(t)
	s.covered("holidays.is_business_day", got, err, c.String(), day(t))
}

func (s *suite) addBusinessDays(c holidays.Calendar, t time.Time, n int) {
	got, err := c.AddBusinessDays(t, n)
	s.covered("holidays.add_business_days", day(got), err, c.String(), day(t), n)
}

func (s *suite) businessDaysBetween(c holidays.Calendar, start, end time.Time) {
	got, err := c.BusinessDaysBetween(start, end)
	s.covered("holidays.business_days_between", got, err, c.String(), day(start), day(end))
}

// covered records a missing year as an error, never as an empty result.
func (s *suite) covered(function string, want any, err error, args ...any) {
	if err != nil {
		*s = append(*s, testCase{Function: function, Args: args, Error: noCoverage})
		return
	}
	s.add(function, want, args...)
}

// nextHoliday records false as missing coverage, the only reason that
// Calendar.NextHoliday finds nothing.
func (s *suite) nextHoliday(c holidays.Calendar, t time.Time) {
	h, ok := c.NextHoliday(t)
	var err error
	if !ok {
		err = holidays.ErrNoCoverage
	}
	s.covered("holidays.next_holiday", day(h.Date), err, c.String(), day(t))
}

func date(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}

func day(t time.Time) string { return t.Format(time.DateOnly) }

func (s *suite) timezones() {
	idInputs := []string{
		"", " ", "America/Sao_Paulo", "america/sao_paulo", " Europe/Zurich\t",
		"Asia/Calcutta", "US/Eastern", "UTC", "Etc/UTC", "Mars/Olympus_Mons",
		"Amerıca/Sao_Paulo",
	}
	for _, in := range idInputs {
		z, ok := timezone.ByID(timezone.ID(in))
		s.lookup("timezone.by_id", string(z.ID), ok, in)
		canon, ok := timezone.Canonical(in)
		s.lookup("timezone.canonical", string(canon), ok, in)
		res, ok := timezone.Resolve(in)
		s.lookup("timezone.resolve", string(res.ID), ok, in)
		s.add("timezone.is_alias", timezone.IsAlias(in), in)
	}
	for _, alias := range []string{
		"Asia/Calcutta", "asia/calcutta", " US/Eastern ", "Europe/Kiev",
		"America/Buenos_Aires", "Brazil/East", "Iceland", "W-SU",
	} {
		canon, ok := timezone.Canonical(alias)
		s.lookup("timezone.canonical", string(canon), ok, alias)
		res, ok := timezone.Resolve(alias)
		s.lookup("timezone.resolve", string(res.ID), ok, alias)
		s.add("timezone.is_alias", timezone.IsAlias(alias), alias)
	}
	for _, in := range []string{
		"America/Sao_Paulo", "america/sao_paulo", " Europe/Kyiv ",
		"Asia/Tokyo", "Asia/Calcutta", "UTC", "Mars/Olympus_Mons", "",
	} {
		aliases := timezone.Aliases(timezone.ID(in))
		if aliases == nil {
			aliases = []string{}
		}
		s.add("timezone.aliases", aliases, in)

		countries := timezone.CountriesFor(timezone.ID(in))
		out := make([]string, len(countries))
		for i, cc := range countries {
			out[i] = string(cc)
		}
		s.add("timezone.countries_for", out, in)
	}
	for _, in := range []string{"BR", "br", " US ", "CH", "XK", "xk", "BV", "HM", "ZZ", "", "ß", "ıN"} {
		zones := timezone.ByCountry(choros.Alpha2(in))
		ids := make([]string, len(zones))
		for i, z := range zones {
			ids[i] = string(z.ID)
		}
		s.add("timezone.by_country", ids, in)
	}
	for _, tc := range []struct {
		name      string
		territory string
	}{
		{"E. South America Standard Time", ""},
		{" e. south america standard time ", ""},
		{"Eastern Standard Time", ""},
		{"Eastern Standard Time", "CA"},
		{"eastern standard time", " ca "},
		{"Eastern Standard Time", "ZZ"},
		{"India Standard Time", ""},
		{"Central Europe Standard Time", "CZ"},
		{"UTC", ""},
		{"utc", "BR"},
		{"Not A Real Zone", ""},
		{"", ""},
	} {
		var id timezone.ID
		var ok bool
		if tc.territory == "" {
			id, ok = timezone.FromWindows(tc.name)
			s.lookup("timezone.from_windows", string(id), ok, tc.name)
		} else {
			id, ok = timezone.FromWindows(tc.name, choros.Alpha2(tc.territory))
			s.lookup("timezone.from_windows", string(id), ok, tc.name, tc.territory)
		}
	}
	for _, in := range []string{
		"America/Sao_Paulo", "america/new_york", "Asia/Calcutta", " Europe/Kiev ",
		"UTC", "Etc/UTC", " etc/utc ", "Mars/Olympus_Mons", "",
	} {
		win, ok := timezone.ToWindows(timezone.ID(in))
		s.lookup("timezone.to_windows", win, ok, in)
	}
	for _, coords := range []choros.Coordinates{
		{Latitude: -23.5505, Longitude: -46.6333}, // São Paulo
		{Latitude: 35.6762, Longitude: 139.6503},  // Tokyo
		{Latitude: 40.7128, Longitude: -74.0060},  // New York
		{Latitude: 51.5074, Longitude: -0.1278},   // London
		{Latitude: 0, Longitude: 0},               // Gulf of Guinea
		{Latitude: 91, Longitude: 0},              // Invalid lat
		{Latitude: -91, Longitude: 0},             // Invalid lat
		{Latitude: 0, Longitude: 181},             // Invalid lon
		{Latitude: 0, Longitude: -181},            // Invalid lon
	} {
		z, _ := timezone.Nearest(coords)
		s.lookup("timezone.nearest", string(z.ID), z.ID != "", coords.Latitude, coords.Longitude)
	}
}

func (s *suite) localizedNames() {
	short, ok := names.CountryShort("US", "eng")
	s.lookup("names.country_short", short, ok, "US", "eng")
	parent, ok := names.Country("SA", "es-CO")
	s.lookup("names.country", parent, ok, "SA", "es-CO")
	for _, loc := range []string{"en", "pt-BR", " PT_br-u-nu-latn ", "es-MX", "zh-Hant-TW", "zh-TW", "zz"} {
		for _, code := range []choros.Alpha2{"BR", "US", "ZZ"} {
			name, ok := names.Country(code, loc)
			s.lookup("names.country", name, ok, string(code), loc)
			short, ok := names.CountryShort(code, loc)
			s.lookup("names.country_short", short, ok, string(code), loc)
		}
		region, ok := names.Region("019", loc)
		s.lookup("names.region", region, ok, "019", loc)
		cur, ok := names.Currency("USD", loc)
		s.lookup("names.currency", cur, ok, "USD", loc)
		sym, ok := names.CurrencySymbol("USD", loc)
		s.lookup("names.currency_symbol", sym, ok, "USD", loc)
		for _, id := range []timezone.ID{"America/Sao_Paulo", "US/Eastern", "Invalid/Zone"} {
			city, ok := names.TimezoneCity(id, loc)
			s.lookup("names.timezone_city", city, ok, string(id), loc)
		}
	}
	for _, code := range []choros.Alpha2{"BR", "JP", "ZZ"} {
		name, ok := names.NativeCountry(code)
		s.lookup("names.native_country", name, ok, string(code))
	}
	for _, loc := range []string{"en", "pt-BR", "de", "ja", "es-CO", "zz"} {
		for _, gcode := range []group.Code{"EU", "eu", "EZ", "UN", "MERCOSUR", "NATO", "G7", "ZZ"} {
			name, ok := names.Group(gcode, loc)
			s.lookup("names.group", name, ok, string(gcode), loc)
		}
		for _, lcode := range []locale.LanguageCode{"pt", "por", "de", "ger", "zh", "zz"} {
			name, ok := names.Language(lcode, loc)
			s.lookup("names.language", name, ok, string(lcode), loc)
		}
		for _, scode := range []locale.ScriptCode{"Latn", "cyrl", "Hant", "Arab", "Zzzz"} {
			name, ok := names.Script(scode, loc)
			s.lookup("names.script", name, ok, string(scode), loc)
		}
	}
	for _, lcode := range []locale.LanguageCode{"de", "el", "ja", "por", "ger", "zz"} {
		name, ok := names.NativeLanguage(lcode)
		s.lookup("names.native_language", name, ok, string(lcode))
	}
}

func (s *suite) groups() {
	for _, in := range codeInputs("EU", "MERCOSUR", "NATO", "SCHENGEN") {
		g, ok := group.ByCode(group.Code(in))
		s.lookup("group.by_code", string(g.Code), ok, in)
	}
	for _, in := range []string{"EU", "eu", " MERCOSUR ", "ZZ", ""} {
		members := group.Members(group.Code(in))
		out := make([]string, len(members))
		for i, cc := range members {
			out[i] = string(cc)
		}
		s.add("group.members", out, in)
	}
	for _, pair := range [][2]string{
		{"DE", "EU"}, {"de", "eu"}, {"BR", "MERCOSUR"}, {"BR", "EU"},
		{"GB", "EU"}, {"GB", "NATO"}, {"ZZ", "EU"}, {"DE", "ZZ"}, {"", "EU"}, {"ß", "EU"},
	} {
		s.add("group.is_member", group.IsMember(choros.Alpha2(pair[0]), group.Code(pair[1])), pair[0], pair[1])
	}
	for _, in := range []string{"DE", "br", " US ", "JP", "AQ", "ZZ", "", "ß"} {
		groups := group.ByCountry(choros.Alpha2(in))
		out := make([]string, len(groups))
		for i, g := range groups {
			out[i] = string(g.Code)
		}
		s.add("group.by_country", out, in)
	}
	for _, in := range []string{"economic", "REGIONAL", " military ", "customs", "political", "unknown", ""} {
		groups := group.ByCategory(group.Category(in))
		out := make([]string, len(groups))
		for i, g := range groups {
			out[i] = string(g.Code)
		}
		s.add("group.by_category", out, in)
	}
}

func (s *suite) locales() {
	for _, in := range []string{
		"", " ", "pt", "PT", " pt ", "por", "POR", "de", "deu", "ger",
		"fr", "fra", "fre", "zh", "zho", "chi", "he", "heb", "yue", "zz", "zzz", "ß", "ıN",
	} {
		l, ok := locale.ByLanguage(locale.LanguageCode(in))
		s.lookup("locale.by_language", string(l.Code), ok, in)
		sc, ok := locale.LikelyScript(locale.LanguageCode(in))
		s.lookup("locale.likely_script", string(sc.Code), ok, in)
	}
	for _, in := range []string{"", " ", "Latn", "latn", " CYRL ", "Arab", "Hant", "Deva", "Xyzq", "ßabc"} {
		sc, ok := locale.ByScript(locale.ScriptCode(in))
		s.lookup("locale.by_script", string(sc.Code), ok, in)
	}
	for _, in := range []string{"BR", "ch", " CA ", "IN", "US", "AQ", "ZZ", "", "ß"} {
		langs := locale.ByCountry(choros.Alpha2(in))
		out := make([]string, len(langs))
		for i, l := range langs {
			out[i] = string(l.Code)
		}
		s.add("locale.by_country", out, in)

		spoken := locale.SpokenIn(choros.Alpha2(in))
		sOut := make([]string, len(spoken))
		for i, cl := range spoken {
			sOut[i] = string(cl.Language)
		}
		s.add("locale.spoken_in", sOut, in)

		official := locale.OfficialIn(choros.Alpha2(in))
		oOut := make([]string, len(official))
		for i, l := range official {
			oOut[i] = string(l.Code)
		}
		s.add("locale.official_in", oOut, in)
	}

	bcpInputs := []string{
		"pt", "PT_br", " pt-latn-br ", "es-419", "zh-Hant-TW", "de-CH-1996",
		"ca-ES-valencia", "sr-Cyrl-RS", "por-BR", "ar-Latn", "en-Arab",
		"", " ", "zz-BR", "pt-Zzzz", "pt-ZZ", "pt-999", "pt--BR",
		"pt-BR-u-nu-latn", "x-private", "de-1996-1996", "pt-123",
	}
	for _, in := range bcpInputs {
		tag, err := locale.ParseBCP47(in)
		if err != nil {
			*s = append(*s, testCase{Function: "locale.parse_bcp47", Args: []any{in}, Error: invalidTag})
			continue
		}
		s.add("locale.parse_bcp47", tag.String(), in)
		s.add("locale.maximize", tag.Maximize().String(), in)
		s.add("locale.minimize", tag.Minimize().String(), in)
		s.add("locale.script_direction", string(tag.ScriptDirection()), in)
	}

	acceptCases := []struct {
		header    string
		supported []string
	}{
		{"pt-BR,pt;q=0.9,en-US;q=0.8", []string{"en-US", "pt-BR", "es"}},
		{"pt-PT,pt;q=0.8,en;q=0.5", []string{"en", "pt-BR"}},
		{"zh-TW,en;q=0.5", []string{"zh-Hans-CN", "zh-Hant-TW", "en"}},
		{"zh-CN", []string{"zh-Hant-TW", "en"}},
		{"es-CO,en;q=0.5", []string{"en", "es-ES"}},
		{"por-BR", []string{"en", "pt-BR"}},
		{"fr-CA;q=0.9,en-GB;q=0.8", []string{"en-US", "de"}},
		{"en;q=0,fr;q=0.5,*;q=0.1", []string{"en-US", "de", "fr"}},
		{"en-US;q=0.9,en;q=0,*;q=0.5", []string{"en-US", "en-GB", "de"}},
		{"*;q=0.5", []string{"ja", "en"}},
		{"*,en;q=0", []string{"en", "ja"}},
		{"invalid-tag,pt;q=1.5,de;q=0.7", []string{"en", "de"}},
		{"", []string{"en"}},
		{"pt-BR", []string{}},
	}
	for _, tc := range acceptCases {
		supTags := make([]locale.Tag, len(tc.supported))
		for i, raw := range tc.supported {
			t, err := locale.ParseBCP47(raw)
			if err != nil {
				panic(err)
			}
			supTags[i] = t
		}
		matched, ok := locale.MatchAcceptLanguage(tc.header, supTags)
		s.lookup("locale.match_accept_language", matched.String(), ok, tc.header, tc.supported)
	}
}

func (s *suite) search() {
	countryQueries := []string{
		"", "  ", "!?", "zzzzzzzzzz",
		// Exact codes, collisions, TLDs, flags, calling codes, and non-ASCII traps.
		"br", " BR ", "bRa", "076", " 076 ", "76",
		"KSA", "RSA", "SUI", "KVX", "BRN", "brn",
		".uk", ".BR", ".brazil",
		"🇯🇵", " 🇧🇷 ", "🇽🇰", "🇿🇿", "🇯🇵🇧🇷",
		"+55", "+1", "+44", "+999", "+ 55",
		"ß", "ıN", "ſE",
		// Localized names, endonyms, demonyms, aliases, short and variant forms.
		" brasil ", "Brazilian", "Czech Republic", "Deutschland",
		"日本", "Ελλάδα", "Magyarország", "Ísland", "Hrvatska", "Česko",
		"Amerika Syarikat", "சிங்கப்பூர்", "இந்தியா", "टोंगा", "टोगो",
		"مصر", "مِصْر", "ישראל", "יִשְׂרָאֵל",
		"São Tomé", "sao tome", "Côte d’Ivoire", "cote d ivoire",
		"Tu\u0308rkiye", "Turkiye", "Åland", "Việt Nam",
		"Congo (DRC)", "Congo (Republic)", "Macau",
		// Ranking tiers, length thresholds, ties, and one-edit typos.
		"guinea", "GUINEA", "united", "island", "stan",
		"a", "el", "raz", "brz",
		"Brazli", "Brazl", "Brrazil", "Brazyl", "टोंग",
	}
	for _, q := range countryQueries {
		matches := search.Countries(q)
		out := make([]string, len(matches))
		for i, c := range matches {
			out[i] = string(c.Alpha2)
		}
		s.add("search.countries", out, q)
	}

	currencyQueries := []string{
		"", "  ", "!?", "zzzzzzzzzz",
		"brl", " BRL ", "986", "008", "8", "ß", "ıNR",
		"R$", "r$", "US$", "us$", "$", "£", "€", "¥", "kr", "KR",
		"Real brasileiro", "dolar americano", "libra esterlina",
		"Bolivar Soberano", "Bolívar Soberano",
		"சிங்கப்பூர் டாலர்", "日本円",
		"dollar", "peso", "franc", "dol", "euor",
	}
	for _, q := range currencyQueries {
		matches := search.Currencies(q)
		out := make([]string, len(matches))
		for i, c := range matches {
			out[i] = string(c.Code)
		}
		s.add("search.currencies", out, q)
	}

	timezoneQueries := []string{
		"", "  ", "!?", "zzzzzzzzzz",
		"America/Sao_Paulo", "america/sao_paulo",
		"Asia/Calcutta", "us/eastern", "Europe/Kiev", "UTC", "Etc/UTC",
		"São Paulo", "sao paulo", "calcutta", "kiev",
		"new york", "Nova York", "サンパウロ", "ニューヨーク",
		"indiana knox", "lord howe", "tokoy",
		"日本", "Brasil", "Singapore", "சிங்கப்பூர்", "Argentina",
	}
	for _, q := range timezoneQueries {
		matches := search.Timezones(q)
		out := make([]string, len(matches))
		for i, z := range matches {
			out[i] = string(z.ID)
		}
		s.add("search.timezones", out, q)
	}

	languageQueries := []string{
		"", "  ", "!?", "zzzzzzzzzz",
		"pt", "PT", "por", "ger", "fre", "zh", "yue", "ß",
		"Portugues", "portuguese", "Deutsch", "日本語",
		"alemao", "Inggeris", "ஆங்கிலம்", "Portuguse",
		"arabic", "chinese", "span", "eng",
	}
	for _, q := range languageQueries {
		matches := search.Languages(q)
		out := make([]string, len(matches))
		for i, l := range matches {
			out[i] = string(l.Code)
		}
		s.add("search.languages", out, q)
	}

	scriptQueries := []string{
		"", "  ", "!?", "zzzzzzzzzz",
		"Latn", "latn", "Cyrl", "Hant", "Arab", "ßabc",
		"Cyrillic", "cirilico", "Arabic", "Latin", "Devanagari", "cirilco", "han",
	}
	for _, q := range scriptQueries {
		matches := search.Scripts(q)
		out := make([]string, len(matches))
		for i, sc := range matches {
			out[i] = string(sc.Code)
		}
		s.add("search.scripts", out, q)
	}

	groupQueries := []string{
		"", "  ", "!?", "zzzzzzzzzz",
		"EU", "eu", "mercosur", "NATO", "G7",
		"Uniao Europeia", "Eurozone", "Schengn",
		"Uniao Africana", "Nordischer Rat", "北大西洋条約機構",
		"economic", "regional", "union",
	}
	for _, q := range groupQueries {
		matches := search.Groups(q)
		out := make([]string, len(matches))
		for i, g := range matches {
			out[i] = string(g.Code)
		}
		s.add("search.groups", out, q)
	}

	subQueries := []struct {
		query     string
		countries []choros.Alpha2
	}{
		{"", nil},
		{"  ", nil},
		{"zzzzzzzzzz", nil},
		{"BR-SP", nil},
		{"br-sp", nil},
		{" US-CA ", nil},
		{"BR-SP", []choros.Alpha2{"BR"}},
		{"BR-SP", []choros.Alpha2{"US"}},
		{"CA", []choros.Alpha2{"US"}},
		{"sp", []choros.Alpha2{"br"}},
		{"CA", []choros.Alpha2{"US", "BR"}},
		{"CA", []choros.Alpha2{"ZZ"}},
		{"Cataluña", nil},
		{"Catalunya", nil},
		{"Madrid", []choros.Alpha2{"ES"}},
		{"Tokyo", nil},
		{"東京都", nil},
		{"Tokyo", []choros.Alpha2{"JP"}},
		{"Osaka", []choros.Alpha2{"JP"}},
		{"Seoul", []choros.Alpha2{"KR"}},
		{"서울", []choros.Alpha2{"KR"}},
		{"Guangdong", []choros.Alpha2{"CN"}},
		{"广东", []choros.Alpha2{"CN"}},
		{"Bayern", []choros.Alpha2{"DE"}},
		{"Sao Paulo", []choros.Alpha2{"BR"}},
		{"São Paulo", nil},
		{"Califronia", []choros.Alpha2{"US"}},
		{"Sao Pualo", []choros.Alpha2{"BR"}},
	}
	for _, tc := range subQueries {
		matches := search.Subdivisions(tc.query, tc.countries...)
		out := make([]string, len(matches))
		for i, sub := range matches {
			out[i] = string(sub.Code)
		}
		if len(tc.countries) == 0 {
			s.add("search.subdivisions", out, tc.query)
		} else {
			cs := make([]string, len(tc.countries))
			for i, cc := range tc.countries {
				cs[i] = string(cc)
			}
			s.add("search.subdivisions", out, tc.query, cs)
		}
	}
}

func (s *suite) geo() {
	for _, in := range []string{"BR", "br", " US ", "JP", "IS", "CH", "XK", "AQ", "ZZ", "", "ß", "ıN"} {
		neighbors := geo.Neighbors(choros.Alpha2(in))
		out := make([]string, len(neighbors))
		for i, cc := range neighbors {
			out[i] = string(cc)
		}
		s.add("geo.neighbors", out, in)
		s.add("geo.has_land_borders", geo.HasLandBorders(choros.Alpha2(in)), in)
		s.add("geo.is_landlocked", geo.IsLandlocked(choros.Alpha2(in)), in)
	}
	for _, pair := range [][2]string{
		{"BR", "AR"}, {"br", "ar"}, {"AR", "BR"}, {"BR", "CL"}, {"BR", "BR"},
		{"US", "CA"}, {"GB", "IE"}, {"JP", "KR"}, {"ZZ", "BR"}, {"ß", "BR"},
	} {
		s.add("geo.shares_border", geo.SharesBorder(choros.Alpha2(pair[0]), choros.Alpha2(pair[1])), pair[0], pair[1])
	}
	ll := geo.Landlocked()
	llOut := make([]string, len(ll))
	for i, cc := range ll {
		llOut[i] = string(cc)
	}
	s.add("geo.landlocked", llOut)

	for _, pair := range [][2]string{
		{"GB", "FR"}, {"gb", " fr "}, {"BR", "JP"}, {"NO", "DE"}, {"BR", "BR"},
		{"BV", "US"}, {"HM", "AU"}, {"ZZ", "BR"}, {"", "BR"}, {"ß", "BR"},
	} {
		if km, ok := geo.DistanceKm(choros.Alpha2(pair[0]), choros.Alpha2(pair[1])); ok {
			s.add("geo.distance_km", km, pair[0], pair[1])
		} else {
			s.add("geo.distance_km", nil, pair[0], pair[1])
		}
		if mi, ok := geo.DistanceMiles(choros.Alpha2(pair[0]), choros.Alpha2(pair[1])); ok {
			s.add("geo.distance_miles", mi, pair[0], pair[1])
		} else {
			s.add("geo.distance_miles", nil, pair[0], pair[1])
		}
		if brng, ok := geo.Bearing(choros.Alpha2(pair[0]), choros.Alpha2(pair[1])); ok {
			s.add("geo.bearing", brng, pair[0], pair[1])
		} else {
			s.add("geo.bearing", nil, pair[0], pair[1])
		}
	}
	for _, coords := range []choros.Coordinates{
		{Latitude: -23.5505, Longitude: -46.6333}, // São Paulo -> BR
		{Latitude: 35.6762, Longitude: 139.6503},  // Tokyo -> JP
		{Latitude: 59.9139, Longitude: 10.7522},   // Oslo -> NO
		{Latitude: 40.7128, Longitude: -74.0060},  // New York -> US
		{Latitude: 51.5074, Longitude: -0.1278},   // London -> GB
		{Latitude: 0, Longitude: 0},               // Gulf of Guinea
		{Latitude: 91, Longitude: 0},              // Invalid lat
		{Latitude: -91, Longitude: 0},             // Invalid lat
		{Latitude: 0, Longitude: 181},             // Invalid lon
		{Latitude: 0, Longitude: -181},            // Invalid lon
	} {
		c, _ := geo.Nearest(coords)
		s.lookup("geo.nearest", string(c.Alpha2), c.Alpha2 != "", coords.Latitude, coords.Longitude)
	}
}

func (s *suite) historic() {
	for _, in := range codeInputs("SUHH", "YUCS", "CSHH", "ANHH", "ZRCD") {
		h, ok := historic.ByCode(historic.Code(in))
		s.lookup("historic.by_code", string(h.Code), ok, in)
	}
	for _, in := range []string{"CS", "cs", " SU ", "YU", "AN", "BR", "ZZ", "", "ß", "ıN"} {
		entries := historic.ByFormerAlpha2(in)
		out := make([]string, len(entries))
		for i, h := range entries {
			out[i] = string(h.Code)
		}
		s.add("historic.by_former_alpha2", out, in)
	}
	for _, in := range []string{"RU", "rs", " UM ", "CZ", "AQ", "BY", "US", "ZZ", "", "ß", "ıN"} {
		entries := historic.BySuccessor(choros.Alpha2(in))
		out := make([]string, len(entries))
		for i, h := range entries {
			out[i] = string(h.Code)
		}
		s.add("historic.by_successor", out, in)
	}
}

func (s *suite) preferences() {
	for _, in := range codeInputs("BR", "US", "GB", "AE", "AF", "IN", "EG", "JP") {
		p, ok := preferences.ByCountry(choros.Alpha2(in))
		s.lookup("preferences.by_country", string(p.Country), ok, in)
	}
	// Cover all weekend patterns: Sat/Sun (BR, US), Fri/Sat (SA, EG), Thu/Fri (AF),
	// Sun-only (IN), and unknown country fallback to Sat/Sun (ZZ, "").
	base := date(2024, 2, 26) // Monday in a leap week
	for _, country := range []string{"BR", "us", "SA", "AF", "IN", "ZZ", ""} {
		for offset := range 7 {
			d := base.AddDate(0, 0, offset)
			s.add("preferences.is_weekend", preferences.IsWeekend(choros.Alpha2(country), d), country, day(d))
			s.add("preferences.is_business_day", preferences.IsBusinessDay(choros.Alpha2(country), d), country, day(d))
		}
		for _, start := range []time.Time{date(2024, 2, 28), date(2024, 3, 1), date(2024, 3, 2)} {
			s.add("preferences.next_business_day", day(preferences.NextBusinessDay(choros.Alpha2(country), start)), country, day(start))
			for _, n := range []int{-10, -5, -1, 0, 1, 5, 10} {
				s.add("preferences.add_business_days", day(preferences.AddBusinessDays(choros.Alpha2(country), start, n)), country, day(start), n)
			}
		}
		for _, span := range [][2]time.Time{
			{date(2024, 2, 26), date(2024, 2, 26)},
			{date(2024, 2, 26), date(2024, 3, 4)},
			{date(2024, 3, 4), date(2024, 2, 26)},
			{date(2024, 2, 28), date(2024, 3, 15)},
		} {
			s.add("preferences.business_days_between", preferences.BusinessDaysBetween(choros.Alpha2(country), span[0], span[1]), country, day(span[0]), day(span[1]))
		}
	}
}

func (s *suite) travel() {
	for _, in := range codeInputs("BR", "US", "GB", "JP", "ZA", "DK") {
		info, ok := travel.ByCountry(choros.Alpha2(in))
		s.lookup("travel.by_country", string(info.Country), ok, in)
	}
	for _, side := range []string{"left", "RIGHT", " left ", "middle", ""} {
		entries := travel.ByDrivingSide(travel.DrivingSide(side))
		out := make([]string, len(entries))
		for i, info := range entries {
			out[i] = string(info.Country)
		}
		s.add("travel.by_driving_side", out, side)
	}
	for _, plug := range []string{"A", "n", " G ", "C", "O", "Z", "", "ı", "AA"} {
		entries := travel.ByPlugType(travel.PlugType(plug))
		out := make([]string, len(entries))
		for i, info := range entries {
			out[i] = string(info.Country)
		}
		s.add("travel.by_plug_type", out, plug)

		pInfo, ok := travel.PlugDetails(travel.PlugType(plug))
		s.lookup("travel.plug_details", string(pInfo.Type), ok, plug)

		sInfo, ok := travel.SocketDetails(travel.PlugType(plug))
		if ok {
			accepts := make([]string, len(sInfo.Accepts))
			for i, p := range sInfo.Accepts {
				accepts[i] = string(p)
			}
			variantDep := make([]string, len(sInfo.VariantDependent))
			for i, p := range sInfo.VariantDependent {
				variantDep[i] = string(p)
			}
			s.add("travel.socket_details", map[string]any{
				"accepts":           accepts,
				"variant_dependent": variantDep,
			}, plug)
		} else {
			s.add("travel.socket_details", nil, plug)
		}
	}
	for _, tc := range [][2]string{
		{"A", "en"}, {"N", "pt-BR"}, {"N", " PT_br "}, {"J", "es-MX"}, {"G", "en-GB"},
		{"c", "pt"}, {"o", "es"}, {"J", "fr"}, {"Z", "pt"}, {"A", ""},
	} {
		desc, ok := travel.PlugDescription(travel.PlugType(tc[0]), tc[1])
		s.lookup("travel.plug_description", desc, ok, tc[0], tc[1])
	}
	for _, tc := range [][2]string{
		{"BR", "190"}, {"BR", "192"}, {"BR", "193"}, {"BR", "911"}, {"BR", "+190"},
		{"US", "911"}, {" us ", "9-1\t1 "}, {"US", "9110"}, {"US", "9.11"}, {"US", "911\n"},
		{"US", "９１１"}, {"US", ""}, {"US", " -\t"},
		{"GB", "999"}, {"GB", "112"}, {"GB", "101"},
		{"JP", "110"}, {"JP", "119"},
		{"AU", "000"}, {"AU", "106"}, {"AU", "112"},
		{"CZ", "150"}, {"CZ", "158"}, {"CZ", "112"}, {"CZ", "160"},
		{"GA", "1300"}, {"GA", "1399"}, {"GA", "1730"}, {"GA", "18"}, {"GA", "130"},
		{"ZZ", "911"}, {"", "911"},
	} {
		s.add("travel.is_emergency_number", travel.IsEmergencyNumber(choros.Alpha2(tc[0]), tc[1]), tc[0], tc[1])
	}
	for _, in := range []string{"BR", " br ", "CU", "JP", "US", "GB", "ZZ", ""} {
		supplies := travel.ElectricalSupplies(choros.Alpha2(in))
		out := make([][2]int, len(supplies))
		for i, sup := range supplies {
			out[i] = [2]int{sup.Voltage, sup.Frequency}
		}
		s.add("travel.electrical_supplies", out, in)

		usages := travel.PlugUsages(choros.Alpha2(in))
		uOut := make([][2]string, len(usages))
		for i, u := range usages {
			uOut[i] = [2]string{string(u.Type), string(u.Status)}
		}
		s.add("travel.plug_usages", uOut, in)
	}
	// Also test countries with specific plug usage statuses (mandatory/permitted/standardized/legacy/reported).
	for _, in := range []string{"ZA", "DK", "CH", "DE", "AD"} {
		usages := travel.PlugUsages(choros.Alpha2(in))
		uOut := make([][2]string, len(usages))
		for i, u := range usages {
			uOut[i] = [2]string{string(u.Type), string(u.Status)}
		}
		s.add("travel.plug_usages", uOut, in)
	}
}

func (s *suite) phone() {
	for _, in := range codeInputs("BR", "US", "GB", "AR", "BY", "JP", "DE", "CA") {
		m, ok := phone.ByCountry(choros.Alpha2(in))
		s.lookup("phone.by_country", string(m.Country), ok, in)
	}
	for _, tc := range [][2]string{
		{"BR", "11961234567"}, {"br", "011 96123-4567"}, {"BR", "1134567890"},
		{"BR", "8001234567"}, {"BR", "01511961234567"}, {"BR", "123"},
		{"US", "6502530000"}, {"US", "1-650-253-0000"}, {"US", "8005551234"},
		{"CA", "5062345678"},
		{"GB", "2079460958"}, {" gb ", "020 7946 0958"}, {"GB", "7400123456"},
		{"JP", "312345678"}, {"JP", "9012345678"},
		{"FR", "142685300"}, {"PT", "213456789"},
		{"AR", "91123456789"}, {"AR", "011 15-2345-6789"}, {"AR", "1123456789"},
		{"BY", "294911911"}, {"BY", "8 029 491-19-11"}, {"BY", "029 491 19 11"},
		{"DE", "2123456789012"}, {"DE", "21234567890123"},
		{"AG", "4641234"}, {"GG", "7781123456"}, {"SM", "812345"},
		{"ZZ", "11961234567"}, {"", "11961234567"},
	} {
		cc := choros.Alpha2(tc[0])
		s.add("phone.validate_national", phone.ValidateNational(cc, tc[1]), tc[0], tc[1])
		s.add("phone.classify", string(phone.Classify(cc, tc[1])), tc[0], tc[1])
		e164, ok := phone.FormatE164(cc, tc[1])
		s.lookup("phone.format_e164", e164, ok, tc[0], tc[1])
		nat, ok := phone.FormatNational(cc, tc[1])
		s.lookup("phone.format_national", nat, ok, tc[0], tc[1])
		intl, ok := phone.FormatInternational(cc, tc[1])
		s.lookup("phone.format_international", intl, ok, tc[0], tc[1])
	}

	for _, tc := range [][3]string{
		{"US", "BR", "11 96123-4567"},
		{"DE", "US", "650-253-0000"},
		{"AU", "GB", "020 7946 0958"},
		{"GB", "GB", "20 7946 0958"},
		{"GB", "GB", "020 7946 0958"},
		{"US", "CA", "506-234-5678"},
		{"GB", "JE", "7797 712345"},
		{"AU", "CX", "412 345 678"},
		{"SG", "US", "650-253-0000"},
		{"TW", "JP", "3-1234-5678"},
		{"US", "DE", "2123456789012"},
		{"US", "DE", "21234567890123"},
		{"US", "BR", "123"},
		{"ZZ", "BR", "11961234567"},
	} {
		got, ok := phone.FormatDialing(choros.Alpha2(tc[0]), choros.Alpha2(tc[1]), tc[2])
		s.lookup("phone.format_dialing", got, ok, tc[0], tc[1], tc[2])
	}

	e164Inputs := []string{
		"+55 11 96123-4567", "+1 506 234 5678", "+1 (650) 253-0000", "+1 (809) 234-5678",
		"+44 20 7946 0958", "+49 30 123456", "+81 3-1234-5678", "+7 701 234 5678",
		"+7 495 123 4567", "+61412345678", "+54 9 11 2345-6789", "+375 29 491 19 11",
		"", "5511961234567", "+55 123", "+1 650 253 000099", "+999 1234567", "+55 11 abcdefg",
	}
	for _, raw := range e164Inputs {
		s.add("phone.validate_e164", phone.ValidateE164(raw), raw)
		n, err := phone.ParseE164(raw)
		if err != nil {
			*s = append(*s, testCase{Function: "phone.parse_e164", Args: []any{raw}, Error: invalidNumber})
		} else {
			s.add("phone.parse_e164", map[string]any{
				"country": string(n.Country),
				"e164":    n.E164,
				"type":    string(n.Type),
			}, raw)
		}
		cands, err := phone.ParseE164Candidates(raw)
		if err != nil {
			*s = append(*s, testCase{Function: "phone.parse_e164_candidates", Args: []any{raw}, Error: invalidNumber})
		} else {
			out := make([]string, len(cands))
			for i, c := range cands {
				out[i] = string(c.Country)
			}
			s.add("phone.parse_e164_candidates", out, raw)
		}
	}

	parseCases := [][2]string{
		{"+55 11 96123-4567", "US"},
		{"(11) 96123-4567", "BR"},
		{"011 96123-4567", "BR"},
		{"020 7946 0958", "GB"},
		{"(650) 253-0000", "US"},
		{"1-650-253-0000", "US"},
		{"416-555-0100", "CA"},
		{"416-555-0100", "US"},
		{"809-234-5678", "US"},
		{"412 345 678", "CX"},
		{"011 55 11 96123-4567", "US"},
		{"00 55 11 96123-4567", "DE"},
		{"0011 44 20 7946 0958", "AU"},
		{"0 55 11 96123-4567", "CV"},
		{"011 15-2345-6789", "AR"},
		{"8 029 491-19-11", "BY"},
		{"029 491 19 11", "BY"},
		{"1 268 464 1234", "AI"},
		{"2684641234", "AI"},
		{"1 200 000 0000", "AI"},
		{"", "US"},
		{"   ", "BR"},
		{"123", "BR"},
		{"21234567890123", "DE"},
		{"000-000-0000", "US"},
		{"1234567890", "ZZ"},
		{"abc", "US"},
		{"55 11 96123-4567", "BR"},
		{"(650) 253-0000 ext. 123", "US"},
	}
	for _, tc := range parseCases {
		n, err := phone.Parse(tc[0], choros.Alpha2(tc[1]))
		if err != nil {
			*s = append(*s, testCase{Function: "phone.parse", Args: []any{tc[0], tc[1]}, Error: invalidNumber})
		} else {
			s.add("phone.parse", map[string]any{
				"country": string(n.Country),
				"e164":    n.E164,
				"type":    string(n.Type),
			}, tc[0], tc[1])
		}
	}

	extCases := [][2]string{
		{"(650) 253-0000", "US"},
		{"(650) 253-0000 ext. 123", "US"},
		{"(650) 253-0000, EXT 123", "US"},
		{"650-253-0000x007", "US"},
		{"+1 650 253 0000 Extension 5", "US"},
		{"+16502530000;ext=123", "US"},
		{"011 55 11 96123-4567 x12", "US"},
		{"6502530000 x" + strings.Repeat("1", 20), "US"},
		{"tel:+1-650-253-0000", "US"},
		{"TEL:+1(650)253.0000;EXT=1-2-3", "US"},
		{"tel:+16502530000;foo=bar;isub=9", "US"},
		{"", "US"},
		{"x123", "US"},
		{"650-253-0000 ext", "US"},
		{"650-253-0000 x1 x2", "US"},
		{"650-253-0000 x12a", "US"},
		{"6502530000 x" + strings.Repeat("1", 21), "US"},
		{"650-253-0000 exten\u017fion 5", "US"},
		{"tel:", "US"},
		{"tel:6502530000", "US"},
		{"tel:+1 650 253 0000", "US"},
		{"tel:+16502530000;ext=", "US"},
		{"tel:+16502530000;ext=1 2", "US"},
		{"tel:+16502530000;ext=a", "US"},
		{"tel:+16502530000;", "US"},
		{"tel:+16502530000;ext=1;ext=2", "US"},
		{"tel:+16502530000;ext=1;isub=2", "US"},
		{"tel:+16502530000;m-x=1", "US"},
		{"tel:+16502530000;phone-context=+1", "US"},
		{"tel:%2B16502530000", "US"},
	}
	for _, tc := range extCases {
		n, ext, err := phone.ParseWithExtension(tc[0], choros.Alpha2(tc[1]))
		if err != nil {
			*s = append(*s, testCase{Function: "phone.parse_with_extension", Args: []any{tc[0], tc[1]}, Error: invalidNumber})
		} else {
			s.add("phone.parse_with_extension", map[string]any{
				"country":   string(n.Country),
				"e164":      n.E164,
				"type":      string(n.Type),
				"extension": ext,
			}, tc[0], tc[1])
		}
	}

	for _, tc := range [][2]string{
		{"+16502530000", ""},
		{"+16502530000", "007"},
		{"+16502530000", "1-2"},
		{"+16502530000", "a"},
		{"+16502530000", "\u0661"},
		{"+16502530000", strings.Repeat("1", 21)},
		{"", ""},
		{"+123", ""},
		{"16502530000", ""},
		{"+1234567890123456", ""},
	} {
		uri, ok := (phone.Number{E164: tc[0]}).RFC3966(tc[1])
		s.lookup("phone.rfc3966", uri, ok, tc[0], tc[1])
	}
}

func (s *suite) address() {
	for _, in := range codeInputs("BR", "US", "GB", "JP", "DE", "IE", "HK", "AX") {
		f, ok := address.ByCountry(choros.Alpha2(in))
		s.lookup("address.by_country", string(f.Country), ok, in)
	}
	for _, tc := range [][2]string{
		{"BR", "Z"}, {"br", "S"}, {"BR", "C"}, {"BR", "N"},
		{"US", "A"}, {"US", "Z"}, {"IE", "Z"}, {"HK", "Z"}, {"ZZ", "C"},
	} {
		s.add("address.requires_field", address.RequiresField(choros.Alpha2(tc[0]), address.Field(tc[1])), tc[0], tc[1])
	}
	for _, in := range []string{"BR", "br", "US", "JP", "CA", "DE", "ZZ", ""} {
		subs := address.Subdivisions(choros.Alpha2(in))
		out := make([]string, len(subs))
		for i, sub := range subs {
			out[i] = sub.Key
		}
		s.add("address.subdivisions", out, in)
	}
	for _, in := range []string{"BR-SP", "br-sp", "US-CA", "JP-13", "DE-BY", "BR-INVALID", "ZZ-ZZ", ""} {
		sub, ok := address.BySubdivision(subdivision.Code(in))
		s.lookup("address.by_subdivision", sub.Key, ok, in)
	}
	for _, tc := range [][2]string{
		{"BR", "01310-100"}, {" br ", " 01310-100 "}, {"BR", "01310"}, {"BR", "ABCDE"}, {"BR", "  "},
		{"US", "94043"}, {"US", "94043-1234"}, {"US", "9404"},
		{"GB", " sw1a 1aa "}, {"GB", "ſw1a 1aa"},
		{"CA", "k1a 0b1"}, {"NL", "1234 ab"},
		{"JP", "154-0023"}, {"DE", "10117"}, {"IE", "D02 X285"}, {"IE", "02108"},
		{"HK", "999077"}, {"AX", "22100"}, {"AS", "96799-1234"}, {"ZZ", "12345"},
	} {
		s.add("address.validate_postal_code", address.ValidatePostalCode(choros.Alpha2(tc[0]), tc[1]), tc[0], tc[1])
	}
	for _, tc := range [][3]string{
		{"BR", "SP", "01310-100"}, {"BR", "SP", "20040-002"},
		{"BR", "São Paulo", "13000-000"}, {"BR", "Sao Paulo", "20040-002"},
		{"BR", "BR-RJ", "20040-002"}, {" br ", " br-sp ", " 01310-100 "},
		{"BR", "", "01310-100"}, {"BR", "unknown", "01310-100"},
		{"US", "CA", "94043"}, {"US", "CA", "10001"},
		{"CA", "ON", "k1a 0b1"}, {"CA", "BC", "k1a 0b1"},
		{"JP", "Tokyo", "154-0023"}, {"JP", "Tokyo", "530-0001"},
		{"ZZ", "SP", "01310-100"},
	} {
		s.add(
			"address.validate_subdivision_postal_code",
			address.ValidateSubdivisionPostalCode(choros.Alpha2(tc[0]), tc[1], tc[2]),
			tc[0], tc[1], tc[2],
		)
	}

	inputToMap := func(in address.Input) map[string]any {
		m := map[string]any{}
		if in.Name != "" {
			m["name"] = in.Name
		}
		if in.Organization != "" {
			m["organization"] = in.Organization
		}
		if len(in.StreetLines) > 0 {
			m["street_lines"] = in.StreetLines
		}
		if in.DependentLocality != "" {
			m["dependent_locality"] = in.DependentLocality
		}
		if in.City != "" {
			m["city"] = in.City
		}
		if in.State != "" {
			m["state"] = in.State
		}
		if in.PostalCode != "" {
			m["postal_code"] = in.PostalCode
		}
		if in.SortingCode != "" {
			m["sorting_code"] = in.SortingCode
		}
		return m
	}

	renderCases := []struct {
		country string
		input   address.Input
	}{
		{"US", address.Input{Name: "Jane Doe", StreetLines: []string{"1600 Amphitheatre Pkwy"}, City: "Mountain View", State: "CA", PostalCode: "94043"}},
		{"us", address.Input{StreetLines: []string{"1 Main St"}, City: "Miami", PostalCode: "33101"}},
		{"BR", address.Input{Name: "Maria Silva", StreetLines: []string{"Av. Paulista, 1578"}, DependentLocality: "Bela Vista", City: "São Paulo", State: "SP", PostalCode: "01310-200"}},
		{"DE", address.Input{Name: "Max Mustermann", StreetLines: []string{"Unter den Linden 1"}, PostalCode: "10117", City: "Berlin"}},
		{"JP", address.Input{PostalCode: "154-0023", State: "Tokyo", StreetLines: []string{"1-2-3 Setagaya"}, Name: "Taro Yamada"}},
		{"AX", address.Input{StreetLines: []string{"Torggatan 1"}, PostalCode: "22100", City: "Mariehamn"}},
		{"GI", address.Input{}},
		{"ZZ", address.Input{Name: "Ada", StreetLines: []string{"Main St"}, City: "London"}},
	}
	for _, tc := range renderCases {
		m := inputToMap(tc.input)
		lines := address.Render(choros.Alpha2(tc.country), tc.input)
		if lines == nil {
			lines = []string{}
		}
		s.add("address.render", lines, tc.country, m)

		latin := address.RenderLatin(choros.Alpha2(tc.country), tc.input)
		if latin == nil {
			latin = []string{}
		}
		s.add("address.render_latin", latin, tc.country, m)
	}

	validateCases := []struct {
		country string
		input   address.Input
	}{
		{"US", address.Input{StreetLines: []string{" ", "\t"}, City: "  ", PostalCode: "123"}},
		{"US", address.Input{StreetLines: []string{"", "Main St"}, City: "Boston", State: "MA", PostalCode: " "}},
		{"US", address.Input{StreetLines: []string{"", "Main St"}, City: "Boston", State: "MA", PostalCode: "02108"}},
		{"US", address.Input{StreetLines: []string{"1 Main St"}, City: "San Francisco", State: "CA", PostalCode: "10001"}},
		{"IE", address.Input{StreetLines: []string{"", "Main St"}, City: "Dublin", PostalCode: " "}},
		{"IE", address.Input{StreetLines: []string{"", "Main St"}, City: "Dublin", PostalCode: "02108"}},
		{"HK", address.Input{StreetLines: []string{"1 Main St"}, City: "Hong Kong", State: "HK", PostalCode: "02108"}},
		{"ZZ", address.Input{StreetLines: []string{"1 Main St"}, City: "Nowhere"}},
	}
	for _, tc := range validateCases {
		issues := address.Validate(choros.Alpha2(tc.country), tc.input)
		out := make([][2]string, len(issues))
		for i, iss := range issues {
			out[i] = [2]string{string(iss.Field), string(iss.Code)}
		}
		s.add("address.validate", out, tc.country, inputToMap(tc.input))
	}
}
