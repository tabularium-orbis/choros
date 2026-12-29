package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/geo"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/historic"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/preferences"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
	"github.com/tabularium-orbis/choros/travel"
)

// exportedCountry omits zero Coordinates (uninhabited territories with no IANA
// time zone, such as BV and HM) without changing choros.Country's public API.
type exportedCountry struct {
	choros.Country
	Coordinates *choros.Coordinates `json:"coordinates,omitempty"`
}

func countries() []exportedCountry {
	all := choros.All()
	out := make([]exportedCountry, len(all))
	for i, c := range all {
		var coords *choros.Coordinates
		if c.Coordinates.Latitude != 0 || c.Coordinates.Longitude != 0 {
			cp := c.Coordinates
			coords = &cp
		}
		out[i] = exportedCountry{Country: c, Coordinates: coords}
	}
	return out
}

func currencies() []currency.Currency { return currency.All() }

func subdivisions() []subdivision.Subdivision { return subdivision.All() }

// calendar is complete on its own. A subdivision's calendar already includes
// the national holidays that apply there.
type calendar struct {
	Code        string            `json:"code"`
	Country     choros.Alpha2     `json:"country"`
	Subdivision subdivision.Code  `json:"subdivision,omitempty"`
	Weekend     []string          `json:"weekend"`
	Sources     []holidays.Source `json:"sources"`
	Years       []calendarYear    `json:"years"`
}

type calendarYear struct {
	Year     int       `json:"year"`
	Holidays []holiday `json:"holidays"`
}

type holiday struct {
	Date        string          `json:"date"`
	Name        string          `json:"name"`
	EnglishName string          `json:"english_name"`
	Type        holidays.Type   `json:"type"`
	Status      holidays.Status `json:"status"`
	Observed    bool            `json:"observed"`
	Note        string          `json:"note,omitempty"`
	Source      string          `json:"source"`
}

// supportedCalendars lists national calendars, then regional ones, by code.
func supportedCalendars() []holidays.Calendar {
	var out []holidays.Calendar
	for _, c := range holidays.SupportedCountries() {
		out = append(out, holidays.ForCountry(c))
	}
	for _, s := range holidays.SupportedSubdivisions() {
		out = append(out, holidays.ForSubdivision(s))
	}
	return out
}

// calendarFor accepts a country or subdivision code.
func calendarFor(code string) holidays.Calendar {
	if strings.Contains(code, "-") {
		return holidays.ForSubdivision(subdivision.Code(code))
	}
	return holidays.ForCountry(choros.Alpha2(code))
}

func calendars() []calendar {
	var out []calendar
	for _, c := range supportedCalendars() {
		cal := calendar{
			Code:        c.String(),
			Country:     c.Country(),
			Subdivision: c.Subdivision(),
			Weekend:     weekend(c.Country()),
			Sources:     c.Sources(),
		}
		for _, year := range c.Coverage() {
			y := calendarYear{Year: year}
			for _, h := range c.Holidays(year) {
				y.Holidays = append(y.Holidays, holiday{
					Date:        h.Date.Format(time.DateOnly),
					Name:        h.Name,
					EnglishName: h.EnglishName(),
					Type:        h.Type,
					Status:      h.Status,
					Observed:    h.Observed,
					Note:        h.Note,
					Source:      h.Source,
				})
			}
			cal.Years = append(cal.Years, y)
		}
		out = append(out, cal)
	}
	return out
}

// weekend returns lower-case English day names, in week order from Monday.
func weekend(country choros.Alpha2) []string {
	var out []string
	monday := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range 7 {
		if day := monday.AddDate(0, 0, i); preferences.IsWeekend(country, day) {
			out = append(out, strings.ToLower(day.Weekday().String()))
		}
	}
	return out
}

type timezoneCatalog struct {
	Zones   []exportedZone `json:"zones"`
	Windows []windowsZone  `json:"windows"`
}

type exportedZone struct {
	ID          timezone.ID        `json:"id"`
	Countries   []choros.Alpha2    `json:"countries"`
	Coordinates choros.Coordinates `json:"coordinates"`
	Comment     string             `json:"comment,omitempty"`
	Aliases     []string           `json:"aliases,omitempty"`
	Windows     string             `json:"windows,omitempty"`
}

type windowsZone struct {
	Name        string                        `json:"name"`
	Default     timezone.ID                   `json:"default"`
	Territories map[choros.Alpha2]timezone.ID `json:"territories,omitempty"`
}

