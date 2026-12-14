// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package players

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

func day(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }

func ptr[T any](v T) *T { return &v }

func TestBuildSkater(t *testing.T) {
	born := time.Date(2000, 5, 3, 0, 0, 0, 0, time.UTC)
	p := store.PlayerProfile{
		Bio: store.PlayerBio{
			ID: 44, FirstName: "Ella", LastName: "Shelton", Shoots: ptr("L"), Birthdate: &born, HeightIn: ptr(68),
			Season: 11, TeamCode: "TOR", TeamName: "Toronto Sceptres", Jersey: "4", Position: "LD",
		},
		Seasons: []int{8, 5},
		Season:  8,
		Skater: []store.SkaterLogLine{
			{
				// D: goal 8 + 3 shots * 1.5 = 12.5
				SkaterLine: store.SkaterLine{GameID: 10, StartAt: day(2), PlayerID: 44, TeamCode: "NY", Position: "D", Goals: 1, Shots: 3},
				GameResult: store.GameResult{Home: true, OpponentCode: "BOS", TeamGoals: 3, OpponentGoals: 2, Overtime: true},
			},
			{
				// PP assist 6 + 1, 2 PIM -1, as a forward 1 shot = 1 -> 7
				SkaterLine: store.SkaterLine{GameID: 11, StartAt: day(5), PlayerID: 44, TeamCode: "NY", Position: "F",
					Assists: 1, PowerPlayAssists: 1, PenaltyMinutes: 2, Shots: 1},
				GameResult: store.GameResult{OpponentCode: "MTL", TeamGoals: 2, OpponentGoals: 3, Overtime: true, Shootout: true},
			},
		},
	}
	r := Build(scoring.Default(), p)

	if r.Player.Birthdate == nil || *r.Player.Birthdate != "2000-05-03" {
		t.Errorf("birthdate = %v", r.Player.Birthdate)
	}
	if r.Player.Roster == nil || r.Player.Roster.TeamCode != "TOR" || r.Player.Roster.Season != 11 {
		t.Errorf("roster = %+v", r.Player.Roster)
	}
	if r.Season == nil || *r.Season != 8 || r.Goalie != nil || r.Skater == nil {
		t.Fatalf("season %v skater %v goalie %v", r.Season, r.Skater, r.Goalie)
	}
	g := r.Skater.Games
	if len(g) != 2 {
		t.Fatalf("games = %d", len(g))
	}
	if g[0].Points != 12.5 || g[1].Points != 7 {
		t.Errorf("game points = %v, %v; want 12.5, 7", g[0].Points, g[1].Points)
	}
	if g[0].Result != "W" || !g[0].Home || g[0].Opponent != "BOS" || g[0].StartAt != "2026-01-02T00:00:00Z" {
		t.Errorf("game 1 = %+v", g[0].Game)
	}
	if g[1].Result != "L" || g[1].Home || !g[1].Shootout || g[1].PowerPlayPoints != 1 {
		t.Errorf("game 2 = %+v", g[1])
	}
	tot := r.Skater.Totals
	if tot.Points != 19.5 || tot.PointsPerGame != 9.75 || tot.GamesPlayed != 2 || tot.Position != "F" {
		t.Errorf("totals = %+v", tot)
	}
}

func TestBuildGoalie(t *testing.T) {
	p := store.PlayerProfile{
		Bio:     store.PlayerBio{ID: 28, FirstName: "Ann-Renée", LastName: "Desbiens"},
		Seasons: []int{8},
		Season:  8,
		Goalie: []store.GoalieLogLine{
			{
				// W 6 + 33 * 0.3 + SO 4 = 19.9
				GoalieLine: store.GoalieLine{GameID: 214, StartAt: day(1), PlayerID: 28, TeamCode: "MTL", Started: true,
					Decision: "W", Saves: 33, Shutout: true},
				GameResult:   store.GameResult{Home: true, OpponentCode: "NY", TeamGoals: 4},
				ShotsAgainst: 33, Seconds: 3600,
			},
			{
				// relief, no decision: 7 * 0.3 = 2.1
				GoalieLine:   store.GoalieLine{GameID: 241, StartAt: day(9), PlayerID: 28, TeamCode: "MTL", Saves: 7},
				GameResult:   store.GameResult{OpponentCode: "MIN", TeamGoals: 1, OpponentGoals: 5},
				ShotsAgainst: 7, Seconds: 1200,
			},
		},
	}
	r := Build(scoring.Default(), p)
	if r.Skater != nil || r.Goalie == nil || r.Player.Roster != nil {
		t.Fatalf("skater %v goalie %v roster %v", r.Skater, r.Goalie, r.Player.Roster)
	}
	g := r.Goalie.Games
	if g[0].Points != 19.9 || g[1].Points != 2.1 || g[1].Decision != "" || g[1].Started {
		t.Errorf("games = %+v", g)
	}
	tot := r.Goalie.Totals
	if tot.Points != 22 || tot.Wins != 1 || tot.Shutouts != 1 || tot.GamesStarted != 1 || tot.GamesPlayed != 2 {
		t.Errorf("totals = %+v", tot)
	}
}

// A player with no games still gets a profile, with empty lists rather
// than JSON nulls where the page expects a list.
func TestBuildNoGames(t *testing.T) {
	r := Build(scoring.Default(), store.PlayerProfile{Bio: store.PlayerBio{ID: 900, FirstName: "New", LastName: "Player"}})
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"player":{"id":900,"firstName":"New","lastName":"Player","shoots":null,"catches":null,"birthdate":null,"heightIn":null,"roster":null},"seasons":[],"season":null,"skater":null,"goalie":null}`
	if string(b) != want {
		t.Errorf("got  %s\nwant %s", b, want)
	}
}
