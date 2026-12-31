package main

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/historic"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/internal/namedata"
	"github.com/tabularium-orbis/choros/internal/textfold"
	"github.com/tabularium-orbis/choros/subdivision"
)

// reader answers holiday cases from holidays.json alone, one day at a time.
// It shares no code with the holidays package, so agreement shows that the
// export carries everything another implementation needs.
type reader struct {
	years   map[int]bool
	weekend []string
	off     map[string]bool
	makeup  []string
}

func (r reader) working(d time.Time) (working, covered bool) {
	weekend := slices.Contains(r.weekend, strings.ToLower(d.Weekday().String()))
	return (!weekend || slices.Contains(r.makeup, day(d))) && !r.off[day(d)], r.years[d.Year()]
}

func (r reader) answer(function string, args []any) (want any, covered bool) {
	at := func(i int) time.Time {
		d, _ := time.Parse(time.DateOnly, args[i].(string))
		return d
	}
	switch function {
	case "holidays.is_holiday":
		return r.off[day(at(1))], r.years[at(1).Year()]
	case "holidays.is_makeup_workday":
		return slices.Contains(r.makeup, day(at(1))), true
	case "holidays.makeup_workdays":
		dates := []any{}
		for _, d := range r.makeup {
			if strings.HasPrefix(d, fmt.Sprintf("%04.0f-", args[1])) {
				dates = append(dates, d)
			}
		}
		return dates, true
	case "holidays.is_business_day":
		return r.working(at(1))
	case "holidays.next_holiday":
		for d := at(1); r.years[d.Year()]; {
			d = d.AddDate(0, 0, 1)
			if r.off[day(d)] {
				return day(d), true
			}
		}
		return nil, false
	case "holidays.add_business_days":
		d, n := at(1), int(args[2].(float64))
		step := 1
		if n < 0 {
			step = -1
		}
		for n != 0 {
			d = d.AddDate(0, 0, step)
			working, covered := r.working(d)
			if !covered {
				return nil, false
			}
			if working {
				n -= step
			}
		}
		return day(d), r.years[at(1).Year()]
	case "holidays.business_days_between":
		a, b, sign := at(1), at(2), 1.0
		if b.Before(a) {
			a, b, sign = b, a, -1
		}
		if a.Equal(b) {
			return 0.0, r.years[a.Year()]
		}
		n := 0.0
		for d := a; d.Before(b); d = d.AddDate(0, 0, 1) {
			working, covered := r.working(d)
			if !covered {
				return nil, false
			}
			if working {
				n++
			}
		}
		return sign * n, true
	}
	panic("unhandled function " + function)
}

func TestHolidayCasesFollowFromExport(t *testing.T) {
	members := exported(t)
	readers := map[string]reader{}
	for _, cal := range decode[[]calendar](t, members["holidays.json"]) {
		r := reader{map[int]bool{}, cal.Weekend, map[string]bool{}, nil}
		for _, y := range cal.Years {
			r.years[y.Year] = true
			for _, h := range y.Holidays {
				if h.Type != holidays.Optional {
					r.off[h.Date] = true
				}
			}
			for _, m := range y.MakeupWorkdays {
				r.makeup = append(r.makeup, m.Date)
			}
		}
		readers[cal.Code] = r
	}
	checked := 0
	for _, c := range decode[[]testCase](t, members["conformance.json"]) {
		if !strings.HasPrefix(c.Function, "holidays.") || c.Function == "holidays.coverage" {
			continue
		}
		checked++
		want, covered := readers[c.Args[0].(string)].answer(c.Function, c.Args)
		if covered != (c.Error == "") || covered && !reflect.DeepEqual(want, c.Want) {
			t.Errorf("%s%v = %v (error %q), export gives %v (covered %v)", c.Function, c.Args, c.Want, c.Error, want, covered)
		}
	}
	if checked < 1000 {
		t.Errorf("only %d holiday cases checked", checked)
	}
}

func TestNameCasesFollowFromExport(t *testing.T) {
	members := exported(t)
	names := map[string]map[string]string{"country.by_name": {}, "currency.by_name": {}}
	add := func(function, name, code string) {
		key := textfold.Fold(name)
		if other, ok := names[function][key]; ok && other != code {
			t.Errorf("%s: %q names both %s and %s", function, name, other, code)
		}
		names[function][key] = code
	}
	for _, c := range decode[[]choros.Country](t, members["countries.json"]) {
		for _, name := range append([]string{c.Name, c.OfficialName}, c.Aliases...) {
			if name != "" {
				add("country.by_name", name, string(c.Alpha2))
			}
		}
	}
	// VED and VES share a name. The one that a country uses wins.
	currencies := decode[[]currency.Currency](t, members["currencies.json"])
	shared := map[string]bool{}
	for _, c := range currencies {
		if len(c.Countries) > 0 {
			add("currency.by_name", c.Name, string(c.Code))
			shared[c.Name] = true
		}
	}
	for _, c := range currencies {
		if !shared[c.Name] {
			add("currency.by_name", c.Name, string(c.Code))
		}
	}
	for _, c := range decode[[]testCase](t, members["conformance.json"]) {
		index, ok := names[c.Function]
		if !ok {
			continue
		}
		got, found := index[textfold.Fold(c.Args[0].(string))]
		if found != (c.Want != nil) || found && got != c.Want {
			t.Errorf("%s(%q) = %v, export gives %q", c.Function, c.Args[0], c.Want, got)
		}
	}
}

