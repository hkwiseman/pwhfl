// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"context"
	"testing"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

type fakeTotals struct {
	skaters []feed.SkaterTotals
	goalies []feed.GoalieTotals
}

func (f fakeTotals) SkaterTotals(context.Context, int) ([]feed.SkaterTotals, error) {
	return f.skaters, nil
}
func (f fakeTotals) GoalieTotals(context.Context, int) ([]feed.GoalieTotals, error) {
	return f.goalies, nil
}

type fakeSeason struct {
	skaters []store.SkaterSeason
	goalies []store.GoalieSeason
}

func (f fakeSeason) SeasonGameCount(context.Context, int) (int, error) { return 1, nil }
func (f fakeSeason) SkaterSeasons(context.Context, int) ([]store.SkaterSeason, error) {
	return f.skaters, nil
}
func (f fakeSeason) GoalieSeasons(context.Context, int) ([]store.GoalieSeason, error) {
	return f.goalies, nil
}

func TestVerifyReportsEveryDifference(t *testing.T) {
	stats := feed.SkaterStats{GamesPlayed: 30, Goals: 16, Assists: 17, Shots: 58}
	f := fakeTotals{
		skaters: []feed.SkaterTotals{
			{PlayerID: 23, FirstName: "Kelly", LastName: "Pannek", NumTeams: 1, SkaterStats: stats, Hits: 7, IceTimeSeconds: 33917},
			// Traded: 19 games for team 8, 11 for team 1.
			{PlayerID: 36, FirstName: "Jessie", LastName: "Eldridge", NumTeams: 2,
				SkaterStats: feed.SkaterStats{GamesPlayed: 30, Goals: 14},
				ByTeam: []feed.SkaterTeamTotals{
					{TeamID: 8, SkaterStats: feed.SkaterStats{GamesPlayed: 19, Goals: 7}},
					{TeamID: 1, SkaterStats: feed.SkaterStats{GamesPlayed: 11, Goals: 7}},
				}},
			{PlayerID: 50, FirstName: "Only", LastName: "InFeed", SkaterStats: feed.SkaterStats{GamesPlayed: 2}},
			// Traded, but the feed's breakdown lists only one of her teams.
			{PlayerID: 40, FirstName: "Sam", LastName: "Split", NumTeams: 2,
				SkaterStats: feed.SkaterStats{GamesPlayed: 10},
				ByTeam:      []feed.SkaterTeamTotals{{TeamID: 3, SkaterStats: feed.SkaterStats{GamesPlayed: 6}}}},
			// Traded, no breakdown, and all our games are under one team.
			{PlayerID: 41, FirstName: "One", LastName: "Team", NumTeams: 2, SkaterStats: feed.SkaterStats{GamesPlayed: 3}},
			// Listed with two teams, but the one breakdown row covers every
			// game, so the split is fully checked (Samantha Isbell, 2025-26).
			{PlayerID: 42, FirstName: "Full", LastName: "Breakdown", NumTeams: 2,
				SkaterStats: feed.SkaterStats{GamesPlayed: 5},
				ByTeam:      []feed.SkaterTeamTotals{{TeamID: 4, SkaterStats: feed.SkaterStats{GamesPlayed: 5}}}},
		},
		goalies: []feed.GoalieTotals{{PlayerID: 28, FirstName: "Ann-Renée", LastName: "Desbiens", GamesPlayed: 25, Wins: 19, Shutouts: 7}},
	}
	s := fakeSeason{
		skaters: []store.SkaterSeason{
			{PlayerID: 23, Name: "Kelly Pannek", GamesPlayed: 30, Goals: 16, Assists: 17, Shots: 58, Hits: 7, IceTimeSeconds: 33900},
			{PlayerID: 36, Name: "Jessie Eldridge", GamesPlayed: 30, Goals: 14},
			// One goal credited to the wrong team's games.
			{PlayerID: 36, TeamID: 8, Name: "Jessie Eldridge", GamesPlayed: 19, Goals: 8},
			{PlayerID: 36, TeamID: 1, Name: "Jessie Eldridge", GamesPlayed: 11, Goals: 6},
			{PlayerID: 77, Name: "Only Ours", GamesPlayed: 1},
			{PlayerID: 40, Name: "Sam Split", GamesPlayed: 10},
			{PlayerID: 40, TeamID: 3, Name: "Sam Split", GamesPlayed: 6},
			{PlayerID: 40, TeamID: 5, Name: "Sam Split", GamesPlayed: 4},
			{PlayerID: 41, Name: "One Team", GamesPlayed: 3},
			{PlayerID: 41, TeamID: 2, Name: "One Team", GamesPlayed: 3},
			{PlayerID: 42, Name: "Full Breakdown", GamesPlayed: 5},
			{PlayerID: 42, TeamID: 4, Name: "Full Breakdown", GamesPlayed: 5},
		},
		goalies: []store.GoalieSeason{{PlayerID: 28, Name: "Ann-Renée Desbiens", GamesPlayed: 25, Wins: 18, Shutouts: 7}},
	}
	r, err := Verify(context.Background(), f, s, 8)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"player 28 Ann-Renée Desbiens: wins ours 18, feed 19",
		"player 36 Jessie Eldridge (team 1 only): goals ours 6, feed 7",
		"player 36 Jessie Eldridge (team 8 only): goals ours 8, feed 7",
		"player 50 Only InFeed: games played ours 0, feed 2",
		"player 77 Only Ours: games played (not in feed totals) ours 1, feed 0",
	}
	if len(r.Mismatches) != len(want) {
		t.Fatalf("mismatches:\n%v\nwant:\n%v", r.Mismatches, want)
	}
	for i, w := range want {
		eq(t, "mismatch", r.Mismatches[i].String(), w)
	}
	// Ice time is reported apart, and doesn't make the report fail.
	eq(t, "ice time differences", len(r.IceTime), 1)
	eq(t, "ice time", r.IceTime[0].String(), "player 23 Kelly Pannek: ice time (s) ours 33900, feed 33917")
	// A team part the feed's breakdown leaves out is listed apart, not
	// counted as a mismatch.
	eq(t, "unchecked splits", len(r.UncheckedSplits), 2)
	eq(t, "unchecked split", r.UncheckedSplits[0].String(),
		"player 41 One Team: teams played for ours 1, feed 2")
	eq(t, "unchecked split", r.UncheckedSplits[1].String(),
		"player 40 Sam Split (team 5 only): games played (team missing from feed breakdown) ours 4, feed 0")
	eq(t, "ok", r.OK(), false)
}

