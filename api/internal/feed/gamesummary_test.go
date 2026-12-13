// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"bytes"
	"testing"
	"time"
)

// Expected values below were read from the saved JSON with a separate
// Python script and checked against published recaps:
//   - Game 379 (SJ 0 at MTL 4, Dec 12 2026): Adam 13:45 1st, Ljungblom PP
//     14:54 1st, Dubois 18:08 2nd, Giaquinto 10:37 3rd; Desbiens 20 saves,
//     Abstreiter 40 saves on 44 shots (castanet.net / Canadian Press).
//   - Game 247 (MIN 2 at MTL 3 OT, Jan 4 2026): Poulin winner at 3:22 of OT,
//     Roque tied it at 19:31 of the 3rd, Rooney 35 saves on 38 shots
//     (thepwhl.com recap).

func parseFixtureGame(t *testing.T, name string) GameSummary {
	t.Helper()
	a, rec := newTestAuditor()
	g, err := parseGameSummary(a, fixture(t, name))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	return g
}

func skater(t *testing.T, tg TeamGame, id int) SkaterLine {
	t.Helper()
	for _, s := range tg.Skaters {
		if s.PlayerID == id {
			return s
		}
	}
	t.Fatalf("skater %d not found", id)
	return SkaterLine{}
}

func goalie(t *testing.T, tg TeamGame, id int) GoalieLine {
	t.Helper()
	for _, g := range tg.Goalies {
		if g.PlayerID == id {
			return g
		}
	}
	t.Fatalf("goalie %d not found", id)
	return GoalieLine{}
}

func TestGameSummaryRegulationShutout(t *testing.T) {
	g := parseFixtureGame(t, "s11/gamesummary_379.json")
	eq(t, "game", g.GameID, 379)
	eq(t, "season", g.SeasonID, 11)
	eq(t, "start", g.Start.UTC(), time.Date(2026, 12, 12, 19, 0, 0, 0, time.UTC))
	eq(t, "final", g.Final, true)
	eq(t, "status", g.Status, StatusFinal)
	eq(t, "home/visitor", [2]int{g.HomeTeamID, g.VisitorTeamID}, [2]int{3, 13})
	eq(t, "score", [2]int{g.HomeGoals, g.VisitorGoals}, [2]int{4, 0})
	eq(t, "overtime", g.Overtime, false)
	eq(t, "shootout", g.Shootout, false)
	eq(t, "goals listed", len(g.Goals), 4)
	eq(t, "home skaters", len(g.Home.Skaters), 19)
	eq(t, "home PP", [2]int{g.Home.PowerPlayGoals, g.Home.PowerPlayChances}, [2]int{1, 3})

	// Second goal: Ljungblom on the power play at 14:54 of the 1st,
	// from Roque and Eldridge.
	pp := g.Goals[1]
	eq(t, "PP goal scorer", pp.ScorerID, 201)
	eq(t, "PP goal period", pp.Period, 1)
	eq(t, "PP goal time", pp.Elapsed, 14*time.Minute+54*time.Second)
	eq(t, "PP goal flag", pp.PowerPlay, true)
	eq(t, "PP goal assists", len(pp.AssistIDs), 2)
	eq(t, "PP goal A1", pp.AssistIDs[0], 42)
	eq(t, "PP goal A2", pp.AssistIDs[1], 36)
	eq(t, "first goal is the winner", g.Goals[0].GameWinning, true)

	// Catherine Dubois: 1 goal, 1 assist (matches the recap).
	d := skater(t, g.Home, 157)
	eq(t, "Dubois position", d.Position, LeftWing)
	eq(t, "Dubois G/A", [2]int{d.Goals, d.Assists}, [2]int{1, 1})
	eq(t, "Dubois shots", d.Shots, 2)
	eq(t, "Dubois hits", d.Hits, 3)
	eq(t, "Dubois +/-", d.PlusMinus, 3)

	// Abby Roque: 2 assists, one of them on the power play.
	r := skater(t, g.Home, 42)
	eq(t, "Roque A", r.Assists, 2)
	eq(t, "Roque PPA", r.PowerPlayAssists, 1)
	eq(t, "Roque faceoffs", [2]int{r.FaceoffWins, r.FaceoffAttempts}, [2]int{13, 18})
	eq(t, "Roque +/- from \"+2\"", r.PlusMinus, 2)
	eq(t, "Roque started", r.Started, true)

	l := skater(t, g.Home, 201)
	eq(t, "Ljungblom PPG", l.PowerPlayGoals, 1)
	eq(t, "Ljungblom PIM", l.PenaltyMinutes, 2)

	// Shots on goal add up to the other side's shots against.
	sumShots := 0
	for _, s := range g.Home.Skaters {
		sumShots += s.Shots
	}
	eq(t, "MTL shots", sumShots, 44)

	des := goalie(t, g.Home, 28)
	eq(t, "Desbiens seconds", des.Seconds, 3600)
	eq(t, "Desbiens SA/SV/GA", [3]int{des.ShotsAgainst, des.Saves, des.GoalsAgainst}, [3]int{20, 20, 0})
	eq(t, "Desbiens win", des.Win, true)
	eq(t, "Desbiens shutout", des.Shutout, true)

	// Abstreiter has two stints in the feed (0:00-4:24, then 4:27-20:00 of
	// the 3rd); her line covers both.
	ab := goalie(t, g.Visitor, 48)
	eq(t, "Abstreiter seconds", ab.Seconds, 3597)
	eq(t, "Abstreiter SA/SV/GA", [3]int{ab.ShotsAgainst, ab.Saves, ab.GoalsAgainst}, [3]int{44, 40, 4})
	eq(t, "Abstreiter loss", ab.Loss, true)
	eq(t, "Abstreiter win", ab.Win, false)

	// MacLeod dressed as the backup and didn't play.
	bk := goalie(t, g.Home, 373)
	eq(t, "backup seconds", bk.Seconds, 0)
	eq(t, "backup decision", bk.Win || bk.Loss, false)
}

