// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/players"
	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// TestSavedGamesPlayerProfiles imports the 7 saved 2025-26 games and
// checks four players' profiles game by game. The expected rows are the
// output of
//
//	python3 -I scripts/player_game_log.py api/internal/feed/testdata/s8 21 24 28 211
//
// which reads the raw box-score JSON itself, not through our parser:
// scheduled start, team, opponent, final score, OT/SO, and fantasy points.
// Fox is a forward, Stecklein a defender (shots count 1.5), Desbiens has a
// shutout and a shootout win, and Kirk has a shootout loss and a game in
// relief with no decision.
func TestSavedGamesPlayerProfiles(t *testing.T) {
	pool := dbtest.New(t)
	client, _ := savedSeasonFeed(t, "s8")
	ctx := context.Background()
	st := store.New(pool)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := Rosters(ctx, client, st, 8, Options{}, logger); err != nil {
		t.Fatal(err)
	}
	if _, err := Games(ctx, savedGamesFeed{client}, st, 8, logger); err != nil {
		t.Fatal(err)
	}

	want := map[int]struct {
		name   string
		fp     string
		rows   []string
		goalie bool
	}{
		21: {"Taylor Fox", "44.2", []string{
			"2025-11-21T19:00:00-05:00 MIN vs TOR L 1-2 4.6",
			"2025-12-30T19:00:00-05:00 MIN @ TOR W 5-1 22.6",
			"2026-01-04T14:00:00-05:00 MIN @ MTL L 2-3 OT 7.8",
			"2026-03-18T19:00:00-04:00 MIN vs OTT W 5-0 9.2",
		}, false},
		24: {"Lee Stecklein", "26.7", []string{
			"2025-11-21T19:00:00-05:00 MIN vs TOR L 1-2 6.5",
			"2025-12-30T19:00:00-05:00 MIN @ TOR W 5-1 3",
			"2026-01-04T14:00:00-05:00 MIN @ MTL L 2-3 OT 8.2",
			"2026-03-18T19:00:00-04:00 MIN vs OTT W 5-0 9",
		}, false},
		28: {"Ann-Renée Desbiens", "42.1", []string{
			"2025-11-25T19:00:00-05:00 MTL vs NY W 4-0 19.9",
			"2025-12-17T18:30:00-05:00 MTL @ TOR W 2-1 SO 14.5",
			"2026-01-04T14:00:00-05:00 MTL vs MIN W 3-2 OT 7.7",
		}, true},
		211: {"Raygan Kirk", "33.7", []string{
			"2025-11-21T19:00:00-05:00 TOR @ MIN W 2-1 13",
			"2025-12-17T18:30:00-05:00 TOR vs MTL L 1-2 SO 9",
			"2025-12-30T19:00:00-05:00 TOR vs MIN L 1-5 2.1",
			"2026-04-21T19:00:00-04:00 TOR vs NY L 0-1 OT 9.6",
		}, true},
	}

	for id, w := range want {
		p, err := st.PlayerProfile(ctx, id, 0)
		if err != nil {
			t.Fatalf("player %d: %v", id, err)
		}
		r := players.Build(scoring.Default(), p)
		eq(t, "name", r.Player.FirstName+" "+r.Player.LastName, w.name)
		eq(t, "seasons", fmt.Sprint(r.Seasons), "[8]")
		if r.Season == nil || *r.Season != 8 {
			t.Fatalf("%s: season = %v, want 8", w.name, r.Season)
		}
		var got []string
		var total float64
		var games []players.Game
		var pts []float64
		if w.goalie {
			if r.Goalie == nil || r.Skater != nil {
				t.Fatalf("%s: want only a goalie section", w.name)
			}
			for _, g := range r.Goalie.Games {
				games, pts = append(games, g.Game), append(pts, g.Points)
			}
			total = r.Goalie.Totals.Points
		} else {
			if r.Skater == nil || r.Goalie != nil {
				t.Fatalf("%s: want only a skater section", w.name)
			}
			for _, g := range r.Skater.Games {
				games, pts = append(games, g.Game), append(pts, g.Points)
			}
			total = r.Skater.Totals.Points
		}
		for i, g := range games {
			got = append(got, logRow(t, g, pts[i]))
		}
		eq(t, w.name+" game log", strings.Join(got, "\n"), strings.Join(w.rows, "\n"))
		eq(t, w.name+" season fp", scoring.Points(math.Round(total*scoring.P)).String(), w.fp)
	}

	// A season she didn't play in gives empty sections, not an error.
	p, err := st.PlayerProfile(ctx, 21, 5)
	if err != nil {
		t.Fatal(err)
	}
	r := players.Build(scoring.Default(), p)
	if r.Skater != nil || r.Goalie != nil || *r.Season != 5 {
		t.Errorf("season 5: got skater %v goalie %v season %v", r.Skater, r.Goalie, *r.Season)
	}

	if _, err := st.PlayerProfile(ctx, 999999, 0); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("unknown player: err = %v, want ErrNotFound", err)
	}
}

// logRow writes a game the way scripts/player_game_log.py prints it. The
// start is shown with the same UTC offset as the feed, so the instant is
// compared exactly.
func logRow(t *testing.T, g players.Game, fp float64) string {
	t.Helper()
	start, err := time.Parse(time.RFC3339, g.StartAt)
	if err != nil {
		t.Fatal(err)
	}
	// The feed's offsets are Toronto time.
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	where := "@ "
	if g.Home {
		where = "vs "
	}
	extra := ""
	switch {
	case g.Shootout:
		extra = " SO"
	case g.Overtime:
		extra = " OT"
	}
	return fmt.Sprintf("%s %s %s%s %s %d-%d%s %s",
		start.In(loc).Format(time.RFC3339), g.Team, where, g.Opponent,
		g.Result, g.TeamGoals, g.OpponentGoals, extra, scoring.Points(math.Round(fp*scoring.P)).String())
}