// TestKnownCases pins results that were worked out by hand, because the
// exported expectations come from this module.
func TestKnownCases(t *testing.T) {
	cases := decode[[]testCase](t, exported(t)["conformance.json"])
	for _, want := range []testCase{
		{Function: "country.by_alpha2", Args: []any{"br"}, Want: "BR"},
		{Function: "country.by_alpha2", Args: []any{"ß"}},
		{Function: "country.by_alpha2", Args: []any{"ıN"}},
		{Function: "country.by_numeric", Args: []any{"076"}, Want: "BR"},
		{Function: "country.by_numeric", Args: []any{"76"}},
		{Function: "country.by_name", Args: []any{"Turkiye"}, Want: "TR"},
		{Function: "currency.by_code", Args: []any{"brl"}, Want: "BRL"},
		{Function: "subdivision.by_name", Args: []any{"BR", "Sao Paulo"}, Want: "BR-SP"},
		{Function: "subdivision.by_country", Args: []any{"ZZ"}, Want: []any{}},
		{Function: "holidays.is_business_day", Args: []any{"US", "2026-12-25"}, Want: false},
		{Function: "holidays.is_business_day", Args: []any{"ZZ", "2026-01-01"}, Error: noCoverage},
		{Function: "holidays.is_business_day", Args: []any{"HU", "2026-01-10"}, Want: true},
		{Function: "holidays.makeup_workdays", Args: []any{"HU", 2026.0}, Want: []any{"2026-01-10", "2026-08-08"}},
		{Function: "timezone.by_id", Args: []any{"america/sao_paulo"}, Want: "America/Sao_Paulo"},
		{Function: "timezone.canonical", Args: []any{"Asia/Calcutta"}, Want: "Asia/Kolkata"},
		{Function: "timezone.from_windows", Args: []any{"Eastern Standard Time", "CA"}, Want: "America/Toronto"},
		{Function: "timezone.to_windows", Args: []any{" etc/utc "}, Want: "UTC"},
		{Function: "timezone.nearest", Args: []any{-23.5505, -46.6333}, Want: "America/Sao_Paulo"},
		{Function: "names.country", Args: []any{"BR", "pt-BR"}, Want: "Brasil"},
		{Function: "names.country", Args: []any{"SA", "es-CO"}, Want: "Arabia Saudita"},
		{Function: "names.country_short", Args: []any{"US", "eng"}, Want: "US"},
		{Function: "names.country_short", Args: []any{"BR", " PT_br-u-nu-latn "}, Want: "Brasil"},
		{Function: "names.native_country", Args: []any{"JP"}, Want: "日本"},
		{Function: "names.currency_symbol", Args: []any{"USD", "en"}, Want: "$"},
		{Function: "names.timezone_city", Args: []any{"Invalid/Zone", "en"}, Want: nil},
		{Function: "search.countries", Args: []any{"BRN"}, Want: []any{"BN", "BH"}},
		{Function: "search.countries", Args: []any{"🇯🇵"}, Want: []any{"JP"}},
		{Function: "search.countries", Args: []any{"Brazli"}, Want: []any{"BR"}},
		{Function: "search.countries", Args: []any{"+999"}, Want: []any{}},
		{Function: "search.currencies", Args: []any{"r$"}, Want: []any{"BRL"}},
		{Function: "search.currencies", Args: []any{"euor"}, Want: []any{"EUR"}},
		{Function: "search.timezones", Args: []any{"Asia/Calcutta"}, Want: []any{"Asia/Kolkata"}},
		{Function: "search.timezones", Args: []any{"tokoy"}, Want: []any{"Asia/Tokyo"}},
		{Function: "group.by_code", Args: []any{"eu"}, Want: "EU"},
		{Function: "group.is_member", Args: []any{"BR", "MERCOSUR"}, Want: true},
		{Function: "locale.by_language", Args: []any{"por"}, Want: "pt"},
		{Function: "locale.by_script", Args: []any{" CYRL "}, Want: "Cyrl"},
		{Function: "locale.parse_bcp47", Args: []any{"PT_br"}, Want: "pt-BR"},
		{Function: "locale.parse_bcp47", Args: []any{"zz-BR"}, Error: invalidTag},
		{Function: "locale.maximize", Args: []any{"pt"}, Want: "pt-Latn-BR"},
		{Function: "locale.minimize", Args: []any{"zh-Hant-TW"}, Want: "zh-TW"},
		{Function: "locale.script_direction", Args: []any{"ar-Latn"}, Want: "LTR"},
		{Function: "names.group", Args: []any{"EU", "pt-BR"}, Want: "União Europeia"},
		{Function: "names.language", Args: []any{"por", "en"}, Want: "Portuguese"},
		{Function: "names.script", Args: []any{"cyrl", "pt-BR"}, Want: "cirílico"},
		{Function: "names.native_language", Args: []any{"ja"}, Want: "日本語"},
		{Function: "search.languages", Args: []any{"por"}, Want: []any{"pt"}},
		{Function: "search.scripts", Args: []any{"cirilico"}, Want: []any{"Cyrl", "Cyrs"}},
		{Function: "search.groups", Args: []any{"Schengn"}, Want: []any{"SCHENGEN"}},
		{Function: "geo.shares_border", Args: []any{"br", "ar"}, Want: true},
		{Function: "geo.is_landlocked", Args: []any{"XK"}, Want: true},
		{Function: "geo.nearest", Args: []any{35.6762, 139.6503}, Want: "JP"},
		{Function: "geo.distance_km", Args: []any{"BV", "US"}, Want: nil},
		{Function: "historic.by_code", Args: []any{"suhh"}, Want: "SUHH"},
		{Function: "historic.by_former_alpha2", Args: []any{"cs"}, Want: []any{"CSHH", "CSXX"}},
		{Function: "historic.by_successor", Args: []any{"rs"}, Want: []any{"CSXX", "YUCS"}},
		{Function: "preferences.by_country", Args: []any{"br"}, Want: "BR"},
		{Function: "preferences.is_weekend", Args: []any{"SA", "2024-03-01"}, Want: true},
		{Function: "preferences.is_weekend", Args: []any{"AF", "2024-02-29"}, Want: true},
		{Function: "preferences.is_weekend", Args: []any{"IN", "2024-03-02"}, Want: false},
		{Function: "travel.by_country", Args: []any{"br"}, Want: "BR"},
		{Function: "travel.is_emergency_number", Args: []any{" us ", "9-1\t1 "}, Want: true},
		{Function: "travel.is_emergency_number", Args: []any{"CZ", "158"}, Want: true},
		{Function: "travel.is_emergency_number", Args: []any{"GA", "1399"}, Want: true},
		{Function: "travel.plug_details", Args: []any{"n"}, Want: "N"},
		{Function: "travel.plug_description", Args: []any{"N", " PT_br "}, Want: "O pino de terra fica mais próximo da linha dos outros dois pinos do que no tipo J. No Brasil, a espessura dos pinos difere entre as versões de 10 A e 20 A."},
		{Function: "travel.electrical_supplies", Args: []any{" br "}, Want: []any{[]any{127.0, 60.0}, []any{220.0, 60.0}}},
		{Function: "phone.by_country", Args: []any{"br"}, Want: "BR"},
		{Function: "phone.classify", Args: []any{"BR", "11961234567"}, Want: "mobile"},
		{Function: "phone.format_national", Args: []any{"AR", "011 15-2345-6789"}, Want: "011 15-2345-6789"},
		{Function: "phone.format_international", Args: []any{"AR", "011 15-2345-6789"}, Want: "+54 9 11 2345-6789"},
		{Function: "phone.parse_e164_candidates", Args: []any{"+61412345678"}, Want: []any{"AU", "CC", "CX"}},
		{Function: "phone.parse", Args: []any{"416-555-0100", "US"}, Want: map[string]any{"country": "CA", "e164": "+14165550100", "type": "fixed_or_mobile"}},
		{Function: "phone.parse_with_extension", Args: []any{"TEL:+1(650)253.0000;EXT=1-2-3", "US"}, Want: map[string]any{"country": "US", "e164": "+16502530000", "type": "fixed_or_mobile", "extension": "123"}},
		{Function: "phone.parse_with_extension", Args: []any{"tel:+16502530000;m-x=1", "US"}, Error: invalidNumber},
		{Function: "phone.rfc3966", Args: []any{"+16502530000", "007"}, Want: "tel:+16502530000;ext=007"},
		{Function: "address.by_country", Args: []any{"br"}, Want: "BR"},
		{Function: "address.validate_postal_code", Args: []any{"GB", " sw1a 1aa "}, Want: true},
		{Function: "address.validate_subdivision_postal_code", Args: []any{"US", "CA", "10001"}, Want: false},
		{Function: "address.by_subdivision", Args: []any{"br-sp"}, Want: "SP"},
		{Function: "search.subdivisions", Args: []any{"Tokyo"}, Want: []any{"JP-13"}},
		{Function: "search.subdivisions", Args: []any{"广东", []any{"CN"}}, Want: []any{"CN-GD"}},
		{Function: "search.subdivisions", Args: []any{"CA", []any{"US"}}, Want: []any{"US-CA"}},
	} {
		if !slices.ContainsFunc(cases, func(c testCase) bool { return reflect.DeepEqual(c, want) }) {
			t.Errorf("no exported case matches %+v", want)
		}
	}
	seen := map[string]bool{}
	for _, c := range cases {
		if c.Error != "" && c.Want != nil {
			t.Errorf("%s%v has both a result and an error", c.Function, c.Args)
		}
		seen[c.Function] = true
	}
	if len(seen) != 114 {
		t.Errorf("%d functions covered: %v", len(seen), seen)
	}
}

