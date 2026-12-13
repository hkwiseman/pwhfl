// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package leaders

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

type fakeDB struct {
	latest    int
	latestErr error
	linesErr  error
	asked     int
	skaters   []store.SkaterLine
	goalies   []store.GoalieLine
}

func (f *fakeDB) LatestGameSeason(context.Context) (int, error) { return f.latest, f.latestErr }
func (f *fakeDB) SkaterLines(_ context.Context, season int) ([]store.SkaterLine, error) {
	f.asked = season
	return f.skaters, f.linesErr
}
func (f *fakeDB) GoalieLines(context.Context, int) ([]store.GoalieLine, error) {
	return f.goalies, nil
}

func get(t *testing.T, db Reader, url string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h := Handler(db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, url, nil))
	return rec
}

func TestHandler(t *testing.T) {
	db := &fakeDB{
		latest: 8,
		skaters: []store.SkaterLine{
			// D: 1 goal 8 + 3 shots * 1.5 = 12.5
			{GameID: 1, StartAt: day(1), PlayerID: 4, FirstName: "Erin", LastName: "Ambrose", TeamCode: "MTL", Position: "D", Goals: 1, Shots: 3},
		},
		goalies: []store.GoalieLine{
			// W 6 + 20 * 0.3 = 12
			{GameID: 1, StartAt: day(1), PlayerID: 28, FirstName: "Ann-Renée", LastName: "Desbiens", TeamCode: "MTL", Started: true, Decision: "W", Saves: 20},
		},
	}
	rec := get(t, db, "/api/leaders")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if db.asked != 8 {
		t.Errorf("read season %d, want the latest (8)", db.asked)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["season"] != 8.0 {
		t.Errorf("season = %v", body["season"])
	}
	sk := body["skaters"].([]any)[0].(map[string]any)
	if sk["fp"] != 12.5 || sk["fpPerGame"] != 12.5 || sk["position"] != "D" || sk["sog"] != 3.0 {
		t.Errorf("skater = %v", sk)
	}
	gl := body["goalies"].([]any)[0].(map[string]any)
	if gl["fp"] != 12.0 || gl["w"] != 1.0 || gl["sv"] != 20.0 || gl["lastName"] != "Desbiens" {
		t.Errorf("goalie = %v", gl)
	}
	if rec.Header().Get("Cache-Control") != "public, max-age=60" {
		t.Errorf("cache = %q", rec.Header().Get("Cache-Control"))
	}

	if get(t, db, "/api/leaders?season=5"); db.asked != 5 {
		t.Errorf("?season=5 read season %d", db.asked)
	}
}

func TestHandlerErrors(t *testing.T) {
	tests := []struct {
		name string
		db   *fakeDB
		url  string
		want int
	}{
		{"bad season", &fakeDB{}, "/api/leaders?season=abc", http.StatusBadRequest},
		{"zero season", &fakeDB{}, "/api/leaders?season=0", http.StatusBadRequest},
		{"no games at all", &fakeDB{latestErr: store.ErrNotFound}, "/api/leaders", http.StatusNotFound},
		{"season without games", &fakeDB{}, "/api/leaders?season=3", http.StatusNotFound},
		{"database down", &fakeDB{latestErr: errors.New("boom")}, "/api/leaders", http.StatusInternalServerError},
		{"query fails", &fakeDB{linesErr: errors.New("boom")}, "/api/leaders?season=8", http.StatusInternalServerError},
	}
	for _, tc := range tests {
		rec := get(t, tc.db, tc.url)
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
