package main

import (
	"slices"
	"strings"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/preferences"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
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
