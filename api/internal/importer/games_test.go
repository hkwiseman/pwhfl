// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// savedGames are the 2025-26 games saved in feed/testdata/s8, picked for
// their edge cases.
var savedGames = []int{
	210, // the visitors' skater ice time adds up to only 86%
	214, // shutout (Desbiens)
	227, // shootout: Kirk takes the shootout loss
	241, // goalie change: Chuli pulled after 40 minutes, Kirk plays two stints
	247, // overtime loss
	290, // shutout over three stints (Rooney); two goalies on the other side; home ice time 110%
	322, // overtime shutout (Osborne), Kirk takes the OT loss
}

// wantGoalie is one goalie line, read from the saved JSON with a separate
// Python script.
type wantGoalie struct {
	id, team, seconds, sa, sv, ga int
	decision                      string
	shutout, started              bool
}

var wantGoalies = map[int][]wantGoalie{
	210: {{123, 2, 3528, 19, 17, 2, "L", false, true}, {211, 6, 3575, 31, 30, 1, "W", false, true}},
	214: {{28, 3, 3591, 33, 33, 0, "W", true, true}, {228, 4, 3346, 29, 26, 3, "L", false, true}},
	227: {{211, 6, 3900, 31, 30, 1, "SOL", false, true}, {28, 3, 3900, 36, 35, 1, "W", false, true}},
	241: {{211, 6, 1052, 7, 7, 0, "", false, false}, {85, 6, 2400, 18, 14, 4, "L", false, true}, {22, 2, 3562, 32, 31, 1, "W", false, true}},
	247: {{28, 3, 3752, 21, 19, 2, "W", false, true}, {123, 2, 3802, 38, 35, 3, "OTL", false, true}},
	290: {{123, 2, 3570, 15, 15, 0, "W", true, true}, {222, 5, 890, 8, 5, 3, "L", false, true}, {290, 5, 2710, 16, 14, 2, "", false, false}},
	322: {{211, 6, 3762, 33, 32, 1, "OTL", false, true}, {228, 4, 3690, 21, 21, 0, "W", true, true}},
}

// wantWarnings are the doubts each game should raise; the others raise none.
var wantWarnings = map[int][]string{
	210: {"team 6 skaters' ice time adds up to 86%"},
	290: {"team 2 skaters' ice time adds up to 109%"},
}

func scheduleByID(t *testing.T, client *feed.Client) map[int]feed.ScheduledGame {
	t.Helper()
	sched, err := client.Schedule(context.Background(), 8)
	if err != nil {
		t.Fatal(err)
	}
	out := map[int]feed.ScheduledGame{}
	for _, g := range sched {
		out[g.ID] = g
	}
	return out
}

// buildSaved runs BuildGame on one saved game.
func buildSaved(t *testing.T, client *feed.Client, sg feed.ScheduledGame) (store.Game, []string, error) {
	t.Helper()
	ctx := context.Background()
	box, err := client.GameSummary(ctx, sg.ID)
	if err != nil {
		t.Fatal(err)
	}
	gc, err := client.GameCenter(ctx, sg.ID)
	if err != nil {
		t.Fatal(err)
	}
	return BuildGame(sg, box, gc)
}

func TestBuildGameFromSavedGames(t *testing.T) {
	client, feedWarn := savedSeasonFeed(t, "s8")
	sched := scheduleByID(t, client)
	for _, id := range savedGames {
		g, warnings, err := buildSaved(t, client, sched[id])
		if err != nil {
			t.Errorf("game %d: %v", id, err)
			continue
		}
		eq(t, "game", g.ID, id)
		eq(t, "skater rows", len(g.Skaters), 38) // 19 a side in every saved game

		var got []wantGoalie
		for _, gl := range g.Goalies {
			got = append(got, wantGoalie{gl.PlayerID, gl.TeamID, gl.Seconds, gl.ShotsAgainst, gl.Saves, gl.GoalsAgainst, gl.Decision, gl.Shutout, gl.Started})
		}
		if len(got) != len(wantGoalies[id]) {
			t.Errorf("game %d goalies = %+v, want %+v", id, got, wantGoalies[id])
		} else {
			for i := range got {
				eq(t, "game goalie", got[i], wantGoalies[id][i])
			}
		}

		want := wantWarnings[id]
		if len(warnings) != len(want) {
			t.Errorf("game %d warnings = %q, want %q", id, warnings, want)
			continue
		}
		for i, w := range want {
			if !strings.Contains(warnings[i], w) {
				t.Errorf("game %d warning %d = %q, want it to contain %q", id, i, warnings[i], w)
			}
		}
	}
	if len(feedWarn.msgs) > 0 {
		t.Errorf("feed warnings:\n%s", strings.Join(feedWarn.msgs, "\n"))
	}
}

