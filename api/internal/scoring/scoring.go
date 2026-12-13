// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package scoring turns one player's game line into fantasy points.
//
// Every point value lives in a Settings value, and Default returns the
// standard scoring agreed in PWH-21. Nothing here reads a fixed constant,
// so a league can later pass its own Settings without code changes.
//
// Points are counted in hundredths (see Points) so that adding up a season
// of 0.2 and 0.3 values gives exact results, with no floating-point drift.
package scoring

import (
	"fmt"
	"strings"
)

// Points is a fantasy point amount in hundredths of a point: 860 is 8.6.
type Points int64

// P is one point in hundredths. Write values as multiples of it, for
// example 0.2 * P. It is an untyped constant, so Go works the product out
// exactly at compile time, and a value finer than a hundredth (0.333 * P)
// won't compile.
const P = 100

// Float64 returns p as a number of points, for display and JSON.
func (p Points) Float64() float64 { return float64(p) / float64(P) }

// String formats p with up to two decimals and no trailing zeros:
// 860 is "8.6", -50 is "-0.5", 1200 is "12".
func (p Points) String() string {
	sign := ""
	v := int64(p)
	if v < 0 {
		sign = "-"
		v = -v
	}
	s := fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
	return strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
}

// Skater holds the point values for skaters.
type Skater struct {
	Goal          Points
	Assist        Points
	Shot          Points // shot on goal
	DefenderShot  Points // added to Shot for each shot by a defender
	BlockedShot   Points
	Hit           Points
	FaceoffWin    Points
	PenaltyMinute Points // per minute, so usually negative

	PowerPlayPoint   Points // per power-play goal or assist
	ShortHandedPoint Points // per short-handed goal or assist
	HatTrick         Points // once per game with 3 or more goals
}

// Goalie holds the point values for goalies.
type Goalie struct {
	Win          Points // includes shootout wins
	OvertimeLoss Points // an overtime or shootout loss
	Save         Points // game saves only; shootout attempts aren't scored
	GoalAgainst  Points // usually negative; shootout goals aren't scored
	Shutout      Points // added on top of the win

	Goal          Points
	Assist        Points
	PenaltyMinute Points
}

// Settings is one league's full scoring.
type Settings struct {
	Skater Skater
	Goalie Goalie
}

// Default returns the standard scoring (Kyle, 2026-12-13). Not scored:
// plus/minus, game-winning goals, ice time, shootout goals and saves.
func Default() Settings {
	return Settings{
		Skater: Skater{
			Goal:             8 * P,
			Assist:           6 * P,
			Shot:             1 * P,
			DefenderShot:     0.5 * P,
			BlockedShot:      1 * P,
			Hit:              0.2 * P,
			FaceoffWin:       0.2 * P,
			PenaltyMinute:    -0.5 * P,
			PowerPlayPoint:   1 * P,
			ShortHandedPoint: 1 * P,
			HatTrick:         4 * P,
		},
		Goalie: Goalie{
			Win:           6 * P,
			OvertimeLoss:  2 * P,
			Save:          0.3 * P,
			GoalAgainst:   -2 * P,
			Shutout:       4 * P,
			Goal:          8 * P,
			Assist:        6 * P,
			PenaltyMinute: -0.5 * P,
		},
	}
}

// SkaterLine is the part of a skater's game line that can score.
type SkaterLine struct {
	Defender           bool // see IsDefender
	Goals              int
	Assists            int
	PowerPlayGoals     int
	PowerPlayAssists   int
	ShortHandedGoals   int
	ShortHandedAssists int
	Shots              int
	BlockedShots       int
	Hits               int
	FaceoffWins        int
	PenaltyMinutes     int
}

// Goalie decisions, matching the feed and goalie_games.decision.
const (
	DecisionWin          = "W"
	DecisionLoss         = "L"
	DecisionOTLoss       = "OTL"
	DecisionShootoutLoss = "SOL"
)

// GoalieLine is the part of a goalie's game line that can score.
type GoalieLine struct {
	Decision       string // a Decision constant, or "" when the other goalie got it
	Saves          int    // game saves, not shootout saves
	GoalsAgainst   int    // game goals against, not shootout goals
	Shutout        bool   // as credited by the league
	Goals          int
	Assists        int
	PenaltyMinutes int
}

// IsDefender reports whether a feed position is a defender. Past seasons
// use D; from 2026-27 the feed says LD or RD.
func IsDefender(position string) bool {
	switch position {
	case "D", "LD", "RD":
		return true
	}
	return false
}

// SkaterPoints scores one skater's game.
func (s Settings) SkaterPoints(l SkaterLine) Points {
	v := s.Skater
	shot := v.Shot
	if l.Defender {
		shot += v.DefenderShot
	}
	p := Points(l.Goals)*v.Goal +
		Points(l.Assists)*v.Assist +
		Points(l.Shots)*shot +
		Points(l.BlockedShots)*v.BlockedShot +
		Points(l.Hits)*v.Hit +
		Points(l.FaceoffWins)*v.FaceoffWin +
		Points(l.PenaltyMinutes)*v.PenaltyMinute +
		Points(l.PowerPlayGoals+l.PowerPlayAssists)*v.PowerPlayPoint +
		Points(l.ShortHandedGoals+l.ShortHandedAssists)*v.ShortHandedPoint
	if l.Goals >= 3 {
		p += v.HatTrick
	}
	return p
}

// GoaliePoints scores one goalie's game. A regulation loss scores nothing
// by itself.
func (s Settings) GoaliePoints(l GoalieLine) Points {
	v := s.Goalie
	p := Points(l.Saves)*v.Save +
		Points(l.GoalsAgainst)*v.GoalAgainst +
		Points(l.Goals)*v.Goal +
		Points(l.Assists)*v.Assist +
		Points(l.PenaltyMinutes)*v.PenaltyMinute
	switch l.Decision {
	case DecisionWin:
		p += v.Win
	case DecisionOTLoss, DecisionShootoutLoss:
		p += v.OvertimeLoss
	}
	if l.Shutout {
		p += v.Shutout
	}
	return p
}
