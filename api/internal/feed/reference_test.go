// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"testing"
	"time"
)

func TestParseSeasons(t *testing.T) {
	a, rec := newTestAuditor()
	seasons, err := parseSeasons(a, fixture(t, "seasons.json"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	eq(t, "season count", len(seasons), 11)
	s := seasons[0]
	eq(t, "newest ID", s.ID, 11)
	eq(t, "newest name", s.Name, "2026-27 Regular Season")
	eq(t, "newest playoff", s.Playoff, false)
	eq(t, "newest career", s.Career, true)
	eq(t, "newest start", s.Start, time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	eq(t, "newest end", s.End, time.Date(2027, 4, 19, 0, 0, 0, 0, time.UTC))

	byID := map[int]Season{}
	for _, s := range seasons {
		byID[s.ID] = s
	}
	eq(t, "season 8 name", byID[8].Name, "2025-26 Regular Season")
	eq(t, "season 9 playoff", byID[9].Playoff, true)
	eq(t, "season 10 (preseason) career", byID[10].Career, false)
}

func TestParseTeams(t *testing.T) {
	a, rec := newTestAuditor()
	teams, err := parseTeams(a, fixture(t, "s11/teams.json"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	eq(t, "2026-27 team count", len(teams), 12)
	var mtl Team
	for _, tm := range teams {
		if tm.Code == "MTL" {
			mtl = tm
		}
	}
	eq(t, "MTL ID", mtl.ID, 3)
	eq(t, "MTL name", mtl.Name, "Montréal Victoire")
	eq(t, "MTL nickname", mtl.Nickname, "Victoire")
	eq(t, "MTL conference", mtl.Conference, "Eastern Conference")

	prev, err := parseTeams(a, fixture(t, "s8/teams.json"))
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "2025-26 team count", len(prev), 8)
}

func TestParseRoster(t *testing.T) {
	a, rec := newTestAuditor()
	r, err := parseRoster(a, fixture(t, "s11/roster_t3.json"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	eq(t, "players", len(r.Players), 27)
	counts := map[Position]int{}
	for _, p := range r.Players {
		counts[p.Position]++
		eq(t, "player team", p.TeamID, 3)
	}
	want := map[Position]int{Center: 5, LeftWing: 4, RightWing: 5, LeftDefense: 6, RightDefense: 4, Goalie: 3}
	for pos, n := range want {
		eq(t, "count of "+string(pos), counts[pos], n)
	}

	var desbiens Player
	for _, p := range r.Players {
		if p.ID == 28 {
			desbiens = p
		}
	}
	eq(t, "Desbiens name", desbiens.LastName, "Desbiens")
	eq(t, "Desbiens jersey", desbiens.Jersey, "35")
	eq(t, "Desbiens position", desbiens.Position, Goalie)
	eq(t, "Desbiens catches", desbiens.Catches, "L")
	eq(t, "Desbiens birthdate", desbiens.Birthdate, time.Date(1994, 4, 10, 0, 0, 0, 0, time.UTC))

	// The staff come as a nested array at the end of the player list.
	eq(t, "staff", len(r.Staff), 2)
	roles := map[string]string{}
	for _, s := range r.Staff {
		roles[s.Role] = s.FirstName + " " + s.LastName
	}
	eq(t, "head coach", roles["Head Coach"], "Kori Cheverie")
	eq(t, "general manager", roles["General Manager"], "Danièle Sauvageau")

	if _, err := parseRoster(a, fixture(t, "s8/roster_t3.json")); err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
}

func TestParseProfile(t *testing.T) {
	a, rec := newTestAuditor()
	sk, err := parseProfile(a, 259, fixture(t, "player_259.json"))
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "skater", sk.FirstName+" "+sk.LastName, "Abby Newhook")
	eq(t, "skater ID", sk.ID, 259)
	eq(t, "skater position", sk.Position, RightWing)
	eq(t, "skater shoots", sk.Shoots, "R")
	eq(t, "skater team", sk.TeamID, 1)
	eq(t, "skater jersey", sk.Jersey, "19")

	g, err := parseProfile(a, 28, fixture(t, "player_28.json"))
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "goalie position", g.Position, Goalie)
	eq(t, "goalie catches", g.Catches, "L")
	eq(t, "goalie team", g.TeamID, 3)
	noWarnings(t, rec)
}

func TestParseSchedule(t *testing.T) {
	a, rec := newTestAuditor()
	games, err := parseSchedule(a, fixture(t, "s8/schedule.json"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	eq(t, "2025-26 games", len(games), 120)
	var ot, so, final int
	byID := map[int]ScheduledGame{}
	for _, g := range games {
		byID[g.ID] = g
		if g.Final {
			final++
		}
		if g.Shootout {
			so++
		} else if g.Overtime {
			ot++
		}
	}
	eq(t, "final games", final, 120)
	eq(t, "overtime games (no shootout)", ot, 20)
	eq(t, "shootout games", so, 10)

	// Game 227: Montréal won 2-1 at Toronto in a shootout.
	g := byID[227]
	eq(t, "227 home", g.HomeTeamID, 6)
	eq(t, "227 visitor", g.VisitorTeamID, 3)
	eq(t, "227 score", [2]int{g.VisitorGoals, g.HomeGoals}, [2]int{2, 1})
	eq(t, "227 overtime", g.Overtime, true)
	eq(t, "227 shootout", g.Shootout, true)
	eq(t, "227 status", g.Status, StatusFinal)
	eq(t, "227 status text", g.StatusText, "Final SO")

	cur, err := parseSchedule(a, fixture(t, "s11/schedule.json"))
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "2026-27 games", len(cur), 180)
	types := map[string]int{}
	for _, g := range cur {
		types[g.GameType]++
		if g.ID == 404 {
			// Boston's home game against Ottawa, played in Washington.
			eq(t, "404 type", g.GameType, "Takeover Tour")
			eq(t, "404 venue", g.Venue, "Capital One Arena | Washington")
		}
		if g.ID == 379 {
			// 2 pm Eastern. The feed's date_time_played says 14:00Z,
			// which would be wrong; we read GameDateISO8601.
			eq(t, "379 start (UTC)", g.Start.UTC(), time.Date(2026, 12, 12, 19, 0, 0, 0, time.UTC))
		}
		if g.ID == 509 {
			eq(t, "509 time TBD", g.TimeTBD, true)
		}
		if g.ID == 380 {
			eq(t, "380 status", g.Status, StatusScheduled)
			eq(t, "380 final", g.Final, false)
		}
	}
	// Counted from the saved JSON with a separate Python script.
	eq(t, "2026-27 blank game type", types[""], 140)
	eq(t, "2026-27 Regular Season", types["Regular Season"], 16)
	eq(t, "2026-27 Takeover Tour", types["Takeover Tour"], 24)
	eq(t, "2026-27 game type kinds", len(types), 3)
	noWarnings(t, rec)
}

func TestPastSeasonRosterUsesForwardDefense(t *testing.T) {
	a, rec := newTestAuditor()
	r, err := parseRoster(a, fixture(t, "s8/roster_t3.json"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	counts := map[Position]int{}
	for _, p := range r.Players {
		counts[p.Position]++
	}
	eq(t, "F", counts[Forward], 17)
	eq(t, "D", counts[Defense], 9)
	eq(t, "G", counts[Goalie], 3)
}

func TestPositionGroups(t *testing.T) {
	for _, p := range []Position{Forward, Center, LeftWing, RightWing} {
		eq(t, string(p)+" forward", p.IsForward(), true)
		eq(t, string(p)+" defense", p.IsDefense(), false)
	}
	for _, p := range []Position{Defense, LeftDefense, RightDefense} {
		eq(t, string(p)+" defense", p.IsDefense(), true)
		eq(t, string(p)+" forward", p.IsForward(), false)
	}
	eq(t, "G goalie", Goalie.IsGoalie(), true)
	eq(t, "X known", Position("X").Known(), false)
}