func TestBuildGameSkaterLines(t *testing.T) {
	client, _ := savedSeasonFeed(t, "s8")
	sched := scheduleByID(t, client)
	find := func(game, player int) store.SkaterGame {
		t.Helper()
		g, _, err := buildSaved(t, client, sched[game])
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range g.Skaters {
			if s.PlayerID == player {
				return s
			}
		}
		t.Fatalf("game %d: no skater %d", game, player)
		return store.SkaterGame{}
	}
	toi := func(s store.SkaterGame) int {
		if s.IceTimeSeconds == nil {
			return -1
		}
		return *s.IceTimeSeconds
	}

	// Laura Stacey, game 214: two assists, 20:07. Past-season box scores
	// have wing positions even though past rosters only say F.
	s := find(214, 32)
	eq(t, "Stacey team", s.TeamID, 3)
	eq(t, "Stacey position", s.Position, "RW")
	eq(t, "Stacey points", [2]int{s.Goals, s.Assists}, [2]int{0, 2})
	eq(t, "Stacey ice time", toi(s), 1207)

	// Dressed but never got on the ice: ice time 0, still a game played.
	eq(t, "Upson ice time (210)", toi(find(210, 269)), 0)
	eq(t, "Baskin ice time (241)", toi(find(241, 311)), 0)
}

