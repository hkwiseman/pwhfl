// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// parseHistory reads the -history flag: season IDs, most recent first,
// separated by commas. Every entry must be a positive whole number, no ID
// may repeat, and the target season can't be part of its own history.
func parseHistory(s string, target int) ([]int, error) {
	var ids []int
	seen := map[int]bool{}
	for _, f := range strings.Split(s, ",") {
		f = strings.TrimSpace(f)
		id, err := strconv.Atoi(f)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("-history: %q is not a season ID", f)
		}
		if id == target {
			return nil, fmt.Errorf("-history: season %d is the target season", id)
		}
		if seen[id] {
			return nil, fmt.Errorf("-history: season %d is listed twice", id)
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids, nil
}

// seasonSpan is when a season's saved games started and ended.
type seasonSpan struct {
	ID          int
	First, Last time.Time
}

// spanOf finds the first and last game start among a season's lines. ok is
// false when the season has no lines.
func spanOf(id int, l store.SeasonLines) (span seasonSpan, ok bool) {
	span.ID = id
	add := func(t time.Time) {
		if !ok || t.Before(span.First) {
			span.First = t
		}
		if !ok || t.After(span.Last) {
			span.Last = t
		}
		ok = true
	}
	for _, x := range l.Skaters {
		add(x.StartAt)
	}
	for _, x := range l.Goalies {
		add(x.StartAt)
	}
	return span, ok
}

// checkChronology makes sure the history seasons are all over before the
// target season starts, and that they are listed most recent first, going
// by the saved game dates rather than by season ID (IDs aren't in date
// order: 9 is the 2026 playoffs, after season 8).
func checkChronology(target seasonSpan, history []seasonSpan) error {
	newer := target
	for i, h := range history {
		if !h.Last.Before(target.First) {
			return fmt.Errorf("season %d (games to %s) doesn't end before target season %d starts (%s)",
				h.ID, h.Last.Format(time.DateOnly), target.ID, target.First.Format(time.DateOnly))
		}
		if i > 0 && !h.Last.Before(newer.First) {
			return fmt.Errorf("-history must list the most recent season first: season %d (games to %s) doesn't end before season %d starts (%s)",
				h.ID, h.Last.Format(time.DateOnly), newer.ID, newer.First.Format(time.DateOnly))
		}
		newer = h
	}
	return nil
}
