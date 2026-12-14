// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package projections estimates each player's fantasy points per game for
// a coming season from past PWHL seasons.
//
// The method is Marcel-style (see the PWH-6 report):
//
//  1. Each stat becomes a per-game rate for every past season.
//  2. Seasons are weighted (3/2/1, most recent first), each also by the
//     games played that season.
//  3. K games of the position average (forwards, defenders or goalies)
//     are added, so a player with little history is pulled toward
//     average and one with a lot barely moves.
//  4. Goals are projected as shots per game times a shooting percentage
//     that is regressed harder, because shooting luck doesn't repeat.
//  5. Fantasy points come last, from the projected rates times the
//     scoring values, so a scoring change never needs a new projection.
//
// Players with no PWHL games get the average first-season rates of past
// rookies at their position, marked as an estimate.
package projections

import (
	"math"

	"github.com/hkwiseman/pwhfl/api/internal/leaders"
	"github.com/hkwiseman/pwhfl/api/internal/scoring"
)

// Params tune the method. Backtesting picks the values (see Backtest).
type Params struct {
	Weights []float64 // per past season, most recent first
	K       float64   // games of position average added to skater rates
	KShots  float64   // shots of position shooting % added to shooting %
	KGoalie float64   // games of goalie average added to goalie rates
	Games   int       // games in the projected season
}

// DefaultParams are the values chosen from the 2025-26 backtest
// (projected from 2024-25 and 2024). K 10 was best or near best for
// defenders and close for forwards; K 0 scored a little better for
// forwards but sits at the edge of the grid and trusts small samples
// fully, so it wasn't chosen from one season. KShots 150 is between the
// forward (higher) and defender (75) best. Goalies get the same K; no
// setting beat "same as last season" for them (10 returning goalies).
func DefaultParams() Params {
	return Params{Weights: []float64{3, 2, 1}, K: 10, KShots: 150, KGoalie: 10, Games: 30}
}

// Season is one past season's totals.
type Season struct {
	ID      int
	Skaters []leaders.Skater
	Goalies []leaders.Goalie
}

// Target is a player to project, with her current position and team.
type Target struct {
	ID        int
	FirstName string
	LastName  string
	Position  string // C, LW, RW, LD, RD, F, D or G
	Team      string
}

// Group is a position group: forwards, defenders or goalies.
type Group string

// The position groups.
const (
	Forwards  Group = "F"
	Defenders Group = "D"
	Goalies   Group = "G"
)

// GroupOf maps a feed position to its group.
func GroupOf(position string) Group {
	switch {
	case position == "G":
		return Goalies
	case scoring.IsDefender(position):
		return Defenders
	}
	return Forwards
}

// SkaterRates are projected per-game rates.
type SkaterRates struct {
	Goals, Assists, PowerPlayPoints, ShortHandedPoints, Shots, BlockedShots, Hits,
	FaceoffWins, PenaltyMinutes, HatTricks float64
}

// GoalieRates are projected per-game rates for goalies.
type GoalieRates struct {
	Wins, OTLosses, Shutouts, Saves, GoalsAgainst, Goals, Assists, PenaltyMinutes float64
}

// PastSeason is one season of a player's history, shown so projections can
// be checked by hand.
type PastSeason struct {
	Season        int
	GamesPlayed   int
	Points        scoring.Points
	PointsPerGame scoring.Points
}

// Projection is one player's projection.
type Projection struct {
	Target
	Estimate      bool         // no games in the weighted seasons: an average, not her own rates
	Rookie        bool         // no PWHL games in any season given: the rookie average
	History       []PastSeason // most recent first; empty for an estimate
	Skater        *SkaterRates // nil for goalies
	ShootingPct   float64      // skaters: regressed goals per shot
	Goalie        *GoalieRates // nil for skaters
	PointsPerGame scoring.Points
	SeasonPoints  scoring.Points // PointsPerGame × Params.Games
}

// skaterStats lists the counts the method projects, in SkaterRates order.
// Goals are handled separately (shots × shooting %).
func skaterCounts(s leaders.Skater) [10]float64 {
	return [10]float64{
		float64(s.Goals), float64(s.Assists), float64(s.PowerPlayPoints), float64(s.ShortHandedPoints),
		float64(s.Shots), float64(s.BlockedShots), float64(s.Hits), float64(s.FaceoffWins),
		float64(s.PenaltyMinutes), float64(s.HatTricks),
	}
}

func goalieCounts(g leaders.Goalie) [8]float64 {
	return [8]float64{
		float64(g.Wins), float64(g.OTLosses), float64(g.Shutouts), float64(g.Saves),
		float64(g.GoalsAgainst), float64(g.Goals), float64(g.Assists), float64(g.PenaltyMinutes),
	}
}

