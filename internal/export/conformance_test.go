package main

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// reader answers holiday cases from holidays.json alone, one day at a time.
// It shares no code with the holidays package, so agreement shows that the
// export carries everything another implementation needs.
type reader struct {
	years   map[int]bool
	weekend []string
	off     map[string]bool
}

func (r reader) working(d time.Time) (working, covered bool) {
	weekend := slices.Contains(r.weekend, strings.ToLower(d.Weekday().String()))
	return !weekend && !r.off[day(d)], r.years[d.Year()]
}

func (r reader) answer(function string, args []any) (want any, covered bool) {
	at := func(i int) time.Time {
		d, _ := time.Parse(time.DateOnly, args[i].(string))
		return d
	}
	switch function {
	case "holidays.is_holiday":
		return r.off[day(at(1))], r.years[at(1).Year()]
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
		r := reader{map[int]bool{}, cal.Weekend, map[string]bool{}}
		for _, y := range cal.Years {
			r.years[y.Year] = true
			for _, h := range y.Holidays {
				if h.Type != holidays.Optional {
					r.off[h.Date] = true
				}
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
		if covered != (c.Error == "") || covered && want != c.Want {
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
	if len(seen) != 36 {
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
