package main

import (
	"fmt"
	"time"
)

// frenchAbolitionDays are the days commemorating the abolition of slavery in
// article L3422-2 of the Labour Code.
var frenchAbolitionDays = map[string]string{
	"FR-971": "05-27",
	"FR-972": "05-22",
	"FR-973": "06-10",
	"FR-974": "12-20",
	"FR-976": "04-27",
	"FR-BL":  "10-09",
	"FR-MF":  "05-27",
}

// frenchRegions lists the subdivisions with statutory days beyond the national
// ones. New Caledonia, French Polynesia, Wallis and Futuna, and Saint Pierre
// and Miquelon are left out: their local holidays have not been reviewed.
func frenchRegions() []string {
	return []string{
		"FR-57", "FR-67", "FR-68", "FR-6AE",
		"FR-971", "FR-972", "FR-973", "FR-974", "FR-976", "FR-BL", "FR-MF",
	}
}

func frenchRegionExtras(code string, year int) []event {
	if day, ok := frenchAbolitionDays[code]; ok {
		e := event{date: fmt.Sprintf("%d-%s", year, day), kind: "Regional", name: "Abolition de l'esclavage", source: "FR-L3422", status: "Calculated"}
		if code == "FR-MF" {
			e.note = "La Collectivité commémore l'abolition le 28 mai"
		}
		return []event{e}
	}
	// Local law in Moselle, Bas-Rhin and Haut-Rhin.
	return []event{
		{
			date: easterSunday(year).AddDate(0, 0, -2).Format(time.DateOnly), kind: "Regional", name: "Vendredi saint",
			note: "Dans les communes ayant un temple protestant ou une église mixte", source: "FR-F2405", status: "Calculated",
		},
		{date: fmt.Sprintf("%d-12-26", year), kind: "Regional", name: "2ème jour de Noël", source: "FR-F2405", status: "Calculated"},
	}
}
