// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package schedule

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

var eastern = time.FixedZone("EST", -5*3600)

// seed saves a small season 11 straight through the store: Montréal and
// Boston in the East, Minnesota in the West. The feed-to-database path is
// tested in the importer package.
func seed(t *testing.T) *store.Store {
	t.Helper()
	ctx := context.Background()
	st := store.New(dbtest.New(t))
	_, err := st.ReplaceSeasonRosters(ctx, store.SeasonRosters{
		SeasonID: 11,
		Teams: []store.Team{
			{ID: 3, Code: "MTL", Name: "Montréal Victoire", Conference: "Eastern Conference"},
			{ID: 1, Code: "BOS", Name: "Boston Fleet", Conference: "Eastern Conference"},
			{ID: 2, Code: "MIN", Name: "Minnesota Frost", Conference: "Western Conference"},
		},
		Players: []store.Player{
			{ID: 31, FirstName: "A", LastName: "A", TeamID: 3, Jersey: "29", Position: "C", Active: true},
			{ID: 10, FirstName: "B", LastName: "B", TeamID: 1, Jersey: "5", Position: "LD", Active: true},
			{ID: 20, FirstName: "C", LastName: "C", TeamID: 2, Jersey: "7", Position: "RW", Active: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	g := func(id, home, visitor int, start time.Time) store.ScheduleGame {
		return store.ScheduleGame{ID: id, SeasonID: 11, StartAt: start, HomeTeamID: home, VisitorTeamID: visitor,
			Status: 1, StatusText: start.Format("3:04 pm") + " EST", Venue: "Arena"}
	}
	final := func(sg store.ScheduleGame, hg, vg int, text string, ot, so bool) store.ScheduleGame {
		sg.HomeGoals, sg.VisitorGoals, sg.Started, sg.Final, sg.Status, sg.StatusText = hg, vg, true, true, 4, text
		sg.Overtime, sg.Shootout = ot || so, so
		return sg
	}
	day := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, eastern) }
	live := g(104, 2, 1, day(12, 19))
	live.Started, live.HomeGoals, live.VisitorGoals, live.Status, live.StatusText = true, 1, 0, 2, "2nd"
	tbd := g(105, 3, 2, day(20, 0))
	tbd.TimeTBD, tbd.StatusText = true, "TBD"
	takeover := g(106, 1, 3, day(27, 12))
	takeover.GameType, takeover.Venue = "Takeover Tour", "Capital One Arena | Washington"
	_, err = st.ReplaceSeasonSchedule(ctx, 11, []store.ScheduleGame{
		final(g(101, 3, 1, day(5, 14)), 3, 2, "Final", false, false),  // MTL beats BOS in regulation
		final(g(102, 1, 2, day(6, 19)), 2, 1, "Final SO", true, true), // BOS beats MIN in a shootout
		final(g(103, 2, 3, day(8, 19)), 4, 3, "Final OT", true, false),
		live, tbd, takeover,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func get(t *testing.T, h http.Handler, url string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, url, nil))
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var body T
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestSchedule(t *testing.T) {
	st := seed(t)
	body := decode[ScheduleResponse](t, get(t, ScheduleHandler(st, quiet()), "/api/schedule"))
	if body.Season != 11 || len(body.Games) != 6 {
		t.Fatalf("season %d with %d games, want 11 with 6", body.Season, len(body.Games))
	}
	byID := map[int]Game{}
	for i, g := range body.Games {
		byID[g.ID] = g
		if i > 0 && g.Start.Before(body.Games[i-1].Start) {
			t.Errorf("games out of order at %d", g.ID)
		}
	}
	g := byID[101]
	if g.State != StateFinal || g.HomeGoals == nil || *g.HomeGoals != 3 || *g.VisitorGoals != 2 ||
		g.Home.Code != "MTL" || g.Visitor.Code != "BOS" {
		t.Errorf("game 101 = %+v", g)
	}
	// 2 pm Eastern is 19:00 UTC.
	if want := time.Date(2026, 12, 5, 19, 0, 0, 0, time.UTC); !g.Start.Equal(want) || g.Start.Location() != time.UTC {
		t.Errorf("game 101 start = %v, want %v", g.Start, want)
	}
	if g := byID[102]; !g.Shootout || !g.Overtime || g.StatusText != "Final SO" {
		t.Errorf("game 102 = %+v", g)
	}
	if g := byID[104]; g.State != StateLive || g.HomeGoals == nil || *g.HomeGoals != 1 {
		t.Errorf("game 104 = %+v", g)
	}
	if g := byID[105]; g.State != StateScheduled || g.HomeGoals != nil || g.VisitorGoals != nil || !g.TimeTBD {
		t.Errorf("game 105 = %+v", g)
	}
	if g := byID[106]; !g.Takeover || g.Venue != "Capital One Arena | Washington" {
		t.Errorf("game 106 = %+v", g)
	}

	// Unstarted goals are JSON null, not 0.
	rec := get(t, ScheduleHandler(st, quiet()), "/api/schedule?season=11")
	var raw struct {
		Games []map[string]any `json:"games"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	for _, g := range raw.Games {
		if g["id"] != float64(105) {
			continue
		}
		for _, key := range []string{"homeGoals", "visitorGoals"} {
			if v, present := g[key]; !present || v != nil {
				t.Errorf("game 105 %s should be present and null: %v", key, g)
			}
		}
	}
}

func TestScheduleForOneTeam(t *testing.T) {
	st := seed(t)
	body := decode[ScheduleResponse](t, get(t, ScheduleHandler(st, quiet()), "/api/schedule?team=min"))
	var ids []int
	for _, g := range body.Games {
		ids = append(ids, g.ID)
	}
	if len(ids) != 4 || ids[0] != 102 || ids[1] != 103 || ids[2] != 104 || ids[3] != 105 {
		t.Errorf("Minnesota's games = %v, want [102 103 104 105]", ids)
	}
}

func TestScheduleErrors(t *testing.T) {
	st := seed(t)
	h := ScheduleHandler(st, quiet())
	for url, want := range map[string]int{
		"/api/schedule?team=M1":        http.StatusBadRequest,
		"/api/schedule?team=TORONTO":   http.StatusBadRequest,
		"/api/schedule?team=TOR":       http.StatusNotFound,
		"/api/schedule?season=x":       http.StatusBadRequest,
		"/api/schedule?season=0":       http.StatusBadRequest,
		"/api/schedule?season=8":       http.StatusNotFound,
		"/api/standings?season=8":      http.StatusNotFound,
		"/api/standings?season=-1":     http.StatusBadRequest,
		"/api/standings?season=99999":  http.StatusBadRequest,
		"/api/schedule?season=11&x=1":  http.StatusOK,
		"/api/schedule?team=%zz":       http.StatusBadRequest,
		"/api/standings?season=%zz":    http.StatusBadRequest,
		"/api/standings?season=11&x=1": http.StatusOK,
	} {
		handler := h
		if url[5:14] == "standings" {
			handler = StandingsHandler(st, quiet())
		}
		if rec := get(t, handler, url); rec.Code != want {
			t.Errorf("%s: status %d, want %d (%s)", url, rec.Code, want, rec.Body)
		}
	}

	empty := store.New(dbtest.New(t))
	if rec := get(t, StandingsHandler(empty, quiet()), "/api/standings"); rec.Code != http.StatusNotFound {
		t.Errorf("nothing imported: status %d, want 404", rec.Code)
	}
}

func TestStandings(t *testing.T) {
	st := seed(t)
	body := decode[StandingsResponse](t, get(t, StandingsHandler(st, quiet()), "/api/standings"))
	// MTL: RW over BOS (3) + OTL at MIN (1) = 4.
	// BOS: L at MTL (0) + SOW over MIN (2) = 2.
	// MIN: SOL at BOS (1) + OTW over MTL (2) = 3.
	// The live game (MIN leading BOS) doesn't count yet.
	want := []struct {
		code                             string
		gp, rw, otw, sow, otl, sol, l, p int
		gf, ga                           int
	}{
		{"MTL", 2, 1, 0, 0, 1, 0, 0, 4, 6, 6},
		{"MIN", 2, 0, 1, 0, 0, 1, 0, 3, 5, 5},
		{"BOS", 2, 0, 0, 1, 0, 0, 1, 2, 4, 4},
	}
	rows := body.League.Rows
	if body.Season != 11 || body.League.Name != "League" || len(rows) != len(want) {
		t.Fatalf("standings = %+v", body)
	}
	for i, w := range want {
		r := rows[i]
		got := [11]int{r.Rank, r.GamesPlayed, r.RegulationWins, r.OvertimeWins, r.ShootoutWins,
			r.OvertimeLosses, r.ShootoutLosses, r.Losses, r.Points, r.GoalsFor, r.GoalsAgainst}
		exp := [11]int{i + 1, w.gp, w.rw, w.otw, w.sow, w.otl, w.sol, w.l, w.p, w.gf, w.ga}
		if r.Team.Code != w.code || got != exp {
			t.Errorf("row %d: %s %v, want %s %v", i, r.Team.Code, got, w.code, exp)
		}
	}
	if len(body.Conferences) != 2 {
		t.Fatalf("conferences = %+v", body.Conferences)
	}
	east, west := body.Conferences[0], body.Conferences[1]
	if east.Name != "Eastern Conference" || len(east.Rows) != 2 || east.Rows[0].Team.Code != "MTL" ||
		east.Rows[1].Team.Code != "BOS" || east.Rows[1].Rank != 2 {
		t.Errorf("east = %+v", east)
	}
	if west.Name != "Western Conference" || len(west.Rows) != 1 || west.Rows[0].Team.Code != "MIN" || west.Rows[0].Rank != 1 {
		t.Errorf("west = %+v", west)
	}
}

// Rosters are imported before the schedule, so for a while the newest
// season has teams but no games. The default stays on the newest season
// that has a schedule.
func TestDefaultSeasonHasASchedule(t *testing.T) {
	st := seed(t)
	if _, err := st.ReplaceSeasonRosters(context.Background(), store.SeasonRosters{
		SeasonID: 12,
		Teams:    []store.Team{{ID: 3, Code: "MTL", Name: "Montréal Victoire", Conference: "Eastern Conference"}},
		Players:  []store.Player{{ID: 31, FirstName: "A", LastName: "A", TeamID: 3, Jersey: "29", Position: "C", Active: true}},
	}); err != nil {
		t.Fatal(err)
	}
	if body := decode[ScheduleResponse](t, get(t, ScheduleHandler(st, quiet()), "/api/schedule")); body.Season != 11 {
		t.Errorf("schedule season = %d, want 11", body.Season)
	}
	if body := decode[StandingsResponse](t, get(t, StandingsHandler(st, quiet()), "/api/standings")); body.Season != 11 {
		t.Errorf("standings season = %d, want 11", body.Season)
	}
	if rec := get(t, ScheduleHandler(st, quiet()), "/api/schedule?season=12"); rec.Code != http.StatusNotFound {
		t.Errorf("season 12 asked for directly: status %d, want 404", rec.Code)
	}
}

// A roster correction can drop a team from a season while its saved games
// stay. Those games keep their teams' names, and their results still
// count in the league table.
func TestTeamDroppedFromSeasonKeepsItsGames(t *testing.T) {
	st := seed(t)
	if _, err := st.ReplaceSeasonRosters(context.Background(), store.SeasonRosters{
		SeasonID:        11,
		AllowBigChanges: true,
		Teams: []store.Team{
			{ID: 3, Code: "MTL", Name: "Montréal Victoire", Conference: "Eastern Conference"},
			{ID: 1, Code: "BOS", Name: "Boston Fleet", Conference: "Eastern Conference"},
		},
		Players: []store.Player{
			{ID: 31, FirstName: "A", LastName: "A", TeamID: 3, Jersey: "29", Position: "C", Active: true},
			{ID: 10, FirstName: "B", LastName: "B", TeamID: 1, Jersey: "5", Position: "LD", Active: true},
		},
	}); err != nil {
		t.Fatal(err)
	}
	sched := decode[ScheduleResponse](t, get(t, ScheduleHandler(st, quiet()), "/api/schedule?team=MIN"))
	if len(sched.Games) != 4 {
		t.Fatalf("Minnesota's games = %d, want 4", len(sched.Games))
	}
	for _, g := range sched.Games {
		if g.Home.Code == "" || g.Visitor.Code == "" || g.Home.Name == "" || g.Visitor.Name == "" {
			t.Errorf("game %d lost a team: %+v vs %+v", g.ID, g.Home, g.Visitor)
		}
	}
	body := decode[StandingsResponse](t, get(t, StandingsHandler(st, quiet()), "/api/standings"))
	points := map[string]int{}
	gp := map[string]int{}
	for _, r := range body.League.Rows {
		points[r.Team.Code], gp[r.Team.Code] = r.Points, r.GamesPlayed
	}
	if len(body.League.Rows) != 3 || points["MTL"] != 4 || points["MIN"] != 3 || points["BOS"] != 2 ||
		gp["MTL"] != 2 || gp["MIN"] != 2 || gp["BOS"] != 2 {
		t.Errorf("league = %+v", body.League.Rows)
	}
}
