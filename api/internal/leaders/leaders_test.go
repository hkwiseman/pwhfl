// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package leaders

import (
	"reflect"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

var day = func(d int) time.Time { return time.Date(2025, 11, d, 19, 0, 0, 0, time.UTC) }

func TestSkatersSumsGamesAndScoresEachOnItsOwn(t *testing.T) {
	lines := []store.SkaterLine{
		// Listed out of order on purpose; the result can't depend on it.
		// Game 3, for TOR as a defender: 2 shots * 1.5 = 3, 1 block = 1 -> 4
		{GameID: 3, StartAt: day(3), PlayerID: 7, FirstName: "Ann", LastName: "Able", TeamCode: "TOR", Position: "D", Shots: 2, BlockedShots: 1},
		// Game 1, for MIN as a forward: hat trick 3*8 + 4 shots + 4 bonus = 32
		{GameID: 1, StartAt: day(1), PlayerID: 7, FirstName: "Ann", LastName: "Able", TeamCode: "MIN", Position: "F", Goals: 3, Shots: 4},
		// Game 2, for MIN: PP assist 6 + 1, 2 PIM -1 -> 6
		{GameID: 2, StartAt: day(2), PlayerID: 7, FirstName: "Ann", LastName: "Able", TeamCode: "MIN", Position: "F", Assists: 1, PowerPlayAssists: 1, PenaltyMinutes: 2},
		// Another skater: 2 goals across 2 games is no hat trick: 8 + 8 + 2 shots = 18
		{GameID: 1, StartAt: day(1), PlayerID: 9, FirstName: "Bea", LastName: "Baker", TeamCode: "MIN", Position: "C", Goals: 1, Shots: 1},
		{GameID: 2, StartAt: day(2), PlayerID: 9, FirstName: "Bea", LastName: "Baker", TeamCode: "MIN", Position: "C", Goals: 1, Shots: 1},
	}
	got := Skaters(scoring.Default(), lines)
	if len(got) != 2 {
		t.Fatalf("got %d skaters, want 2", len(got))
	}
	a := got[0]
	// 32 + 6 + 4 = 42 over 3 games = 14
	if a.ID != 7 || a.Points != 42*scoring.P || a.PointsPerGame != 14*scoring.P {
		t.Errorf("Able: id %d, points %v, per game %v; want 7, 42, 14", a.ID, a.Points, a.PointsPerGame)
	}
	if a.GamesPlayed != 3 || a.Goals != 3 || a.Assists != 1 || a.PowerPlayPoints != 1 || a.Shots != 6 ||
		a.BlockedShots != 1 || a.PenaltyMinutes != 2 || a.HatTricks != 1 {
		t.Errorf("Able totals wrong: %+v", a)
	}
	if !reflect.DeepEqual(a.Teams, []string{"MIN", "TOR"}) {
		t.Errorf("Able teams = %v, want [MIN TOR]", a.Teams)
	}
	if a.Position != "D" {
		t.Errorf("Able position = %q, want D (her latest game)", a.Position)
	}
	b := got[1]
	if b.ID != 9 || b.Points != 18*scoring.P || b.HatTricks != 0 || b.PointsPerGame != 9*scoring.P {
		t.Errorf("Baker: %+v", b)
	}
}

func TestGoaliesCountDecisions(t *testing.T) {
	lines := []store.GoalieLine{
		// W 6 + 30*0.3 - 2*1 = 13
		{GameID: 1, StartAt: day(1), PlayerID: 5, LastName: "Cole", TeamCode: "OTT", Started: true, Decision: "W", Saves: 30, GoalsAgainst: 1},
		// SOL 2 + 20*0.3 - 2*2 = 4
		{GameID: 2, StartAt: day(2), PlayerID: 5, LastName: "Cole", TeamCode: "OTT", Started: true, Decision: "SOL", Saves: 20, GoalsAgainst: 2},
		// relief: 5*0.3 = 1.5
		{GameID: 3, StartAt: day(3), PlayerID: 5, LastName: "Cole", TeamCode: "OTT", Saves: 5},
		// L 0 + 10*0.3 - 3*2 = -3
		{GameID: 4, StartAt: day(4), PlayerID: 5, LastName: "Cole", TeamCode: "OTT", Started: true, Decision: "L", Saves: 10, GoalsAgainst: 3},
		// OTL 2 + 25*0.3 - 2 = 7.5;  W 6 + 28*0.3 + SO 4 = 18.4
		{GameID: 1, StartAt: day(1), PlayerID: 6, LastName: "Dunn", TeamCode: "BOS", Started: true, Decision: "OTL", Saves: 25, GoalsAgainst: 1},
		{GameID: 2, StartAt: day(2), PlayerID: 6, LastName: "Dunn", TeamCode: "BOS", Started: true, Decision: "W", Saves: 28, Shutout: true},
	}
	got := Goalies(scoring.Default(), lines)
	if len(got) != 2 {
		t.Fatalf("got %d goalies", len(got))
	}
	// Dunn 25.9 over 2 = 12.95; Cole 15.5 over 4 = 3.875 -> 3.88
	d, c := got[0], got[1]
	if d.ID != 6 || d.Points.String() != "25.9" || d.PointsPerGame.String() != "12.95" {
		t.Errorf("Dunn: %+v", d)
	}
	if c.ID != 5 || c.Points.String() != "15.5" || c.PointsPerGame.String() != "3.88" {
		t.Errorf("Cole: %+v", c)
	}
	if got := [6]int{c.GamesPlayed, c.GamesStarted, c.Wins, c.Losses, c.OTLosses, c.Shutouts}; got != [6]int{4, 3, 1, 1, 1, 0} {
		t.Errorf("Cole record = %v", got)
	}
	if got := [2]int{d.OTLosses, d.Shutouts}; got != [2]int{1, 1} {
		t.Errorf("Dunn OTL/SO = %v", got)
	}
}

func TestOrderBreaksTies(t *testing.T) {
	// Same points: fewer games (better per game) first, then last name.
	lines := []store.SkaterLine{
		{GameID: 1, StartAt: day(1), PlayerID: 1, LastName: "Zed", TeamCode: "MIN", Position: "F", Goals: 1},
		{GameID: 1, StartAt: day(1), PlayerID: 2, LastName: "Young", TeamCode: "MIN", Position: "F", Shots: 4},
		{GameID: 2, StartAt: day(2), PlayerID: 2, LastName: "Young", TeamCode: "MIN", Position: "F", Shots: 4},
		{GameID: 1, StartAt: day(1), PlayerID: 3, LastName: "Adams", TeamCode: "MIN", Position: "F", Goals: 1},
	}
	got := Skaters(scoring.Default(), lines)
	var ids []int
	for _, s := range got {
		ids = append(ids, s.ID)
	}
	if !reflect.DeepEqual(ids, []int{3, 1, 2}) {
		t.Errorf("order = %v, want [3 1 2]", ids)
	}
}

func TestPerGame(t *testing.T) {
	for _, c := range []struct {
		total scoring.Points
		games int
		want  scoring.Points
	}{
		{0, 0, 0},
		{1000, 0, 0},
		{1000, 3, 333},   // 3.333 -> 3.33
		{2000, 3, 667},   // 6.667 -> 6.67
		{1550, 4, 388},   // 3.875 -> 3.88 (half up)
		{-1550, 4, -388}, // half away from zero
		{-1000, 3, -333},
		{1, 2, 1}, // 0.005 -> 0.01
	} {
		if got := PerGame(c.total, c.games); got != c.want {
			t.Errorf("PerGame(%d, %d) = %d, want %d", c.total, c.games, got, c.want)
		}
	}
}
