// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"context"
	"fmt"
	"sort"

	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// TotalsFeed is the part of feed.Client the check uses.
type TotalsFeed interface {
	SkaterTotals(ctx context.Context, seasonID int) ([]feed.SkaterTotals, error)
	GoalieTotals(ctx context.Context, seasonID int) ([]feed.GoalieTotals, error)
}

// SeasonReader is the part of store.Store the check uses.
type SeasonReader interface {
	SeasonGameCount(ctx context.Context, seasonID int) (int, error)
	SkaterSeasons(ctx context.Context, seasonID int) ([]store.SkaterSeason, error)
	GoalieSeasons(ctx context.Context, seasonID int) ([]store.GoalieSeason, error)
}

// Mismatch is one stat where our summed games differ from the feed's
// season total.
type Mismatch struct {
	PlayerID int
	Name     string
	TeamID   int // set when the difference is in one team's part of a season
	Stat     string
	Ours     int
	Feed     int
}

func (m Mismatch) String() string {
	team := ""
	if m.TeamID != 0 {
		team = fmt.Sprintf(" (team %d only)", m.TeamID)
	}
	return fmt.Sprintf("player %d %s%s: %s ours %d, feed %d", m.PlayerID, m.Name, team, m.Stat, m.Ours, m.Feed)
}

// VerifyReport is the result of comparing a season's saved games with the
// feed's season totals. Every difference is listed; nothing is rounded
// away or skipped.
type VerifyReport struct {
	Games          int // games saved for the season
	SkatersChecked int
	GoaliesChecked int
	StatsChecked   int        // individual numbers compared
	Mismatches     []Mismatch // everything else, by player then stat
	// IceTime lists ice time differences apart from Mismatches, because
	// the feed's per-game ice time is known to be approximate.
	IceTime []Mismatch
	// Shootout lists goalie shootout save and shootout goals-against
	// differences apart from Mismatches. The feed counts a blank shootout
	// attempt (no shooter or no result) differently from game to game, and
	// neither stat is scored. Listed apart; doesn't make the report fail.
	Shootout []Mismatch
	// UncheckedSplits lists team parts we have saved games for that the
	// feed's per-team breakdown leaves out (it sometimes lists fewer teams
	// than a traded player played for). The season total still covers
	// them, but how it splits across teams couldn't be checked. Listed
	// apart; doesn't make the report fail.
	UncheckedSplits []Mismatch
}

// OK reports whether every compared number matched (ice time and
// shootout saves and goals against aside).
func (r VerifyReport) OK() bool { return len(r.Mismatches) == 0 }

