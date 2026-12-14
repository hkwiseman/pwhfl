// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package projections

import (
	"math"
	"testing"

	"github.com/hkwiseman/pwhfl/api/internal/leaders"
	"github.com/hkwiseman/pwhfl/api/internal/scoring"
)

// The report's worked example: 3×12 + 2×8 + 1×4 = 56 goals over
// 3×30 + 2×30 + 1×20 = 170 weighted games, plus 30 games at 0.17:
// 61.1 / 200 = 0.3055 goals per game.
func TestRegressedWorkedExample(t *testing.T) {
	if got := Regressed(56, 170, 30, 0.17); math.Abs(got-0.3055) > 1e-12 {
		t.Errorf("got %v, want 0.3055", got)
	}
	if got := Regressed(0, 0, 0, 0.4); got != 0.4 {
		t.Errorf("no history and no regression should give the average, got %v", got)
	}
}

func sk(id int, pos string, gp, g, a, sog int) leaders.Skater {
	return leaders.Skater{ID: id, Position: pos, GamesPlayed: gp, Goals: g, Assists: a, Shots: sog}
}

// A tiny league, worked out by hand (see the comments for each number).
//
//	Season 8 (weight 3): A  10 GP, 2 G, 3 A, 20 SOG;  B 10 GP, 0 G, 1 A, 10 SOG
//	Season 5 (weight 2): A  10 GP, 4 G, 1 A, 20 SOG;  C 10 GP, 1 G, 1 A, 10 SOG
//
// Forward averages, weighted: games 3×20 + 2×20 = 100; assists
// 3×4 + 2×2 = 16 (0.16/GP); shots 3×30 + 2×30 = 150 (1.5/GP); goals
// 3×2 + 2×5 = 16, so shooting 16/150.
func tinyLeague() []Season {
	return []Season{
		{ID: 8, Skaters: []leaders.Skater{sk(1, "F", 10, 2, 3, 20), sk(2, "C", 10, 0, 1, 10)}},
		{ID: 5, Skaters: []leaders.Skater{sk(1, "F", 10, 4, 1, 20), sk(3, "F", 10, 1, 1, 10)}},
	}
}

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %.10f, want %.10f", what, got, want)
	}
}

func TestProjectSkaterByHand(t *testing.T) {
	p := Params{Weights: []float64{3, 2}, K: 10, KShots: 20, KGoalie: 10, Games: 30}
	got := Project(scoring.Default(), p, tinyLeague(), []Target{{ID: 1, Position: "C"}})[0]
	if got.Estimate {
		t.Fatal("A has history; should not be an estimate")
	}
	r := got.Skater
	// Assists: own 3×3 + 2×1 = 11 over 50 games; (11 + 10×0.16) / 60 = 0.21
	near(t, "assists", r.Assists, 0.21)
	// Shots: own 3×20 + 2×20 = 100; (100 + 10×1.5) / 60 = 1.91666…
	near(t, "shots", r.Shots, 115.0/60)
	// Shooting: own goals 3×2 + 2×4 = 14 on 100 weighted shots, plus 20
	// shots at 16/150: (14 + 20×16/150) / 120
	pct := (14 + 20*16.0/150) / 120
	near(t, "shooting %", got.ShootingPct, pct)
	near(t, "goals", r.Goals, 115.0/60*pct)
	// FP/G = 8×0.2576852 + 6×0.21 + 1×1.9166667 = 5.238 -> 5.24
	if got.PointsPerGame.String() != "5.24" || got.SeasonPoints.String() != "157.2" {
		t.Errorf("FP/G %v, season %v; want 5.24 and 157.2", got.PointsPerGame, got.SeasonPoints)
	}
	if len(got.History) != 2 || got.History[0].Season != 8 || got.History[1].Season != 5 {
		t.Errorf("history = %+v", got.History)
	}
}

// B played in season 8 and not before, so B is the only rookie we know
// of: 0 G, 0.1 A and 1 SOG per game. A new forward gets exactly that:
// 6×0.1 + 1×1 = 1.6 FP/G, marked as an estimate.
func TestNewPlayerGetsRookieAverage(t *testing.T) {
	p := Params{Weights: []float64{3, 2}, K: 10, KShots: 20, KGoalie: 10, Games: 30}
	got := Project(scoring.Default(), p, tinyLeague(), []Target{{ID: 99, Position: "LW"}})[0]
	if !got.Estimate || !got.Rookie || len(got.History) != 0 {
		t.Fatalf("new player: estimate %v, rookie %v, history %v", got.Estimate, got.Rookie, got.History)
	}
	near(t, "rookie assists", got.Skater.Assists, 0.1)
	near(t, "rookie shots", got.Skater.Shots, 1)
	if got.PointsPerGame.String() != "1.6" {
		t.Errorf("rookie FP/G = %v, want 1.6", got.PointsPerGame)
	}
}

