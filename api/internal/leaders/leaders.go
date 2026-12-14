// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package leaders adds up a season's fantasy points per player and serves
// them over HTTP:
//
//	GET /api/leaders?season=ID   skaters and goalies, most points first
//
// Without ?season it uses the newest season that has saved games. Every
// game is scored on its own (a hat trick is a one-game bonus, and a
// defender's shot bonus follows the position listed for that game), then
// the games are summed.
package leaders

import (
	"cmp"
	"slices"

	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Skater is one skater's season.
type Skater struct {
	ID        int
	FirstName string
	LastName  string
	Position  string   // from her most recent game
	Teams     []string // team codes in the order she played for them

	GamesPlayed       int
	Goals             int
	Assists           int
	PowerPlayPoints   int
	ShortHandedPoints int
	Shots             int
	BlockedShots      int
	Hits              int
	FaceoffWins       int
	PenaltyMinutes    int
	HatTricks         int

	Points        scoring.Points
	PointsPerGame scoring.Points // rounded to the nearest hundredth
}

// Goalie is one goalie's season.
type Goalie struct {
	ID        int
	FirstName string
	LastName  string
	Teams     []string

	GamesPlayed    int
	GamesStarted   int
	Wins           int
	Losses         int // regulation
	OTLosses       int // overtime and shootout losses
	Shutouts       int
	Saves          int
	GoalsAgainst   int
	Goals          int
	Assists        int
	PenaltyMinutes int

	Points        scoring.Points
	PointsPerGame scoring.Points
}

// Skaters scores and sums each player's lines. Lines may come in any
// order; the result is sorted by points, most first.
func Skaters(s scoring.Settings, lines []store.SkaterLine) []Skater {
	byID := map[int]*Skater{}
	lastGame := map[int]store.SkaterLine{}
	for _, l := range lines {
		k := byID[l.PlayerID]
		if k == nil {
			k = &Skater{ID: l.PlayerID, FirstName: l.FirstName, LastName: l.LastName}
			byID[l.PlayerID] = k
		}
		if prev, ok := lastGame[l.PlayerID]; !ok || later(l.StartAt.Unix(), l.GameID, prev.StartAt.Unix(), prev.GameID) {
			lastGame[l.PlayerID] = l
		}
		k.GamesPlayed++
		k.Goals += l.Goals
		k.Assists += l.Assists
		k.PowerPlayPoints += l.PowerPlayGoals + l.PowerPlayAssists
		k.ShortHandedPoints += l.ShortHandedGoals + l.ShortHandedAssists
		k.Shots += l.Shots
		k.BlockedShots += l.BlockedShots
		k.Hits += l.Hits
		k.FaceoffWins += l.FaceoffWins
		k.PenaltyMinutes += l.PenaltyMinutes
		if l.Goals >= 3 {
			k.HatTricks++
		}
		k.Points += SkaterGamePoints(s, l)
	}
	teams := teamsInOrder(lines, func(l store.SkaterLine) (int, int64, int, string) {
		return l.PlayerID, l.StartAt.Unix(), l.GameID, l.TeamCode
	})
	out := make([]Skater, 0, len(byID))
	for id, k := range byID {
		k.Position = lastGame[id].Position
		k.Teams = teams[id]
		k.PointsPerGame = PerGame(k.Points, k.GamesPlayed)
		out = append(out, *k)
	}
	slices.SortFunc(out, func(a, b Skater) int {
		return byPoints(a.Points, b.Points, a.PointsPerGame, b.PointsPerGame, a.LastName, b.LastName, a.ID, b.ID)
	})
	return out
}

// Goalies scores and sums each goalie's lines, sorted by points.
func Goalies(s scoring.Settings, lines []store.GoalieLine) []Goalie {
	byID := map[int]*Goalie{}
	for _, l := range lines {
		g := byID[l.PlayerID]
		if g == nil {
			g = &Goalie{ID: l.PlayerID, FirstName: l.FirstName, LastName: l.LastName}
			byID[l.PlayerID] = g
		}
		g.GamesPlayed++
		if l.Started {
			g.GamesStarted++
		}
		switch l.Decision {
		case store.DecisionWin:
			g.Wins++
		case store.DecisionLoss:
			g.Losses++
		case store.DecisionOTLoss, store.DecisionShootoutLoss:
			g.OTLosses++
		}
		if l.Shutout {
			g.Shutouts++
		}
		g.Saves += l.Saves
		g.GoalsAgainst += l.GoalsAgainst
		g.Goals += l.Goals
		g.Assists += l.Assists
		g.PenaltyMinutes += l.PenaltyMinutes
		g.Points += GoalieGamePoints(s, l)
	}
	teams := teamsInOrder(lines, func(l store.GoalieLine) (int, int64, int, string) {
		return l.PlayerID, l.StartAt.Unix(), l.GameID, l.TeamCode
	})
	out := make([]Goalie, 0, len(byID))
	for id, g := range byID {
		g.Teams = teams[id]
		g.PointsPerGame = PerGame(g.Points, g.GamesPlayed)
		out = append(out, *g)
	}
	slices.SortFunc(out, func(a, b Goalie) int {
		return byPoints(a.Points, b.Points, a.PointsPerGame, b.PointsPerGame, a.LastName, b.LastName, a.ID, b.ID)
	})
	return out
}

// SkaterGamePoints scores one saved skater game. The defender shot bonus
// follows the position listed for that game.
func SkaterGamePoints(s scoring.Settings, l store.SkaterLine) scoring.Points {
	return s.SkaterPoints(scoring.SkaterLine{
		Defender:           scoring.IsDefender(l.Position),
		Goals:              l.Goals,
		Assists:            l.Assists,
		PowerPlayGoals:     l.PowerPlayGoals,
		PowerPlayAssists:   l.PowerPlayAssists,
		ShortHandedGoals:   l.ShortHandedGoals,
		ShortHandedAssists: l.ShortHandedAssists,
		Shots:              l.Shots,
		BlockedShots:       l.BlockedShots,
		Hits:               l.Hits,
		FaceoffWins:        l.FaceoffWins,
		PenaltyMinutes:     l.PenaltyMinutes,
	})
}

// GoalieGamePoints scores one saved goalie game.
func GoalieGamePoints(s scoring.Settings, l store.GoalieLine) scoring.Points {
	return s.GoaliePoints(scoring.GoalieLine{
		Decision:       l.Decision,
		Saves:          l.Saves,
		GoalsAgainst:   l.GoalsAgainst,
		Shutout:        l.Shutout,
		Goals:          l.Goals,
		Assists:        l.Assists,
		PenaltyMinutes: l.PenaltyMinutes,
	})
}

// PerGame divides total by games, rounding half away from zero to the
// nearest hundredth. Zero games gives zero.
func PerGame(total scoring.Points, games int) scoring.Points {
	if games <= 0 {
		return 0
	}
	n, d := int64(total), int64(games)
	if n < 0 {
		return -scoring.Points((-2*n + d) / (2 * d))
	}
	return scoring.Points((2*n + d) / (2 * d))
}

// byPoints orders most points first, then best per game, then by last
// name and ID so the order never changes between requests.
func byPoints(ap, bp, apg, bpg scoring.Points, aName, bName string, aID, bID int) int {
	if c := cmp.Compare(bp, ap); c != 0 {
		return c
	}
	if c := cmp.Compare(bpg, apg); c != 0 {
		return c
	}
	if c := cmp.Compare(aName, bName); c != 0 {
		return c
	}
	return cmp.Compare(aID, bID)
}

func later(aStart int64, aGame int, bStart int64, bGame int) bool {
	if aStart != bStart {
		return aStart > bStart
	}
	return aGame > bGame
}

// teamsInOrder lists each player's team codes in the order of their
// games, each code once.
func teamsInOrder[L any](lines []L, key func(L) (player int, start int64, game int, team string)) map[int][]string {
	type g struct {
		start int64
		game  int
		team  string
	}
	games := map[int][]g{}
	for _, l := range lines {
		p, s, id, t := key(l)
		games[p] = append(games[p], g{s, id, t})
	}
	out := make(map[int][]string, len(games))
	for p, gs := range games {
		slices.SortFunc(gs, func(a, b g) int {
			if c := cmp.Compare(a.start, b.start); c != 0 {
				return c
			}
			return cmp.Compare(a.game, b.game)
		})
		var codes []string
		for _, x := range gs {
			if !slices.Contains(codes, x.team) {
				codes = append(codes, x.team)
			}
		}
		out[p] = codes
	}
	return out
}
