// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package standings works out the PWHL table from final scores.
//
// Points follow the league's 3-2-1-0 system: 3 for a regulation win, 2 for
// an overtime or shootout win, 1 for an overtime or shootout loss and 0 for
// a regulation loss. Teams level on points are ordered by the league's
// published tiebreakers (thepwhl.com/en/playoff-tiebreaker-procedure):
//
//  1. fewer games played
//  2. more regulation wins
//  3. more regulation plus overtime wins (shootout wins left out)
//  4. more wins of any kind
//  5. more points in games between the tied teams (as a share of the
//     points available when three or more are tied)
//  6. better goal difference
//  7. more goals for
//
// Goals include the extra goal a shootout winner is given, as the league's
// own GF and GA columns do. If every step ties, teams are listed by code so
// the order never changes between requests.
package standings

import (
	"cmp"
	"slices"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Points per result.
const (
	RegulationWinPoints = 3
	ExtraTimeWinPoints  = 2 // overtime or shootout win
	ExtraTimeLossPoints = 1 // overtime or shootout loss
)

// Row is one team's line in the table.
type Row struct {
	Team store.Team

	GamesPlayed    int
	RegulationWins int
	OvertimeWins   int // won in overtime, not a shootout
	ShootoutWins   int
	OvertimeLosses int // lost in overtime, not a shootout
	ShootoutLosses int
	Losses         int // regulation losses
	GoalsFor       int
	GoalsAgainst   int
	Points         int
}

// Wins counts wins of any kind.
func (r Row) Wins() int { return r.RegulationWins + r.OvertimeWins + r.ShootoutWins }

// GoalDiff is goals for minus goals against.
func (r Row) GoalDiff() int { return r.GoalsFor - r.GoalsAgainst }

// Compute returns the league table for teams from the final games in
// games, best team first. Games that aren't final, or that involve a team
// not in teams, are left out.
func Compute(teams []store.Team, games []store.ScheduleGame) []Row {
	rows := make([]*Row, len(teams))
	byID := make(map[int]*Row, len(teams))
	for i, t := range teams {
		rows[i] = &Row{Team: t}
		byID[t.ID] = rows[i]
	}
	for _, g := range games {
		home, visitor := byID[g.HomeTeamID], byID[g.VisitorTeamID]
		if !g.Final || home == nil || visitor == nil {
			continue
		}
		add(home, g, g.HomeGoals, g.VisitorGoals)
		add(visitor, g, g.VisitorGoals, g.HomeGoals)
	}
	out := make([]Row, len(rows))
	for i, r := range rows {
		out[i] = *r
	}
	order(out, games)
	return out
}

// Conference returns one conference's table: its teams' rows from the
// league table (every game counts, including games against the other
// conference), ordered again so that head to head is worked out among
// the conference's tied teams only.
func Conference(league []Row, name string, games []store.ScheduleGame) []Row {
	var out []Row
	for _, r := range league {
		if r.Team.Conference == name {
			out = append(out, r)
		}
	}
	order(out, games)
	return out
}

// order sorts rows by points, then settles each group level on points.
func order(rows []Row, games []store.ScheduleGame) {
	slices.SortStableFunc(rows, func(a, b Row) int { return cmp.Compare(b.Points, a.Points) })
	for start := 0; start < len(rows); {
		end := start + 1
		for end < len(rows) && rows[end].Points == rows[start].Points {
			end++
		}
		settle(rows[start:end], games, 0)
		start = end
	}
}

func add(r *Row, g store.ScheduleGame, gf, ga int) {
	r.GamesPlayed++
	r.GoalsFor += gf
	r.GoalsAgainst += ga
	won := gf > ga
	switch {
	case won && g.Shootout:
		r.ShootoutWins++
	case won && g.Overtime:
		r.OvertimeWins++
	case won:
		r.RegulationWins++
	case g.Shootout:
		r.ShootoutLosses++
	case g.Overtime:
		r.OvertimeLosses++
	default:
		r.Losses++
	}
	r.Points = r.RegulationWins*RegulationWinPoints +
		(r.OvertimeWins+r.ShootoutWins)*ExtraTimeWinPoints +
		(r.OvertimeLosses+r.ShootoutLosses)*ExtraTimeLossPoints
}

// tiebreaker reports a team's value for one step; higher is better. The
// group is the set of teams still tied when the step is applied, which
// only the head-to-head step uses.
type tiebreaker func(r Row, group []Row, games []store.ScheduleGame) float64

var tiebreakers = []tiebreaker{
	func(r Row, _ []Row, _ []store.ScheduleGame) float64 { return -float64(r.GamesPlayed) },
	func(r Row, _ []Row, _ []store.ScheduleGame) float64 { return float64(r.RegulationWins) },
	func(r Row, _ []Row, _ []store.ScheduleGame) float64 {
		return float64(r.RegulationWins + r.OvertimeWins)
	},
	func(r Row, _ []Row, _ []store.ScheduleGame) float64 { return float64(r.Wins()) },
	headToHead,
	func(r Row, _ []Row, _ []store.ScheduleGame) float64 { return float64(r.GoalDiff()) },
	func(r Row, _ []Row, _ []store.ScheduleGame) float64 { return float64(r.GoalsFor) },
}

// settle orders group (teams level on points) in place, starting at
// tiebreaker step. Each step splits the group into smaller groups that are
// still level, and each of those carries on with the next step, so head to
// head is always worked out among the teams that are actually still tied.
func settle(group []Row, games []store.ScheduleGame, step int) {
	if len(group) < 2 {
		return
	}
	if step == len(tiebreakers) {
		slices.SortFunc(group, func(a, b Row) int { return cmp.Compare(a.Team.Code, b.Team.Code) })
		return
	}
	tb := tiebreakers[step]
	snapshot := slices.Clone(group)
	value := make(map[int]float64, len(group))
	for _, r := range snapshot {
		value[r.Team.ID] = tb(r, snapshot, games)
	}
	slices.SortStableFunc(group, func(a, b Row) int { return cmp.Compare(value[b.Team.ID], value[a.Team.ID]) })
	for start := 0; start < len(group); {
		end := start + 1
		for end < len(group) && value[group[end].Team.ID] == value[group[start].Team.ID] {
			end++
		}
		settle(group[start:end], games, step+1)
		start = end
	}
}

// headToHead is the share of available points a team took in games against
// the other teams in group. With two teams this orders them the same way
// as raw points would.
//
// The league leaves out "the first game played in the city with the extra
// game" when tied teams played an odd number of times. That isn't applied
// here yet: it needs to know where each game was played, which the
// schedule only gives as free text (and Takeover Tour games are played in
// neither city).
func headToHead(r Row, group []Row, games []store.ScheduleGame) float64 {
	in := make(map[int]bool, len(group))
	for _, g := range group {
		in[g.Team.ID] = true
	}
	var got, played int
	for _, g := range games {
		if !g.Final || !in[g.HomeTeamID] || !in[g.VisitorTeamID] {
			continue
		}
		var gf, ga int
		switch r.Team.ID {
		case g.HomeTeamID:
			gf, ga = g.HomeGoals, g.VisitorGoals
		case g.VisitorTeamID:
			gf, ga = g.VisitorGoals, g.HomeGoals
		default:
			continue
		}
		played++
		switch {
		case gf > ga && !g.Overtime:
			got += RegulationWinPoints
		case gf > ga:
			got += ExtraTimeWinPoints
		case g.Overtime:
			got += ExtraTimeLossPoints
		}
	}
	if played == 0 {
		return 0
	}
	return float64(got) / float64(played*RegulationWinPoints)
}
