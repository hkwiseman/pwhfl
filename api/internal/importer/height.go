// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"regexp"
	"strconv"
	"strings"
)

// heightRE matches feet and inches as the feed writes them. The 2026-27
// rosters use 5'8" and 5'8” (two apostrophes), plus one each of 5'10 (no
// inch mark), 5'8' (one apostrophe) and curly quotes, which are turned
// into straight ones first. 5' 8" is accepted too.
var heightRE = regexp.MustCompile(`^([4-7])'\s*(\d{1,2})\s*(?:"|''|')?$`)

// ParseHeight turns the feed's height text into total inches. It returns
// false for empty or unrecognized text, for inches of 12 or more, and for
// anything outside 4'0" to 7'0".
func ParseHeight(s string) (int, bool) {
	s = strings.TrimSpace(s)
	s = strings.NewReplacer("’", "'", "′", "'", "”", `"`, "″", `"`).Replace(s)
	m := heightRE.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	feet, _ := strconv.Atoi(m[1])
	inches, _ := strconv.Atoi(m[2])
	total := feet*12 + inches
	// 48-84 matches the players.height_in CHECK, so a bad value fails here
	// (saved as unknown, with a warning) instead of aborting the import.
	if inches > 11 || total < 48 || total > 84 {
		return 0, false
	}
	return total, true
}