const (
	iGoals = iota
	iAssists
	iPPP
	iSHP
	iShots
	iBlocks
	iHits
	iFOW
	iPIM
	iHatTricks
)

// sums is a weighted pile of games and counts.
type sums[C [10]float64 | [8]float64] struct {
	games  float64
	counts C
}

func (s *sums[C]) add(weight float64, games int, counts C) {
	s.games += weight * float64(games)
	for i := range len(counts) {
		s.counts[i] += weight * counts[i]
	}
}

// Regressed returns (weighted count + k × average rate) / (weighted games + k),
// the core of the method. With no history and k = 0 it returns the average.
func Regressed(count, games, k, average float64) float64 {
	if games+k == 0 {
		return average
	}
	return (count + k*average) / (games + k)
}

// Project projects every target from history (most recent season first).
// Only the first len(p.Weights) seasons give rates; any older ones only
// tell a rookie from a player who returns after time away.
func Project(s scoring.Settings, p Params, history []Season, targets []Target) []Projection {
	m := newModel(p, history)
	out := make([]Projection, 0, len(targets))
	for _, t := range targets {
		out = append(out, m.project(s, t))
	}
	return out
}

type model struct {
	p       Params
	history []Season                 // every season given, most recent first
	window  int                      // how many of them are weighted into rates
	skaters []map[int]leaders.Skater // per season, by player
	goalies []map[int]leaders.Goalie
	avg     map[Group]sums[[10]float64]
	avgG    sums[[8]float64]
	rookie  map[Group]sums[[10]float64]
	rookieG sums[[8]float64]
}

func newModel(p Params, history []Season) *model {
	// Only the first len(p.Weights) seasons are weighted into rates, but
	// every season given is used to tell rookies from returning players.
	window := min(len(history), len(p.Weights))
	m := &model{p: p, history: history, window: window,
		avg: map[Group]sums[[10]float64]{}, rookie: map[Group]sums[[10]float64]{}}
	for i, season := range history {
		sk, gl := map[int]leaders.Skater{}, map[int]leaders.Goalie{}
		for _, x := range season.Skaters {
			sk[x.ID] = x
			if i < window {
				a := m.avg[GroupOf(x.Position)]
				a.add(p.Weights[i], x.GamesPlayed, skaterCounts(x))
				m.avg[GroupOf(x.Position)] = a
			}
		}
		for _, x := range season.Goalies {
			gl[x.ID] = x
			if i < window {
				m.avgG.add(p.Weights[i], x.GamesPlayed, goalieCounts(x))
			}
		}
		m.skaters = append(m.skaters, sk)
		m.goalies = append(m.goalies, gl)
	}
	// Rookies: players in a weighted season who played in none of the
	// older seasons we have (weighted or not). The oldest season given is
	// left out, since everyone is new there. Rookie seasons are averaged by
	// games played, not by season weight.
	for i := range min(window, len(history)-1) {
		for id, x := range m.skaters[i] {
			if !m.playedBefore(id, i, false) {
				r := m.rookie[GroupOf(x.Position)]
				r.add(1, x.GamesPlayed, skaterCounts(x))
				m.rookie[GroupOf(x.Position)] = r
			}
		}
		for id, x := range m.goalies[i] {
			if !m.playedBefore(id, i, true) {
				m.rookieG.add(1, x.GamesPlayed, goalieCounts(x))
			}
		}
	}
	return m
}

// playedAny reports whether a player appears in any season given.
func (m *model) playedAny(id int, goalie bool) bool {
	return m.playedBefore(id, -1, goalie)
}

// playedBefore reports whether a player appears in any season older than
// history[i].
func (m *model) playedBefore(id, i int, goalie bool) bool {
	for j := i + 1; j < len(m.history); j++ {
		if goalie {
			if _, ok := m.goalies[j][id]; ok {
				return true
			}
		} else if _, ok := m.skaters[j][id]; ok {
			return true
		}
	}
	return false
}

func rate(s sums[[10]float64], i int) float64 {
	if s.games == 0 {
		return 0
	}
	return s.counts[i] / s.games
}

func rateG(s sums[[8]float64], i int) float64 {
	if s.games == 0 {
		return 0
	}
	return s.counts[i] / s.games
}