func TestTimezoneCasesFollowFromExport(t *testing.T) {
	members := exported(t)
	cat := decode[timezoneCatalog](t, members["timezones.json"])

	byID := make(map[string]exportedZone, len(cat.Zones))
	aliasToCanon := make(map[string]string)
	byCountry := make(map[string][]any)
	for _, z := range cat.Zones {
		byID[textfold.LowerASCII(string(z.ID))] = z
		for _, a := range z.Aliases {
			aliasToCanon[textfold.LowerASCII(a)] = string(z.ID)
		}
		for _, cc := range z.Countries {
			byCountry[string(cc)] = append(byCountry[string(cc)], string(z.ID))
		}
	}
	byWin := make(map[string]windowsZone, len(cat.Windows))
	for _, w := range cat.Windows {
		byWin[textfold.LowerASCII(w.Name)] = w
	}

	canonical := func(raw string) (string, bool) {
		k := textfold.LowerASCII(strings.TrimSpace(raw))
		if z, ok := byID[k]; ok {
			return string(z.ID), true
		}
		c, ok := aliasToCanon[k]
		return c, ok
	}

	checked := 0
	for _, c := range decode[[]testCase](t, members["conformance.json"]) {
		if !strings.HasPrefix(c.Function, "timezone.") {
			continue
		}
		checked++
		var got any
		switch c.Function {
		case "timezone.by_id":
			if z, ok := byID[textfold.LowerASCII(strings.TrimSpace(c.Args[0].(string)))]; ok {
				got = string(z.ID)
			}
		case "timezone.canonical", "timezone.resolve":
			if id, ok := canonical(c.Args[0].(string)); ok {
				got = id
			}
		case "timezone.is_alias":
			_, got = aliasToCanon[textfold.LowerASCII(strings.TrimSpace(c.Args[0].(string)))]
		case "timezone.aliases":
			out := []any{}
			if z, ok := byID[textfold.LowerASCII(strings.TrimSpace(c.Args[0].(string)))]; ok {
				for _, a := range z.Aliases {
					out = append(out, a)
				}
			}
			got = out
		case "timezone.countries_for":
			out := []any{}
			if z, ok := byID[textfold.LowerASCII(strings.TrimSpace(c.Args[0].(string)))]; ok {
				for _, cc := range z.Countries {
					out = append(out, string(cc))
				}
			}
			got = out
		case "timezone.by_country":
			cc := textfold.Code(c.Args[0].(string))
			if ids := byCountry[cc]; ids != nil {
				got = ids
			} else {
				got = []any{}
			}
		case "timezone.from_windows":
			if w, ok := byWin[textfold.LowerASCII(strings.TrimSpace(c.Args[0].(string)))]; ok {
				res := w.Default
				if len(c.Args) > 1 {
					if cc := choros.Alpha2(textfold.Code(c.Args[1].(string))); cc != "" {
						if override, ok := w.Territories[cc]; ok {
							res = override
						}
					}
				}
				got = string(res)
			}
		case "timezone.to_windows":
			raw := textfold.LowerASCII(strings.TrimSpace(c.Args[0].(string)))
			if raw == "utc" || raw == "etc/utc" {
				got = "UTC"
			} else if id, ok := canonical(c.Args[0].(string)); ok {
				if w := byID[textfold.LowerASCII(id)].Windows; w != "" {
					got = w
				}
			}
		case "timezone.nearest":
			lat, lon := c.Args[0].(float64), c.Args[1].(float64)
			if math.Abs(lat) <= 90 && math.Abs(lon) <= 180 {
				bestID := ""
				bestDist := math.MaxFloat64
				p := choros.Coordinates{Latitude: lat, Longitude: lon}
				for _, z := range cat.Zones {
					if d := p.DistanceKm(z.Coordinates); d < bestDist {
						bestDist = d
						bestID = string(z.ID)
					}
				}
				got = bestID
			}
		default:
			t.Fatalf("unhandled timezone function %s", c.Function)
		}
		if !reflect.DeepEqual(got, c.Want) {
			t.Errorf("%s%v = %#v, want %#v", c.Function, c.Args, got, c.Want)
		}
	}
	if checked < 100 {
		t.Errorf("only %d timezone cases checked", checked)
	}
}

