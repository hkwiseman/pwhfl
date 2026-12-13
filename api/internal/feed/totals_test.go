// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"bytes"
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// Expected values below were read from the saved JSON with a separate
// Python script, not with this package.

func TestParseSkaterTotals(t *testing.T) {
	a, rec := newTestAuditor()
	skaters, err := parseSkaterTotals(a, fixture(t, "s8/topscorers.json"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	eq(t, "2025-26 skaters", len(skaters), 187)

	byID := map[int]SkaterTotals{}
	var goals, shots, toi, multi int
	for _, s := range skaters {
		byID[s.PlayerID] = s
		goals += s.Goals
		shots += s.Shots
		toi += s.IceTimeSeconds
		if s.NumTeams > 1 {
			multi++
		}
		if s.Position.IsGoalie() || !s.Position.Known() {
			t.Errorf("player %d: position %q", s.PlayerID, s.Position)
		}
	}
	eq(t, "league goals by skaters", goals, 550)
	eq(t, "league shots by skaters", shots, 6714)
	eq(t, "league skater ice time (s)", toi, 4189940)
	eq(t, "skaters with more than one team", multi, 12)

	// Kelly Pannek, Minnesota: one team all season.
	want := SkaterTotals{
		PlayerID: 23, FirstName: "Kelly", LastName: "Pannek", Position: "F", TeamID: 2, NumTeams: 1,
		SkaterStats: SkaterStats{
			GamesPlayed: 30, Goals: 16, Assists: 17, PowerPlayGoals: 7, PowerPlayAssists: 3,
			GameWinningGoals: 4, Shots: 58, PenaltyMinutes: 6, PlusMinus: 13,
			FaceoffWins: 341, FaceoffAttempts: 575,
		},
		IceTimeSeconds: 33917, Hits: 7, BlockedShots: 33,
	}
	if got := byID[23]; !reflect.DeepEqual(got, want) {
		t.Errorf("Pannek:\n got %+v\nwant %+v", got, want)
	}

	// Jessie Eldridge: 19 games for Seattle, then 11 for Boston. The
	// combined row has the full season's ice time (32095 s); the feed's
	// "335:28" text for it is wrong, which is why we don't read it.
	e := byID[36]
	eq(t, "Eldridge team", e.TeamID, 1)
	eq(t, "Eldridge ice time", e.IceTimeSeconds, 32095)
	eq(t, "Eldridge teams", len(e.ByTeam), 2)
	eq(t, "Eldridge SEA", [3]int{e.ByTeam[0].TeamID, e.ByTeam[0].GamesPlayed, e.ByTeam[0].Goals}, [3]int{8, 19, 7})
	eq(t, "Eldridge BOS", [3]int{e.ByTeam[1].TeamID, e.ByTeam[1].GamesPlayed, e.ByTeam[1].Goals}, [3]int{1, 11, 7})

	// Samantha Isbell is listed with two teams but only played for one,
	// so her breakdown has a single row.
	i := byID[108]
	eq(t, "Isbell teams", i.NumTeams, 2)
	eq(t, "Isbell breakdown rows", len(i.ByTeam), 1)
	eq(t, "Isbell games", i.GamesPlayed, i.ByTeam[0].GamesPlayed)

	// Brianna Brooks played one game and the feed has no ice time for it.
	eq(t, "Brooks games", byID[300].GamesPlayed, 1)
	eq(t, "Brooks ice time", byID[300].IceTimeSeconds, 0)

	// For everyone who changed teams, the per-team rows add up to the
	// combined row.
	for _, s := range skaters {
		if len(s.ByTeam) == 0 {
			continue
		}
		var sum SkaterStats
		for _, b := range s.ByTeam {
			sum = addSkaterStats(sum, b.SkaterStats)
		}
		eq(t, s.FirstName+" "+s.LastName+" team rows add up", sum, s.SkaterStats)
	}
}

func addSkaterStats(a, b SkaterStats) SkaterStats {
	return SkaterStats{
		GamesPlayed: a.GamesPlayed + b.GamesPlayed, Goals: a.Goals + b.Goals, Assists: a.Assists + b.Assists,
		PowerPlayGoals: a.PowerPlayGoals + b.PowerPlayGoals, PowerPlayAssists: a.PowerPlayAssists + b.PowerPlayAssists,
		ShortHandedGoals: a.ShortHandedGoals + b.ShortHandedGoals, ShortHandedAssists: a.ShortHandedAssists + b.ShortHandedAssists,
		GameWinningGoals: a.GameWinningGoals + b.GameWinningGoals, Shots: a.Shots + b.Shots,
		PenaltyMinutes: a.PenaltyMinutes + b.PenaltyMinutes, PlusMinus: a.PlusMinus + b.PlusMinus,
		FaceoffWins: a.FaceoffWins + b.FaceoffWins, FaceoffAttempts: a.FaceoffAttempts + b.FaceoffAttempts,
		ShootoutGoals: a.ShootoutGoals + b.ShootoutGoals, ShootoutAttempts: a.ShootoutAttempts + b.ShootoutAttempts,
	}
}

func TestParseGoalieTotals(t *testing.T) {
	a, rec := newTestAuditor()
	goalies, err := parseGoalieTotals(a, fixture(t, "s8/topgoalies.json"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	eq(t, "2025-26 goalies", len(goalies), 20)

	// League-wide checks against the schedule: 120 games, so 120 wins and
	// 120 losses of some kind; 20 went to overtime and 10 to a shootout.
	var sum GoalieTotals
	for _, g := range goalies {
		sum.GamesPlayed += g.GamesPlayed
		sum.Wins += g.Wins
		sum.Losses += g.Losses
		sum.OTLosses += g.OTLosses
		sum.ShootoutLosses += g.ShootoutLosses
		sum.Shutouts += g.Shutouts
		sum.GoalsAgainst += g.GoalsAgainst
		sum.Saves += g.Saves
		sum.ShotsAgainst += g.ShotsAgainst
		if g.Saves+g.GoalsAgainst != g.ShotsAgainst {
			t.Errorf("goalie %d: saves %d + GA %d != shots %d", g.PlayerID, g.Saves, g.GoalsAgainst, g.ShotsAgainst)
		}
	}
	eq(t, "wins", sum.Wins, 120)
	eq(t, "losses of any kind", sum.Losses+sum.OTLosses+sum.ShootoutLosses, 120)
	eq(t, "OT losses", sum.OTLosses, 20)
	eq(t, "shootout losses", sum.ShootoutLosses, 10)
	eq(t, "shutouts", sum.Shutouts, 30)
	eq(t, "goalie appearances", sum.GamesPlayed, 246)
	// 550 skater goals minus 512 against goalies, and 6714 skater shots
	// minus 6677 against goalies: the gaps are empty-net goals and shots.
	eq(t, "goals against", sum.GoalsAgainst, 512)
	eq(t, "shots against", sum.ShotsAgainst, 6677)

	// Aerin Frankel, Boston: has regulation, OT and shootout losses.
	want := GoalieTotals{
		PlayerID: 6, FirstName: "Aerin", LastName: "Frankel", TeamID: 1, NumTeams: 1,
		GamesPlayed: 26, Seconds: 94992, ShotsAgainst: 662, Saves: 631, GoalsAgainst: 31,
		Wins: 19, Losses: 4, OTLosses: 1, ShootoutLosses: 2, Shutouts: 8,
		ShootoutSaves: 21, ShootoutGoalsAgainst: 9,
	}
	for _, g := range goalies {
		if g.PlayerID == 6 {
			eq(t, "Frankel", g, want)
		}
	}
}

func TestSkaterTotalsAuditsEmbeddedFields(t *testing.T) {
	a, rec := newTestAuditor()
	data := bytes.Replace(fixture(t, "s8/topscorers.json"), []byte(`"faceoff_wins":`), []byte(`"faceoff_wins_x":`), 1)
	if _, err := parseSkaterTotals(a, data); err != nil {
		t.Fatal(err)
	}
	assertLogged(t, rec, "missing field", "SiteKit.Statviewtype[].faceoff_wins")
	assertLogged(t, rec, "unknown field", "SiteKit.Statviewtype[].faceoff_wins_x")
}

func TestSkaterTotalsRejectsDuplicatePlayer(t *testing.T) {
	data := bytes.Replace(fixture(t, "s8/topscorers.json"), []byte(`"player_id":"23"`), []byte(`"player_id":"36"`), 1)
	a, _ := newTestAuditor()
	_, err := parseSkaterTotals(a, data)
	if err == nil || !strings.Contains(err.Error(), "player 36 listed twice") {
		t.Fatalf("want duplicate error, got %v", err)
	}
}

func TestTotalsClientChecksViewAndCount(t *testing.T) {
	serve := func(name string) *Client {
		return newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(fixtureBytes(t, name))
		}, nil)
	}
	ctx := context.Background()

	// The real fixture passes.
	if s, err := serve("s8/topscorers.json").SkaterTotals(ctx, 8); err != nil || len(s) != 187 {
		t.Fatalf("skaters: %d, %v", len(s), err)
	}
	// Goalies sent back for a skaters request.
	if _, err := serve("s8/topgoalies.json").SkaterTotals(ctx, 8); err == nil || !strings.Contains(err.Error(), `view "topgoalies"`) {
		t.Errorf("wrong view: got %v", err)
	}
	// An empty list.
	empty := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"SiteKit":{"Parameters":{"season_id":8,"team_id":0,"type":"topgoalies"},"Statviewtype":[],"Copyright":{}}}`))
	}, nil)
	if _, err := empty.GoalieTotals(ctx, 8); err == nil || !strings.Contains(err.Error(), "no players") {
		t.Errorf("empty list: got %v", err)
	}
}
