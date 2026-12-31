package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/geo"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/historic"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/phone"
	"github.com/tabularium-orbis/choros/preferences"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
	"github.com/tabularium-orbis/choros/travel"
)

const testVersion = "v1.20261228.1"

var (
	exportedOnce    sync.Once
	exportedMembers map[string][]byte
	exportedErr     error
)

// exported builds a real archive once per test binary and returns its members by name.
func exported(t *testing.T) map[string][]byte {
	t.Helper()
	exportedOnce.Do(func() {
		dir, err := os.MkdirTemp("", "choros-export-test-*")
		if err != nil {
			exportedErr = err
			return
		}
		defer os.RemoveAll(dir)
		exportedMembers, exportedErr = exportMembers(dir)
	})
	if exportedErr != nil {
		t.Fatal(exportedErr)
	}
	return exportedMembers
}

func exportMembers(dir string) (map[string][]byte, error) {
	path, err := run("../..", testVersion, dir)
	if err != nil {
		return nil, err
	}
	archive, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sum, err := os.ReadFile(path + ".sha256")
	if err != nil {
		return nil, err
	}
	if want := digest(archive) + "  choros-data-" + testVersion + ".tar.gz\n"; string(sum) != want {
		return nil, fmt.Errorf("checksum file = %q, want %q", sum, want)
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	members := map[string][]byte{}
	for tr := tar.NewReader(gz); ; {
		h, err := tr.Next()
		if err == io.EOF {
			return members, nil
		}
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		members[strings.TrimPrefix(h.Name, "choros-data-"+testVersion+"/")] = data
	}
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestManifest(t *testing.T) {
	members := exported(t)
	m := decode[manifest](t, members["manifest.json"])
	if m.SchemaVersion != schemaVersion || m.DataVersion != testVersion {
		t.Errorf("versions = %d, %q", m.SchemaVersion, m.DataVersion)
	}
	if m.Upstream.ISOCodesRef == "" || m.Upstream.CLDRRef == "" || m.Upstream.LibphonenumberRef == "" || m.Upstream.TZRef == "" {
		t.Errorf("missing upstream revision: %+v", m.Upstream)
	}
	if len(m.Files) != len(members)-1 {
		t.Errorf("manifest lists %d files, archive has %d besides the manifest", len(m.Files), len(members)-1)
	}
	for name, info := range m.Files {
		if data := members[name]; digest(data) != info.SHA256 || len(data) != info.Size {
			t.Errorf("%s does not match its manifest entry", name)
		}
	}
}

func TestArchiveIsReproducible(t *testing.T) {
	a, err := exportMembers(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b, err := exportMembers(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Error("two exports differ")
	}
}

func TestRunErrors(t *testing.T) {
	for _, version := range []string{"", "latest", "v1.20261228", "v1.20261228.1/x"} {
		if _, err := run("../..", version, t.TempDir()); err == nil {
			t.Errorf("version %q accepted", version)
		}
	}
	if _, err := run(t.TempDir(), testVersion, t.TempDir()); err == nil {
		t.Error("missing repository files accepted")
	}
	occupied := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(occupied, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run("../..", testVersion, occupied); err == nil {
		t.Error("output path that is a file accepted")
	}
}

func TestCatalogsRoundTrip(t *testing.T) {
	members := exported(t)
	if got := decode[[]choros.Country](t, members["countries.json"]); !reflect.DeepEqual(got, choros.All()) {
		t.Error("countries.json differs from choros.All")
	}
	// Territories without an IANA time zone (BV, HM) omit "coordinates" rather
	// than exporting (0, 0), while populated countries include it.
	rawCountries := decode[[]map[string]any](t, members["countries.json"])
	byAlpha2 := make(map[string]map[string]any, len(rawCountries))
	for _, entry := range rawCountries {
		byAlpha2[entry["alpha2"].(string)] = entry
	}
	for _, uninhabited := range []string{"BV", "HM"} {
		if _, has := byAlpha2[uninhabited]["coordinates"]; has {
			t.Errorf("%s unexpectedly exported coordinates: %v", uninhabited, byAlpha2[uninhabited]["coordinates"])
		}
	}
	if _, has := byAlpha2["BR"]["coordinates"]; !has {
		t.Error("BR missing coordinates in countries.json")
	}
	if got := decode[[]currency.Currency](t, members["currencies.json"]); !reflect.DeepEqual(got, currency.All()) {
		t.Error("currencies.json differs from currency.All")
	}
	if got := decode[[]subdivision.Subdivision](t, members["subdivisions.json"]); !reflect.DeepEqual(got, subdivision.All()) {
		t.Error("subdivisions.json differs from subdivision.All")
	}
}

// TestCalendarsRoundTrip also checks that dropping the country and subdivision
// from each entry loses nothing: they always match the calendar.
func TestCalendarsRoundTrip(t *testing.T) {
	cals := decode[[]calendar](t, exported(t)["holidays.json"])
	if want := len(holidays.SupportedCountries()) + len(holidays.SupportedSubdivisions()); len(cals) != want {
		t.Fatalf("%d calendars, want %d", len(cals), want)
	}
	for _, cal := range cals {
		c := calendarFor(cal.Code)
		if !reflect.DeepEqual(cal.Sources, c.Sources()) {
			t.Errorf("%s: sources differ", cal.Code)
		}
		var years []int
		for _, y := range cal.Years {
			years = append(years, y.Year)
			var got []holidays.Holiday
			for _, h := range y.Holidays {
				d, err := time.Parse(time.DateOnly, h.Date)
				if err != nil {
					t.Fatal(err)
				}
				full := holidays.Holiday{Date: d, Name: h.Name, Country: cal.Country, Subdivision: cal.Subdivision, Type: h.Type, Observed: h.Observed, Note: h.Note, Source: h.Source, Status: h.Status}
				if h.EnglishName != full.EnglishName() {
					t.Errorf("%s %s: English name %q", cal.Code, h.Date, h.EnglishName)
				}
				got = append(got, full)
			}
			if !reflect.DeepEqual(got, c.Holidays(y.Year)) {
				t.Errorf("%s %d: holidays differ", cal.Code, y.Year)
			}
			var makeup []holidays.MakeupWorkday
			for _, m := range y.MakeupWorkdays {
				d, err := time.Parse(time.DateOnly, m.Date)
				if err != nil {
					t.Fatal(err)
				}
				makeup = append(makeup, holidays.MakeupWorkday{Date: d, Country: cal.Country, Subdivision: cal.Subdivision, Note: m.Note, Source: m.Source, Status: m.Status})
			}
			if !reflect.DeepEqual(makeup, c.MakeupWorkdays(y.Year)) {
				t.Errorf("%s %d: make-up workdays differ", cal.Code, y.Year)
			}
		}
		if !slices.Equal(years, c.Coverage()) {
			t.Errorf("%s: years = %v", cal.Code, years)
		}
	}
}

func TestWeekend(t *testing.T) {
	for country, want := range map[choros.Alpha2][]string{
		"BR": {"saturday", "sunday"},
		"IN": {"sunday"},
		"EG": {"friday", "saturday"},
	} {
		if got := weekend(country); !slices.Equal(got, want) {
			t.Errorf("weekend(%s) = %v, want %v", country, got, want)
		}
	}
}

func TestTimezonesRoundTrip(t *testing.T) {
	cat := decode[timezoneCatalog](t, exported(t)["timezones.json"])
	all := timezone.All()
	if len(cat.Zones) != len(all) {
		t.Fatalf("%d zones exported, want %d", len(cat.Zones), len(all))
	}
	byCountry := make(map[choros.Alpha2][]timezone.ID)
	for i, z := range cat.Zones {
		want := all[i]
		if z.ID != want.ID || !slices.Equal(z.Countries, want.Countries) || z.Coordinates != want.Coordinates || z.Comment != want.Comment {
			t.Errorf("zone[%d] = %+v, want %+v", i, z, want)
		}
		if !slices.Equal(z.Aliases, timezone.Aliases(want.ID)) {
			t.Errorf("%s: aliases = %v, want %v", z.ID, z.Aliases, timezone.Aliases(want.ID))
		}
		wantWin, _ := timezone.ToWindows(want.ID)
		if z.Windows != wantWin {
			t.Errorf("%s: windows = %q, want %q", z.ID, z.Windows, wantWin)
		}
		for _, cc := range z.Countries {
			byCountry[cc] = append(byCountry[cc], z.ID)
		}
	}
	for _, c := range choros.All() {
		var wantIDs []timezone.ID
		for _, z := range timezone.ByCountry(c.Alpha2) {
			wantIDs = append(wantIDs, z.ID)
		}
		if !slices.Equal(byCountry[c.Alpha2], wantIDs) {
			t.Errorf("by_country(%s) = %v, want %v", c.Alpha2, byCountry[c.Alpha2], wantIDs)
		}
	}
	if len(cat.Windows) < 100 {
		t.Fatalf("only %d windows zones exported", len(cat.Windows))
	}
	for _, w := range cat.Windows {
		wantDefault, ok := timezone.FromWindows(w.Name)
		if !ok || w.Default != wantDefault {
			t.Errorf("windows %q default = %q, want (%q, %v)", w.Name, w.Default, wantDefault, ok)
		}
		for cc, gotID := range w.Territories {
			wantID, ok := timezone.FromWindows(w.Name, cc)
			if !ok || gotID != wantID {
				t.Errorf("windows %q[%s] = %q, want (%q, %v)", w.Name, cc, gotID, wantID, ok)
			}
		}
	}
}

func TestNamesCatalog(t *testing.T) {
	type pair struct {
		Key   string
		Value json.RawMessage
	}
	type localized struct {
		Locale string
		Rows   []pair
	}
	cat := decode[map[string]json.RawMessage](t, exported(t)["names.json"])
	for _, key := range []string{"aliases", "parents", "native_countries", "native_languages"} {
		rows := decode[[]pair](t, cat[key])
		if len(rows) == 0 || rows[0].Key == "" || len(rows[0].Value) == 0 {
			t.Errorf("empty %s", key)
		}
	}
	for _, key := range []string{"countries", "regions", "groups", "currencies", "symbols", "languages", "scripts", "timezone_cities"} {
		tables := decode[[]localized](t, cat[key])
		if len(tables) == 0 {
			t.Fatalf("empty %s", key)
		}
		for _, table := range tables {
			if table.Locale == "" || len(table.Rows) == 0 {
				t.Fatalf("missing locale or rows in %s", key)
			}
			for i, row := range table.Rows {
				if i > 0 && row.Key <= table.Rows[i-1].Key {
					t.Fatalf("unordered %s %s", key, table.Locale)
				}
				if key == "countries" {
					entry := decode[struct{ Name string }](t, row.Value)
					if entry.Name == "" {
						t.Fatalf("missing country name for %s %s", table.Locale, row.Key)
					}
				} else if decode[string](t, row.Value) == "" {
					t.Fatalf("empty %s %s %s", key, table.Locale, row.Key)
				}
			}
		}
	}
}

func TestGroupsRoundTrip(t *testing.T) {
	got := decode[[]group.Group](t, exported(t)["groups.json"])
	if !reflect.DeepEqual(got, group.All()) {
		t.Error("groups.json differs from group.All")
	}
}

func TestLocalesRoundTrip(t *testing.T) {
	cat := decode[localeCatalog](t, exported(t)["locales.json"])
	if !reflect.DeepEqual(cat.Languages, locale.AllLanguages()) {
		t.Error("locales.json languages differ from locale.AllLanguages")
	}
	if !reflect.DeepEqual(cat.Scripts, locale.AllScripts()) {
		t.Error("locales.json scripts differ from locale.AllScripts")
	}
	if len(cat.LikelySubtags) < 5000 {
		t.Fatalf("only %d likely_subtags exported", len(cat.LikelySubtags))
	}
	if len(cat.Regions) < 20 {
		t.Fatalf("only %d UN M.49 regions exported", len(cat.Regions))
	}
	for _, r := range cat.Regions {
		if !r.IsValid() {
			t.Errorf("exported invalid region %q", r)
		}
	}
	// Verify every 3-letter ASCII code recognized by locale.ByLanguage is in Languages or LanguageAliases.
	knownLangs := make(map[string]bool, len(cat.Languages))
	for _, l := range cat.Languages {
		knownLangs[string(l.Code)] = true
	}
	for a := byte('a'); a <= 'z'; a++ {
		for b := byte('a'); b <= 'z'; b++ {
			for c := byte('a'); c <= 'z'; c++ {
				code := string([]byte{a, b, c})
				l, ok := locale.ByLanguage(locale.LanguageCode(code))
				if !ok {
					if _, exists := cat.LanguageAliases[code]; exists {
						t.Errorf("unexpected alias %q", code)
					}
					continue
				}
				if string(l.Code) == code {
					if !knownLangs[code] {
						t.Errorf("missing canonical language %q", code)
					}
				} else if got := cat.LanguageAliases[code]; got != string(l.Code) {
					t.Errorf("language_aliases[%q] = %q, want %q", code, got, l.Code)
				}
			}
		}
	}
	for _, c := range choros.All() {
		want := locale.SpokenIn(c.Alpha2)
		got := cat.SpokenByCountry[c.Alpha2]
		if !reflect.DeepEqual(got, want) {
			t.Errorf("spoken_by_country[%s] = %+v, want %+v", c.Alpha2, got, want)
		}
	}
}

func TestGeoRoundTrip(t *testing.T) {
	cat := decode[geoCatalog](t, exported(t)["geo.json"])
	if !slices.Equal(cat.Landlocked, geo.Landlocked()) {
		t.Error("geo.json landlocked differs from geo.Landlocked")
	}
	for _, c := range choros.All() {
		want := geo.Neighbors(c.Alpha2)
		got := cat.Borders[c.Alpha2]
		if !slices.Equal(got, want) {
			t.Errorf("geo.json borders[%s] = %v, want %v", c.Alpha2, got, want)
		}
	}
}

func TestHistoricRoundTrip(t *testing.T) {
	got := decode[[]historic.Country](t, exported(t)["historic.json"])
	if !reflect.DeepEqual(got, historic.All()) {
		t.Error("historic.json differs from historic.All")
	}
}

func TestPreferencesRoundTrip(t *testing.T) {
	got := decode[[]exportedPreference](t, exported(t)["preferences.json"])
	want := preferences.All()
	if len(got) != len(want) {
		t.Fatalf("%d preferences exported, want %d", len(got), len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.Country != w.Country ||
			g.PreferredLanguage != w.PreferredLanguage ||
			g.MeasurementSystem != w.MeasurementSystem ||
			g.TemperatureUnit != w.TemperatureUnit ||
			g.PaperSize != w.PaperSize ||
			g.CurrencyPattern != w.CurrencyPattern ||
			g.DecimalSeparator != w.DecimalSeparator ||
			g.GroupSeparator != w.GroupSeparator ||
			g.HourCycle != w.HourCycle ||
			g.DateOrder != w.DateOrder ||
			g.DateFormat != w.DateFormat ||
			g.Calendar != w.Calendar ||
			g.NumberingSystem != w.NumberingSystem ||
			g.FirstDayOfWeek != weekdayName(w.FirstDayOfWeek) ||
			g.WeekendStart != weekdayName(w.WeekendStart) ||
			g.WeekendEnd != weekdayName(w.WeekendEnd) {
			t.Errorf("preferences[%d] = %+v, want %+v", i, g, w)
		}
	}
}

func TestTravelRoundTrip(t *testing.T) {
	cat := decode[travelCatalog](t, exported(t)["travel.json"])
	want := travel.All()
	if len(cat.Countries) != len(want) {
		t.Fatalf("%d travel entries exported, want %d", len(cat.Countries), len(want))
	}
	for i, w := range want {
		g := cat.Countries[i]
		if !reflect.DeepEqual(g.Info, w) {
			t.Errorf("travel[%s] info = %+v, want %+v", w.Country, g.Info, w)
		}
		if !slices.Equal(g.ElectricalSupplies, travel.ElectricalSupplies(w.Country)) {
			t.Errorf("travel[%s] supplies = %v, want %v", w.Country, g.ElectricalSupplies, travel.ElectricalSupplies(w.Country))
		}
		if !slices.Equal(g.PlugUsages, travel.PlugUsages(w.Country)) {
			t.Errorf("travel[%s] usages = %v, want %v", w.Country, g.PlugUsages, travel.PlugUsages(w.Country))
		}
	}
	if len(cat.Plugs) != 15 || len(cat.Sockets) != 15 {
		t.Fatalf("plugs=%d sockets=%d, want 15/15", len(cat.Plugs), len(cat.Sockets))
	}
	for i, letter := range "ABCDEFGHIJKLMNO" {
		pt := travel.PlugType(string(letter))
		pWant, _ := travel.PlugDetails(pt)
		pGot := cat.Plugs[i]
		if pGot.Type != pWant.Type || pGot.Description != pWant.Description || !slices.Equal(pGot.Variants, pWant.Variants) {
			t.Errorf("plug %s = %+v, want %+v", pt, pGot, pWant)
		}
		for _, lang := range []string{"en", "pt", "es"} {
			dWant, _ := travel.PlugDescription(pt, lang)
			if pGot.Descriptions[lang] != dWant {
				t.Errorf("plug %s[%s] = %q, want %q", pt, lang, pGot.Descriptions[lang], dWant)
			}
		}
		sWant, _ := travel.SocketDetails(pt)
		sGot := cat.Sockets[i]
		if sGot.Type != sWant.Type || !slices.Equal(sGot.Accepts, sWant.Accepts) || !slices.Equal(sGot.VariantDependent, sWant.VariantDependent) {
			t.Errorf("socket %s = %+v, want %+v", pt, sGot, sWant)
		}
	}
}

func TestPhoneRoundTrip(t *testing.T) {
	got := decode[[]exportedPhone](t, exported(t)["phone.json"])
	want := phone.All()
	if len(got) != len(want) {
		t.Fatalf("%d phone entries exported, want %d", len(got), len(want))
	}
	for i, w := range want {
		if !reflect.DeepEqual(got[i].Metadata, w) {
			t.Errorf("phone[%s] metadata = %+v, want %+v", w.Country, got[i].Metadata, w)
		}
	}
	byCC := make(map[choros.Alpha2]exportedPhone, len(got))
	for _, entry := range got {
		byCC[entry.Country] = entry
	}
	if byCC["AR"].NationalPrefixRule == nil || byCC["AR"].NationalPrefixRule.Transform != "9$1" {
		t.Errorf("AR missing national_prefix_rule: %+v", byCC["AR"].NationalPrefixRule)
	}
	if byCC["BR"].Types == nil || byCC["BR"].Types.Mobile == "" || len(byCC["BR"].Formats) == 0 {
		t.Errorf("BR missing types or formats: %+v", byCC["BR"])
	}
	if byCC["US"].SpecificPattern == "" {
		t.Error("US missing specific_pattern for shared +1 calling code")
	}
	if byCC["BR"].SpecificPattern != "" {
		t.Errorf("BR unexpectedly exported specific_pattern: %q", byCC["BR"].SpecificPattern)
	}
}

func TestAddressRoundTrip(t *testing.T) {
	cat := decode[addressCatalog](t, exported(t)["address.json"])
	if !reflect.DeepEqual(cat.Formats, address.All()) {
		t.Error("address.json formats differ from address.All")
	}
	for _, c := range choros.All() {
		want := address.Subdivisions(c.Alpha2)
		got := cat.Subdivisions[c.Alpha2]
		if !reflect.DeepEqual(got, want) {
			t.Errorf("address.json subdivisions[%s] differ", c.Alpha2)
		}
	}
	if _, ok := exported(t)["LICENSES/CC-BY-4.0.txt"]; !ok {
		t.Error("archive missing LICENSES/CC-BY-4.0.txt")
	}
}
