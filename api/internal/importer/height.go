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
// false for empty or unrecognized text, and for inches of 12 or more.
func ParseHeight(s string) (int, bool) {
	s = strings.TrimSpace(s)
	s = strings.NewReplacer("’", "'", "′", "'", "”", `"`, "″", `"`).Replace(s)
	m := heightRE.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	feet, _ := strconv.Atoi(m[1])
	inches, _ := strconv.Atoi(m[2])
	if inches > 11 {
		return 0, false
	}
	return feet*12 + inches, true
}
