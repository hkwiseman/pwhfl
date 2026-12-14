// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package projections

import (
	"math"

	"github.com/hkwiseman/pwhfl/api/internal/scoring"
)

// BacktestGroup is the error for one position group, in fantasy points per
// game. Lower is better.
type BacktestGroup struct {
	Players int // players checked: MinGP games or more in the actual season

	// Players who also played the season before: the method against the
	// naive guess "same FP/G as last season".
	Returning      int
	ModelMAE       float64 // mean absolute error of the method
	LastSeasonMAE  float64 // mean absolute error of the naive guess
	ModelBias      float64 // mean of (projected - actual); positive means too high
	LastSeasonBias float64 // mean of (last season - actual) for the naive guess
	ReturningOther int     // returning players with history only in older seasons

	// Players with no history in any season given, projected from the
	// rookie average.
	Rookies    int
	RookieMAE  float64
	RookieBias float64
}

// BacktestResult holds one backtest, by group, and every player checked.
type BacktestResult struct {
	Groups map[Group]*BacktestGroup
	Rows   []BacktestRow // in projection order
}

// BacktestRow is one player's projection next to what she did.
type BacktestRow struct {
	ID        int
	Group     Group
	Estimate  bool    // no games in the weighted seasons: an average, not her own rates
	Rookie    bool    // no games in any season given: the rookie average
	Projected float64 // FP/G
	Actual    float64 // FP/G
}

// Backtest projects the actual season from history (the seasons before
// it, most recent first) and compares with what happened, for players with
// at least minGP games in the actual season. Positions come from the
// actual season.
func Backtest(s scoring.Settings, p Params, history []Season, actual Season, minGP int) BacktestResult {
	res := BacktestResult{Groups: map[Group]*BacktestGroup{
		Forwards: {}, Defenders: {}, Goalies: {},
	}}
	// A player can appear as both a skater and a goalie, so look players up
	// by ID and role. Forwards and defenders share the skater role.
	type key struct {
		id     int
		goalie bool
	}
	type truth struct {
		group Group
		fpg   float64
	}
	var targets []Target
	actualFPG := map[key]truth{}
	for _, x := range actual.Skaters {
		if x.GamesPlayed >= minGP {
			targets = append(targets, Target{ID: x.ID, Position: x.Position})
			actualFPG[key{x.ID, false}] = truth{GroupOf(x.Position), x.PointsPerGame.Float64()}
		}
	}
	for _, x := range actual.Goalies {
		if x.GamesPlayed >= minGP {
			targets = append(targets, Target{ID: x.ID, Position: "G"})
			actualFPG[key{x.ID, true}] = truth{Goalies, x.PointsPerGame.Float64()}
		}
	}
	last := map[key]float64{}
	if len(history) > 0 {
		for _, x := range history[0].Skaters {
			last[key{x.ID, false}] = x.PointsPerGame.Float64()
		}
		for _, x := range history[0].Goalies {
			last[key{x.ID, true}] = x.PointsPerGame.Float64()
		}
	}

	for _, pr := range Project(s, p, history, targets) {
		k := key{pr.ID, GroupOf(pr.Position) == Goalies}
		t := actualFPG[k]
		g := res.Groups[t.group]
		g.Players++
		diff := pr.PointsPerGame.Float64() - t.fpg
		res.Rows = append(res.Rows, BacktestRow{ID: pr.ID, Group: t.group, Estimate: pr.Estimate, Rookie: pr.Rookie,
			Projected: pr.PointsPerGame.Float64(), Actual: t.fpg})
		switch {
		case pr.Rookie:
			g.Rookies++
			g.RookieMAE += math.Abs(diff)
			g.RookieBias += diff
		default:
			if lastFPG, ok := last[k]; ok {
				g.Returning++
				g.ModelMAE += math.Abs(diff)
				g.ModelBias += diff
				g.LastSeasonMAE += math.Abs(lastFPG - t.fpg)
				g.LastSeasonBias += lastFPG - t.fpg
			} else {
				g.ReturningOther++
			}
		}
	}
	for _, g := range res.Groups {
		if g.Returning > 0 {
			n := float64(g.Returning)
			g.ModelMAE /= n
			g.ModelBias /= n
			g.LastSeasonMAE /= n
			g.LastSeasonBias /= n
		}
		if g.Rookies > 0 {
			n := float64(g.Rookies)
			g.RookieMAE /= n
			g.RookieBias /= n
		}
	}
	return res
}