func (m *model) project(s scoring.Settings, t Target) Projection {
	if GroupOf(t.Position) == Goalies {
		return m.projectGoalie(s, t)
	}
	pr := Projection{Target: t}
	group := GroupOf(t.Position)
	var own sums[[10]float64]
	for i := range m.window {
		x, ok := m.skaters[i][t.ID]
		if !ok {
			continue
		}
		own.add(m.p.Weights[i], x.GamesPlayed, skaterCounts(x))
		pr.History = append(pr.History, PastSeason{
			Season: m.history[i].ID, GamesPlayed: x.GamesPlayed, Points: x.Points, PointsPerGame: x.PointsPerGame,
		})
	}

	var r [10]float64
	if own.games == 0 {
		pr.Estimate = true
		pr.Rookie = !m.playedAny(t.ID, false)
		base := m.rookie[group]
		if !pr.Rookie || base.games == 0 {
			// Played only before the weighted seasons, or no rookies to
			// learn from: use the position average.
			base = m.avg[group]
		}
		for i := range r {
			r[i] = rate(base, i)
		}
		if shots := base.counts[iShots]; shots > 0 {
			pr.ShootingPct = base.counts[iGoals] / shots
		}
	} else {
		avg := m.avg[group]
		for i := range r {
			r[i] = Regressed(own.counts[i], own.games, m.p.K, rate(avg, i))
		}
		avgPct := 0.0
		if avg.counts[iShots] > 0 {
			avgPct = avg.counts[iGoals] / avg.counts[iShots]
		}
		pr.ShootingPct = Regressed(own.counts[iGoals], own.counts[iShots], m.p.KShots, avgPct)
		r[iGoals] = r[iShots] * pr.ShootingPct
	}
	rates := SkaterRates{
		Goals: r[iGoals], Assists: r[iAssists], PowerPlayPoints: r[iPPP], ShortHandedPoints: r[iSHP],
		Shots: r[iShots], BlockedShots: r[iBlocks], Hits: r[iHits], FaceoffWins: r[iFOW],
		PenaltyMinutes: r[iPIM], HatTricks: r[iHatTricks],
	}
	pr.Skater = &rates
	pr.PointsPerGame = SkaterPointsPerGame(s, rates, group == Defenders)
	pr.SeasonPoints = pr.PointsPerGame * scoring.Points(m.p.Games)
	return pr
}

func (m *model) projectGoalie(s scoring.Settings, t Target) Projection {
	pr := Projection{Target: t}
	var own sums[[8]float64]
	for i := range m.window {
		x, ok := m.goalies[i][t.ID]
		if !ok {
			continue
		}
		own.add(m.p.Weights[i], x.GamesPlayed, goalieCounts(x))
		pr.History = append(pr.History, PastSeason{
			Season: m.history[i].ID, GamesPlayed: x.GamesPlayed, Points: x.Points, PointsPerGame: x.PointsPerGame,
		})
	}
	var r [8]float64
	if own.games == 0 {
		pr.Estimate = true
		pr.Rookie = !m.playedAny(t.ID, true)
		base := m.rookieG
		if !pr.Rookie || base.games == 0 {
			base = m.avgG
		}
		for i := range r {
			r[i] = rateG(base, i)
		}
	} else {
		for i := range r {
			r[i] = Regressed(own.counts[i], own.games, m.p.KGoalie, rateG(m.avgG, i))
		}
	}
	rates := GoalieRates{
		Wins: r[0], OTLosses: r[1], Shutouts: r[2], Saves: r[3], GoalsAgainst: r[4],
		Goals: r[5], Assists: r[6], PenaltyMinutes: r[7],
	}
	pr.Goalie = &rates
	pr.PointsPerGame = GoaliePointsPerGame(s, rates)
	pr.SeasonPoints = pr.PointsPerGame * scoring.Points(m.p.Games)
	return pr
}

// SkaterPointsPerGame turns projected rates into fantasy points per game,
// rounded to the nearest hundredth.
func SkaterPointsPerGame(s scoring.Settings, r SkaterRates, defender bool) scoring.Points {
	v := s.Skater
	shot := v.Shot
	if defender {
		shot += v.DefenderShot
	}
	total := r.Goals*float64(v.Goal) + r.Assists*float64(v.Assist) + r.Shots*float64(shot) +
		r.BlockedShots*float64(v.BlockedShot) + r.Hits*float64(v.Hit) + r.FaceoffWins*float64(v.FaceoffWin) +
		r.PenaltyMinutes*float64(v.PenaltyMinute) + r.PowerPlayPoints*float64(v.PowerPlayPoint) +
		r.ShortHandedPoints*float64(v.ShortHandedPoint) + r.HatTricks*float64(v.HatTrick)
	return scoring.Points(math.Round(total))
}

// GoaliePointsPerGame turns projected goalie rates into fantasy points per
// game, rounded to the nearest hundredth.
func GoaliePointsPerGame(s scoring.Settings, r GoalieRates) scoring.Points {
	v := s.Goalie
	total := r.Wins*float64(v.Win) + r.OTLosses*float64(v.OvertimeLoss) + r.Shutouts*float64(v.Shutout) +
		r.Saves*float64(v.Save) + r.GoalsAgainst*float64(v.GoalAgainst) + r.Goals*float64(v.Goal) +
		r.Assists*float64(v.Assist) + r.PenaltyMinutes*float64(v.PenaltyMinute)
	return scoring.Points(math.Round(total))
}
