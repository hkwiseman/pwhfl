// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

type okDB struct{}

func (okDB) Ping(context.Context) error { return nil }

// emptyRosters has one team and no rosters.
type emptyRosters struct{}

func (emptyRosters) LatestSeason(context.Context) (int, error) { return 11, nil }
func (emptyRosters) Teams(context.Context, int) ([]store.Team, error) {
	return []store.Team{{ID: 3, Code: "MTL", Name: "Montréal Victoire"}}, nil
}
func (emptyRosters) Roster(context.Context, int, string) (store.TeamRoster, error) {
	return store.TeamRoster{}, store.ErrNotFound
}

// oneGame has a season with one final game, so the schedule and standings
// routes answer 200 and can be told apart by their bodies.
type oneGame struct{}

func (oneGame) LatestScheduleSeason(context.Context) (int, error) { return 11, nil }
func (oneGame) SeasonScheduleView(context.Context, int) (store.ScheduleView, error) {
	return store.ScheduleView{
		Teams: []store.Team{{ID: 1, Code: "BOS", Name: "Boston Fleet"}, {ID: 3, Code: "MTL", Name: "Montréal Victoire"}},
		Games: []store.ScheduleGame{{ID: 1, SeasonID: 11, HomeTeamID: 3, VisitorTeamID: 1,
			HomeGoals: 2, VisitorGoals: 1, Started: true, Final: true, Status: 4, StatusText: "Final"}},
	}, nil
}

// noGames has no saved games.
type noGames struct{}

func (noGames) LatestGameSeason(context.Context) (int, error) { return 0, store.ErrNotFound }
func (noGames) SeasonLines(context.Context, int) (store.SeasonLines, error) {
	return store.SeasonLines{}, nil
}

// noPlayers has no players.
type noPlayers struct{}

func (noPlayers) PlayerProfile(context.Context, int, int) (store.PlayerProfile, error) {
	return store.PlayerProfile{}, store.ErrNotFound
}

func TestRoutes(t *testing.T) {
	router := NewRouter(Deps{DB: okDB{}, Rosters: emptyRosters{}, Leaders: noGames{}, Players: noPlayers{}, Schedule: oneGame{}, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})

	tests := []struct {
		method, path string
		wantCode     int
		wantKey      string // a top-level JSON key only this route's body has
	}{
		{http.MethodGet, "/api/health", http.StatusOK, ""},
		{http.MethodPost, "/api/health", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/api/nope", http.StatusNotFound, ""},
		{http.MethodGet, "/api/teams", http.StatusOK, ""},
		{http.MethodPost, "/api/teams", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/api/teams/MTL/roster", http.StatusNotFound, ""},
		{http.MethodGet, "/api/leaders", http.StatusNotFound, ""},
		{http.MethodPost, "/api/leaders", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/api/schedule", http.StatusOK, "games"},
		{http.MethodPost, "/api/schedule", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/api/standings", http.StatusOK, "league"},
		{http.MethodPost, "/api/standings", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/api/players/21", http.StatusNotFound, ""},
		{http.MethodGet, "/api/players/abc", http.StatusBadRequest, ""},
		{http.MethodPost, "/api/players/21", http.StatusMethodNotAllowed, ""},
	}
	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, nil))
			if rec.Code != tc.wantCode {
				t.Errorf("status code = %d, want %d", rec.Code, tc.wantCode)
			}
			if tc.wantKey != "" {
				var body map[string]json.RawMessage
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if _, ok := body[tc.wantKey]; !ok {
					t.Errorf("body has no %q: %s", tc.wantKey, rec.Body)
				}
			}
		})
	}
}
