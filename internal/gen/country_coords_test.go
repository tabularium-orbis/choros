package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Countries that share a zone must not take the coordinates of the zone's main
// city when that city is in another country.
func TestCountryCoordinatesAreInTheCountry(t *testing.T) {
	zones, coords, err := parseZone1970("data")
	if err != nil {
		t.Fatal(err)
	}
	if err := addZoneTabCoords("data", coords); err != nil {
		t.Fatal(err)
	}

	seen := make(map[coordPair]string, len(coords))
	for cc, c := range coords {
		if other, dup := seen[c]; dup {
			t.Errorf("%s and %s share coordinates %+v", cc, other, c)
		}
		seen[c] = cc
	}
	for _, z := range zones {
		for _, cc := range z.Countries {
			if _, ok := coords[cc]; !ok {
				t.Errorf("%s (%s) has no coordinates", cc, z.ID)
			}
		}
	}

	for cc, iso := range map[string]string{
		"NO": "+5955+01045",     // Oslo, not Berlin
		"DE": "+5230+01322",     // Berlin, not Zurich
		"NL": "+5222+00454",     // Amsterdam, not Brussels
		"VN": "+1045+10640",     // Ho Chi Minh City, not Bangkok
		"IS": "+6409-02151",     // Reykjavik, not Abidjan
		"UA": "+5026+03031",     // Kyiv, not Simferopol
		"BR": "-0351-03225",     // unchanged: first zone, Noronha
		"MY": "+0133+11020",     // unchanged: first zone, Kuching
		"US": "+404251-0740023", // unchanged: New York
	} {
		want, err := parseISO6709(iso)
		if err != nil {
			t.Fatal(err)
		}
		if coords[cc] != want {
			t.Errorf("%s coordinates = %+v, want %+v", cc, coords[cc], want)
		}
	}
}

func TestAddZoneTabCoordsErrors(t *testing.T) {
	dir := t.TempDir()
	if err := addZoneTabCoords(dir, map[string]coordPair{}); err == nil {
		t.Error("expected error when zone.tab is missing")
	}
	for _, row := range []string{"NO\t+5955+01045", "NO\tbad\tEurope/Oslo"} {
		if err := os.WriteFile(filepath.Join(dir, "zone.tab"), []byte("# comment\n"+row+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := addZoneTabCoords(dir, map[string]coordPair{}); err == nil {
			t.Errorf("expected error for row %q", row)
		}
	}
}
