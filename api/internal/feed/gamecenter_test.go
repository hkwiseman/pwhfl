// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"testing"
)

// gameCenterFixture reads a saved game center response and strips the
// (...) wrapper, as the client does.
func gameCenterFixture(t *testing.T, game string) []byte {
	t.Helper()
	data, _, err := unwrap(fixture(t, "s8/gamecenter_"+game+".json"), "unused")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// Expected values were read from the saved JSON with a separate Python
// script, which also found that every shared stat for every skater in
// games 214 and 227 matches the gc box score.

func TestParseGameCenter(t *testing.T) {
	a, rec := newTestAuditor()
	g, err := parseGameCenter(a, gameCenterFixture(t, "214"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	eq(t, "game", g.GameID, 214)
	eq(t, "season", g.SeasonID, 8)
	eq(t, "final", g.Final, true)
	eq(t, "home team", g.Home.TeamID, 3)
	eq(t, "visitor team", g.Visitor.TeamID, 4)
	eq(t, "home skaters", len(g.Home.Skaters), 19)
	eq(t, "visitor skaters", len(g.Visitor.Skaters), 19)
	eq(t, "home ice time", sumIceTime(g.Home), 17177)
	eq(t, "visitor ice time", sumIceTime(g.Visitor), 17277)

	// Laura Stacey: 20:07, two assists, +3. Past-season box scores still
	// give wing and side positions, unlike past-season rosters.
	eq(t, "Stacey", g.Home.Skaters[0], GameCenterSkater{
		PlayerID: 32, Position: "RW", IceTimeSeconds: 1207, Assists: 2, Shots: 2, PlusMinus: 3,
	})

	g, err = parseGameCenter(a, gameCenterFixture(t, "227"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	eq(t, "227 home ice time", sumIceTime(g.Home), 18302)
	eq(t, "227 visitor ice time", sumIceTime(g.Visitor), 18737)
	eq(t, "Labad", g.Visitor.Skaters[0], GameCenterSkater{
		PlayerID: 273, Position: "LW", IceTimeSeconds: 736, Goals: 1, Shots: 1, PlusMinus: 1,
	})
}

func sumIceTime(t GameCenterTeam) int {
	n := 0
	for _, s := range t.Skaters {
		n += s.IceTimeSeconds
	}
	return n
}

// The game center and the gc box score agree on every shared stat.
func TestGameCenterMatchesBoxScore(t *testing.T) {
	a, _ := newTestAuditor()
	for _, game := range []string{"214", "227"} {
		gc, err := parseGameCenter(a, gameCenterFixture(t, game))
		if err != nil {
			t.Fatal(err)
		}
		box, err := parseGameSummary(a, fixture(t, "s8/gamesummary_"+game+".json"))
		if err != nil {
			t.Fatal(err)
		}
		lines := map[int]SkaterLine{}
		for _, s := range append(box.Home.Skaters, box.Visitor.Skaters...) {
			lines[s.PlayerID] = s
		}
		n := 0
		for _, s := range append(gc.Home.Skaters, gc.Visitor.Skaters...) {
			b, ok := lines[s.PlayerID]
			if !ok {
				t.Errorf("game %s: player %d not in box score", game, s.PlayerID)
				continue
			}
			n++
			got := [9]int{s.Goals, s.Assists, s.Shots, s.Hits, s.BlockedShots, s.PenaltyMinutes, s.PlusMinus, s.FaceoffWins, s.FaceoffAttempts}
			want := [9]int{b.Goals, b.Assists, b.Shots, b.Hits, b.BlockedShots, b.PenaltyMinutes, b.PlusMinus, b.FaceoffWins, b.FaceoffAttempts}
			eq(t, "game "+game+" stats", got, want)
			eq(t, "game "+game+" position", s.Position, b.Position)
		}
		eq(t, "game "+game+" skaters matched", n, len(lines))
	}
}

func TestParseIceTime(t *testing.T) {
	for in, want := range map[string]int{"20:07": 1207, "0:41": 41, "65:00": 3900, "": -1, " 9:01 ": 541, "180:00": 10800, "0:00": 0} {
		got, err := parseIceTime(in)
		if err != nil || got != want {
			t.Errorf("parseIceTime(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"20", "20:7", "20:60", "-1:00", "a:bc", "181:00", "1:2:3", "4611686018427387904:00"} {
		if _, err := parseIceTime(in); err == nil {
			t.Errorf("parseIceTime(%q): want error", in)
		}
	}
}