// mutate builds a saved game after changing its box score.
func mutate(t *testing.T, id int, change func(*feed.GameSummary)) error {
	t.Helper()
	client, _ := savedSeasonFeed(t, "s8")
	sg := scheduleByID(t, client)[id]
	ctx := context.Background()
	box, err := client.GameSummary(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	gc, err := client.GameCenter(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	change(&box)
	_, _, err = BuildGame(sg, box, gc)
	return err
}

func TestBuildGameRejectsBadNumbers(t *testing.T) {
	cases := []struct {
		name string
		game int
		want string
		edit func(*feed.GameSummary)
	}{
		{"goal missing from a skater", 214, "players scored 3 goals", func(b *feed.GameSummary) {
			for i := range b.Home.Skaters {
				if b.Home.Skaters[i].Goals > 0 {
					b.Home.Skaters[i].Goals--
					return
				}
			}
		}},
		{"two decisions on one goalie", 214, "more than one decision", func(b *feed.GameSummary) {
			b.Home.Goalies[goalieIndex(b.Home, 28)].Loss = true
		}},
		{"regulation loss in an overtime game", 247, "game calls for OTL", func(b *feed.GameSummary) {
			gl := &b.Visitor.Goalies[goalieIndex(b.Visitor, 123)]
			gl.OTLoss, gl.Loss = false, true
		}},
		{"winner without a win", 210, "winning team 6 has 0 goalie wins", func(b *feed.GameSummary) {
			b.Visitor.Goalies[goalieIndex(b.Visitor, 211)].Win = false
		}},
		{"saves don't add up", 214, "saves + 0 goals against != 33", func(b *feed.GameSummary) {
			b.Home.Goalies[goalieIndex(b.Home, 28)].Saves = 32
		}},
		{"shutout with a goal against", 290, "has a shutout but allowed", func(b *feed.GameSummary) {
			gl := &b.Home.Goalies[goalieIndex(b.Home, 123)]
			gl.GoalsAgainst, gl.Saves = 1, gl.Saves-1
		}},
		{"player twice", 214, "listed twice", func(b *feed.GameSummary) {
			b.Visitor.Skaters[0].PlayerID = b.Home.Skaters[0].PlayerID
		}},
		{"goalie position on a skater", 214, `position "G"`, func(b *feed.GameSummary) {
			b.Home.Skaters[0].Position = "G"
		}},
		{"not final", 214, "box score doesn't", func(b *feed.GameSummary) { b.Final = false }},
		{"power-play assists over the total", 214, "power-play and short-handed points", func(b *feed.GameSummary) {
			b.Home.Skaters[0].PowerPlayAssists = b.Home.Skaters[0].Assists + 1
		}},
		{"score differs from schedule", 214, "schedule says", func(b *feed.GameSummary) { b.HomeGoals = 5 }},
	}
	for _, c := range cases {
		err := mutate(t, c.game, c.edit)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error containing %q", c.name, err, c.want)
		}
	}
}

func TestBuildGameRejectsNonFinalGameCenter(t *testing.T) {
	client, _ := savedSeasonFeed(t, "s8")
	sg := scheduleByID(t, client)[214]
	ctx := context.Background()
	box, err := client.GameSummary(ctx, 214)
	if err != nil {
		t.Fatal(err)
	}
	gc, err := client.GameCenter(ctx, 214)
	if err != nil {
		t.Fatal(err)
	}
	gc.Final = false
	if _, _, err := BuildGame(sg, box, gc); err == nil || !strings.Contains(err.Error(), "game center view doesn't") {
		t.Errorf("got %v, want a not-final error", err)
	}
}

// A goal credited to a goalie counts toward the team's score.
func TestBuildGameCountsGoalieGoals(t *testing.T) {
	err := mutate(t, 214, func(b *feed.GameSummary) {
		for i := range b.Home.Skaters {
			if b.Home.Skaters[i].Goals > 0 && b.Home.Skaters[i].PowerPlayGoals == 0 &&
				b.Home.Skaters[i].ShortHandedGoals == 0 && b.Home.Skaters[i].GameWinningGoals == 0 {
				b.Home.Skaters[i].Goals--
				b.Home.Goalies[goalieIndex(b.Home, 28)].Goals = 1
				return
			}
		}
		panic("no plain goal to move")
	})
	if err != nil {
		t.Errorf("goalie goal: %v", err)
	}
}

func goalieIndex(tg feed.TeamGame, id int) int {
	for i, g := range tg.Goalies {
		if g.PlayerID == id {
			return i
		}
	}
	panic("no such goalie")
}

// savedGamesFeed limits the season-8 schedule to the games we have saved.
type savedGamesFeed struct{ *feed.Client }

func (f savedGamesFeed) Schedule(ctx context.Context, season int) ([]feed.ScheduledGame, error) {
	all, err := f.Client.Schedule(ctx, season)
	var out []feed.ScheduledGame
	for _, g := range all {
		for _, id := range savedGames {
			if g.ID == id {
				out = append(out, g)
			}
		}
	}
	return out, err
}

func TestImportSavedGames(t *testing.T) {
	pool := dbtest.New(t)
	client, warn := savedSeasonFeed(t, "s8")
	ctx := context.Background()
	st := store.New(pool)
	logger := slog.New(warn)

	// Games need the season's teams and players, so a games import before
	// the roster import fails and saves nothing.
	if _, err := Games(ctx, savedGamesFeed{client}, st, 8, logger); err == nil || !strings.Contains(err.Error(), "import that season's rosters first") {
		t.Fatalf("games before rosters: got %v", err)
	}
	eq(t, "games saved before rosters", count(t, pool, "games"), 0)
	warn.msgs = nil

	if _, err := Rosters(ctx, client, st, 8, Options{}, logger); err != nil {
		t.Fatal(err)
	}
	sum, err := Games(ctx, savedGamesFeed{client}, st, 8, logger)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "scheduled", sum.Scheduled, len(savedGames))
	eq(t, "saved", sum.Saved, len(savedGames))
	eq(t, "players added", len(sum.AddedPlayers), 0) // everyone is on a season-8 roster
	eq(t, "warnings", len(sum.Warnings), 2)          // the two ice-time doubts
	eq(t, "games rows", count(t, pool, "games"), 7)
	eq(t, "skater rows", count(t, pool, "skater_games"), 266)
	eq(t, "goalie rows", count(t, pool, "goalie_games"), 16)

	// Re-importing changes nothing but the import time.
	first := gameSnapshot(t, pool)
	if _, err := Games(ctx, savedGamesFeed{client}, st, 8, logger); err != nil {
		t.Fatal(err)
	}
	if gameSnapshot(t, pool) != first {
		t.Error("importing the same games twice changed the data")
	}

	// Totals straight from the tables, as scoring will read them.
	var goals, assists, shots, toi int
	if err := pool.QueryRow(ctx, `
		SELECT sum(goals), sum(assists), sum(shots), sum(toi_seconds)
		FROM skater_games WHERE game_id = 214 AND team_id = 3`).Scan(&goals, &assists, &shots, &toi); err != nil {
		t.Fatal(err)
	}
	eq(t, "MTL 214 goals/assists/shots/ice", [4]int{goals, assists, shots, toi}, [4]int{4, 8, 30, 17177})

	var decision string
	var shutout bool
	if err := pool.QueryRow(ctx, `
		SELECT decision, shutout FROM goalie_games WHERE game_id = 322 AND player_id = 228`).Scan(&decision, &shutout); err != nil {
		t.Fatal(err)
	}
	eq(t, "Osborne 322", decision+map[bool]string{true: " SO", false: ""}[shutout], "W SO")

	var shootout bool
	var home, visitor int
	if err := pool.QueryRow(ctx, `SELECT shootout, home_goals, visitor_goals FROM games WHERE id = 227`).Scan(&shootout, &home, &visitor); err != nil {
		t.Fatal(err)
	}
	eq(t, "227", [3]any{shootout, home, visitor}, [3]any{true, 1, 2})
}