func TestGameSummaryShutoutAcrossStintsAndEmptyNet(t *testing.T) {
	// 2025-26: NY 0 at MTL 4. Both goalies have several stints.
	g := parseFixtureGame(t, "s8/gamesummary_214.json")
	des := goalie(t, g.Home, 28)
	eq(t, "Desbiens seconds (2 stints)", des.Seconds, 3591)
	eq(t, "Desbiens SA/SV", [2]int{des.ShotsAgainst, des.Saves}, [2]int{33, 33})
	eq(t, "Desbiens shutout", des.Shutout, true)
	eq(t, "Desbiens win", des.Win, true)

	os := goalie(t, g.Visitor, 228)
	eq(t, "Osborne seconds (3 stints)", os.Seconds, 3346)
	eq(t, "Osborne SA/SV/GA", [3]int{os.ShotsAgainst, os.Saves, os.GoalsAgainst}, [3]int{29, 26, 3})
	eq(t, "Osborne loss", os.Loss, true)

	last := g.Goals[len(g.Goals)-1]
	eq(t, "EN goal scorer", last.ScorerID, 79)
	eq(t, "EN flag", last.EmptyNet, true)
	eq(t, "EN time", last.Elapsed, 19*time.Minute+50*time.Second)
	eq(t, "first goal PP", g.Goals[0].PowerPlay, true)
}

func TestGameSummaryShootout(t *testing.T) {
	// 2025-26: MTL 2 at TOR 1, won in a shootout.
	g := parseFixtureGame(t, "s8/gamesummary_227.json")
	eq(t, "overtime", g.Overtime, true)
	eq(t, "shootout", g.Shootout, true)
	eq(t, "official score", [2]int{g.VisitorGoals, g.HomeGoals}, [2]int{2, 1})
	// The shootout winner isn't a real goal, so each team has one listed.
	eq(t, "goals listed", len(g.Goals), 2)

	kirk := goalie(t, g.Home, 211)
	eq(t, "Kirk shootout loss", kirk.ShootoutLoss, true)
	eq(t, "Kirk loss", kirk.Loss, false)
	eq(t, "Kirk OT loss", kirk.OTLoss, false)
	eq(t, "Kirk seconds", kirk.Seconds, 3900)
	eq(t, "Kirk SA/SV/GA", [3]int{kirk.ShotsAgainst, kirk.Saves, kirk.GoalsAgainst}, [3]int{31, 30, 1})
	eq(t, "Kirk shootout saves/goals", [2]int{kirk.ShootoutSaves, kirk.ShootoutGoalsAgainst}, [2]int{4, 1})

	des := goalie(t, g.Visitor, 28)
	eq(t, "Desbiens win", des.Win, true)
	eq(t, "Desbiens SA/SV", [2]int{des.ShotsAgainst, des.Saves}, [2]int{36, 35})
	eq(t, "Desbiens shootout saves", des.ShootoutSaves, 5)
}

