package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestEmitMakeupWorkdays(t *testing.T) {
	sources := map[string]calendarSource{"HU": {"HU", "u", ""}, "BR": {"BR", "u", ""}}
	byArea := map[string]map[int][]event{"HU": {2026: {
		{date: "2026-01-03", kind: "National"},
		{date: "2026-01-17", kind: "Optional"},
	}}}
	for _, tc := range []struct {
		name, want string
		days       []makeupWorkday
	}{
		{"valid and sorted", "", []makeupWorkday{{"2026-01-17", "", "HU"}, {"2026-01-10", "", "HU"}}},
		{"weekday", "not a weekend", []makeupWorkday{{"2026-01-09", "", "HU"}}},
		{"holiday", "is a holiday", []makeupWorkday{{"2026-01-03", "", "HU"}}},
		{"duplicate", "duplicate", []makeupWorkday{{"2026-01-10", "", "HU"}, {"2026-01-10", "", "HU"}}},
		{"uncovered", "not covered", []makeupWorkday{{"2027-01-09", "", "HU"}}},
		{"foreign source", "invalid source", []makeupWorkday{{"2026-01-10", "", "BR"}}},
		{"bad date", "cannot parse", []makeupWorkday{{"2026-1-10", "", "HU"}}},
	} {
		var b bytes.Buffer
		err := emitMakeupWorkdays(&b, map[string][]makeupWorkday{"HU": tc.days}, byArea, sources)
		if tc.want == "" {
			if err != nil || strings.Index(b.String(), "{2026,1,10,") > strings.Index(b.String(), "{2026,1,17,") {
				t.Errorf("%s: %v\n%s", tc.name, err, b.String())
			}
		} else if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want %q", tc.name, err, tc.want)
		}
	}
}
