// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import "testing"

func TestParseHeight(t *testing.T) {
	cases := []struct {
		in     string
		want   int
		wantOK bool
	}{
		// Both spellings appear in the saved Montréal roster.
		{`5'7"`, 67, true},
		{`5'7''`, 67, true},
		{`5'11"`, 71, true},
		{`6'0"`, 72, true},
		{`5' 8"`, 68, true},
		{`5'8`, 68, true},
		{`5'10`, 70, true}, // Boston roster, no inch mark
		{`5'8'`, 68, true}, // Ottawa roster, one apostrophe
		{"5’6”", 66, true}, // San Jose roster, curly quotes
		{` 5'4" `, 64, true},
		{"5’9”", 69, true},
		{"", 0, false},
		{"0", 0, false},
		{`5'12"`, 0, false},
		{`7'0"`, 84, true},
		{`7'1"`, 0, false}, // above the database's 84-inch limit
		{`4'0"`, 48, true},
		{`5-8`, 0, false},
		{`170 cm`, 0, false},
		{`5'7"x`, 0, false},
	}
	for _, c := range cases {
		got, ok := ParseHeight(c.in)
		if got != c.want || ok != c.wantOK {
			t.Errorf("ParseHeight(%q) = %d, %v; want %d, %v", c.in, got, ok, c.want, c.wantOK)
		}
	}
}