// A goalie who leaves and returns has one stint per stretch, and the feed
// repeats the game's shootout saves and goals against on each of them.
// They are counted once; the regular stats are added up. Expected values
// were read from the saved JSON with a separate script.
func TestGameSummaryShootoutWithRepeatedStints(t *testing.T) {
	a, rec := newTestAuditor()
	g, err := parseGameSummary(a, fixture(t, "s8/gamesummary_251.json"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	// OTT 2 at BOS 1, shootout. Ahola has three stints.
	ahola := goalie(t, g.Visitor, 238)
	eq(t, "Ahola seconds/SA/SV/GA", [4]int{ahola.Seconds, ahola.ShotsAgainst, ahola.Saves, ahola.GoalsAgainst}, [4]int{3877, 32, 31, 1})
	eq(t, "Ahola shootout saves/goals", [2]int{ahola.ShootoutSaves, ahola.ShootoutGoalsAgainst}, [2]int{3, 2})
	eq(t, "Ahola win", ahola.Win, true)

	g, err = parseGameSummary(a, fixture(t, "s8/gamesummary_276.json"))
	if err != nil {
		t.Fatal(err)
	}
	noWarnings(t, rec)
	// MTL 4 at TOR 3, shootout. Kirk has two stints and takes the loss.
	kirk := goalie(t, g.Home, 211)
	eq(t, "Kirk seconds/SA/SV/GA", [4]int{kirk.Seconds, kirk.ShotsAgainst, kirk.Saves, kirk.GoalsAgainst}, [4]int{3888, 34, 31, 3})
	eq(t, "Kirk shootout saves/goals", [2]int{kirk.ShootoutSaves, kirk.ShootoutGoalsAgainst}, [2]int{2, 4})
	eq(t, "Kirk shootout loss", kirk.ShootoutLoss, true)
}

func TestGoalieStintsDisagreeingOnShootoutIsLogged(t *testing.T) {
	a, rec := newTestAuditor()
	data := bytes.Replace(fixture(t, "s8/gamesummary_276.json"),
		[]byte(`"shootout_saves":"2"`), []byte(`"shootout_saves":"1"`), 1)
	if _, err := parseGameSummary(a, data); err != nil {
		t.Fatal(err)
	}
	assertLogged(t, rec, "disagree on shootout")
}

func TestGameSummaryOvertime(t *testing.T) {
	// 2025-26: MIN 2 at MTL 3 in overtime.
	g := parseFixtureGame(t, "s8/gamesummary_247.json")
	eq(t, "overtime", g.Overtime, true)
	eq(t, "shootout", g.Shootout, false)
	eq(t, "status text", g.StatusText, "Final OT1")
	eq(t, "score", [2]int{g.HomeGoals, g.VisitorGoals}, [2]int{3, 2})

	ot := g.Goals[len(g.Goals)-1]
	eq(t, "OT goal period", ot.Period, 4)
	eq(t, "OT goal time", ot.Elapsed, 3*time.Minute+22*time.Second)
	eq(t, "OT goal scorer", ot.ScorerID, 31)
	eq(t, "OT goal winner", ot.GameWinning, true)
	eq(t, "tying goal time", g.Goals[3].Elapsed, 19*time.Minute+31*time.Second)

	p := skater(t, g.Home, 31)
	eq(t, "Poulin G/A", [2]int{p.Goals, p.Assists}, [2]int{2, 1})
	eq(t, "Poulin GWG", p.GameWinningGoals, 1)

	rooney := goalie(t, g.Visitor, 123)
	eq(t, "Rooney SA/SV", [2]int{rooney.ShotsAgainst, rooney.Saves}, [2]int{38, 35})
	eq(t, "Rooney OT loss", rooney.OTLoss, true)
	eq(t, "Rooney loss", rooney.Loss, false)

	des := goalie(t, g.Home, 28)
	eq(t, "Desbiens saves", des.Saves, 19)
	eq(t, "Desbiens seconds (2 stints)", des.Seconds, 3752)
	eq(t, "Desbiens win", des.Win, true)
}

func TestGameSummaryBeforeGame(t *testing.T) {
	// 380 had lineups posted but no stats yet.
	g := parseFixtureGame(t, "s11/gamesummary_380.json")
	eq(t, "status", g.Status, StatusScheduled)
	eq(t, "started", g.Started, false)
	eq(t, "goals", len(g.Goals), 0)
	eq(t, "home skaters", len(g.Home.Skaters), 19)

	// 381 had no lineups: the feed sends [] where objects belong and null
	// for the goal and goalie lists.
	g = parseFixtureGame(t, "s11/gamesummary_381.json")
	eq(t, "381 skaters", len(g.Home.Skaters)+len(g.Visitor.Skaters), 0)
	eq(t, "381 goalies", len(g.Home.Goalies)+len(g.Visitor.Goalies), 0)
	eq(t, "381 start (UTC)", g.Start.UTC(), time.Date(2026, 12, 13, 2, 0, 0, 0, time.UTC))
}

func TestAuditLogsInsideWrappedTypes(t *testing.T) {
	// goals[].goal_scorer is decoded through objOrEmpty; the auditor
	// should still see inside it.
	a, rec := newTestAuditor()
	data := bytes.Replace(fixture(t, "s11/gamesummary_379.json"),
		[]byte(`"goal_scorer":{`), []byte(`"goal_scorer":{"shot_type":"wrist",`), 1)
	if _, err := parseGameSummary(a, data); err != nil {
		t.Fatal(err)
	}
	assertLogged(t, rec, "unknown field", "GC.Gamesummary.goals[].goal_scorer.shot_type")
}

func TestGoalieStintMismatchIsLogged(t *testing.T) {
	// Change one stint's saves so it no longer adds up to the lineup row.
	a, rec := newTestAuditor()
	data := bytes.Replace(fixture(t, "s11/gamesummary_379.json"), []byte(`"saves":"37"`), []byte(`"saves":"36"`), 1)
	if _, err := parseGameSummary(a, data); err != nil {
		t.Fatal(err)
	}
	assertLogged(t, rec, "goalie stints don't add up", "player_id=48")
}
