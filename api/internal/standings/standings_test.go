// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package standings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// savedSchedule reads a saved feed schedule with its own small decoder, not
// the feed package's, so a parsing mistake there can't hide here. It
// returns the teams (by code) and every game.
func savedSchedule(t *testing.T, dir string) ([]store.Team, []store.ScheduleGame) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "feed", "testdata", dir, "schedule.json")) //nolint:gosec // G304: test reads its own fixtures
	if err != nil {
		t.Fatal(err)
	}
	var raw struct {
		SiteKit struct {
			Schedule []map[string]any `json:"Schedule"`
		} `json:"SiteKit"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	num := func(m map[string]any, k string) int {
		s, _ := m[k].(string)
		n, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("%s = %v: %v", k, m[k], err)
		}
		return n
	}
	teams := map[int]store.Team{}
	var games []store.ScheduleGame
	for _, m := range raw.SiteKit.Schedule {
		for _, side := range []string{"home", "visiting"} {
			id := num(m, side+"_team")
			teams[id] = store.Team{
				ID: id, Code: m[side+"_team_code"].(string), Name: m[side+"_team_name"].(string),
				Conference: m[side+"_team_division_long"].(string),
			}
		}
		games = append(games, store.ScheduleGame{
			ID: num(m, "game_id"), HomeTeamID: num(m, "home_team"), VisitorTeamID: num(m, "visiting_team"),
			HomeGoals: num(m, "home_goal_count"), VisitorGoals: num(m, "visiting_goal_count"),
			Final: m["final"] == "1", Overtime: m["overtime"] == "1", Shootout: m["shootout"] != "0",
		})
	}
	var list []store.Team
	for _, tm := range teams {
		list = append(list, tm)
	}
	return list, games
}

// The 2025-26 final regular-season table as published (Wikipedia's 2025-26
// PWHL season page; Montréal's first place by tiebreaker was reported by
// thepwhl.com on 2026-04-26). The league's OTW and OTL columns include
// shootouts.
var published2025 = []struct {
	code                          string
	gp, w, otw, otl, l, gf, ga, p int
}{
	{"MTL", 30, 16, 6, 2, 6, 78, 41, 62},
	{"BOS", 30, 16, 5, 4, 5, 74, 45, 62},
	{"MIN", 30, 13, 3, 5, 9, 91, 73, 50},
	{"OTT", 30, 9, 8, 1, 12, 71, 73, 44},
	{"TOR", 30, 10, 1, 6, 13, 51, 72, 38},
	{"VAN", 30, 9, 3, 4, 14, 68, 81, 37},
	{"NY", 30, 9, 3, 3, 15, 63, 83, 36},
	{"SEA", 30, 8, 1, 5, 16, 64, 92, 31},
}

func TestSeason2025MatchesPublishedTable(t *testing.T) {
	teams, games := savedSchedule(t, "s8")
	rows := Compute(teams, games)
	if len(rows) != len(published2025) {
		t.Fatalf("%d rows, want %d", len(rows), len(published2025))
	}
	for i, want := range published2025 {
		r := rows[i]
		got := [8]int{r.GamesPlayed, r.RegulationWins, r.OvertimeWins + r.ShootoutWins,
			r.OvertimeLosses + r.ShootoutLosses, r.Losses, r.GoalsFor, r.GoalsAgainst, r.Points}
		exp := [8]int{want.gp, want.w, want.otw, want.otl, want.l, want.gf, want.ga, want.p}
		if r.Team.Code != want.code || got != exp {
			t.Errorf("place %d: %s %v, want %s %v", i+1, r.Team.Code, got, want.code, exp)
		}
	}
	// Montréal and Boston both had 62 points and 16 regulation wins;
	// Montréal had 19 regulation plus overtime wins to Boston's 18.
	mtl, bos := rows[0], rows[1]
	if mtl.RegulationWins+mtl.OvertimeWins != 19 || bos.RegulationWins+bos.OvertimeWins != 18 {
		t.Errorf("reg+OT wins: MTL %d, BOS %d; want 19, 18",
			mtl.RegulationWins+mtl.OvertimeWins, bos.RegulationWins+bos.OvertimeWins)
	}
}

func TestSeason2026SoFar(t *testing.T) {
	teams, games := savedSchedule(t, "s11")
	rows := Compute(teams, games)
	if len(rows) != 12 {
		t.Fatalf("%d rows, want 12", len(rows))
	}
	// 12 final games when the schedule was saved: 24 team games, and
	// every game hands out 3 points (3+0 or 2+1).
	var gp, pts, gf, ga int
	for _, r := range rows {
		gp += r.GamesPlayed
		pts += r.Points
		gf += r.GoalsFor
		ga += r.GoalsAgainst
		if r.Wins()+r.Losses+r.OvertimeLosses+r.ShootoutLosses != r.GamesPlayed {
			t.Errorf("%s: results don't add up to games played", r.Team.Code)
		}
	}
	if gp != 24 || pts != 36 || gf != ga {
		t.Errorf("totals: %d games, %d points, GF %d GA %d; want 24, 36, equal", gp, pts, gf, ga)
	}
	east, west := Conference(rows, "Eastern Conference", games), Conference(rows, "Western Conference", games)
	if len(east) != 6 || len(west) != 6 {
		t.Errorf("conferences: %d east, %d west; want 6 and 6", len(east), len(west))
	}
}

func team(id int, code string) store.Team { return store.Team{ID: id, Code: code} }

func game(id, home, visitor, hg, vg int, ot, so bool) store.ScheduleGame {
	return store.ScheduleGame{ID: id, HomeTeamID: home, VisitorTeamID: visitor,
		HomeGoals: hg, VisitorGoals: vg, Final: true, Overtime: ot || so, Shootout: so,
		StartAt: time.Date(2026, 12, id, 19, 0, 0, 0, time.UTC)}
}

func codes(rows []Row) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Team.Code)
	}
	return out
}

func sameOrder(t *testing.T, what string, rows []Row, want ...string) {
	t.Helper()
	got := codes(rows)
	if len(got) != len(want) {
		t.Fatalf("%s: %v, want %v", what, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s: %v, want %v", what, got, want)
		}
	}
}

func TestPointsAndResultTypes(t *testing.T) {
	teams := []store.Team{team(1, "AAA"), team(2, "BBB")}
	rows := Compute(teams, []store.ScheduleGame{
		game(1, 1, 2, 3, 1, false, false),                                     // AAA regulation win
		game(2, 2, 1, 2, 1, true, false),                                      // BBB overtime win
		game(3, 1, 2, 2, 1, true, true),                                       // AAA shootout win
		{ID: 4, HomeTeamID: 1, VisitorTeamID: 2, HomeGoals: 1, Started: true}, // in progress: ignored
		{ID: 5, HomeTeamID: 1, VisitorTeamID: 9, HomeGoals: 5, Final: true},   // unknown team: ignored
	})
	a, b := rows[0], rows[1]
	if a.Team.Code != "AAA" {
		t.Fatalf("order %v", codes(rows))
	}
	if a.Points != 3+2+1 || b.Points != 2+1+0 {
		t.Errorf("points AAA %d BBB %d; want 6, 3", a.Points, b.Points)
	}
	if a.RegulationWins != 1 || a.ShootoutWins != 1 || a.OvertimeLosses != 1 || a.GamesPlayed != 3 {
		t.Errorf("AAA line %+v", a)
	}
	if b.OvertimeWins != 1 || b.ShootoutLosses != 1 || b.Losses != 1 {
		t.Errorf("BBB line %+v", b)
	}
	if a.GoalsFor != 6 || a.GoalsAgainst != 4 {
		t.Errorf("AAA goals %d-%d, want 6-4", a.GoalsFor, a.GoalsAgainst)
	}
}

func TestTiebreakers(t *testing.T) {
	// Fewer games played wins a points tie, even against more regulation
	// wins.
	rows := Compute([]store.Team{team(1, "AAA"), team(2, "BBB"), team(3, "CCC"), team(4, "DDD")}, []store.ScheduleGame{
		game(1, 1, 3, 2, 1, true, false),  // AAA OTW
		game(2, 3, 1, 2, 1, true, false),  // AAA OTL -> 3 points in 2 games
		game(3, 2, 4, 3, 0, false, false), // BBB RW
		game(4, 4, 2, 2, 0, false, false), // BBB L
		game(5, 4, 2, 2, 0, false, false), // BBB L  -> 3 points in 3 games
	})
	// CCC also has 3 points in 2 games (OTL, OTW) and is level with AAA
	// all the way down, so those two are listed by code.
	sameOrder(t, "games played", rows, "DDD", "AAA", "CCC", "BBB")

	// Same points and games: regulation wins first.
	rows = Compute([]store.Team{team(1, "AAA"), team(2, "BBB"), team(3, "CCC"), team(4, "DDD")}, []store.ScheduleGame{
		game(1, 1, 3, 2, 1, true, false),  // AAA OTW 2, CCC 1
		game(2, 1, 3, 1, 2, true, false),  // CCC OTW 2, AAA 1  -> AAA 3
		game(3, 2, 4, 2, 1, false, false), // BBB RW 3
		game(4, 4, 2, 3, 0, false, false), // DDD RW 3        -> BBB 3
	})
	// All on 3 points. BBB and DDD have a regulation win, so they go first
	// and split 1-1 head to head, then on goal difference (DDD +2, BBB -2).
	// AAA and CCC are level all the way to goals for (3 each): by code.
	sameOrder(t, "regulation wins", rows, "DDD", "BBB", "AAA", "CCC")

	// Regulation plus overtime wins beat shootout wins (the 2025-26
	// Montréal-Boston case in miniature).
	rows = Compute([]store.Team{team(1, "AAA"), team(2, "BBB"), team(3, "CCC")}, []store.ScheduleGame{
		game(1, 1, 3, 2, 1, true, true),  // AAA SOW 2, CCC 1
		game(2, 2, 3, 2, 1, true, false), // BBB OTW 2, CCC 1
	})
	sameOrder(t, "reg+OT wins", rows, "BBB", "AAA", "CCC")

	// Total wins: a shootout win and two regulation losses (2 points)
	// beats two overtime losses and a regulation loss (also 2 points), even
	// with a much worse goal difference.
	rows = Compute([]store.Team{team(1, "AAA"), team(2, "BBB"), team(3, "CCC"), team(4, "DDD")}, []store.ScheduleGame{
		game(1, 1, 3, 2, 1, true, true),   // AAA SOW
		game(2, 3, 1, 5, 0, false, false), // AAA L 0-5
		game(3, 3, 1, 5, 0, false, false), // AAA L 0-5
		game(4, 2, 4, 1, 2, true, false),  // BBB OTL
		game(5, 2, 4, 1, 2, true, false),  // BBB OTL
		game(6, 4, 2, 2, 1, false, false), // BBB L
	})
	if got := codes(rows); got[2] != "AAA" || got[3] != "BBB" {
		t.Errorf("total wins: %v, want AAA third and BBB last", got)
	}

	// Head to head: equal on everything above, AAA beat BBB.
	rows = Compute([]store.Team{team(1, "AAA"), team(2, "BBB"), team(3, "CCC")}, []store.ScheduleGame{
		game(1, 2, 1, 1, 3, false, false), // AAA beats BBB
		game(2, 2, 3, 4, 0, false, false), // BBB beats CCC
		game(3, 3, 1, 2, 1, false, false), // CCC beats AAA
		game(4, 1, 3, 2, 1, false, false), // AAA beats CCC
		game(5, 3, 2, 1, 0, false, false), // CCC beats BBB
		game(6, 2, 1, 1, 0, false, false), // BBB beats AAA
	})
	// All on 6 points with 2 regulation wins, and even head to head, so
	// goal difference decides: BBB +2, AAA +1, CCC -3.
	sameOrder(t, "three-way to goal difference", rows, "BBB", "AAA", "CCC")

	rows = Compute([]store.Team{team(1, "AAA"), team(2, "BBB"), team(3, "CCC")}, []store.ScheduleGame{
		game(1, 1, 2, 1, 0, false, false), // AAA beats BBB 1-0
		game(2, 3, 1, 9, 0, false, false), // CCC thrashes AAA
		game(3, 2, 3, 9, 0, false, false), // BBB thrashes CCC
	})
	// Everyone 3 points, 1 RW. Three-way head to head is even (each 3 of
	// 6), so goal difference: BBB +8, CCC 0, AAA -8.
	sameOrder(t, "three-way, lopsided scores", rows, "BBB", "CCC", "AAA")

	rows = Compute([]store.Team{team(1, "AAA"), team(2, "BBB")}, []store.ScheduleGame{
		game(1, 1, 2, 1, 0, false, false), // AAA beats BBB 1-0
		game(2, 2, 1, 2, 0, false, false), // BBB beats AAA 2-0
		game(3, 1, 2, 3, 2, true, false),  // AAA beats BBB in OT
		game(4, 2, 1, 2, 1, true, false),  // BBB beats AAA in OT
	})
	// Level on everything down to head to head; BBB +1 goal difference.
	sameOrder(t, "two-way goal difference", rows, "BBB", "AAA")

	// Head to head decides before goal difference.
	rows = Compute([]store.Team{team(1, "AAA"), team(2, "BBB"), team(3, "CCC"), team(4, "DDD")}, []store.ScheduleGame{
		game(1, 1, 2, 2, 1, false, false), // AAA beats BBB
		game(2, 2, 3, 9, 0, false, false), // BBB beats CCC big
		game(3, 4, 1, 1, 0, false, false), // DDD beats AAA
		game(4, 4, 3, 5, 0, false, false), // DDD beats CCC
	})
	// DDD 6; AAA 3 (+0), BBB 3 (+8), CCC 0. AAA beat BBB, so AAA is above.
	sameOrder(t, "head to head over goal difference", rows, "DDD", "AAA", "BBB", "CCC")

	// Same goal difference: more goals for.
	rows = Compute([]store.Team{team(1, "AAA"), team(2, "BBB"), team(3, "CCC"), team(4, "DDD")}, []store.ScheduleGame{
		game(1, 2, 3, 5, 4, false, false), // BBB +1 with 5 goals
		game(2, 1, 4, 1, 0, false, false), // AAA +1 with 1 goal
	})
	sameOrder(t, "goals for", rows, "BBB", "AAA", "CCC", "DDD")

	// Nothing separates them: listed by code.
	rows = Compute([]store.Team{team(2, "ZZZ"), team(1, "AAA")}, nil)
	sameOrder(t, "no games", rows, "AAA", "ZZZ")
}

func TestConferenceHeadToHeadOnlyCountsTiedConferenceTeams(t *testing.T) {
	east := func(id int, code string) store.Team {
		return store.Team{ID: id, Code: code, Conference: "East"}
	}
	teams := []store.Team{east(1, "AAA"), east(2, "BBB"), {ID: 3, Code: "CCC", Conference: "West"}}
	games := []store.ScheduleGame{
		game(1, 1, 2, 1, 0, false, false), // AAA beats BBB
		game(2, 2, 3, 9, 0, false, false), // BBB beats CCC big
		game(3, 3, 1, 1, 0, false, false), // CCC beats AAA
	}
	league := Compute(teams, games)
	// League-wide the three-way head to head is even, so goal difference
	// decides: BBB +8, AAA 0, CCC -8.
	sameOrder(t, "league", league, "BBB", "AAA", "CCC")
	// In the East only AAA and BBB are tied, and AAA beat BBB.
	sameOrder(t, "east", Conference(league, "East", games), "AAA", "BBB")
	sameOrder(t, "west", Conference(league, "West", games), "CCC")
}