func TestSearchCasesFollowFromExport(t *testing.T) {
	members := exported(t)

	type exportedNames struct {
		Countries []struct {
			Locale string
			Rows   []struct {
				Key   string
				Value namedata.CountryName
			}
		} `json:"countries"`
		Currencies []struct {
			Locale string
			Rows   []struct {
				Key   string
				Value string
			}
		} `json:"currencies"`
		Symbols []struct {
			Locale string
			Rows   []struct {
				Key   string
				Value string
			}
		} `json:"symbols"`
		TimezoneCities []struct {
			Locale string
			Rows   []struct {
				Key   string
				Value string
			}
		} `json:"timezone_cities"`
		Groups []struct {
			Locale string
			Rows   []struct {
				Key   string
				Value string
			}
		} `json:"groups"`
		Languages []struct {
			Locale string
			Rows   []struct {
				Key   string
				Value string
			}
		} `json:"languages"`
		Scripts []struct {
			Locale string
			Rows   []struct {
				Key   string
				Value string
			}
		} `json:"scripts"`
		NativeCountries []struct {
			Key   string
			Value string
		} `json:"native_countries"`
		NativeLanguages []struct {
			Key   string
			Value string
		} `json:"native_languages"`
	}

	countriesList := decode[[]choros.Country](t, members["countries.json"])
	currenciesList := decode[[]currency.Currency](t, members["currencies.json"])
	tzCat := decode[timezoneCatalog](t, members["timezones.json"])
	groupsList := decode[[]group.Group](t, members["groups.json"])
	locCat := decode[localeCatalog](t, members["locales.json"])
	namesCat := decode[exportedNames](t, members["names.json"])

	oneEdit := func(a, b string) bool {
		if len(a) > len(b)+utf8.UTFMax || len(b) > len(a)+utf8.UTFMax {
			return false
		}
		for a != "" && b != "" {
			x, i := utf8.DecodeRuneInString(a)
			y, j := utf8.DecodeRuneInString(b)
			if x != y {
				if a[i:] == b[j:] || a[i:] == b || a == b[j:] {
					return true
				}
				u, k := utf8.DecodeRuneInString(a[i:])
				v, l := utf8.DecodeRuneInString(b[j:])
				return k > 0 && l > 0 && x == v && y == u && a[i+k:] == b[j+l:]
			}
			a, b = a[i:], b[j:]
		}
		return utf8.RuneCountInString(a)+utf8.RuneCountInString(b) == 1
	}
	bestRank := func(q string, labels map[string]struct{}) int {
		word := " " + q
		length := utf8.RuneCountInString(q)
		best := 5
		for l := range labels {
			r := 5
			switch {
			case l == q:
				r = 0
			case strings.HasPrefix(l, q):
				r = 1
			case length >= 2 && strings.Contains(l, word):
				r = 2
			case length >= 3 && strings.Contains(l, q):
				r = 3
			case length >= 4 && oneEdit(q, l):
				r = 4
			}
			if r < best {
				best = r
				if best == 0 {
					return 0
				}
			}
		}
		return best
	}
	addWord := func(dst map[string]struct{}, raw string) {
		if s := textfold.Words(raw); s != "" {
			dst[s] = struct{}{}
		}
	}

	// Build country search indexes strictly from countries.json + names.json.
	byA2 := map[string]string{}
	byA3 := map[string]string{}
	byNum := map[string]string{}
	byIOC := map[string]string{}
	byFIFA := map[string]string{}
	byTLD := map[string]string{}
	byCC := map[string][]string{}
	countryLabels := map[string]map[string]struct{}{}
	for _, c := range countriesList {
		a2 := string(c.Alpha2)
		byA2[a2] = a2
		if c.Alpha3 != "" {
			byA3[string(c.Alpha3)] = a2
		}
		if c.Numeric != "" {
			byNum[string(c.Numeric)] = a2
		}
		if c.IOCCode != "" {
			byIOC[c.IOCCode] = a2
		}
		if c.FIFACode != "" {
			byFIFA[c.FIFACode] = a2
		}
		if c.TLD != "" {
			byTLD[c.TLD] = a2
		}
		for _, cc := range c.CallingCodes {
			byCC[string(cc)] = append(byCC[string(cc)], a2)
		}
		lbls := map[string]struct{}{}
		addWord(lbls, c.Name)
		addWord(lbls, c.OfficialName)
		addWord(lbls, c.Demonym)
		for _, alias := range c.Aliases {
			addWord(lbls, alias)
		}
		countryLabels[a2] = lbls
	}
	for _, row := range namesCat.NativeCountries {
		if lbls, ok := countryLabels[row.Key]; ok {
			addWord(lbls, row.Value)
		}
	}
	for _, loc := range namesCat.Countries {
		for _, row := range loc.Rows {
			if lbls, ok := countryLabels[row.Key]; ok {
				addWord(lbls, row.Value.Name)
				if row.Value.Alt != nil {
					addWord(lbls, row.Value.Alt.Short)
					addWord(lbls, row.Value.Alt.Variant)
				}
			}
		}
	}

	searchCountries := func(query string) []any {
		raw := strings.TrimSpace(query)
		if raw == "" {
			return []any{}
		}
		toAny := func(codes []string) []any {
			out := make([]any, len(codes))
			for i, c := range codes {
				out[i] = c
			}
			return out
		}
		if after, ok := strings.CutPrefix(raw, "+"); ok {
			codes := slices.Clone(byCC[after])
			slices.Sort(codes)
			return toAny(codes)
		}
		if strings.HasPrefix(raw, ".") {
			if a2, ok := byTLD[textfold.LowerASCII(raw)]; ok {
				return []any{a2}
			}
		} else {
			switch len(raw) {
			case 2:
				if a2, ok := byA2[textfold.UpperASCII(raw)]; ok {
					return []any{a2}
				}
			case 3:
				if raw[0] >= '0' && raw[0] <= '9' {
					if a2, ok := byNum[raw]; ok {
						return []any{a2}
					}
				} else {
					u := textfold.UpperASCII(raw)
					var matches, extras []string
					if a2, ok := byA3[u]; ok {
						matches = append(matches, a2)
					}
					for _, m := range []string{byIOC[u], byFIFA[u]} {
						if m != "" && !slices.Contains(matches, m) && !slices.Contains(extras, m) {
							extras = append(extras, m)
						}
					}
					slices.Sort(extras)
					matches = append(matches, extras...)
					if len(matches) > 0 {
						return toAny(matches)
					}
				}
			case 8:
				a, n := utf8.DecodeRuneInString(raw)
				b, _ := utf8.DecodeRuneInString(raw[n:])
				const regA = '🇦'
				if a >= regA && a < regA+26 && b >= regA && b < regA+26 {
					code := string([]rune{'A' + a - regA, 'A' + b - regA})
					if a2, ok := byA2[code]; ok {
						return []any{a2}
					}
				}
			}
		}
		q := textfold.Words(raw)
		if q == "" {
			return []any{}
		}
		type hit struct {
			code string
			rank int
		}
		var hits []hit
		for a2, lbls := range countryLabels {
			if r := bestRank(q, lbls); r < 5 {
				hits = append(hits, hit{a2, r})
			}
		}
		slices.SortFunc(hits, func(a, b hit) int {
			return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.code, b.code))
		})
		out := make([]any, len(hits))
		for i, h := range hits {
			out[i] = h.code
		}
		return out
	}

	// Build currency search indexes strictly from currencies.json + names.json.
	curByCode := map[string]currency.Currency{}
	curByNum := map[string]string{}
	curBySym := map[string][]string{}
	curBySymLower := map[string][]string{}
	curLabels := map[string]map[string]struct{}{}
	addSym := func(sym, code string) {
		if sym == "" {
			return
		}
		if !slices.Contains(curBySym[sym], code) {
			curBySym[sym] = append(curBySym[sym], code)
		}
		low := strings.ToLower(sym)
		if !slices.Contains(curBySymLower[low], code) {
			curBySymLower[low] = append(curBySymLower[low], code)
		}
	}
	for _, c := range currenciesList {
		code := string(c.Code)
		curByCode[code] = c
		if c.Numeric != "" {
			curByNum[c.Numeric] = code
		}
		lbls := map[string]struct{}{}
		addWord(lbls, c.Name)
		curLabels[code] = lbls
		addSym(c.Symbol, code)
	}
	for _, loc := range namesCat.Currencies {
		for _, row := range loc.Rows {
			if lbls, ok := curLabels[row.Key]; ok {
				addWord(lbls, row.Value)
			}
		}
	}
	for _, loc := range namesCat.Symbols {
		for _, row := range loc.Rows {
			if _, ok := curByCode[row.Key]; ok {
				addSym(row.Value, row.Key)
			}
		}
	}
	sortSyms := func(m map[string][]string) {
		for k, list := range m {
			slices.SortFunc(list, func(a, b string) int {
				return cmp.Or(cmp.Compare(len(curByCode[b].Countries), len(curByCode[a].Countries)), cmp.Compare(a, b))
			})
			m[k] = list
		}
	}
	sortSyms(curBySym)
	sortSyms(curBySymLower)

	searchCurrencies := func(query string) []any {
		raw := strings.TrimSpace(query)
		if raw == "" {
			return []any{}
		}
		if len(raw) == 3 {
			if raw[0] >= '0' && raw[0] <= '9' {
				if code, ok := curByNum[raw]; ok {
					return []any{code}
				}
			} else if _, ok := curByCode[textfold.UpperASCII(raw)]; ok {
				return []any{textfold.UpperASCII(raw)}
			}
		}
		codes := curBySym[raw]
		if len(codes) == 0 {
			codes = curBySymLower[strings.ToLower(raw)]
		}
		if len(codes) > 0 {
			out := make([]any, len(codes))
			for i, c := range codes {
				out[i] = c
			}
			return out
		}
		q := textfold.Words(raw)
		if q == "" {
			return []any{}
		}
		type hit struct {
			code   string
			rank   int
			active bool
		}
		var hits []hit
		for code, lbls := range curLabels {
			if r := bestRank(q, lbls); r < 5 {
				hits = append(hits, hit{code, r, len(curByCode[code].Countries) > 0})
			}
		}
		slices.SortFunc(hits, func(a, b hit) int {
			if c := cmp.Compare(a.rank, b.rank); c != 0 {
				return c
			}
			if a.active != b.active {
				if a.active {
					return -1
				}
				return 1
			}
			return cmp.Compare(a.code, b.code)
		})
		out := make([]any, len(hits))
		for i, h := range hits {
			out[i] = h.code
		}
		return out
	}

	// Build timezone search indexes strictly from timezones.json + countries.json + names.json.
	tzResolve := map[string]string{}
	tzLabels := map[string]map[string]struct{}{}
	tzCountries := map[string][]string{}
	addZoneLabels := func(dst map[string]struct{}, id string) {
		add := func(s string) {
			addWord(dst, strings.ReplaceAll(s, "_", " "))
		}
		add(id)
		parts := strings.Split(id, "/")
		if len(parts) >= 2 {
			add(parts[len(parts)-1])
		}
		if len(parts) >= 3 {
			add(parts[len(parts)-2] + " " + parts[len(parts)-1])
		}
	}
	for _, z := range tzCat.Zones {
		id := string(z.ID)
		tzResolve[textfold.LowerASCII(id)] = id
		for _, cc := range z.Countries {
			tzCountries[id] = append(tzCountries[id], string(cc))
		}
		lbls := map[string]struct{}{}
		addZoneLabels(lbls, id)
		for _, alias := range z.Aliases {
			tzResolve[textfold.LowerASCII(alias)] = id
			addZoneLabels(lbls, alias)
		}
		addWord(lbls, z.Comment)
		tzLabels[id] = lbls
	}
	for _, loc := range namesCat.TimezoneCities {
		for _, row := range loc.Rows {
			if lbls, ok := tzLabels[row.Key]; ok {
				addWord(lbls, row.Value)
			}
		}
	}

	searchTimezones := func(query string) []any {
		raw := strings.TrimSpace(query)
		if raw == "" {
			return []any{}
		}
		if id, ok := tzResolve[textfold.LowerASCII(raw)]; ok {
			return []any{id}
		}
		q := textfold.Words(raw)
		if q == "" {
			return []any{}
		}
		type hit struct {
			id   string
			rank int
		}
		var hits []hit
		for id, lbls := range tzLabels {
			r := bestRank(q, lbls)
			if r == 5 {
				sec := 5
				for _, cc := range tzCountries[id] {
					if sr := bestRank(q, countryLabels[cc]); sr < sec {
						sec = sr
						if sec == 0 {
							break
						}
					}
				}
				r = 5 + sec
			}
			if r < 10 {
				hits = append(hits, hit{id, r})
			}
		}
		slices.SortFunc(hits, func(a, b hit) int {
			return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.id, b.id))
		})
		out := make([]any, len(hits))
		for i, h := range hits {
			out[i] = h.id
		}
		return out
	}

	// Build language, script, and group search indexes strictly from locales.json, groups.json, and names.json.
	langByCode := map[string]string{}
	langLabels := map[string]map[string]struct{}{}
	for _, l := range locCat.Languages {
		code := string(l.Code)
		langByCode[code] = code
		lbls := map[string]struct{}{}
		addWord(lbls, l.Name)
		langLabels[code] = lbls
	}
	maps.Copy(langByCode, locCat.LanguageAliases)
	for _, row := range namesCat.NativeLanguages {
		if lbls, ok := langLabels[row.Key]; ok {
			addWord(lbls, row.Value)
		}
	}
	for _, loc := range namesCat.Languages {
		for _, row := range loc.Rows {
			if lbls, ok := langLabels[row.Key]; ok {
				addWord(lbls, row.Value)
			}
		}
	}
	searchLanguages := func(query string) []any {
		raw := strings.TrimSpace(query)
		if raw == "" {
			return []any{}
		}
		if len(raw) == 2 || len(raw) == 3 {
			if code, ok := langByCode[textfold.LowerASCII(raw)]; ok {
				return []any{code}
			}
		}
		q := textfold.Words(raw)
		if q == "" {
			return []any{}
		}
		type hit struct {
			code string
			rank int
		}
		var hits []hit
		for code, lbls := range langLabels {
			if r := bestRank(q, lbls); r < 5 {
				hits = append(hits, hit{code, r})
			}
		}
		slices.SortFunc(hits, func(a, b hit) int {
			return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(len(a.code), len(b.code)), cmp.Compare(a.code, b.code))
		})
		out := make([]any, len(hits))
		for i, h := range hits {
			out[i] = h.code
		}
		return out
	}

	scriptByCode := map[string]string{}
	scriptLabels := map[string]map[string]struct{}{}
	for _, sc := range locCat.Scripts {
		code := string(sc.Code)
		scriptByCode[code] = code
		lbls := map[string]struct{}{}
		addWord(lbls, sc.Name)
		scriptLabels[code] = lbls
	}
	for _, loc := range namesCat.Scripts {
		for _, row := range loc.Rows {
			if lbls, ok := scriptLabels[row.Key]; ok {
				addWord(lbls, row.Value)
			}
		}
	}
	searchScripts := func(query string) []any {
		raw := strings.TrimSpace(query)
		if raw == "" {
			return []any{}
		}
		if len(raw) == 4 {
			if code, ok := scriptByCode[textfold.TitleCaseASCII(raw)]; ok {
				return []any{code}
			}
		}
		q := textfold.Words(raw)
		if q == "" {
			return []any{}
		}
		type hit struct {
			code string
			rank int
		}
		var hits []hit
		for code, lbls := range scriptLabels {
			if r := bestRank(q, lbls); r < 5 {
				hits = append(hits, hit{code, r})
			}
		}
		slices.SortFunc(hits, func(a, b hit) int {
			return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.code, b.code))
		})
		out := make([]any, len(hits))
		for i, h := range hits {
			out[i] = h.code
		}
		return out
	}

	groupByCode := map[string]string{}
	groupLabels := map[string]map[string]struct{}{}
	for _, g := range groupsList {
		code := string(g.Code)
		groupByCode[code] = code
		lbls := map[string]struct{}{}
		addWord(lbls, code)
		addWord(lbls, g.Name)
		addWord(lbls, string(g.Category))
		groupLabels[code] = lbls
	}
	for _, loc := range namesCat.Groups {
		for _, row := range loc.Rows {
			if lbls, ok := groupLabels[row.Key]; ok {
				addWord(lbls, row.Value)
			}
		}
	}
	searchGroups := func(query string) []any {
		raw := strings.TrimSpace(query)
		if raw == "" {
			return []any{}
		}
		if code, ok := groupByCode[textfold.Code(raw)]; ok {
			return []any{code}
		}
		q := textfold.Words(raw)
		if q == "" {
			return []any{}
		}
		type hit struct {
			code string
			rank int
		}
		var hits []hit
		for code, lbls := range groupLabels {
			if r := bestRank(q, lbls); r < 5 {
				hits = append(hits, hit{code, r})
			}
		}
		slices.SortFunc(hits, func(a, b hit) int {
			return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.code, b.code))
		})
		out := make([]any, len(hits))
		for i, h := range hits {
			out[i] = h.code
		}
		return out
	}

	checked := 0
	for _, c := range decode[[]testCase](t, members["conformance.json"]) {
		if !strings.HasPrefix(c.Function, "search.") {
			continue
		}
		checked++
		var got []any
		switch c.Function {
		case "search.countries":
			got = searchCountries(c.Args[0].(string))
		case "search.currencies":
			got = searchCurrencies(c.Args[0].(string))
		case "search.timezones":
			got = searchTimezones(c.Args[0].(string))
		case "search.languages":
			got = searchLanguages(c.Args[0].(string))
		case "search.scripts":
			got = searchScripts(c.Args[0].(string))
		case "search.groups":
			got = searchGroups(c.Args[0].(string))
		case "search.subdivisions":
			continue
		default:
			t.Fatalf("unhandled search function %s", c.Function)
		}
		if !reflect.DeepEqual(got, c.Want) {
			t.Errorf("%s(%q) = %#v, want %#v", c.Function, c.Args[0], got, c.Want)
		}
	}
	if checked < 180 {
		t.Errorf("only %d search cases checked", checked)
	}
}