// Verify sums each player's saved games for a season and compares them,
// stat by stat, with the feed's season totals. A player in one list but
// not the other shows up as a games-played mismatch. For a skater who
// changed teams, each team's part is compared too.
func Verify(ctx context.Context, f TotalsFeed, s SeasonReader, seasonID int) (VerifyReport, error) {
	var r VerifyReport
	var err error
	if r.Games, err = s.SeasonGameCount(ctx, seasonID); err != nil {
		return r, err
	}
	if r.Games == 0 {
		return r, fmt.Errorf("no games saved for season %d; run import-games first", seasonID)
	}

	feedSkaters, err := f.SkaterTotals(ctx, seasonID)
	if err != nil {
		return r, fmt.Errorf("fetching skater totals: %w", err)
	}
	feedGoalies, err := f.GoalieTotals(ctx, seasonID)
	if err != nil {
		return r, fmt.Errorf("fetching goalie totals: %w", err)
	}
	ourSkaters, err := s.SkaterSeasons(ctx, seasonID)
	if err != nil {
		return r, err
	}
	ourGoalies, err := s.GoalieSeasons(ctx, seasonID)
	if err != nil {
		return r, err
	}

	type key struct{ player, team int }
	ours := map[key]store.SkaterSeason{}
	for _, o := range ourSkaters {
		ours[key{o.PlayerID, o.TeamID}] = o
	}
	compare := func(id, team int, name, stat string, ourV, feedV int) {
		r.StatsChecked++
		if ourV != feedV {
			r.Mismatches = append(r.Mismatches, Mismatch{id, name, team, stat, ourV, feedV})
		}
	}

	seen := map[int]bool{}
	for _, ft := range feedSkaters {
		seen[ft.PlayerID] = true
		r.SkatersChecked++
		name := ft.FirstName + " " + ft.LastName
		o := ours[key{ft.PlayerID, 0}]
		if o.Name != "" {
			name = o.Name
		}
		compareSkaterStats(func(stat string, a, b int) { compare(ft.PlayerID, 0, name, stat, a, b) }, o, ft.SkaterStats)
		compare(ft.PlayerID, 0, name, "hits", o.Hits, ft.Hits)
		compare(ft.PlayerID, 0, name, "blocked shots", o.BlockedShots, ft.BlockedShots)
		if o.IceTimeSeconds != ft.IceTimeSeconds {
			r.IceTime = append(r.IceTime, Mismatch{ft.PlayerID, name, 0, "ice time (s)", o.IceTimeSeconds, ft.IceTimeSeconds})
		}
		for _, bt := range ft.ByTeam {
			ot := ours[key{ft.PlayerID, bt.TeamID}]
			compareSkaterStats(func(stat string, a, b int) { compare(ft.PlayerID, bt.TeamID, name, stat, a, b) }, ot, bt.SkaterStats)
		}
	}
	feedTeams := map[key]bool{}
	for _, ft := range feedSkaters {
		for _, bt := range ft.ByTeam {
			feedTeams[key{ft.PlayerID, bt.TeamID}] = true
		}
	}
	teamRows := map[int]int{}
	for _, o := range ourSkaters {
		if o.TeamID != 0 {
			teamRows[o.PlayerID]++
		}
	}
	for _, ft := range feedSkaters {
		// The feed says she played for more teams than our saved games
		// show, and its breakdown didn't name the one we're missing.
		// A breakdown whose rows add up to all her games is complete even
		// with fewer rows than NumTeams (the feed can count a team she
		// never played a game for).
		byTeamGames := 0
		for _, bt := range ft.ByTeam {
			byTeamGames += bt.GamesPlayed
		}
		if ft.NumTeams > 1 && teamRows[ft.PlayerID] < ft.NumTeams && len(ft.ByTeam) < ft.NumTeams &&
			byTeamGames < ft.GamesPlayed {
			r.UncheckedSplits = append(r.UncheckedSplits,
				Mismatch{ft.PlayerID, ft.FirstName + " " + ft.LastName, 0, "teams played for", teamRows[ft.PlayerID], ft.NumTeams})
		}
	}
	for _, o := range ourSkaters {
		if o.TeamID != 0 && teamRows[o.PlayerID] > 1 && seen[o.PlayerID] && !feedTeams[key{o.PlayerID, o.TeamID}] {
			r.UncheckedSplits = append(r.UncheckedSplits,
				Mismatch{o.PlayerID, o.Name, o.TeamID, "games played (team missing from feed breakdown)", o.GamesPlayed, 0})
		}
	}
	for _, o := range ourSkaters {
		if o.TeamID == 0 && !seen[o.PlayerID] {
			// Someone we have games for whom the feed's totals leave out.
			compare(o.PlayerID, 0, o.Name, "games played (not in feed totals)", o.GamesPlayed, 0)
		}
	}

	ourG := map[int]store.GoalieSeason{}
	for _, o := range ourGoalies {
		ourG[o.PlayerID] = o
	}
	seenG := map[int]bool{}
	for _, ft := range feedGoalies {
		seenG[ft.PlayerID] = true
		r.GoaliesChecked++
		o := ourG[ft.PlayerID]
		name := ft.FirstName + " " + ft.LastName
		c := func(stat string, a, b int) { compare(ft.PlayerID, 0, name, stat, a, b) }
		c("games played", o.GamesPlayed, ft.GamesPlayed)
		c("seconds", o.Seconds, ft.Seconds)
		c("shots against", o.ShotsAgainst, ft.ShotsAgainst)
		c("saves", o.Saves, ft.Saves)
		c("goals against", o.GoalsAgainst, ft.GoalsAgainst)
		c("wins", o.Wins, ft.Wins)
		c("regulation losses", o.Losses, ft.Losses)
		c("OT losses", o.OTLosses, ft.OTLosses)
		c("shootout losses", o.ShootoutLosses, ft.ShootoutLosses)
		c("shutouts", o.Shutouts, ft.Shutouts)
		so := func(stat string, a, b int) {
			r.StatsChecked++
			if a != b {
				r.Shootout = append(r.Shootout, Mismatch{ft.PlayerID, name, 0, stat, a, b})
			}
		}
		so("shootout saves", o.ShootoutSaves, ft.ShootoutSaves)
		so("shootout goals against", o.ShootoutGoalsAgainst, ft.ShootoutGoalsAgainst)
		c("goals", o.Goals, ft.Goals)
		c("assists", o.Assists, ft.Assists)
		c("penalty minutes", o.PenaltyMinutes, ft.PenaltyMinutes)
	}
	for _, o := range ourGoalies {
		if !seenG[o.PlayerID] {
			compare(o.PlayerID, 0, o.Name, "goalie games played (not in feed totals)", o.GamesPlayed, 0)
		}
	}

	sort.SliceStable(r.Mismatches, func(i, j int) bool {
		a, b := r.Mismatches[i], r.Mismatches[j]
		if a.PlayerID != b.PlayerID {
			return a.PlayerID < b.PlayerID
		}
		return a.TeamID < b.TeamID
	})
	return r, nil
}

// compareSkaterStats compares the stats found in both a season total and a
// per-team total. Shootout goals and attempts aren't in box scores, so
// they aren't compared.
func compareSkaterStats(c func(stat string, ours, feed int), o store.SkaterSeason, f feed.SkaterStats) {
	c("games played", o.GamesPlayed, f.GamesPlayed)
	c("goals", o.Goals, f.Goals)
	c("assists", o.Assists, f.Assists)
	c("power-play goals", o.PowerPlayGoals, f.PowerPlayGoals)
	c("power-play assists", o.PowerPlayAssists, f.PowerPlayAssists)
	c("short-handed goals", o.ShortHandedGoals, f.ShortHandedGoals)
	c("short-handed assists", o.ShortHandedAssists, f.ShortHandedAssists)
	c("game-winning goals", o.GameWinningGoals, f.GameWinningGoals)
	c("shots", o.Shots, f.Shots)
	c("penalty minutes", o.PenaltyMinutes, f.PenaltyMinutes)
	c("plus/minus", o.PlusMinus, f.PlusMinus)
	c("faceoff wins", o.FaceoffWins, f.FaceoffWins)
	c("faceoff attempts", o.FaceoffAttempts, f.FaceoffAttempts)
}
