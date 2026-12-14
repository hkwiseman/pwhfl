// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// savedFeed is a feed.Client pointed at a test server that answers with
// the real responses saved in feed/testdata/s11 (2026-27, captured
// 2026-12-13). Warnings the client logs, such as an unknown field, are
// collected so the test can fail on them.
func savedFeed(t *testing.T) (*feed.Client, *warnings) {
	t.Helper()
	return savedSeasonFeed(t, "s11")
}

// savedSeasonFeed is savedFeed for any saved season folder ("s8", "s11").
// It serves teams, rosters, the schedule, box scores and game center views.
func savedSeasonFeed(t *testing.T, season string) (*feed.Client, *warnings) {
	t.Helper()
	dir := filepath.Join("..", "feed", "testdata", season)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var name string
		switch {
		case q.Get("view") == "teamsbyseason":
			name = "teams.json"
		case q.Get("view") == "roster":
			name = "roster_t" + q.Get("team_id") + ".json"
		case q.Get("view") == "schedule":
			name = "schedule.json"
		case q.Get("feed") == "gc" && q.Get("tab") == "gamesummary":
			name = "gamesummary_" + q.Get("game_id") + ".json"
		case q.Get("feed") == "statviewfeed" && q.Get("view") == "gameSummary":
			name = "gamecenter_" + q.Get("game_id") + ".json"
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.Base(name))) //nolint:gosec // G304: test reads its own fixtures
		if name == "" || err != nil {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data) //nolint:gosec // G705: serves our own saved JSON fixtures to the test client
	}))
	t.Cleanup(srv.Close)

	w := &warnings{}
	c, err := feed.New(feed.Config{
		BaseURL: srv.URL, Key: "test", MinInterval: time.Millisecond,
		RetryBase: time.Millisecond, MaxRetries: 1, Logger: slog.New(w),
	})
	if err != nil {
		t.Fatal(err)
	}
	return c, w
}

type warnings struct {
	mu   sync.Mutex
	msgs []string
}

func (w *warnings) Enabled(_ context.Context, l slog.Level) bool { return l >= slog.LevelWarn }
func (w *warnings) WithAttrs([]slog.Attr) slog.Handler           { return w }
func (w *warnings) WithGroup(string) slog.Handler                { return w }
func (w *warnings) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString(r.Message)
	r.Attrs(func(a slog.Attr) bool {
		b.WriteString(" " + a.String())
		return true
	})
	w.mu.Lock()
	w.msgs = append(w.msgs, b.String())
	w.mu.Unlock()
	return nil
}

// Expected values were counted from the saved JSON with a separate Python
// script, not with this package's code.
var wantSeason11 = map[string]struct{ players, goalies int }{
	"BOS": {24, 3}, "MIN": {25, 3}, "MTL": {27, 3}, "NY": {25, 3}, "OTT": {24, 3}, "TOR": {24, 3},
	"SEA": {24, 3}, "VAN": {25, 4}, "DET": {25, 3}, "HAM": {24, 3}, "VGS": {24, 3}, "SJ": {25, 4},
}

func TestFetchRostersFromSavedFeed(t *testing.T) {
	client, warn := savedFeed(t)
	season, err := FetchRosters(context.Background(), client, 11, Placement{}, slog.New(warn))
	if err != nil {
		t.Fatal(err)
	}
	if len(warn.msgs) > 0 {
		t.Errorf("unexpected warnings:\n%s", strings.Join(warn.msgs, "\n"))
	}

	codeOf := map[int]string{}
	for _, tm := range season.Teams {
		codeOf[tm.ID] = tm.Code
	}
	if len(season.Teams) != 12 {
		t.Fatalf("teams = %d, want 12", len(season.Teams))
	}
	type tally struct{ players, goalies int }
	got := map[string]tally{}
	for _, p := range season.Players {
		c := got[codeOf[p.TeamID]]
		c.players++
		if p.Position == "G" {
			c.goalies++
		}
		got[codeOf[p.TeamID]] = c
		if p.HeightIn == nil {
			t.Errorf("player %d (%s %s) has no height", p.ID, p.FirstName, p.LastName)
		}
	}
	for code, want := range wantSeason11 {
		if g := got[code]; g.players != want.players || g.goalies != want.goalies {
			t.Errorf("%s: %d players, %d goalies; want %d, %d", code, g.players, g.goalies, want.players, want.goalies)
		}
	}
	if len(season.Players) != 296 {
		t.Errorf("players = %d, want 296", len(season.Players))
	}
	// Two staff per team. San Jose's Troy Ryan is both GM and head coach,
	// so that is 24 jobs held by 23 people.
	if len(season.Staff) != 24 {
		t.Errorf("staff jobs = %d, want 24", len(season.Staff))
	}
}