func TestGeoCasesFollowFromExport(t *testing.T) {
	members := exported(t)
	geoCat := decode[geoCatalog](t, members["geo.json"])
	countriesList := decode[[]exportedCountry](t, members["countries.json"])

	byCode := make(map[string]exportedCountry, len(countriesList))
	for _, c := range countriesList {
		byCode[string(c.Alpha2)] = c
	}
	landlocked := make(map[string]bool, len(geoCat.Landlocked))
	for _, cc := range geoCat.Landlocked {
		landlocked[string(cc)] = true
	}

	checked := 0
	for _, c := range decode[[]testCase](t, members["conformance.json"]) {
		if !strings.HasPrefix(c.Function, "geo.") {
			continue
		}
		checked++
		var got any
		switch c.Function {
		case "geo.neighbors":
			k := choros.Alpha2(textfold.Code(c.Args[0].(string)))
			out := make([]any, len(geoCat.Borders[k]))
			for i, cc := range geoCat.Borders[k] {
				out[i] = string(cc)
			}
			got = out
		case "geo.has_land_borders":
			k := choros.Alpha2(textfold.Code(c.Args[0].(string)))
			got = len(geoCat.Borders[k]) > 0
		case "geo.is_landlocked":
			got = landlocked[textfold.Code(c.Args[0].(string))]
		case "geo.shares_border":
			a := choros.Alpha2(textfold.Code(c.Args[0].(string)))
			b := choros.Alpha2(textfold.Code(c.Args[1].(string)))
			got = slices.Contains(geoCat.Borders[a], b)
		case "geo.landlocked":
			out := make([]any, len(geoCat.Landlocked))
			for i, cc := range geoCat.Landlocked {
				out[i] = string(cc)
			}
			got = out
		case "geo.distance_km", "geo.distance_miles", "geo.bearing":
			ca, okA := byCode[textfold.Code(c.Args[0].(string))]
			cb, okB := byCode[textfold.Code(c.Args[1].(string))]
			if okA && okB && ca.Coordinates != nil && cb.Coordinates != nil {
				switch c.Function {
				case "geo.distance_km":
					got = ca.Coordinates.DistanceKm(*cb.Coordinates)
				case "geo.distance_miles":
					got = ca.Coordinates.DistanceMiles(*cb.Coordinates)
				case "geo.bearing":
					got = ca.Coordinates.Bearing(*cb.Coordinates)
				}
			}
		case "geo.nearest":
			lat, lon := c.Args[0].(float64), c.Args[1].(float64)
			if math.Abs(lat) <= 90 && math.Abs(lon) <= 180 {
				p := choros.Coordinates{Latitude: lat, Longitude: lon}
				best := ""
				bestDist := math.MaxFloat64
				for _, entry := range countriesList {
					if entry.Coordinates == nil {
						continue
					}
					if d := p.DistanceKm(*entry.Coordinates); d < bestDist {
						bestDist = d
						best = string(entry.Alpha2)
					}
				}
				got = best
			}
		default:
			t.Fatalf("unhandled geo function %s", c.Function)
		}
		if !reflect.DeepEqual(got, c.Want) {
			t.Errorf("%s%v = %#v, want %#v", c.Function, c.Args, got, c.Want)
		}
	}
	if checked < 70 {
		t.Errorf("only %d geo cases checked", checked)
	}
}

func TestHistoricCasesFollowFromExport(t *testing.T) {
	members := exported(t)
	all := decode[[]historic.Country](t, members["historic.json"])
	byCode := make(map[string]historic.Country, len(all))
	byFormer := make(map[string][]any)
	bySucc := make(map[string][]any)
	for _, h := range all {
		byCode[string(h.Code)] = h
		byFormer[h.Alpha2] = append(byFormer[h.Alpha2], string(h.Code))
		for _, succ := range h.Successors {
			bySucc[string(succ)] = append(bySucc[string(succ)], string(h.Code))
		}
	}

	checked := 0
	for _, c := range decode[[]testCase](t, members["conformance.json"]) {
		if !strings.HasPrefix(c.Function, "historic.") {
			continue
		}
		checked++
		var got any
		switch c.Function {
		case "historic.by_code":
			if h, ok := byCode[textfold.Code(c.Args[0].(string))]; ok {
				got = string(h.Code)
			}
		case "historic.by_former_alpha2":
			if list := byFormer[textfold.Code(c.Args[0].(string))]; list != nil {
				got = list
			} else {
				got = []any{}
			}
		case "historic.by_successor":
			if list := bySucc[textfold.Code(c.Args[0].(string))]; list != nil {
				got = list
			} else {
				got = []any{}
			}
		default:
			t.Fatalf("unhandled historic function %s", c.Function)
		}
		if !reflect.DeepEqual(got, c.Want) {
			t.Errorf("%s%v = %#v, want %#v", c.Function, c.Args, got, c.Want)
		}
	}
	if checked < 40 {
		t.Errorf("only %d historic cases checked", checked)
	}
}

