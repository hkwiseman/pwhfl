// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package scoring

import (
	"testing"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Each expected value is worked out by hand in its comment from the
// standard values: G 8, A 6, SOG 1 (+0.5 for D), BLK 1, HIT 0.2, FOW 0.2,
// PIM -0.5/min, PPP +1, SHP +1, hat trick +4.
func TestSkaterPointsDefault(t *testing.T) {
	tests := []struct {
		name string
		line SkaterLine
		want Points
	}{
		{"empty game", SkaterLine{}, 0},
		{
			// 8 + 6 + 3*1 = 17
			"forward goal, assist, 3 shots",
			SkaterLine{Goals: 1, Assists: 1, Shots: 3},
			17 * P,
		},
		{
			// 3*8 = 24, 5 shots = 5, hat trick 4 -> 33
			"hat trick",
			SkaterLine{Goals: 3, Shots: 5},
			33 * P,
		},
		{
			// 4*8 = 32, 6 shots = 6, hat trick once = 4 -> 42
			"four goals get one hat trick bonus",
			SkaterLine{Goals: 4, Shots: 6},
			42 * P,
		},
		{
			// 4 shots * 1.5 = 6, 2 blocks = 2, 1 hit = 0.2 -> 8.2
			"defender shots",
			SkaterLine{Defender: true, Shots: 4, BlockedShots: 2, Hits: 1},
			8.2 * P,
		},
		{
			// same line as a forward: 4 + 2 + 0.2 = 6.2
			"same line as a forward",
			SkaterLine{Shots: 4, BlockedShots: 2, Hits: 1},
			6.2 * P,
		},
		{
			// PP goal: 8 + 1 PPP; PP assist: 6 + 1 PPP; SH goal: 8 + 1 SHP;
			// 3 shots: 3. Total 9 + 7 + 9 + 3 = 28
			"power-play and short-handed points",
			SkaterLine{Goals: 2, Assists: 1, PowerPlayGoals: 1, PowerPlayAssists: 1, ShortHandedGoals: 1, Shots: 3},
			28 * P,
		},
		{
			// SH assist: 6 + 1 = 7
			"short-handed assist",
			SkaterLine{Assists: 1, ShortHandedAssists: 1},
			7 * P,
		},
		{
			// 12 faceoff wins * 0.2 = 2.4, 1 shot = 1 -> 3.4
			"faceoff wins",
			SkaterLine{FaceoffWins: 12, Shots: 1},
			3.4 * P,
		},
		{
			// 2 shots = 2, 7 PIM * -0.5 = -3.5 -> -1.5
			"penalty minutes can go negative",
			SkaterLine{Shots: 2, PenaltyMinutes: 7},
			-1.5 * P,
		},
		{
			// 0.2 * 7 = 1.4 exactly (no float drift)
			"many hits add exactly",
			SkaterLine{Hits: 7},
			1.4 * P,
		},
	}
	s := Default()
	for _, tt := range tests {
		if got := s.SkaterPoints(tt.line); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

// Standard goalie values: W 6, OTL/SOL 2, SV 0.3, GA -2, SO 4, G 8, A 6,
// PIM -0.5/min.
func TestGoaliePointsDefault(t *testing.T) {
	tests := []struct {
		name string
		line GoalieLine
		want Points
	}{
		{
			// W 6 + 28*0.3 = 8.4 - 2*2 = 4 -> 10.4
			"regulation win",
			GoalieLine{Decision: DecisionWin, Saves: 28, GoalsAgainst: 2},
			10.4 * P,
		},
		{
			// W 6 + 31*0.3 = 9.3 + SO 4 -> 19.3
			"shutout win",
			GoalieLine{Decision: DecisionWin, Saves: 31, Shutout: true},
			19.3 * P,
		},
		{
			// Shootout win is a W: 6 + 25*0.3 = 7.5 - 2*2 -> 9.5
			"shootout win",
			GoalieLine{Decision: DecisionWin, Saves: 25, GoalsAgainst: 2},
			9.5 * P,
		},
		{
			// OTL 2 + 30*0.3 = 9 - 3*2 -> 5
			"overtime loss",
			GoalieLine{Decision: DecisionOTLoss, Saves: 30, GoalsAgainst: 3},
			5 * P,
		},
		{
			// SOL 2 + 20*0.3 = 6 - 1*2 -> 6
			"shootout loss",
			GoalieLine{Decision: DecisionShootoutLoss, Saves: 20, GoalsAgainst: 1},
			6 * P,
		},
		{
			// L 0 + 22*0.3 = 6.6 - 4*2 -> -1.4
			"regulation loss",
			GoalieLine{Decision: DecisionLoss, Saves: 22, GoalsAgainst: 4},
			-1.4 * P,
		},
		{
			// relief, no decision: 10*0.3 = 3 - 1*2 -> 1
			"relief without a decision",
			GoalieLine{Saves: 10, GoalsAgainst: 1},
			1 * P,
		},
		{
			// W 6 + 24*0.3 = 7.2 - 1*2 + A 6 + 2 PIM * -0.5 = -1 -> 16.2
			"goalie assist and penalty",
			GoalieLine{Decision: DecisionWin, Saves: 24, GoalsAgainst: 1, Assists: 1, PenaltyMinutes: 2},
			16.2 * P,
		},
		{
			// W 6 + 18*0.3 = 5.4 + G 8 -> 19.4
			"goalie goal",
			GoalieLine{Decision: DecisionWin, Saves: 18, Goals: 1},
			19.4 * P,
		},
	}
	s := Default()
	for _, tt := range tests {
		if got := s.GoaliePoints(tt.line); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

// Every value in Default, checked one by one against the agreed scoring,
// so a changed default fails here and not just in a total.
func TestDefaultValues(t *testing.T) {
	d := Default()
	checks := []struct {
		name string
		got  Points
		want string
	}{
		{"skater goal", d.Skater.Goal, "8"},
		{"skater assist", d.Skater.Assist, "6"},
		{"shot", d.Skater.Shot, "1"},
		{"defender shot bonus", d.Skater.DefenderShot, "0.5"},
		{"blocked shot", d.Skater.BlockedShot, "1"},
		{"hit", d.Skater.Hit, "0.2"},
		{"faceoff win", d.Skater.FaceoffWin, "0.2"},
		{"skater PIM", d.Skater.PenaltyMinute, "-0.5"},
		{"PPP", d.Skater.PowerPlayPoint, "1"},
		{"SHP", d.Skater.ShortHandedPoint, "1"},
		{"hat trick", d.Skater.HatTrick, "4"},
		{"win", d.Goalie.Win, "6"},
		{"OTL/SOL", d.Goalie.OvertimeLoss, "2"},
		{"save", d.Goalie.Save, "0.3"},
		{"goal against", d.Goalie.GoalAgainst, "-2"},
		{"shutout", d.Goalie.Shutout, "4"},
		{"goalie goal", d.Goalie.Goal, "8"},
		{"goalie assist", d.Goalie.Assist, "6"},
		{"goalie PIM", d.Goalie.PenaltyMinute, "-0.5"},
	}
	for _, c := range checks {
		if c.got.String() != c.want {
			t.Errorf("%s: got %v, want %s", c.name, c.got, c.want)
		}
	}
}

// Settings is a value: a league with its own numbers scores differently,
// and the default is untouched.
func TestCustomSettings(t *testing.T) {
	custom := Default()
	custom.Skater.Hit = 0
	custom.Goalie.Win = 4 * P
	line := SkaterLine{Hits: 5, Shots: 1}
	if got := custom.SkaterPoints(line); got != 1*P {
		t.Errorf("custom skater: got %v, want 1", got)
	}
	if got := Default().SkaterPoints(line); got != 2*P {
		t.Errorf("default skater after custom change: got %v, want 2", got)
	}
	if got := custom.GoaliePoints(GoalieLine{Decision: DecisionWin}); got != 4*P {
		t.Errorf("custom goalie: got %v, want 4", got)
	}
}

func TestIsDefender(t *testing.T) {
	for pos, want := range map[string]bool{
		"D": true, "LD": true, "RD": true,
		"F": false, "C": false, "LW": false, "RW": false, "G": false, "": false,
	} {
		if got := IsDefender(pos); got != want {
			t.Errorf("IsDefender(%q) = %v, want %v", pos, got, want)
		}
	}
}

// The decision strings must match what the games import saves.
func TestDecisionsMatchStore(t *testing.T) {
	pairs := [][2]string{
		{DecisionWin, store.DecisionWin},
		{DecisionLoss, store.DecisionLoss},
		{DecisionOTLoss, store.DecisionOTLoss},
		{DecisionShootoutLoss, store.DecisionShootoutLoss},
	}
	for _, p := range pairs {
		if p[0] != p[1] {
			t.Errorf("scoring decision %q doesn't match store %q", p[0], p[1])
		}
	}
}

func TestPointsString(t *testing.T) {
	for p, want := range map[Points]string{
		0: "0", 1000: "10", 860: "8.6", 1200: "12", -50: "-0.5", 5: "0.05", -1205: "-12.05", 30: "0.3",
	} {
		if got := p.String(); got != want {
			t.Errorf("Points(%d).String() = %q, want %q", int64(p), got, want)
		}
	}
	if got := Points(-140).Float64(); got != -1.4 {
		t.Errorf("Float64 = %v, want -1.4", got)
	}
}