func timezones() timezoneCatalog {
	all := timezone.All()
	zones := make([]exportedZone, len(all))
	winNames := map[string]struct{}{"UTC": {}}
	for i, z := range all {
		win, _ := timezone.ToWindows(z.ID)
		if win != "" {
			winNames[win] = struct{}{}
		}
		zones[i] = exportedZone{
			ID:          z.ID,
			Countries:   z.Countries,
			Coordinates: z.Coordinates,
			Comment:     z.Comment,
			Aliases:     timezone.Aliases(z.ID),
			Windows:     win,
		}
	}
	sortedWin := make([]string, 0, len(winNames))
	for name := range winNames {
		sortedWin = append(sortedWin, name)
	}
	slices.Sort(sortedWin)

	allCountries := choros.All()
	windows := make([]windowsZone, 0, len(sortedWin))
	for _, name := range sortedWin {
		def, ok := timezone.FromWindows(name)
		if !ok {
			continue
		}
		var territories map[choros.Alpha2]timezone.ID
		for _, c := range allCountries {
			if id, ok := timezone.FromWindows(name, c.Alpha2); ok && id != def {
				if territories == nil {
					territories = make(map[choros.Alpha2]timezone.ID)
				}
				territories[c.Alpha2] = id
			}
		}
		windows = append(windows, windowsZone{
			Name:        name,
			Default:     def,
			Territories: territories,
		})
	}
	return timezoneCatalog{Zones: zones, Windows: windows}
}

func groups() []group.Group { return group.All() }

type localeCatalog struct {
	Languages       []locale.Language                          `json:"languages"`
	Scripts         []locale.Script                            `json:"scripts"`
	LanguageAliases map[string]string                          `json:"language_aliases"`
	LikelySubtags   map[string]string                          `json:"likely_subtags"`
	SpokenByCountry map[choros.Alpha2][]locale.CountryLanguage `json:"spoken_by_country"`
	Regions         []choros.RegionCode                        `json:"regions"`
}