func TestPreferencesCasesFollowFromExport(t *testing.T) {
	members := exported(t)
	all := decode[[]exportedPreference](t, members["preferences.json"])
	parseWeekday := func(name string) time.Weekday {
		for wd := time.Sunday; wd <= time.Saturday; wd++ {
			if weekdayName(wd) == name {
				return wd
			}
		}
		t.Fatalf("unknown weekday %q", name)
		return time.Sunday
	}
	byCountry := make(map[string]exportedPreference, len(all))
	for _, p := range all {
		byCountry[string(p.Country)] = p
	}
	isWeekend := func(country string, d time.Time) bool {
		start, end := time.Saturday, time.Sunday
		if p, ok := byCountry[textfold.Code(country)]; ok {
			start = parseWeekday(p.WeekendStart)
			end = parseWeekday(p.WeekendEnd)
		}
		length := int((end-start+7)%7) + 1
		return int((d.Weekday()-start+7)%7) < length
	}
	at := func(s string) time.Time {
		d, err := time.Parse(time.DateOnly, s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	checked := 0
	for _, c := range decode[[]testCase](t, members["conformance.json"]) {
		if !strings.HasPrefix(c.Function, "preferences.") {
			continue
		}
		checked++
		var got any
		switch c.Function {
		case "preferences.by_country":
			if p, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				got = string(p.Country)
			}
		case "preferences.is_weekend":
			got = isWeekend(c.Args[0].(string), at(c.Args[1].(string)))
		case "preferences.is_business_day":
			got = !isWeekend(c.Args[0].(string), at(c.Args[1].(string)))
		case "preferences.next_business_day":
			d := at(c.Args[1].(string)).AddDate(0, 0, 1)
			for isWeekend(c.Args[0].(string), d) {
				d = d.AddDate(0, 0, 1)
			}
			got = day(d)
		case "preferences.add_business_days":
			d, n := at(c.Args[1].(string)), int(c.Args[2].(float64))
			step := 1
			if n < 0 {
				step = -1
			}
			for n != 0 {
				d = d.AddDate(0, 0, step)
				if !isWeekend(c.Args[0].(string), d) {
					n -= step
				}
			}
			got = day(d)
		case "preferences.business_days_between":
			a, b := at(c.Args[1].(string)), at(c.Args[2].(string))
			sign := 1.0
			if b.Before(a) {
				a, b, sign = b, a, -1.0
			}
			total := 0.0
			for d := a; d.Before(b); d = d.AddDate(0, 0, 1) {
				if !isWeekend(c.Args[0].(string), d) {
					total++
				}
			}
			got = sign * total
		default:
			t.Fatalf("unhandled preferences function %s", c.Function)
		}
		if !reflect.DeepEqual(got, c.Want) {
			t.Errorf("%s%v = %#v, want %#v", c.Function, c.Args, got, c.Want)
		}
	}
	if checked < 250 {
		t.Errorf("only %d preferences cases checked", checked)
	}
}

func TestTravelCasesFollowFromExport(t *testing.T) {
	members := exported(t)
	cat := decode[travelCatalog](t, members["travel.json"])
	byCountry := make(map[string]exportedTravelInfo, len(cat.Countries))
	byDriving := make(map[string][]any)
	byPlug := make(map[string][]any)
	for _, info := range cat.Countries {
		cc := string(info.Country)
		byCountry[cc] = info
		if info.DrivingSide != "" {
			byDriving[string(info.DrivingSide)] = append(byDriving[string(info.DrivingSide)], cc)
		}
		for _, pt := range info.PlugTypes {
			byPlug[string(pt)] = append(byPlug[string(pt)], cc)
		}
	}
	plugByType := make(map[string]exportedPlugInfo, len(cat.Plugs))
	for _, p := range cat.Plugs {
		plugByType[string(p.Type)] = p
	}
	socketByType := make(map[string]exportedSocketInfo, len(cat.Sockets))
	for _, s := range cat.Sockets {
		socketByType[string(s.Type)] = s
	}

	checked := 0
	for _, c := range decode[[]testCase](t, members["conformance.json"]) {
		if !strings.HasPrefix(c.Function, "travel.") {
			continue
		}
		checked++
		var got any
		switch c.Function {
		case "travel.by_country":
			if info, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				got = string(info.Country)
			}
		case "travel.by_driving_side":
			k := textfold.LowerASCII(strings.TrimSpace(c.Args[0].(string)))
			if list := byDriving[k]; list != nil {
				got = list
			} else {
				got = []any{}
			}
		case "travel.by_plug_type":
			k := textfold.Code(c.Args[0].(string))
			if list := byPlug[k]; list != nil {
				got = list
			} else {
				got = []any{}
			}
		case "travel.plug_details":
			if p, ok := plugByType[textfold.Code(c.Args[0].(string))]; ok {
				got = string(p.Type)
			}
		case "travel.plug_description":
			if p, ok := plugByType[textfold.Code(c.Args[0].(string))]; ok {
				lang := strings.TrimSpace(c.Args[1].(string))
				if i := strings.IndexAny(lang, "-_"); i >= 0 {
					lang = lang[:i]
				}
				if d, ok := p.Descriptions[textfold.LowerASCII(lang)]; ok {
					got = d
				}
			}
		case "travel.socket_details":
			if s, ok := socketByType[textfold.Code(c.Args[0].(string))]; ok {
				accepts := make([]any, len(s.Accepts))
				for i, p := range s.Accepts {
					accepts[i] = string(p)
				}
				vdep := make([]any, len(s.VariantDependent))
				for i, p := range s.VariantDependent {
					vdep[i] = string(p)
				}
				got = map[string]any{"accepts": accepts, "variant_dependent": vdep}
			}
		case "travel.is_emergency_number":
			matched := false
			if info, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok && info.EmergencyPattern != "" {
				raw := c.Args[1].(string)
				var digits strings.Builder
				valid := true
				for i := range len(raw) {
					ch := raw[i]
					if ch >= '0' && ch <= '9' {
						digits.WriteByte(ch)
					} else if ch != ' ' && ch != '-' && ch != '\t' {
						valid = false
						break
					}
				}
				if valid && digits.Len() > 0 {
					re := regexp.MustCompile("^(?:" + info.EmergencyPattern + ")$")
					matched = re.MatchString(digits.String())
				}
			}
			got = matched
		case "travel.electrical_supplies":
			out := []any{}
			if info, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				for _, sup := range info.ElectricalSupplies {
					out = append(out, []any{float64(sup.Voltage), float64(sup.Frequency)})
				}
			}
			got = out
		case "travel.plug_usages":
			out := []any{}
			if info, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				for _, u := range info.PlugUsages {
					out = append(out, []any{string(u.Type), string(u.Status)})
				}
			}
			got = out
		default:
			t.Fatalf("unhandled travel function %s", c.Function)
		}
		if !reflect.DeepEqual(got, c.Want) {
			t.Errorf("%s%v = %#v, want %#v", c.Function, c.Args, got, c.Want)
		}
	}
	if checked < 100 {
		t.Errorf("only %d travel cases checked", checked)
	}
}

