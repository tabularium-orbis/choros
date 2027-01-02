package holidays_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestREADMEHolidayCoverage(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}

	const heading = "## Holiday coverage"
	_, rest, ok := strings.Cut(string(raw), heading)
	if !ok {
		t.Fatalf("README.md missing %q section", heading)
	}

	var got []choros.Alpha2
	inTable := false
	for line := range strings.SplitSeq(rest, "\n") {
		line = strings.TrimSpace(line)
		if !inTable {
			if strings.HasPrefix(line, "| Calendar |") {
				inTable = true
			}
			continue
		}
		if !strings.HasPrefix(line, "|") {
			break
		}
		if strings.HasPrefix(line, "|---") {
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) < 3 {
			continue
		}
		cell := strings.TrimSpace(fields[1])
		// Extract leading calendar token (handles "ES and ES-*" and "GB and GB-*").
		code, _, _ := strings.Cut(cell, " ")
		// Skip subdivision-only rows such as "AU-* (all 8 states/territories)".
		if strings.HasSuffix(code, "-*") {
			continue
		}
		got = append(got, choros.Alpha2(code))
	}

	if !inTable {
		t.Fatal("README.md missing holiday coverage table")
	}

	want := holidays.SupportedCountries()
	if !slices.Equal(got, want) {
		t.Fatalf("README.md holiday coverage countries mismatch:\n got: %v\nwant: %v", got, want)
	}
}
