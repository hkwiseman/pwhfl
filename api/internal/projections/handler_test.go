// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package projections

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/leaders"
	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

type fakeDB struct {
	latest    int
	latestErr error
	players   []store.RosterPlayer
	lines     map[int]store.SeasonLines
	linesErr  error
	read      []int // seasons whose lines were read
}

func (f *fakeDB) LatestSeason(context.Context) (int, error) { return f.latest, f.latestErr }
func (f *fakeDB) SeasonPlayers(context.Context, int) ([]store.RosterPlayer, error) {
	return f.players, nil
}
func (f *fakeDB) SeasonLines(_ context.Context, season int) (store.SeasonLines, error) {
	f.read = append(f.read, season)
	return f.lines[season], f.linesErr
}

func at(day int) time.Time { return time.Date(2025, 1, day, 19, 0, 0, 0, time.UTC) }

// skLines gives a player n games of the same line.
func skLines(id int, pos string, n, g, a, sog int) []store.SkaterLine {
	var out []store.SkaterLine
	for i := range n {
		out = append(out, store.SkaterLine{GameID: id*100 + i, StartAt: at(i + 1), PlayerID: id,
			TeamCode: "BOS", Position: pos, Goals: g, Assists: a, Shots: sog})
	}
	return out
}

func glLines(id, n, saves, ga int, decision string) []store.GoalieLine {
	var out []store.GoalieLine
	for i := range n {
		out = append(out, store.GoalieLine{GameID: id*100 + i, StartAt: at(i + 1), PlayerID: id,
			TeamCode: "BOS", Started: true, Saves: saves, GoalsAgainst: ga, Decision: decision})
	}
	return out
}

func league() *fakeDB {
	s8 := store.SeasonLines{
		Skaters: append(append(skLines(1, "C", 10, 1, 0, 3), skLines(4, "F", 10, 0, 1, 2)...),
			skLines(5, "LD", 10, 0, 0, 2)...),
		Goalies: glLines(3, 10, 25, 2, "W"),
	}
	s5 := store.SeasonLines{
		Skaters: append(skLines(1, "F", 10, 0, 1, 2), skLines(5, "D", 10, 0, 1, 1)...),
		Goalies: glLines(3, 10, 20, 3, "L"),
	}
	// Playoff games: must never be used.
	s9 := store.SeasonLines{Skaters: skLines(1, "C", 4, 5, 5, 10)}
	return &fakeDB{
		latest: 11,
		players: []store.RosterPlayer{
			{ID: 1, FirstName: "Ann", LastName: "Ahn", Position: "C", TeamCode: "BOS"},
			{ID: 2, FirstName: "Bea", LastName: "Rookie", Position: "LD", TeamCode: "MIN"},
			{ID: 3, FirstName: "Gil", LastName: "Goalie", Position: "G", TeamCode: "BOS"},
		},
		lines: map[int]store.SeasonLines{8: s8, 5: s5, 9: s9},
	}
}

func get(t *testing.T, db Reader) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h := Handler(db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/projections", nil))
	return rec
}

