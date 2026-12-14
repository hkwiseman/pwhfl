// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package players

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

type fakeDB struct {
	profile        store.PlayerProfile
	err            error
	gotID, gotSeas int
}

func (f *fakeDB) PlayerProfile(_ context.Context, id, season int) (store.PlayerProfile, error) {
	f.gotID, f.gotSeas = id, season
	return f.profile, f.err
}

func get(t *testing.T, db Reader, url string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle("GET /api/players/{id}", Handler(db, slog.New(slog.NewTextHandler(io.Discard, nil))))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, url, nil))
	return rec
}

func TestHandlerOK(t *testing.T) {
	db := &fakeDB{profile: store.PlayerProfile{
		Bio:     store.PlayerBio{ID: 21, FirstName: "Taylor", LastName: "Fox"},
		Seasons: []int{8},
		Season:  8,
		Skater: []store.SkaterLogLine{{
			SkaterLine: store.SkaterLine{GameID: 1, StartAt: day(1), PlayerID: 21, TeamCode: "MIN", Position: "F", Goals: 1},
			GameResult: store.GameResult{OpponentCode: "TOR", TeamGoals: 2, OpponentGoals: 1},
		}},
	}}
	rec := get(t, db, "/api/players/21")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if db.gotID != 21 || db.gotSeas != 0 {
		t.Errorf("asked for player %d season %d", db.gotID, db.gotSeas)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=60" {
		t.Errorf("Cache-Control = %q", got)
	}
	var r Response
	if err := json.NewDecoder(rec.Body).Decode(&r); err != nil {
		t.Fatal(err)
	}
	if r.Skater == nil || r.Skater.Totals.Points != 8 || r.Skater.Games[0].Points != 8 {
		t.Errorf("skater = %+v", r.Skater)
	}

	get(t, db, "/api/players/21?season=5")
	if db.gotSeas != 5 {
		t.Errorf("season passed = %d, want 5", db.gotSeas)
	}
}

func TestHandlerErrors(t *testing.T) {
	tests := []struct {
		name, url string
		err       error
		code      int
	}{
		{"letters", "/api/players/abc", nil, http.StatusBadRequest},
		{"zero", "/api/players/0", nil, http.StatusBadRequest},
		{"negative", "/api/players/-3", nil, http.StatusBadRequest},
		{"too long", "/api/players/1234567890", nil, http.StatusBadRequest},
		{"bad season", "/api/players/21?season=x", nil, http.StatusBadRequest},
		{"zero season", "/api/players/21?season=0", nil, http.StatusBadRequest},
		{"unknown player", "/api/players/21", store.ErrNotFound, http.StatusNotFound},
		{"db error", "/api/players/21", errors.New("pq: secret table detail"), http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := get(t, &fakeDB{err: tc.err}, tc.url)
			if rec.Code != tc.code {
				t.Fatalf("status %d, want %d: %s", rec.Code, tc.code, rec.Body)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control = %q", got)
			}
			if strings.Contains(rec.Body.String(), "secret") {
				t.Errorf("error leaked: %s", rec.Body)
			}
		})
	}
}