func locales(root string) (localeCatalog, error) {
	langs := locale.AllLanguages()
	aliases := make(map[string]string)
	for _, l := range langs {
		if l.Alpha2 != "" && l.Alpha3 != "" {
			aliases[l.Alpha3] = l.Alpha2
		}
	}
	rawISO2, err := os.ReadFile(filepath.Join(root, "internal", "gen", "data", "iso_639-2.json"))
	if err != nil {
		return localeCatalog{}, err
	}
	var iso2 struct {
		Items []struct {
			Alpha2        string `json:"alpha_2"`
			Alpha3        string `json:"alpha_3"`
			Bibliographic string `json:"bibliographic"`
		} `json:"639-2"`
	}
	if err := json.Unmarshal(rawISO2, &iso2); err != nil {
		return localeCatalog{}, fmt.Errorf("iso_639-2.json: %w", err)
	}
	for _, item := range iso2.Items {
		code := item.Alpha3
		if item.Alpha2 != "" {
			code = item.Alpha2
			aliases[item.Alpha3] = item.Alpha2
		}
		if len(code) != 2 && len(code) != 3 {
			continue
		}
		if item.Bibliographic != "" && item.Bibliographic != code {
			aliases[item.Bibliographic] = code
		}
	}

	rawLikely, err := os.ReadFile(filepath.Join(root, "internal", "gen", "data", "cldr_likely_subtags.json"))
	if err != nil {
		return localeCatalog{}, err
	}
	var likelyFile struct {
		Supplemental struct {
			LikelySubtags map[string]string `json:"likelySubtags"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(rawLikely, &likelyFile); err != nil {
		return localeCatalog{}, fmt.Errorf("cldr_likely_subtags.json: %w", err)
	}
	likely := make(map[string]string, len(likelyFile.Supplemental.LikelySubtags))
	for k, v := range likelyFile.Supplemental.LikelySubtags {
		likely[strings.ReplaceAll(k, "_", "-")] = strings.ReplaceAll(v, "_", "-")
	}

	spoken := make(map[choros.Alpha2][]locale.CountryLanguage)
	for _, c := range choros.All() {
		if entries := locale.SpokenIn(c.Alpha2); len(entries) > 0 {
			spoken[c.Alpha2] = entries
		}
	}

	var regions []choros.RegionCode
	for i := range 1000 {
		code := choros.RegionCode(fmt.Sprintf("%03d", i))
		if code.IsValid() {
			regions = append(regions, code)
		}
	}

	return localeCatalog{
		Languages:       langs,
		Scripts:         locale.AllScripts(),
		LanguageAliases: aliases,
		LikelySubtags:   likely,
		SpokenByCountry: spoken,
		Regions:         regions,
	}, nil
}

type geoCatalog struct {
	Borders    map[choros.Alpha2][]choros.Alpha2 `json:"borders"`
	Landlocked []choros.Alpha2                   `json:"landlocked"`
}

func geoData() geoCatalog {
	borders := make(map[choros.Alpha2][]choros.Alpha2)
	for _, c := range choros.All() {
		if neighbors := geo.Neighbors(c.Alpha2); len(neighbors) > 0 {
			borders[c.Alpha2] = neighbors
		}
	}
	return geoCatalog{
		Borders:    borders,
		Landlocked: geo.Landlocked(),
	}
}

func historicData() []historic.Country { return historic.All() }

type exportedPreference struct {
	Country           choros.Alpha2                 `json:"country"`
	PreferredLanguage choros.LanguageCode           `json:"preferred_language,omitempty"`
	MeasurementSystem preferences.MeasurementSystem `json:"measurement_system"`
	TemperatureUnit   preferences.TemperatureUnit   `json:"temperature_unit"`
	PaperSize         preferences.PaperSize         `json:"paper_size"`
	CurrencyPattern   string                        `json:"currency_pattern"`
	DecimalSeparator  string                        `json:"decimal_separator"`
	GroupSeparator    string                        `json:"group_separator"`
	HourCycle         preferences.HourCycle         `json:"hour_cycle"`
	DateOrder         preferences.DateOrder         `json:"date_order"`
	DateFormat        string                        `json:"date_format"`
	Calendar          preferences.Calendar          `json:"calendar"`
	NumberingSystem   preferences.NumberingSystem   `json:"numbering_system"`
	FirstDayOfWeek    string                        `json:"first_day_of_week"`
	WeekendStart      string                        `json:"weekend_start"`
	WeekendEnd        string                        `json:"weekend_end"`
}

func weekdayName(w time.Weekday) string {
	return strings.ToLower(w.String())
}

func preferencesData() []exportedPreference {
	all := preferences.All()
	out := make([]exportedPreference, len(all))
	for i, p := range all {
		out[i] = exportedPreference{
			Country:           p.Country,
			PreferredLanguage: p.PreferredLanguage,
			MeasurementSystem: p.MeasurementSystem,
			TemperatureUnit:   p.TemperatureUnit,
			PaperSize:         p.PaperSize,
			CurrencyPattern:   p.CurrencyPattern,
			DecimalSeparator:  p.DecimalSeparator,
			GroupSeparator:    p.GroupSeparator,
			HourCycle:         p.HourCycle,
			DateOrder:         p.DateOrder,
			DateFormat:        p.DateFormat,
			Calendar:          p.Calendar,
			NumberingSystem:   p.NumberingSystem,
			FirstDayOfWeek:    weekdayName(p.FirstDayOfWeek),
			WeekendStart:      weekdayName(p.WeekendStart),
			WeekendEnd:        weekdayName(p.WeekendEnd),
		}
	}
	return out
}

type travelCatalog struct {
	Countries []exportedTravelInfo `json:"countries"`
	Plugs     []exportedPlugInfo   `json:"plugs"`
	Sockets   []exportedSocketInfo `json:"sockets"`
}

type exportedTravelInfo struct {
	travel.Info
	ElectricalSupplies []travel.ElectricalSupply `json:"electrical_supplies,omitempty"`
	PlugUsages         []travel.PlugUsage        `json:"plug_usages,omitempty"`
}

type exportedPlugInfo struct {
	Type         travel.PlugType      `json:"type"`
	Description  string               `json:"description"`
	Descriptions map[string]string    `json:"descriptions"`
	Variants     []travel.PlugVariant `json:"variants"`
}

type exportedSocketInfo struct {
	Type             travel.PlugType   `json:"type"`
	Accepts          []travel.PlugType `json:"accepts"`
	VariantDependent []travel.PlugType `json:"variant_dependent,omitempty"`
}

func travelData() travelCatalog {
	all := travel.All()
	countries := make([]exportedTravelInfo, len(all))
	for i, info := range all {
		countries[i] = exportedTravelInfo{
			Info:               info,
			ElectricalSupplies: travel.ElectricalSupplies(info.Country),
			PlugUsages:         travel.PlugUsages(info.Country),
		}
	}
	plugs := make([]exportedPlugInfo, 0, 15)
	sockets := make([]exportedSocketInfo, 0, 15)
	for letter := 'A'; letter <= 'O'; letter++ {
		pt := travel.PlugType(string(letter))
		pInfo, ok := travel.PlugDetails(pt)
		if !ok {
			continue
		}
		descs := make(map[string]string, 3)
		for _, lang := range []string{"en", "pt", "es"} {
			if d, ok := travel.PlugDescription(pt, lang); ok {
				descs[lang] = d
			}
		}
		plugs = append(plugs, exportedPlugInfo{
			Type:         pInfo.Type,
			Description:  pInfo.Description,
			Descriptions: descs,
			Variants:     pInfo.Variants,
		})
		if sInfo, ok := travel.SocketDetails(pt); ok {
			accepts := sInfo.Accepts
			if accepts == nil {
				accepts = []travel.PlugType{}
			}
			sockets = append(sockets, exportedSocketInfo{
				Type:             sInfo.Type,
				Accepts:          accepts,
				VariantDependent: sInfo.VariantDependent,
			})
		}
	}
	return travelCatalog{
		Countries: countries,
		Plugs:     plugs,
		Sockets:   sockets,
	}
}
