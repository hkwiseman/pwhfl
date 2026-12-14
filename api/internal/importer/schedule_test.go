// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

func TestImportSavedSchedules(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	st := store.New(pool)

	// Expected counts come from the saved JSON, counted with a separate
	// Python script (not this code).
	for _, c := range []struct {
		season, dir                   string
		id, games, final, ot, so, tbd int
	}{
		{"2025-26", "s8", 8, 120, 120, 30, 10, 0},
		{"2026-27", "s11", 11, 180, 12, 2, 0, 7},
	} {
		client, warn := savedSeasonFeed(t, c.dir)
		if _, err := Rosters(ctx, client, st, c.id, Options{}, quietLogger()); err != nil {
			t.Fatal(err)
		}
		sum, err := Schedule(ctx, client, st, c.id, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.season, err)
		}
		if len(warn.msgs) > 0 {
			t.Errorf("%s: unexpected warnings:\n%s", c.season, strings.Join(warn.msgs, "\n"))
		}
		eq(t, c.season+" games", sum.Games, c.games)
		eq(t, c.season+" final", sum.Final, c.final)
		eq(t, c.season+" added", len(sum.Changes.Added), c.games)
		eq(t, c.season+" new finals", len(sum.Changes.NewFinals), c.final)

		var games, final, ot, so, tbd int
		if err := pool.QueryRow(ctx, `
			SELECT count(*), count(*) FILTER (WHERE final), count(*) FILTER (WHERE overtime),
			       count(*) FILTER (WHERE shootout), count(*) FILTER (WHERE time_tbd)
			FROM schedule_games WHERE season_id = $1`, c.id).Scan(&games, &final, &ot, &so, &tbd); err != nil {
			t.Fatal(err)
		}
		eq(t, c.season+" saved games", games, c.games)
		eq(t, c.season+" saved final", final, c.final)
		eq(t, c.season+" saved overtime", ot, c.ot)
		eq(t, c.season+" saved shootouts", so, c.so)
		eq(t, c.season+" saved TBD", tbd, c.tbd)

		// Re-importing the same feed changes nothing.
		again, err := Schedule(ctx, client, st, c.id, nil)
		if err != nil {
			t.Fatal(err)
		}
		if ch := again.Changes; len(ch.Added)+len(ch.Dropped)+len(ch.NewFinals)+len(ch.Moved) != 0 {
			t.Errorf("%s: second import reported changes: %+v", c.season, ch)
		}
	}

	byID := map[int]store.ScheduleGame{}
	for _, season := range []int{8, 11} {
		games, err := st.SeasonSchedule(ctx, season)
		if err != nil {
			t.Fatal(err)
		}
		for i, g := range games {
			if i > 0 && g.StartAt.Before(games[i-1].StartAt) {
				t.Errorf("season %d schedule out of order at game %d", season, g.ID)
			}
			byID[g.ID] = g
		}
	}

	// Game 227 (2025-26): Montréal won 2-1 at Toronto in a shootout.
	g := byID[227]
	eq(t, "227 teams", [2]int{g.VisitorTeamID, g.HomeTeamID}, [2]int{3, 6})
	eq(t, "227 score", [2]int{g.VisitorGoals, g.HomeGoals}, [2]int{2, 1})
	eq(t, "227 shootout", g.Shootout && g.Overtime && g.Final, true)
	eq(t, "227 status text", g.StatusText, "Final SO")

	// Game 379: 2 pm Eastern, which is 19:00 UTC. The feed's
	// date_time_played says 14:00Z, which would be five hours off.
	g = byID[379]
	eq(t, "379 start", g.StartAt.UTC(), time.Date(2026, 12, 12, 19, 0, 0, 0, time.UTC))
	eq(t, "379 final", g.Final, true)

	// Game 380 hadn't started when the schedule was saved.
	g = byID[380]
	eq(t, "380 started", g.Started, false)
	eq(t, "380 score", [2]int{g.VisitorGoals, g.HomeGoals}, [2]int{0, 0})
	eq(t, "380 status text", g.StatusText, "7:00 pm EST")

	// Game 404: Boston's home game against Ottawa, moved to Washington.
	g = byID[404]
	eq(t, "404 home", g.HomeTeamID, 1)
	eq(t, "404 type", g.GameType, "Takeover Tour")
	eq(t, "404 venue", g.Venue, "Capital One Arena | Washington")

	// Game 509: date known, time not.
	g = byID[509]
	eq(t, "509 TBD", g.TimeTBD, true)
	eq(t, "509 status text", g.StatusText, "TBD")
}

// editedFeed serves a fixed schedule, for tests that change one.
type editedFeed []feed.ScheduledGame