// A confirmed roster correction can still drop a team from a season that
// already has games saved; the games stay.
func TestRosterCorrectionKeepsGames(t *testing.T) {
	pool := dbtest.New(t)
	client, _ := savedSeasonFeed(t, "s8")
	ctx := context.Background()
	st := store.New(pool)
	if _, err := Rosters(ctx, client, st, 8, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	if _, err := Games(ctx, savedGamesFeed{client}, st, 8, quietLogger()); err != nil {
		t.Fatal(err)
	}
	season, err := FetchRosters(ctx, client, 8, Placement{}, quietLogger())
	if err != nil {
		t.Fatal(err)
	}
	// Drop Montréal (3), which played in four of the saved games.
	var teams []store.Team
	for _, tm := range season.Teams {
		if tm.ID != 3 {
			teams = append(teams, tm)
		}
	}
	var players []store.Player
	for _, p := range season.Players {
		if p.TeamID != 3 {
			players = append(players, p)
		}
	}
	var staff []store.Staff
	for _, m := range season.Staff {
		if m.TeamID != 3 {
			staff = append(staff, m)
		}
	}
	season.Teams, season.Players, season.Staff, season.AllowBigChanges = teams, players, staff, true
	if _, err := st.ReplaceSeasonRosters(ctx, season); err != nil {
		t.Fatalf("roster correction with games saved: %v", err)
	}
	eq(t, "games kept", count(t, pool, "games"), 7)
}

func TestReplaceGameAddsUnknownPlayer(t *testing.T) {
	pool := dbtest.New(t)
	client, _ := savedSeasonFeed(t, "s8")
	ctx := context.Background()
	st := store.New(pool)
	if _, err := Rosters(ctx, client, st, 8, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	g, _, err := buildSaved(t, client, scheduleByID(t, client)[214])
	if err != nil {
		t.Fatal(err)
	}
	g.Skaters[0].PlayerID, g.Skaters[0].FirstName, g.Skaters[0].LastName = 999999, "Test", "Skater"
	added, err := st.ReplaceGame(ctx, g)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "added", len(added), 1)
	eq(t, "added id", added[0], 999999)
	var name string
	if err := pool.QueryRow(ctx, `SELECT first_name || ' ' || last_name FROM players WHERE id = 999999`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	eq(t, "added name", name, "Test Skater")
}

// gameSnapshot prints every games table except import times.
func gameSnapshot(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var b strings.Builder
	for _, q := range []string{
		`SELECT id, season_id, start_at, home_team_id, visitor_team_id, home_goals, visitor_goals, overtime, shootout FROM games ORDER BY id`,
		`SELECT * FROM skater_games ORDER BY game_id, player_id`,
		`SELECT * FROM goalie_games ORDER BY game_id, player_id`,
	} {
		rows, err := pool.Query(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			vals, err := rows.Values()
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintln(&b, vals...)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
	}
	return b.String()
}

func eq[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

// LastGameTeams, read from the 7 saved games: Desbiens (28) last played
// for MTL (3), Kirk (211) for TOR (6), and every player who played has an
// entry (107 skaters and 8 goalies).
func TestLastGameTeams(t *testing.T) {
	pool := dbtest.New(t)
	client, _ := savedSeasonFeed(t, "s8")
	ctx := context.Background()
	st := store.New(pool)
	empty, err := st.LastGameTeams(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "before any games", len(empty), 0)
	if _, err := Rosters(ctx, client, st, 8, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	if _, err := Games(ctx, savedGamesFeed{client}, st, 8, quietLogger()); err != nil {
		t.Fatal(err)
	}
	last, err := st.LastGameTeams(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "players", len(last), 115)
	eq(t, "Desbiens, Kirk", [2]int{last[28], last[211]}, [2]int{3, 6})
}