func TestPhoneCasesFollowFromExport(t *testing.T) {
	members := exported(t)
	all := decode[[]exportedPhone](t, members["phone.json"])

	byCountry := make(map[string]exportedPhone, len(all))
	byCCMain := make(map[string][]string)
	byCCOther := make(map[string][]string)
	for _, entry := range all {
		cc := string(entry.Country)
		byCountry[cc] = entry
		if entry.MainCountry {
			byCCMain[string(entry.CallingCode)] = append(byCCMain[string(entry.CallingCode)], cc)
		} else {
			byCCOther[string(entry.CallingCode)] = append(byCCOther[string(entry.CallingCode)], cc)
		}
	}
	byCC := make(map[string][]string)
	for k, v := range byCCMain {
		byCC[k] = append(byCC[k], v...)
	}
	for k, v := range byCCOther {
		byCC[k] = append(byCC[k], v...)
	}

	reCache := map[string]*regexp.Regexp{}
	compile := func(pat string) *regexp.Regexp {
		if re, ok := reCache[pat]; ok {
			return re
		}
		re := regexp.MustCompile(pat)
		reCache[pat] = re
		return re
	}
	matchFull := func(pat, s string) bool {
		return compile("^(?:" + pat + ")$").MatchString(s)
	}
	matchPrefix := func(pat, s string) bool {
		return compile("^(?:" + pat + ")").MatchString(s)
	}
	matchNat := func(e exportedPhone, nat string) bool {
		if len(e.NationalLengths) > 0 && !slices.Contains(e.NationalLengths, len(nat)) {
			return false
		}
		if e.NationalPattern == "" {
			return len(nat) > 0
		}
		return matchFull(e.NationalPattern, nat)
	}
	normalizeNat := func(e exportedPhone, raw string) (string, bool) {
		digits, ok := textfold.Digits(raw)
		if !ok || digits == "" {
			return "", false
		}
		if matchNat(e, digits) {
			return digits, true
		}
		if e.NationalPrefixRule != nil {
			re := compile("^(?:" + e.NationalPrefixRule.Pattern + ")")
			if m := re.FindStringSubmatchIndex(digits); len(m) >= 2 && m[0] == 0 && m[1] > 0 {
				var repl []byte
				if e.NationalPrefixRule.Transform != "" {
					for i := 2; i+1 < len(m); i += 2 {
						if m[i] >= 0 {
							repl = re.ExpandString(nil, e.NationalPrefixRule.Transform, digits, m)
							break
						}
					}
				}
				cand := string(repl) + digits[m[1]:]
				if matchNat(e, cand) {
					return cand, true
				}
			}
		}
		if e.NationalPrefix != "" {
			if stripped, found := strings.CutPrefix(digits, e.NationalPrefix); found && matchNat(e, stripped) {
				return stripped, true
			}
		}
		return "", false
	}
	classifyDigits := func(e exportedPhone, digits string) string {
		if !matchNat(e, digits) || e.Types == nil {
			return ""
		}
		tp := e.Types
		for _, pair := range [][2]string{
			{"premium_rate", tp.PremiumRate},
			{"toll_free", tp.TollFree},
			{"shared_cost", tp.SharedCost},
			{"voip", tp.VoIP},
			{"personal_number", tp.PersonalNumber},
			{"pager", tp.Pager},
			{"uan", tp.UAN},
			{"voicemail", tp.Voicemail},
		} {
			if pair[1] != "" && matchFull(pair[1], digits) {
				return pair[0]
			}
		}
		isFixed := tp.FixedLine != "" && matchFull(tp.FixedLine, digits)
		isMobile := tp.Mobile != "" && matchFull(tp.Mobile, digits)
		switch {
		case isFixed && isMobile:
			return "fixed_or_mobile"
		case isFixed:
			return "fixed_line"
		case isMobile:
			return "mobile"
		default:
			return ""
		}
	}
	matchFmt := func(e exportedPhone, digits string) (exportedPhoneFormat, *regexp.Regexp, bool) {
		rules := e.Formats
		if len(rules) == 0 {
			if list := byCC[string(e.CallingCode)]; len(list) > 0 {
				rules = byCountry[list[0]].Formats
			}
		}
		for _, r := range rules {
			if r.LeadingDigits != "" && !matchPrefix(r.LeadingDigits, digits) {
				continue
			}
			re := compile("^(?:" + r.Pattern + ")$")
			if re.MatchString(digits) {
				return r, re, true
			}
		}
		return exportedPhoneFormat{}, nil, false
	}

	type parsedNum struct {
		country string
		e164    string
		typ     string
	}
	parseE164Cands := func(raw string) ([]parsedNum, bool) {
		s := strings.TrimSpace(raw)
		rest, ok := strings.CutPrefix(s, "+")
		if !ok {
			return nil, false
		}
		digits, ok := textfold.Digits(rest)
		if !ok || len(digits) < 4 || len(digits) > 15 {
			return nil, false
		}
		var cc string
		var list []string
		for l := 1; l <= 3 && l < len(digits); l++ {
			if cands := byCC[digits[:l]]; len(cands) > 0 {
				cc = digits[:l]
				list = cands
				break
			}
		}
		if len(list) == 0 {
			return nil, false
		}
		nat := digits[len(cc):]
		var leading, specific, general []parsedNum
		for _, a2 := range list {
			e := byCountry[a2]
			if !matchNat(e, nat) {
				continue
			}
			n := parsedNum{a2, "+" + digits, classifyDigits(e, nat)}
			switch {
			case e.LeadingDigits != "" && matchPrefix(e.LeadingDigits, nat):
				leading = append(leading, n)
			case e.SpecificPattern != "" && matchFull(e.SpecificPattern, nat):
				specific = append(specific, n)
			default:
				general = append(general, n)
			}
		}
		if len(leading) > 0 {
			return append(leading, specific...), true
		}
		if len(specific) > 0 {
			return specific, true
		}
		if len(general) > 0 {
			return general, true
		}
		return nil, false
	}

	checked := 0
	for _, c := range decode[[]testCase](t, members["conformance.json"]) {
		if !strings.HasPrefix(c.Function, "phone.") {
			continue
		}
		checked++
		var got any
		var gotErr string
		switch c.Function {
		case "phone.by_country":
			if e, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				got = string(e.Country)
			}
		case "phone.validate_national":
			e, ok := byCountry[textfold.Code(c.Args[0].(string))]
			if ok {
				_, ok = normalizeNat(e, c.Args[1].(string))
			}
			got = ok
		case "phone.classify":
			if e, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				if nat, ok := normalizeNat(e, c.Args[1].(string)); ok {
					got = classifyDigits(e, nat)
				} else {
					got = ""
				}
			} else {
				got = ""
			}
		case "phone.format_e164":
			if e, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok && e.CallingCode != "" {
				if nat, ok := normalizeNat(e, c.Args[1].(string)); ok && len(e.CallingCode)+len(nat) >= 4 && len(e.CallingCode)+len(nat) <= 15 {
					got = "+" + string(e.CallingCode) + nat
				}
			}
		case "phone.format_national":
			if e, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				if nat, ok := normalizeNat(e, c.Args[1].(string)); ok {
					r, re, found := matchFmt(e, nat)
					if !found || r.Format == "" {
						got = e.NationalPrefix + nat
					} else {
						tmpl := r.Format
						if r.NationalPrefixRule != "" {
							for i := 0; i+1 < len(tmpl); i++ {
								if tmpl[i] == '$' && tmpl[i+1] >= '1' && tmpl[i+1] <= '9' {
									exp := strings.ReplaceAll(r.NationalPrefixRule, "$NP", e.NationalPrefix)
									exp = strings.ReplaceAll(exp, "$FG", "${"+tmpl[i+1:i+2]+"}")
									tmpl = tmpl[:i] + exp + tmpl[i+2:]
									break
								}
							}
						}
						got = re.ReplaceAllString(nat, tmpl)
					}
				}
			}
		case "phone.format_international":
			if e, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				if nat, ok := normalizeNat(e, c.Args[1].(string)); ok && len(e.CallingCode)+len(nat) >= 4 && len(e.CallingCode)+len(nat) <= 15 {
					r, re, found := matchFmt(e, nat)
					if !found || r.IntlFormat == "NA" {
						got = "+" + string(e.CallingCode) + " " + nat
					} else {
						tmpl := r.IntlFormat
						if tmpl == "" {
							tmpl = r.Format
						}
						if tmpl == "" {
							got = "+" + string(e.CallingCode) + " " + nat
						} else {
							got = "+" + string(e.CallingCode) + " " + re.ReplaceAllString(nat, tmpl)
						}
					}
				}
			}
		case "phone.format_dialing":
			from, okF := byCountry[textfold.Code(c.Args[0].(string))]
			to, okT := byCountry[textfold.Code(c.Args[1].(string))]
			if okF && okT {
				if nat, ok := normalizeNat(to, c.Args[2].(string)); ok {
					if from.Country == to.Country || (from.CallingCode != "" && from.CallingCode == to.CallingCode) {
						got = from.NationalPrefix + nat
					} else if from.InternationalPrefix != "" && to.CallingCode != "" && len(to.CallingCode)+len(nat) >= 4 && len(to.CallingCode)+len(nat) <= 15 {
						got = from.InternationalPrefix + string(to.CallingCode) + nat
					}
				}
			}
		case "phone.validate_e164":
			_, got = parseE164Cands(c.Args[0].(string))
		case "phone.parse_e164":
			if cands, ok := parseE164Cands(c.Args[0].(string)); ok {
				got = map[string]any{"country": cands[0].country, "e164": cands[0].e164, "type": cands[0].typ}
			} else {
				gotErr = invalidNumber
			}
		case "phone.parse_e164_candidates":
			if cands, ok := parseE164Cands(c.Args[0].(string)); ok {
				out := make([]any, len(cands))
				for i, cand := range cands {
					out[i] = cand.country
				}
				got = out
			} else {
				gotErr = invalidNumber
			}
		case "phone.parse", "phone.parse_with_extension", "phone.rfc3966":
			// Verified directly via TestKnownCases and Go phone tests; skip duplicating full RFC 3966 parser here.
			continue
		default:
			t.Fatalf("unhandled phone function %s", c.Function)
		}
		if gotErr != c.Error || (gotErr == "" && !reflect.DeepEqual(got, c.Want)) {
			t.Errorf("%s%v = (%#v, %q), want (%#v, %q)", c.Function, c.Args, got, gotErr, c.Want, c.Error)
		}
	}
	if checked < 250 {
		t.Errorf("only %d phone cases checked", checked)
	}
}