func (f editedFeed) Schedule(context.Context, int) ([]feed.ScheduledGame, error) { return f, nil }

func TestScheduleImportGuardsDrops(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	st := store.New(pool)
	client, _ := savedSeasonFeed(t, "s11")
	if _, err := Rosters(ctx, client, st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	full, err := client.Schedule(ctx, 11)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Schedule(ctx, editedFeed(full), st, 11, nil); err != nil {
		t.Fatal(err)
	}

	// The feed comes back missing two games and with game 380 final and
	// game 382 moved a day later.
	var edited []feed.ScheduledGame
	for _, g := range full {
		switch g.ID {
		case 400, 401:
			continue
		case 380:
			g.Started, g.Final, g.Status, g.StatusText = true, true, feed.StatusFinal, "Final"
			g.VisitorGoals, g.HomeGoals = 3, 2
		case 382:
			g.Start = g.Start.Add(24 * time.Hour)
		}
		edited = append(edited, g)
	}

	sum, err := Schedule(ctx, editedFeed(edited), st, 11, nil)
	if !errors.Is(err, store.ErrScheduleDrops) {
		t.Fatalf("error = %v, want ErrScheduleDrops", err)
	}
	eq(t, "dropped", len(sum.Changes.Dropped), 2)
	if n := count(t, pool, "schedule_games"); n != 180 {
		t.Errorf("refused import still changed the table: %d rows, want 180", n)
	}

	// Approving only one of the two missing games still saves nothing.
	if _, err := Schedule(ctx, editedFeed(edited), st, 11, []int{400}); !errors.Is(err, store.ErrScheduleDrops) {
		t.Fatalf("one of two drops approved: error = %v, want ErrScheduleDrops", err)
	}
	if n := count(t, pool, "schedule_games"); n != 180 {
		t.Errorf("partly approved import still changed the table: %d rows, want 180", n)
	}

	sum, err = Schedule(ctx, editedFeed(edited), st, 11, []int{401, 400})
	if err != nil {
		t.Fatal(err)
	}
	ch := sum.Changes
	eq(t, "dropped games", [2]int{ch.Dropped[0], ch.Dropped[1]}, [2]int{400, 401})
	eq(t, "new finals", len(ch.NewFinals) == 1 && ch.NewFinals[0] == 380, true)
	eq(t, "moved", len(ch.Moved) == 1 && ch.Moved[0] == 382, true)
	eq(t, "added", len(ch.Added), 0)
	eq(t, "rows", count(t, pool, "schedule_games"), 178)
}

func TestScheduleImportNeedsRosters(t *testing.T) {
	pool := dbtest.New(t)
	client, _ := savedSeasonFeed(t, "s11")
	_, err := Schedule(context.Background(), client, store.New(pool), 11, nil)
	if !errors.Is(err, store.ErrSeasonNotImported) {
		t.Fatalf("error = %v, want ErrSeasonNotImported", err)
	}
}

func TestScheduleImportRefusesAnotherSeasonsGame(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	st := store.New(pool)
	old, _ := savedSeasonFeed(t, "s8")
	cur, _ := savedSeasonFeed(t, "s11")
	for _, c := range []struct {
		id     int
		client *feed.Client
	}{{8, old}, {11, cur}} {
		if _, err := Rosters(ctx, c.client, st, c.id, Options{}, quietLogger()); err != nil {
			t.Fatal(err)
		}
		if _, err := Schedule(ctx, c.client, st, c.id, nil); err != nil {
			t.Fatal(err)
		}
	}
	// A 2026-27 response that reuses 2025-26 game 227's ID.
	full, err := cur.Schedule(ctx, 11)
	if err != nil {
		t.Fatal(err)
	}
	extra := full[0]
	extra.ID = 227
	_, err = Schedule(ctx, editedFeed(append(full, extra)), st, 11, nil)
	if !errors.Is(err, store.ErrOtherSeasonGame) {
		t.Fatalf("error = %v, want ErrOtherSeasonGame", err)
	}
	var season int
	if err := pool.QueryRow(ctx, `SELECT season_id FROM schedule_games WHERE id = 227`).Scan(&season); err != nil || season != 8 {
		t.Errorf("game 227 season = %d (%v), want 8", season, err)
	}
}

// Imports of different seasons take different locks, so another season can
// save a shared ID after this import's up-front check. The write itself must
// still refuse to move that game.
func TestScheduleImportRefusesGameSavedByAnotherSeasonMidImport(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	st := store.New(pool)
	old, _ := savedSeasonFeed(t, "s8")
	cur, _ := savedSeasonFeed(t, "s11")
	for _, c := range []struct {
		id     int
		client *feed.Client
	}{{8, old}, {11, cur}} {
		if _, err := Rosters(ctx, c.client, st, c.id, Options{}, quietLogger()); err != nil {
			t.Fatal(err)
		}
	}
	full, err := cur.Schedule(ctx, 11)
	if err != nil {
		t.Fatal(err)
	}
	extra := full[0]
	extra.ID = 900

	// Season 8 saves game 900 in a transaction that is still open, so the
	// season-11 import's check can't see it yet.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	if _, err := tx.Exec(ctx, `
		INSERT INTO schedule_games (id, season_id, start_at, time_tbd, home_team_id, visitor_team_id,
			home_goals, visitor_goals, status, status_text, started, final, overtime, shootout, game_type, venue)
		VALUES (900, 8, '2025-11-21 19:00Z', false, 1, 2, 0, 0, 1, '7:00 pm EST', false, false, false, false, '', '')`); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := Schedule(ctx, editedFeed(append(full, extra)), st, 11, nil)
		done <- err
	}()
	// Wait until the import is blocked on game 900's uncommitted row.
	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting bool
		if err := pool.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			WHERE wait_event_type = 'Lock' AND query LIKE '%INSERT INTO schedule_games%' AND pid <> pg_backend_pid())`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("import finished before season 8 committed: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("import never reached game 900")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	if err := <-done; !errors.Is(err, store.ErrOtherSeasonGame) {
		t.Fatalf("error = %v, want ErrOtherSeasonGame", err)
	}
	var season int
	if err := pool.QueryRow(ctx, `SELECT season_id FROM schedule_games WHERE id = 900`).Scan(&season); err != nil || season != 8 {
		t.Errorf("game 900 season = %d (%v), want 8", season, err)
	}
	var saved int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schedule_games WHERE season_id = 11`).Scan(&saved); err != nil || saved != 0 {
		t.Errorf("season 11 saved %d games (%v), want 0 after rollback", saved, err)
	}
}

func TestBuildScheduleGameRejectsBadEntries(t *testing.T) {
	good := feed.ScheduledGame{
		ID: 1, SeasonID: 11, Start: time.Date(2026, 12, 12, 19, 0, 0, 0, time.UTC),
		HomeTeamID: 1, VisitorTeamID: 2, HomeGoals: 3, VisitorGoals: 2,
		Status: feed.StatusFinal, Started: true, Final: true,
	}
	if _, err := BuildScheduleGame(11, good); err != nil {
		t.Fatalf("good game rejected: %v", err)
	}
	so := good
	so.Overtime, so.Shootout = true, true
	if _, err := BuildScheduleGame(11, so); err != nil {
		t.Fatalf("3-2 shootout rejected: %v", err)
	}
	for _, c := range []struct {
		name   string
		change func(*feed.ScheduledGame)
	}{
		{"wrong season", func(g *feed.ScheduledGame) { g.SeasonID = 8 }},
		{"no ID", func(g *feed.ScheduledGame) { g.ID = 0 }},
		{"missing team", func(g *feed.ScheduledGame) { g.VisitorTeamID = 0 }},
		{"plays itself", func(g *feed.ScheduledGame) { g.VisitorTeamID = 1 }},
		{"no start", func(g *feed.ScheduledGame) { g.Start = time.Time{} }},
		{"tied final", func(g *feed.ScheduledGame) { g.VisitorGoals = 3 }},
		{"final never started", func(g *feed.ScheduledGame) { g.Started = false }},
		{"final flag without final status", func(g *feed.ScheduledGame) { g.Status = feed.StatusInProgress }},
		{"final status without final flag", func(g *feed.ScheduledGame) { g.Final = false }},
		{"shootout without overtime", func(g *feed.ScheduledGame) { g.Shootout = true }},
		{"shootout won by two", func(g *feed.ScheduledGame) { g.Overtime, g.Shootout, g.HomeGoals = true, true, 4 }},
		{"score before the start", func(g *feed.ScheduledGame) {
			g.Started, g.Final, g.Status = false, false, feed.StatusScheduled
		}},
	} {
		g := good
		c.change(&g)
		if _, err := BuildScheduleGame(11, g); err == nil {
			t.Errorf("%s: accepted", c.name)
		}
	}
}

func TestScheduleImportsOfOneSeasonRunOneAtATime(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	st := store.New(pool)
	client, _ := savedSeasonFeed(t, "s11")
	if _, err := Rosters(ctx, client, st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}

	// Hold the season's schedule lock the way an import would.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Runs before the pool closes, even if the test fails early.
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1, $2)`, 0x53434844, 11); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := Schedule(ctx, client, st, 11, nil)
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("import finished while another held the lock (err %v)", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("import still waiting after the lock was released")
	}
	eq(t, "rows", count(t, pool, "schedule_games"), 180)
}
