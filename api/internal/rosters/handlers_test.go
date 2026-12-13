// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package rosters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func ptr[T any](v T) *T { return &v }

// seed saves a small season 11 (and one season 8 team) straight through
// the store. The feed-to-database path is tested in the importer package.
func seed(t *testing.T) *store.Store {
	t.Helper()
	st := store.New(dbtest.New(t))
	born := time.Date(1991, 3, 28, 0, 0, 0, 0, time.UTC)
	mtl := store.Team{ID: 3, Code: "MTL", Name: "Montréal Victoire", City: "Montréal", Nickname: "Victoire", Conference: "Eastern Conference"}
	bos := store.Team{ID: 1, Code: "BOS", Name: "Boston Fleet", City: "Boston", Nickname: "Fleet", Conference: "Eastern Conference"}
	_, err := st.ReplaceSeasonRosters(context.Background(), store.SeasonRosters{
		SeasonID: 11,
		Teams:    []store.Team{mtl, bos},
		Players: []store.Player{
			{ID: 31, FirstName: "Marie-Philip", LastName: "Poulin", Shoots: ptr("L"), Birthdate: &born, HeightIn: ptr(67), TeamID: 3, Jersey: "29", Position: "C", Active: true},
			{ID: 28, FirstName: "Ann-Renée", LastName: "Desbiens", Shoots: ptr("L"), Catches: ptr("L"), TeamID: 3, Jersey: "35", Position: "G", Active: true},
			{ID: 90, FirstName: "Double", LastName: "Zero", TeamID: 3, Jersey: "00", Position: "G", Rookie: true, Active: true},
			{ID: 91, FirstName: "Single", LastName: "Zero", TeamID: 3, Jersey: "0", Position: "LD", Active: true},
			{ID: 92, FirstName: "Big", LastName: "Number", TeamID: 3, Jersey: "7", Position: "RW", Active: true},
			{ID: 10, FirstName: "Boston", LastName: "Player", TeamID: 1, Jersey: "5", Position: "LD", Active: true},
		},
		Staff: []store.Staff{
			{ID: 500, FirstName: "Kori", LastName: "Cheverie", TeamID: 3, Role: "Head Coach"},
			{ID: 501, FirstName: "Danièle", LastName: "Sauvageau", TeamID: 3, Role: "General Manager"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.ReplaceSeasonRosters(context.Background(), store.SeasonRosters{
		SeasonID: 8, Teams: []store.Team{mtl},
		Players: []store.Player{{ID: 31, FirstName: "Marie-Philip", LastName: "Poulin", TeamID: 3, Jersey: "29", Position: "F", Active: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func get(t *testing.T, h http.Handler, pattern, url string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(pattern, h)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, url, nil))
	return rec
}

func TestTeams(t *testing.T) {
	st := seed(t)
	rec := get(t, TeamsHandler(st, quiet()), "GET /api/teams", "/api/teams")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var body TeamsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Season != 11 {
		t.Errorf("season = %d, want the newest imported, 11", body.Season)
	}
	if len(body.Teams) != 2 || body.Teams[0].Code != "BOS" || body.Teams[1].Name != "Montréal Victoire" {
		t.Errorf("teams = %+v, want BOS then MTL (sorted by name)", body.Teams)
	}

	rec = get(t, TeamsHandler(st, quiet()), "GET /api/teams", "/api/teams?season=8")
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Season != 8 || len(body.Teams) != 1 {
		t.Errorf("season 8 = %+v, want just MTL", body)
	}
}

func TestRoster(t *testing.T) {
	st := seed(t)
	// Lower-case codes work too.
	rec := get(t, RosterHandler(st, quiet()), "GET /api/teams/{code}/roster", "/api/teams/mtl/roster")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var body RosterResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Season != 11 || body.Team.Code != "MTL" {
		t.Errorf("season %d team %s, want 11 MTL", body.Season, body.Team.Code)
	}
	var jerseys []string
	for _, p := range body.Players {
		jerseys = append(jerseys, p.Jersey)
	}
	if got := strings.Join(jerseys, " "); got != "0 00 7 29 35" {
		t.Errorf("jersey order = %s, want 0 00 7 29 35", got)
	}

	// Poulin's full row, exactly as the page will receive it.
	raw := map[string]json.RawMessage{}
	var all struct {
		Players []json.RawMessage `json:"players"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &all); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(all.Players[3], &raw); err != nil {
		t.Fatal(err)
	}
	want := `{"id":31,"firstName":"Marie-Philip","lastName":"Poulin","jersey":"29","position":"C","shoots":"L","catches":null,"birthdate":"1991-03-28","heightIn":67,"rookie":false}`
	if got := string(all.Players[3]); got != want {
		t.Errorf("Poulin =\n%s\nwant\n%s", got, want)
	}
	if len(body.Staff) != 2 || body.Staff[0].Role != "General Manager" || body.Staff[1].LastName != "Cheverie" {
		t.Errorf("staff = %+v, want GM then head coach", body.Staff)
	}

	// Season 8 shows that season's position (F), not this season's (C).
	rec = get(t, RosterHandler(st, quiet()), "GET /api/teams/{code}/roster", "/api/teams/MTL/roster?season=8")
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Players) != 1 || body.Players[0].Position != "F" || len(body.Staff) != 0 {
		t.Errorf("season 8 roster = %+v", body)
	}
	if body.Players == nil || body.Staff == nil {
		t.Error("empty lists must be [] in JSON, not null")
	}
}

func TestRosterErrors(t *testing.T) {
	st := seed(t)
	h := RosterHandler(st, quiet())
	cases := map[string]int{
		"/api/teams/XYZ/roster":            http.StatusNotFound,   // no such team
		"/api/teams/BOS/roster?season=8":   http.StatusNotFound,   // not in that season
		"/api/teams/M%27TL/roster":         http.StatusNotFound,   // not a team code
		"/api/teams/MTL/roster?season=abc": http.StatusBadRequest, // bad season
		"/api/teams/MTL/roster?season=-1":  http.StatusBadRequest,
	}
	for url, want := range cases {
		rec := get(t, h, "GET /api/teams/{code}/roster", url)
		if rec.Code != want {
			t.Errorf("%s: status = %d, want %d", url, rec.Code, want)
		}
		if !strings.Contains(rec.Body.String(), `"error"`) {
			t.Errorf("%s: body %s has no error message", url, rec.Body)
		}
	}
}

// fakeReader fails in chosen ways.
type fakeReader struct{ latestErr, err error }

func (f fakeReader) LatestSeason(context.Context) (int, error) { return 11, f.latestErr }
func (f fakeReader) Teams(context.Context, int) ([]store.Team, error) {
	return nil, f.err
}
func (f fakeReader) Roster(context.Context, int, string) (store.TeamRoster, error) {
	return store.TeamRoster{}, f.err
}

func TestNothingImportedYet(t *testing.T) {
	rec := get(t, TeamsHandler(fakeReader{latestErr: store.ErrNotFound}, quiet()), "GET /api/teams", "/api/teams")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "no rosters have been imported yet") {
		t.Errorf("got %d %s", rec.Code, rec.Body)
	}
}

func TestDatabaseErrorsStayPrivate(t *testing.T) {
	secret := errors.New("connection to 10.0.0.5 refused")
	for _, h := range []http.Handler{
		TeamsHandler(fakeReader{err: secret}, quiet()),
		RosterHandler(fakeReader{err: secret}, quiet()),
	} {
		rec := get(t, h, "GET /x/{code}", "/x/MTL")
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "10.0.0.5") {
			t.Errorf("error details leaked to the client: %s", rec.Body)
		}
	}
}

// Jerseys too long for an integer, or blank, sort last instead of
// breaking the whole roster.
func TestRosterOddJerseys(t *testing.T) {
	st := seed(t)
	mtl := store.Team{ID: 3, Code: "MTL", Name: "Montréal Victoire"}
	_, err := st.ReplaceSeasonRosters(context.Background(), store.SeasonRosters{
		SeasonID: 7, Teams: []store.Team{mtl},
		Players: []store.Player{
			{ID: 31, FirstName: "Marie-Philip", LastName: "Poulin", TeamID: 3, Jersey: "2147483648", Position: "C"},
			{ID: 28, FirstName: "Ann-Renée", LastName: "Desbiens", TeamID: 3, Jersey: "35", Position: "G"},
			{ID: 90, FirstName: "Double", LastName: "Zero", TeamID: 3, Jersey: "", Position: "G"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := get(t, RosterHandler(st, quiet()), "GET /api/teams/{code}/roster", "/api/teams/MTL/roster?season=7")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var body RosterResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	var jerseys []string
	for _, p := range body.Players {
		jerseys = append(jerseys, fmt.Sprintf("%q", p.Jersey))
	}
	if got := strings.Join(jerseys, " "); got != `"35" "" "2147483648"` {
		t.Errorf("jersey order = %s, want \"35\" \"\" \"2147483648\"", got)
	}
}

func TestTeamsForASeasonNeverImported(t *testing.T) {
	st := seed(t)
	rec := get(t, TeamsHandler(st, quiet()), "GET /api/teams", "/api/teams?season=5")
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404 (body %s)", rec.Code, rec.Body)
	}
}