func TestAddressAndSubdivisionSearchFollowFromExport(t *testing.T) {
	members := exported(t)
	addrCat := decode[addressCatalog](t, members["address.json"])
	subsList := decode[[]subdivision.Subdivision](t, members["subdivisions.json"])

	byCountry := make(map[string]address.Format, len(addrCat.Formats))
	for _, f := range addrCat.Formats {
		byCountry[string(f.Country)] = f
	}
	bySubCode := make(map[string]address.SubdivisionFormat)
	for _, list := range addrCat.Subdivisions {
		for _, sub := range list {
			if sub.Code != "" {
				bySubCode[string(sub.Code)] = sub
			}
		}
	}

	subByCode := make(map[string]subdivision.Subdivision, len(subsList))
	subLabels := make(map[string]map[string]struct{}, len(subsList))
	addWord := func(dst map[string]struct{}, raw string) {
		if s := textfold.Words(raw); s != "" {
			dst[s] = struct{}{}
		}
	}
	for _, sub := range subsList {
		code := string(sub.Code)
		subByCode[code] = sub
		lbls := map[string]struct{}{}
		addWord(lbls, sub.Name)
		if before, rest, ok := strings.Cut(sub.Name, "["); ok {
			addWord(lbls, before)
			if alt, _, ok := strings.Cut(rest, "]"); ok {
				addWord(lbls, alt)
			}
		}
		if before, _, ok := strings.Cut(sub.Name, ","); ok {
			addWord(lbls, before)
		}
		if extra, ok := bySubCode[code]; ok {
			addWord(lbls, extra.Name)
			addWord(lbls, extra.LatinName)
		}
		subLabels[code] = lbls
	}

	oneEdit := func(a, b string) bool {
		if len(a) > len(b)+utf8.UTFMax || len(b) > len(a)+utf8.UTFMax {
			return false
		}
		for a != "" && b != "" {
			x, i := utf8.DecodeRuneInString(a)
			y, j := utf8.DecodeRuneInString(b)
			if x != y {
				if a[i:] == b[j:] || a[i:] == b || a == b[j:] {
					return true
				}
				u, k := utf8.DecodeRuneInString(a[i:])
				v, l := utf8.DecodeRuneInString(b[j:])
				return k > 0 && l > 0 && x == v && y == u && a[i+k:] == b[j+l:]
			}
			a, b = a[i:], b[j:]
		}
		return utf8.RuneCountInString(a)+utf8.RuneCountInString(b) == 1
	}
	bestRank := func(q string, labels map[string]struct{}) int {
		word := " " + q
		length := utf8.RuneCountInString(q)
		best := 5
		for l := range labels {
			r := 5
			switch {
			case l == q:
				r = 0
			case strings.HasPrefix(l, q):
				r = 1
			case length >= 2 && strings.Contains(l, word):
				r = 2
			case length >= 3 && strings.Contains(l, q):
				r = 3
			case length >= 4 && oneEdit(q, l):
				r = 4
			}
			if r < best {
				best = r
				if best == 0 {
					return 0
				}
			}
		}
		return best
	}

	reCache := map[string]*regexp.Regexp{}
	compile := func(pat string) *regexp.Regexp {
		if re, ok := reCache[pat]; ok {
			return re
		}
		re := regexp.MustCompile(pat)
		reCache[pat] = re
		return re
	}
	lookupSub := func(country choros.Alpha2, state string) (address.SubdivisionFormat, bool) {
		list := addrCat.Subdivisions[country]
		trimmed := strings.TrimSpace(state)
		if len(list) == 0 || trimmed == "" {
			return address.SubdivisionFormat{}, false
		}
		upper := strings.ToUpper(trimmed)
		for _, sub := range list {
			if sub.Key == trimmed || strings.ToUpper(sub.Key) == upper {
				return sub, true
			}
			if sub.Code != "" {
				cs := string(sub.Code)
				if cs == upper {
					return sub, true
				}
				if _, suffix, ok := strings.Cut(cs, "-"); ok && suffix == upper {
					return sub, true
				}
			}
		}
		folded := textfold.Fold(trimmed)
		if folded == "" {
			return address.SubdivisionFormat{}, false
		}
		for _, sub := range list {
			if (sub.Name != "" && textfold.Fold(sub.Name) == folded) ||
				(sub.LatinName != "" && textfold.Fold(sub.LatinName) == folded) {
				return sub, true
			}
		}
		return address.SubdivisionFormat{}, false
	}

	checked := 0
	for _, c := range decode[[]testCase](t, members["conformance.json"]) {
		if !strings.HasPrefix(c.Function, "address.") && c.Function != "search.subdivisions" {
			continue
		}
		checked++
		var got any
		switch c.Function {
		case "address.by_country":
			if f, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				got = string(f.Country)
			}
		case "address.requires_field":
			if f, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				got = slices.Contains(f.Required, address.Field(c.Args[1].(string)))
			} else {
				got = false
			}
		case "address.subdivisions":
			out := []any{}
			if f, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok {
				for _, sub := range addrCat.Subdivisions[f.Country] {
					out = append(out, sub.Key)
				}
			}
			got = out
		case "address.by_subdivision":
			if sub, ok := bySubCode[textfold.Code(c.Args[0].(string))]; ok {
				got = sub.Key
			}
		case "address.validate_postal_code":
			valid := false
			if f, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok && f.PostalCodePattern != "" {
				norm := textfold.Code(c.Args[1].(string))
				valid = norm != "" && compile("^(?:"+f.PostalCodePattern+")$").MatchString(norm)
			}
			got = valid
		case "address.validate_subdivision_postal_code":
			valid := false
			if f, ok := byCountry[textfold.Code(c.Args[0].(string))]; ok && f.PostalCodePattern != "" {
				norm := textfold.Code(c.Args[2].(string))
				if norm != "" && compile("^(?:"+f.PostalCodePattern+")$").MatchString(norm) {
					sub, found := lookupSub(f.Country, c.Args[1].(string))
					valid = !found || sub.PostalCodePattern == "" || compile("^(?:"+sub.PostalCodePattern+")").MatchString(norm)
				}
			}
			got = valid
		case "address.render", "address.render_latin", "address.validate":
			continue
		case "search.subdivisions":
			raw := strings.TrimSpace(c.Args[0].(string))
			var filter []string
			if len(c.Args) > 1 {
				for _, item := range c.Args[1].([]any) {
					cc := textfold.Code(item.(string))
					if choros.Alpha2(cc).IsValid() && !slices.Contains(filter, cc) {
						filter = append(filter, cc)
					}
				}
				if len(filter) == 0 {
					got = []any{}
					break
				}
			}
			if raw == "" {
				got = []any{}
				break
			}
			if sub, ok := subByCode[textfold.Code(raw)]; ok {
				if len(filter) == 0 || slices.Contains(filter, string(sub.Country)) {
					got = []any{string(sub.Code)}
				} else {
					got = []any{}
				}
				break
			}
			if len(filter) > 0 && !strings.Contains(raw, "-") {
				upper := textfold.UpperASCII(raw)
				var exact []string
				for _, cc := range filter {
					if sub, ok := subByCode[cc+"-"+upper]; ok {
						exact = append(exact, string(sub.Code))
					}
				}
				if len(exact) > 0 {
					slices.Sort(exact)
					out := make([]any, len(exact))
					for i, code := range exact {
						out[i] = code
					}
					got = out
					break
				}
			}
			q := textfold.Words(raw)
			if q == "" {
				got = []any{}
				break
			}
			type hit struct {
				code string
				rank int
			}
			var hits []hit
			for _, sub := range subsList {
				if len(filter) > 0 && !slices.Contains(filter, string(sub.Country)) {
					continue
				}
				code := string(sub.Code)
				if r := bestRank(q, subLabels[code]); r < 5 {
					hits = append(hits, hit{code, r})
				}
			}
			slices.SortFunc(hits, func(a, b hit) int {
				return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.code, b.code))
			})
			out := make([]any, len(hits))
			for i, h := range hits {
				out[i] = h.code
			}
			got = out
		}
		if !reflect.DeepEqual(got, c.Want) {
			t.Errorf("%s%v = %#v, want %#v", c.Function, c.Args, got, c.Want)
		}
	}
	if checked < 100 {
		t.Errorf("only %d address/subdivision-search cases checked", checked)
	}
}