// A defender with the same rates as a forward scores more, from the
// defender shot bonus (1.5 per shot instead of 1).
func TestDefenderShotBonus(t *testing.T) {
	r := SkaterRates{Shots: 2, Assists: 0.5}
	f := SkaterPointsPerGame(scoring.Default(), r, false) // 2 + 3 = 5
	d := SkaterPointsPerGame(scoring.Default(), r, true)  // 3 + 3 = 6
	if f.String() != "5" || d.String() != "6" {
		t.Errorf("forward %v, defender %v; want 5 and 6", f, d)
	}
}

// Seasons beyond the weights are ignored.
func TestExtraSeasonsIgnored(t *testing.T) {
	p := Params{Weights: []float64{3, 2}, K: 10, KShots: 20, KGoalie: 10, Games: 30}
	league := append(tinyLeague(), Season{ID: 1, Skaters: []leaders.Skater{sk(1, "F", 10, 9, 9, 50)}})
	a := Project(scoring.Default(), p, tinyLeague(), []Target{{ID: 1, Position: "C"}})[0]
	b := Project(scoring.Default(), p, league, []Target{{ID: 1, Position: "C"}})[0]
	if a.PointsPerGame != b.PointsPerGame {
		t.Errorf("a third season changed a 2-weight projection: %v vs %v", a.PointsPerGame, b.PointsPerGame)
	}
}

// A player who played only in a season older than the weights is not a
// rookie: she gets the position average, and the extra season makes the
// rookie average leave her out. With weights {3} only season 8 is weighted.
// C played only in season 5.
//
// Forward average, season 8 only: 20 games, 2 G, 4 A, 30 SOG. Shooting
// regressed with no own shots is the average, 2/30, so goals = shots ×
// 2/30 = 0.1 per game. FP/G = 8×0.1 + 6×0.2 + 1.5 = 3.5.
func TestOlderSeasonPlayerIsNotARookie(t *testing.T) {
	p := Params{Weights: []float64{3}, K: 10, KShots: 20, KGoalie: 10, Games: 30}
	got := Project(scoring.Default(), p, tinyLeague(), []Target{{ID: 3, Position: "LW"}, {ID: 99, Position: "LW"}})
	c, rookie := got[0], got[1]
	if !c.Estimate || c.Rookie {
		t.Errorf("C: estimate %v, rookie %v; want true, false", c.Estimate, c.Rookie)
	}
	if c.PointsPerGame.String() != "3.5" {
		t.Errorf("C FP/G = %v, want the forward average 3.5", c.PointsPerGame)
	}
	// B is season 8's only rookie (absent from season 5): 1.6 FP/G.
	if !rookie.Rookie || rookie.PointsPerGame.String() != "1.6" {
		t.Errorf("new player: rookie %v, FP/G %v; want true, 1.6", rookie.Rookie, rookie.PointsPerGame)
	}
}

// Goalies, by hand. G1: season 8 10 GP, 6 W, 1 OTL, 2 SO, 250 SV, 20 GA;
// season 5 10 GP, 4 W, 2 OTL, 0 SO, 240 SV, 30 GA. G2 (season 5 only):
// 10 GP, 5 W, 1 OTL, 1 SO, 260 SV, 25 GA.
//
// Goalie averages: games 3×10 + 2×20 = 70; W 18 + 2×9 = 36; OTL 3 + 2×3 = 9;
// SO 6 + 2×1 = 8; SV 750 + 2×500 = 1750; GA 60 + 2×55 = 170.
// G1 own (50 games): W 26, OTL 7, SO 6, SV 1230, GA 120; K = 10.
// FP/G = 6×(26+10×36/70)/60 + 2×(7+10×9/70)/60 + 4×(6+10×8/70)/60
//
//   - 0.3×(1230+10×25)/60 − 2×(120+10×170/70)/60 = 6.457 -> 6.46
func TestProjectGoalieByHand(t *testing.T) {
	gl := func(id, gp, w, otl, so, sv, ga int) leaders.Goalie {
		return leaders.Goalie{ID: id, GamesPlayed: gp, Wins: w, OTLosses: otl, Shutouts: so, Saves: sv, GoalsAgainst: ga}
	}
	history := []Season{
		{ID: 8, Goalies: []leaders.Goalie{gl(1, 10, 6, 1, 2, 250, 20)}},
		{ID: 5, Goalies: []leaders.Goalie{gl(1, 10, 4, 2, 0, 240, 30), gl(2, 10, 5, 1, 1, 260, 25)}},
	}
	p := Params{Weights: []float64{3, 2}, K: 10, KShots: 20, KGoalie: 10, Games: 30}
	got := Project(scoring.Default(), p, history, []Target{{ID: 1, Position: "G"}, {ID: 7, Position: "G"}})
	near(t, "G1 saves", got[0].Goalie.Saves, (1230+10*25.0)/60)
	if got[0].PointsPerGame.String() != "6.46" {
		t.Errorf("G1 FP/G = %v, want 6.46", got[0].PointsPerGame)
	}
	// No rookie goalies in this history (G1 played in season 5), so a new
	// goalie falls back to the goalie average:
	// 6×36/70 + 2×9/70 + 4×8/70 + 0.3×25 − 2×170/70 = 6.4428… -> 6.44
	if !got[1].Estimate || got[1].PointsPerGame.String() != "6.44" {
		t.Errorf("new goalie: estimate %v, FP/G %v; want true, 6.44", got[1].Estimate, got[1].PointsPerGame)
	}
}

