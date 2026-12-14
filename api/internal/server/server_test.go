// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package server

import (
	"context"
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

type noNews struct{}

func (noNews) News(context.Context, store.NewsQuery) ([]store.NewsStory, error) { return nil, nil }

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
	router := NewRouter(Deps{DB: okDB{}, Rosters: emptyRosters{}, Leaders: noGames{}, News: noNews{}, Players: noPlayers{}, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})

	tests := []struct {
		method, path string
		wantCode     int
	}{
		{http.MethodGet, "/api/health", http.StatusOK},
		{http.MethodPost, "/api/health", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/nope", http.StatusNotFound},
		{http.MethodGet, "/api/teams", http.StatusOK},
		{http.MethodPost, "/api/teams", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/teams/MTL/roster", http.StatusNotFound},
		{http.MethodGet, "/api/news", http.StatusOK},
		{http.MethodPost, "/api/news", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/leaders", http.StatusNotFound},
		{http.MethodPost, "/api/leaders", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/players/21", http.StatusNotFound},
		{http.MethodGet, "/api/players/abc", http.StatusBadRequest},
		{http.MethodPost, "/api/players/21", http.StatusMethodNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, nil))
			if rec.Code != tc.wantCode {
				t.Errorf("status code = %d, want %d", rec.Code, tc.wantCode)
			}
		})
	}
}