// Shootout saves and goals against are listed apart and don't fail the
// report: the feed counts blank shootout attempts differently from game
// to game (goalie 123: ours 12, feed 10 in 2024-25), and
// neither stat is scored.
func TestVerifyListsShootoutApart(t *testing.T) {
	f := fakeTotals{goalies: []feed.GoalieTotals{{PlayerID: 123, FirstName: "Shootout", LastName: "Goalie",
		GamesPlayed: 20, Wins: 9, ShootoutSaves: 10, ShootoutGoalsAgainst: 4}}}
	s := fakeSeason{goalies: []store.GoalieSeason{{PlayerID: 123, Name: "Shootout Goalie",
		GamesPlayed: 20, Wins: 9, ShootoutSaves: 12, ShootoutGoalsAgainst: 3}}}
	r, err := Verify(context.Background(), f, s, 5)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "mismatches", len(r.Mismatches), 0)
	eq(t, "shootout differences", len(r.Shootout), 2)
	eq(t, "shootout saves", r.Shootout[0].String(), "player 123 Shootout Goalie: shootout saves ours 12, feed 10")
	eq(t, "shootout GA", r.Shootout[1].String(), "player 123 Shootout Goalie: shootout goals against ours 3, feed 4")
	// Still compared: 15 goalie stats per goalie.
	eq(t, "stats checked", r.StatsChecked, 15)
	eq(t, "ok", r.OK(), true)
}

// Season sums read from the tables after importing the seven saved games.
// Expected values were added up from the saved JSON with a separate Python
// script.
func TestSeasonSumsFromSavedGames(t *testing.T) {
	pool := dbtest.New(t)
	client, _ := savedSeasonFeed(t, "s8")
	ctx := context.Background()
	st := store.New(pool)
	if _, err := Rosters(ctx, client, st, 8, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	if _, err := Games(ctx, savedGamesFeed{client}, st, 8, quietLogger()); err != nil {
		t.Fatal(err)
	}

	goalies, err := st.GoalieSeasons(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}
	g := map[int]store.GoalieSeason{}
	for _, x := range goalies {
		g[x.PlayerID] = x
	}
	// Desbiens: games 214 (shutout), 227 (shootout win), 247 (OT win).
	d := g[28]
	eq(t, "Desbiens", [7]int{d.GamesPlayed, d.Seconds, d.ShotsAgainst, d.Saves, d.GoalsAgainst, d.Wins, d.Shutouts},
		[7]int{3, 11243, 90, 87, 3, 3, 1})
	// Kirk: a win (210), a shootout loss (227), relief with no decision
	// over two stints (241) and an OT loss (322).
	k := g[211]
	eq(t, "Kirk", [9]int{k.GamesPlayed, k.Seconds, k.ShotsAgainst, k.Saves, k.GoalsAgainst, k.Wins, k.Losses, k.OTLosses, k.ShootoutLosses},
		[9]int{4, 12289, 102, 99, 3, 1, 0, 1, 1})

	skaters, err := st.SkaterSeasons(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}
	type key struct{ player, team int }
	sk := map[key]store.SkaterSeason{}
	totals := 0
	for _, x := range skaters {
		sk[key{x.PlayerID, x.TeamID}] = x
		if x.TeamID == 0 {
			totals++
		}
	}
	eq(t, "skaters with games", totals, 107)
	s := sk[key{32, 0}]
	eq(t, "Stacey", [8]int{s.GamesPlayed, s.Goals, s.Assists, s.Shots, s.Hits, s.BlockedShots, s.PlusMinus, s.IceTimeSeconds},
		[8]int{3, 0, 4, 16, 1, 1, 4, 3927})
	// Křížová played four of these games for Minnesota (2) and one for
	// New York (4) after her trade.
	eq(t, "Křížová all", [3]int{sk[key{104, 0}].GamesPlayed, sk[key{104, 0}].Assists, sk[key{104, 0}].Shots}, [3]int{5, 1, 5})
	eq(t, "Křížová MIN", sk[key{104, 2}].GamesPlayed, 4)
	eq(t, "Křížová NY", sk[key{104, 4}].GamesPlayed, 1)
}
