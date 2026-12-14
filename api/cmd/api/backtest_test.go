// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

func TestParseHistory(t *testing.T) {
	got, err := parseHistory(" 5, 1 ", 8)
	if err != nil || !slices.Equal(got, []int{5, 1}) {
		t.Fatalf("parseHistory(5,1) = %v, %v", got, err)
	}
	for in, want := range map[string]string{
		"":      "not a season ID",
		"5,":    "not a season ID",
		"5,x":   "not a season ID",
		"0":     "not a season ID",
		"-1":    "not a season ID",
		"5,5":   "listed twice",
		"5,8,1": "target season",
	} {
		_, err := parseHistory(in, 8)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("parseHistory(%q) error = %v, want %q", in, err, want)
		}
	}
}

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestSpanOf(t *testing.T) {
	l := store.SeasonLines{
		Skaters: []store.SkaterLine{{StartAt: day("2025-12-01")}, {StartAt: day("2026-03-01")}},
		Goalies: []store.GoalieLine{{StartAt: day("2025-11-21")}, {StartAt: day("2026-04-25")}},
	}
	got, ok := spanOf(8, l)
	want := seasonSpan{ID: 8, First: day("2025-11-21"), Last: day("2026-04-25")}
	if !ok || got != want {
		t.Errorf("spanOf = %+v, %v; want %+v", got, ok, want)
	}
	if _, ok := spanOf(9, store.SeasonLines{}); ok {
		t.Error("spanOf(no lines) ok = true")
	}
}

func TestCheckChronology(t *testing.T) {
	s1 := seasonSpan{ID: 1, First: day("2024-01-01"), Last: day("2024-05-05")}
	s5 := seasonSpan{ID: 5, First: day("2024-11-30"), Last: day("2025-04-26")}
	s8 := seasonSpan{ID: 8, First: day("2025-11-21"), Last: day("2026-04-25")}
	s9 := seasonSpan{ID: 9, First: day("2026-04-29"), Last: day("2026-05-20")}

	if err := checkChronology(s8, []seasonSpan{s5, s1}); err != nil {
		t.Errorf("8 from 5,1: %v", err)
	}
	for name, c := range map[string]struct {
		target  seasonSpan
		history []seasonSpan
		want    string
	}{
		"later season in history": {s8, []seasonSpan{s9, s5}, "doesn't end before target"},
		"oldest first":            {s8, []seasonSpan{s1, s5}, "most recent season first"},
		"overlapping target":      {s5, []seasonSpan{{ID: 4, First: day("2024-01-01"), Last: day("2024-11-30")}}, "doesn't end before target"},
	} {
		err := checkChronology(c.target, c.history)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %v, want %q", name, err, c.want)
		}
	}
}