func TestHandlerMatchesEngine(t *testing.T) {
	db := league()
	rec := get(t, db)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Season != 11 || got.Games != 30 || len(got.BasedOn) != 2 || got.BasedOn[0] != 8 || got.BasedOn[1] != 5 {
		t.Fatalf("season %d, games %d, based on %v; want 11, 30, [8 5]", got.Season, got.Games, got.BasedOn)
	}
	// Season 1 has nothing saved, and 9 (playoffs) is never read.
	for _, s := range db.read {
		if s != 8 && s != 5 && s != 1 {
			t.Errorf("read season %d", s)
		}
	}

	// The same projection straight from the engine.
	s := scoring.Default()
	history := []Season{}
	for _, id := range []int{8, 5} {
		l := db.lines[id]
		history = append(history, Season{ID: id, Skaters: leaders.Skaters(s, l.Skaters), Goalies: leaders.Goalies(s, l.Goalies)})
	}
	want := map[int]Projection{}
	for _, p := range Project(s, DefaultParams(), history, []Target{
		{ID: 1, Position: "C"}, {ID: 2, Position: "LD"}, {ID: 3, Position: "G"},
	}) {
		want[p.ID] = p
	}
	if len(got.Players) != 3 {
		t.Fatalf("players: %+v", got.Players)
	}
	for i, p := range got.Players {
		w := want[p.ID]
		if p.PointsPerGame != w.PointsPerGame.Float64() || p.SeasonPoints != w.SeasonPoints.Float64() {
			t.Errorf("player %d: FP/G %v, season %v; engine %v, %v", p.ID, p.PointsPerGame, p.SeasonPoints,
				w.PointsPerGame, w.SeasonPoints)
		}
		if p.Estimate != w.Estimate || len(p.History) != len(w.History) {
			t.Errorf("player %d: estimate %v, history %d; engine %v, %d", p.ID, p.Estimate, len(p.History),
				w.Estimate, len(w.History))
		}
		if i > 0 && p.PointsPerGame > got.Players[i-1].PointsPerGame {
			t.Errorf("not sorted by FP/G: %v after %v", p.PointsPerGame, got.Players[i-1].PointsPerGame)
		}
	}

	byID := map[int]PlayerJSON{}
	for _, p := range got.Players {
		byID[p.ID] = p
	}
	ann := byID[1]
	if ann.Team != "BOS" || ann.Position != "C" || ann.Skater == nil || ann.Goalie != nil || ann.ShootingPct == nil {
		t.Errorf("Ann: %+v", ann)
	}
	// Ann's history: season 8, 10 GP, 8 + 3 = 11 FP/G; season 5, 10 GP, 6 + 2 = 8.
	if len(ann.History) != 2 || ann.History[0] != (SeasonJSON{8, 10, 11}) || ann.History[1] != (SeasonJSON{5, 10, 8}) {
		t.Errorf("Ann history: %+v", ann.History)
	}
	if ann.Skater.Shots != round3(want[1].Skater.Shots) || ann.Skater.Goals != round3(want[1].Skater.Goals) {
		t.Errorf("Ann rates: %+v; engine %+v", ann.Skater, want[1].Skater)
	}
	if !byID[2].Estimate || len(byID[2].History) != 0 || byID[2].Team != "MIN" {
		t.Errorf("rookie: %+v", byID[2])
	}
	if g := byID[3]; g.Goalie == nil || g.Skater != nil || g.ShootingPct != nil {
		t.Errorf("goalie: %+v", g)
	}

	// Field names the page reads.
	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	p0 := raw["players"].([]any)[0].(map[string]any)
	for _, k := range []string{"id", "firstName", "lastName", "position", "team", "estimate", "history", "fpPerGame", "fp"} {
		if _, ok := p0[k]; !ok {
			t.Errorf("missing %q in %v", k, p0)
		}
	}
	if rec.Header().Get("Cache-Control") != "public, max-age=60" {
		t.Errorf("cache = %q", rec.Header().Get("Cache-Control"))
	}
}

func TestHandlerErrors(t *testing.T) {
	noHistory := league()
	noHistory.lines = nil
	tests := []struct {
		name string
		db   *fakeDB
		want int
	}{
		{"no rosters", &fakeDB{latestErr: store.ErrNotFound}, http.StatusNotFound},
		{"no past seasons", noHistory, http.StatusNotFound},
		{"database down", &fakeDB{latestErr: errors.New("boom")}, http.StatusInternalServerError},
		{"lines fail", &fakeDB{latest: 11, linesErr: errors.New("boom")}, http.StatusInternalServerError},
	}
	for _, tc := range tests {
		rec := get(t, tc.db)
		if rec.Code != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, rec.Code, tc.want)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: errors must not be cached", tc.name)
		}
		if rec.Code == http.StatusInternalServerError && rec.Body.String() != "{\"error\":\"something went wrong\"}\n" {
			t.Errorf("%s: leaked details: %s", tc.name, rec.Body)
		}
	}
}
