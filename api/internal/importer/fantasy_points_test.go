// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"context"
	"io"
	"log/slog"
	"reflect"
	"testing"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/leaders"
	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// TestSavedGamesFantasyPoints imports the 7 saved 2025-26 games and scores
// them through the store and leaders packages. The expected numbers come
// from scripts/saved_games_fp.py, which reads the raw box-score JSON itself
// (not through our parser) and applies the standard scoring. Desbiens and
// Kirk were also worked out by hand:
//
//	Desbiens 214: W 6 + 33 sv * 0.3 + SO 4           = 19.9
//	         227: W 6 + 35 sv * 0.3 - 1 GA * 2       = 14.5  (shootout win)
//	         247: W 6 + 19 sv * 0.3 - 2 GA * 2       =  7.7
//	                                            total 42.1
//	Kirk     210: W 6 + 30 * 0.3 - 2                 = 13
//	         227: SOL 2 + 30 * 0.3 - 2               =  9
//	         241: no decision, 7 * 0.3               =  2.1
//	         322: OTL 2 + 32 * 0.3 - 2               =  9.6
//	                                            total 33.7
func TestSavedGamesFantasyPoints(t *testing.T) {
	pool := dbtest.New(t)
	client, _ := savedSeasonFeed(t, "s8")
	ctx := context.Background()
	st := store.New(pool)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := Rosters(ctx, client, st, 8, Options{}, logger); err != nil {
		t.Fatal(err)
	}
	if _, err := Games(ctx, savedGamesFeed{client}, st, 8, logger); err != nil {
		t.Fatal(err)
	}

	latest, err := st.LatestGameSeason(ctx)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "latest season with games", latest, 8)

	// The handler reads both kinds of lines from one snapshot; they must
	// be the same as the separate reads.
	lines, err := st.SeasonLines(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}
	skLines, glLines := lines.Skaters, lines.Goalies
	skAlone, err := st.SkaterLines(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}
	glAlone, err := st.GoalieLines(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(skLines, skAlone) || !reflect.DeepEqual(glLines, glAlone) {
		t.Fatal("SeasonLines differs from SkaterLines and GoalieLines")
	}
	eq(t, "skater lines", len(skLines), 266)
	eq(t, "goalie lines", len(glLines), 16)

	skaters := leaders.Skaters(scoring.Default(), skLines)
	goalies := leaders.Goalies(scoring.Default(), glLines)

	var skTotal, glTotal scoring.Points
	for _, s := range skaters {
		skTotal += s.Points
	}
	for _, g := range goalies {
		glTotal += g.Points
	}
	eq(t, "skaters", len(skaters), 107)
	eq(t, "skater points total", skTotal.String(), "1225")
	eq(t, "goalies", len(goalies), 8)
	eq(t, "goalie points total", glTotal.String(), "121.2")

	wantSkaters := []struct {
		id, gp int
		fp     string
	}{
		{20, 3, "56.2"},  // Coyne Schofield
		{31, 3, "54.4"},  // Poulin
		{42, 3, "48.2"},  // Roque
		{21, 4, "44.2"},  // Fox
		{32, 3, "41.2"},  // Stacey
		{23, 4, "39"},    // Pannek
		{189, 4, "37.8"}, // Curl-Salemme
		{44, 4, "32.6"},  // Shelton (defender)
	}
	for i, w := range wantSkaters {
		got := skaters[i]
		eq(t, "skater rank", got.ID, w.id)
		eq(t, "skater gp", got.GamesPlayed, w.gp)
		eq(t, "skater fp", got.Points.String(), w.fp)
	}

	wantGoalies := []struct {
		id, gp, sv, ga int
		fp, perGame    string
	}{
		{28, 3, 87, 3, "42.1", "14.03"}, // Desbiens
		{211, 4, 99, 3, "33.7", "8.43"}, // Kirk: 8.425 rounds up
		{123, 3, 67, 5, "22.1", "7.37"}, // Rooney
		{228, 2, 47, 3, "18.1", "9.05"}, // Osborne
		{22, 1, 31, 1, "13.3", "13.3"},  // Hensley
		{290, 1, 14, 2, "0.2", "0.2"},   // Woodland
		{85, 1, 14, 4, "-3.8", "-3.8"},  // Chuli
		{222, 1, 5, 3, "-4.5", "-4.5"},  // Philips
	}
	for i, w := range wantGoalies {
		got := goalies[i]
		eq(t, "goalie rank", got.ID, w.id)
		eq(t, "goalie line", [3]int{got.GamesPlayed, got.Saves, got.GoalsAgainst}, [3]int{w.gp, w.sv, w.ga})
		eq(t, "goalie fp", got.Points.String(), w.fp)
		eq(t, "goalie fp/g", got.PointsPerGame.String(), w.perGame)
	}

	// Kirk: 3 decisions (W, SOL, OTL) in 4 games, one in relief.
	k := goalies[1]
	eq(t, "Kirk record", [5]int{k.GamesStarted, k.Wins, k.Losses, k.OTLosses, k.Shutouts}, [5]int{3, 1, 0, 2, 0})
}