func TestImportSavedFeed(t *testing.T) {
	pool := dbtest.New(t)
	client, warn := savedFeed(t)
	ctx := context.Background()
	st := store.New(pool)

	sum, err := Rosters(ctx, client, st, 11, Options{}, slog.New(warn))
	if err != nil {
		t.Fatal(err)
	}
	if sum.Teams != 12 || sum.Players != 296 || sum.Staff != 24 {
		t.Errorf("summary = %d teams, %d players, %d staff jobs; want 12, 296, 24", sum.Teams, sum.Players, sum.Staff)
	}
	if len(sum.Changes.Added) != 296 || len(sum.Changes.Dropped)+len(sum.Changes.Moved) != 0 {
		t.Errorf("first import: %d added, %d dropped, %d moved; want 296, 0, 0",
			len(sum.Changes.Added), len(sum.Changes.Dropped), len(sum.Changes.Moved))
	}
	first := snapshot(t, pool)
	again, err := Rosters(ctx, client, st, 11, Options{}, slog.New(warn))
	if err != nil {
		t.Fatal(err)
	}
	if c := again.Changes; len(c.Added)+len(c.Dropped)+len(c.Moved)+len(c.TeamsDropped)+len(c.StaffGaps) != 0 {
		t.Errorf("second import of the same feed reported changes: %+v", c)
	}
	if snapshot(t, pool) != first {
		t.Error("importing the saved feed twice changed the data")
	}
	for table, want := range map[string]int{"teams": 12, "players": 296, "roster_spots": 296, "staff": 23, "team_staff": 24} {
		if got := count(t, pool, table); got != want {
			t.Errorf("%s rows = %d, want %d", table, got, want)
		}
	}

	// Named players, checked against the saved JSON and thepwhl.com.
	cases := []struct {
		id                         int
		name, team, jersey, pos    string
		heightIn                   int
		shoots, catches, birthdate string
	}{
		{31, "Marie-Philip Poulin", "MTL", "29", "C", 67, "L", "", "1991-03-28"},
		{28, "Ann-Renée Desbiens", "MTL", "35", "G", 70, "L", "L", "1994-04-10"},
		{13, "Hilary Knight", "DET", "21", "RW", 71, "R", "", "1989-07-12"},
		{67, "Renata Fast", "TOR", "14", "RD", 68, "R", "", "1994-10-06"},
		{78, "Susanna Tapani", "BOS", "77", "C", 70, "L", "", "1993-03-02"},   // height written 5'10
		{199, "Dara Greig", "OTT", "77", "RW", 68, "L", "", "2000-12-30"},     // height written 5'8'
		{249, "Anne Cherkowski", "SJ", "24", "RW", 66, "R", "", "2002-07-06"}, // curly quotes
	}
	for _, c := range cases {
		var name, team, jersey, pos, birthdate string
		var shoots, catches *string
		var height int
		err := pool.QueryRow(ctx, `
			SELECT p.first_name || ' ' || p.last_name, t.code, r.jersey, r.position, p.height_in,
			       p.shoots, p.catches, to_char(p.birthdate, 'YYYY-MM-DD')
			FROM players p
			JOIN roster_spots r ON r.player_id = p.id AND r.season_id = 11
			JOIN teams t ON t.id = r.team_id
			WHERE p.id = $1`, c.id).Scan(&name, &team, &jersey, &pos, &height, &shoots, &catches, &birthdate)
		if err != nil {
			t.Errorf("player %d: %v", c.id, err)
			continue
		}
		deref := func(s *string) string {
			if s == nil {
				return ""
			}
			return *s
		}
		if name != c.name || team != c.team || jersey != c.jersey || pos != c.pos || height != c.heightIn ||
			deref(shoots) != c.shoots || deref(catches) != c.catches || birthdate != c.birthdate {
			t.Errorf("player %d = %s %s #%s %s %din shoots %q catches %q born %s; want %s %s #%s %s %din shoots %q catches %q born %s",
				c.id, name, team, jersey, pos, height, deref(shoots), deref(catches), birthdate,
				c.name, c.team, c.jersey, c.pos, c.heightIn, c.shoots, c.catches, c.birthdate)
		}
	}

	var roles string
	if err := pool.QueryRow(ctx, `
		SELECT string_agg(role, ', ' ORDER BY role) FROM team_staff ts
		JOIN staff s ON s.id = ts.staff_id
		WHERE ts.season_id = 11 AND s.first_name = 'Troy' AND s.last_name = 'Ryan'`).Scan(&roles); err != nil {
		t.Fatal(err)
	}
	if roles != "General Manager, Head Coach" {
		t.Errorf("Troy Ryan's roles = %q, want General Manager, Head Coach", roles)
	}
}