func TestBacktest(t *testing.T) {
	// Project season 8 from season 5 only. A returns, B is new.
	league := tinyLeague()
	p := Params{Weights: []float64{3}, K: 10, KShots: 20, KGoalie: 10, Games: 30}
	actual := league[0]
	for i := range actual.Skaters {
		x := &actual.Skaters[i]
		x.Points = scoring.Points(8*x.Goals+6*x.Assists+x.Shots) * scoring.P
		x.PointsPerGame = leaders.PerGame(x.Points, x.GamesPlayed)
	}
	for i := range league[1].Skaters {
		x := &league[1].Skaters[i]
		x.Points = scoring.Points(8*x.Goals+6*x.Assists+x.Shots) * scoring.P
		x.PointsPerGame = leaders.PerGame(x.Points, x.GamesPlayed)
	}
	res := Backtest(scoring.Default(), p, league[1:], actual, 5)
	f := res.Groups[Forwards]
	if f.Players != 2 || f.Returning != 1 || f.Rookies != 1 {
		t.Fatalf("forwards: %+v", f)
	}
	// A in season 5: 32 + 6 + 20 = 58 FP / 10 = 5.8; in season 8: 16 + 18 + 20 = 54 / 10 = 5.4.
	near(t, "naive error", f.LastSeasonMAE, 0.4)
	near(t, "naive bias", f.LastSeasonBias, 0.4) // 5.8 - 5.4: too high
	// One row per player checked, each with its own projection and truth.
	if len(res.Rows) != 2 {
		t.Fatalf("rows: %+v", res.Rows)
	}
	seen := map[int]int{}
	for _, r := range res.Rows {
		seen[r.ID]++
		switch r.ID {
		case 1:
			near(t, "A actual", r.Actual, 5.4)
			near(t, "A error", math.Abs(r.Projected-r.Actual), f.ModelMAE)
		case 2:
			near(t, "B actual", r.Actual, 1.6) // 6 + 10 = 16 FP over 10 games
		}
		if r.Estimate != (r.ID != 1) || r.Rookie != (r.ID != 1) {
			t.Errorf("row %+v: only B is an estimate and a rookie", r)
		}
	}
	if seen[1] != 1 || seen[2] != 1 {
		t.Errorf("rows per player = %v, want A and B once each", seen)
	}
	if f.ModelMAE <= 0 || f.RookieMAE <= 0 {
		t.Errorf("errors should be positive: %+v", f)
	}
}

// A skater and a goalie can share an ID. Each is checked against her own
// season, in her own group.
func TestBacktestSkaterAndGoalieShareID(t *testing.T) {
	g := leaders.Goalie{ID: 1, GamesPlayed: 10, Wins: 5, Saves: 250, GoalsAgainst: 20}
	history := []Season{{ID: 5,
		Skaters: []leaders.Skater{sk(1, "F", 10, 1, 1, 10)},
		Goalies: []leaders.Goalie{g}}}
	actual := Season{ID: 8,
		Skaters: []leaders.Skater{sk(1, "F", 10, 1, 1, 10)},
		Goalies: []leaders.Goalie{g}}
	actual.Skaters[0].PointsPerGame = leaders.PerGame(2400, 10) // 2.4
	actual.Goalies[0].PointsPerGame = leaders.PerGame(7000, 10) // 7
	p := Params{Weights: []float64{1}, K: 10, KShots: 20, KGoalie: 10, Games: 30}
	res := Backtest(scoring.Default(), p, history, actual, 5)
	if len(res.Rows) != 2 {
		t.Fatalf("rows: %+v", res.Rows)
	}
	for _, r := range res.Rows {
		want := map[Group]float64{Forwards: 2.4, Goalies: 7}[r.Group]
		near(t, string(r.Group)+" actual", r.Actual, want)
	}
	if res.Groups[Forwards].Returning != 1 || res.Groups[Goalies].Returning != 1 {
		t.Errorf("each role should return once: F %+v, G %+v", res.Groups[Forwards], res.Groups[Goalies])
	}
}
