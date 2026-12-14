// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// fakeFeed serves made-up teams and rosters, so tests can stage trades,
// departures and feed hiccups that the saved responses don't contain.
type fakeFeed struct {
	teams   []feed.Team
	rosters map[int]feed.Roster
}

func (f *fakeFeed) Teams(context.Context, int) ([]feed.Team, error) { return f.teams, nil }
func (f *fakeFeed) Roster(_ context.Context, _ int, teamID int) (feed.Roster, error) {
	r, ok := f.rosters[teamID]
	if !ok {
		return feed.Roster{}, fmt.Errorf("no roster for team %d", teamID)
	}
	return r, nil
}

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func player(id int, first, last string, pos feed.Position, jersey string, team int) feed.Player {
	return feed.Player{
		ID: id, FirstName: first, LastName: last, Position: pos, Jersey: jersey, Shoots: "L",
		Catches: "L", Height: `5'8"`, Birthdate: time.Date(1999, 3, 4, 0, 0, 0, 0, time.UTC),
		Active: true, TeamID: team,
	}
}

// twoTeams is a small league: Montréal with three players and a coach,
// Toronto with two players.
func twoTeams() *fakeFeed {
	return &fakeFeed{
		teams: []feed.Team{
			{ID: 3, Code: "MTL", Name: "Montréal Victoire", City: "Montréal", Nickname: "Victoire", Conference: "Eastern"},
			{ID: 6, Code: "TOR", Name: "Toronto Sceptres", City: "Toronto", Nickname: "Sceptres", Conference: "Eastern"},
		},
		rosters: map[int]feed.Roster{
			3: {
				Players: []feed.Player{
					player(31, "Marie-Philip", "Poulin", feed.Center, "29", 3),
					player(32, "Ann-Renée", "Desbiens", feed.Goalie, "35", 3),
					player(33, "Laura", "Stacey", feed.RightWing, "7", 3),
				},
				Staff: []feed.Staff{{PersonID: 900, FirstName: "Kori", LastName: "Cheverie", Role: "Head Coach", TeamID: 3}},
			},
			6: {
				Players: []feed.Player{
					player(61, "Renata", "Fast", feed.RightDefense, "14", 6),
					player(62, "Emma", "Woods", feed.Center, "12", 6),
				},
				Staff: []feed.Staff{{PersonID: 910, FirstName: "Troy", LastName: "Ryan", Role: "Head Coach", TeamID: 6}},
			},
		},
	}
}

func TestFetchRostersConvertsFields(t *testing.T) {
	season, err := FetchRosters(context.Background(), twoTeams(), 11, Placement{}, quietLogger())
	if err != nil {
		t.Fatal(err)
	}
	if len(season.Teams) != 2 || len(season.Players) != 5 || len(season.Staff) != 2 {
		t.Fatalf("got %d teams, %d players, %d staff; want 2, 5, 2", len(season.Teams), len(season.Players), len(season.Staff))
	}
	poulin, desbiens := season.Players[0], season.Players[1]
	if poulin.Catches != nil {
		t.Errorf("skater catches = %q, want nil (catches is for goalies)", *poulin.Catches)
	}
	if desbiens.Catches == nil || *desbiens.Catches != "L" {
		t.Errorf("goalie catches = %v, want L", desbiens.Catches)
	}
	if poulin.HeightIn == nil || *poulin.HeightIn != 68 {
		t.Errorf("height = %v, want 68", poulin.HeightIn)
	}
	if poulin.Birthdate == nil || poulin.Birthdate.Format(time.DateOnly) != "1999-03-04" {
		t.Errorf("birthdate = %v, want 1999-03-04", poulin.Birthdate)
	}
}

func TestFetchRostersRejectsBadFeedData(t *testing.T) {
	cases := map[string]func(f *fakeFeed){
		"empty roster": func(f *fakeFeed) { f.rosters[6] = feed.Roster{} },
		"no staff": func(f *fakeFeed) {
			r := f.rosters[6]
			r.Staff = nil
			f.rosters[6] = r
		},
		"player twice on one team": func(f *fakeFeed) {
			r := f.rosters[6]
			r.Players = append(r.Players, player(61, "Renata", "Fast", feed.RightDefense, "14", 6))
			f.rosters[6] = r
		},
		"unknown position":     func(f *fakeFeed) { f.rosters[6].Players[0].Position = "W" },
		"duplicate team code":  func(f *fakeFeed) { f.teams[1].Code = "MTL" },
		"codes differ by case": func(f *fakeFeed) { f.teams[1].Code = "mtl" },
		"code with a digit":    func(f *fakeFeed) { f.teams[1].Code = "TO1" },
		"code too long":        func(f *fakeFeed) { f.teams[1].Code = "TORON" },
		"no teams":             func(f *fakeFeed) { f.teams = nil },
		"roster fetch fails":   func(f *fakeFeed) { delete(f.rosters, 6) },
	}
	for name, breakIt := range cases {
		t.Run(name, func(t *testing.T) {
			f := twoTeams()
			breakIt(f)
			if _, err := FetchRosters(context.Background(), f, 11, Placement{}, quietLogger()); err == nil {
				t.Error("want an error, got none")
			}
		})
	}
}

func TestFetchRostersUpperCasesTeamCodes(t *testing.T) {
	f := twoTeams()
	f.teams[1].Code = " tor "
	season, err := FetchRosters(context.Background(), f, 11, Placement{}, quietLogger())
	if err != nil {
		t.Fatal(err)
	}
	if got := season.Teams[1].Code; got != "TOR" {
		t.Errorf("code = %q, want TOR", got)
	}
}

func TestFetchRostersSkipsRepeatedStaffJob(t *testing.T) {
	f := twoTeams()
	r := f.rosters[3]
	r.Staff = append(r.Staff, r.Staff[0])
	f.rosters[3] = r
	season, err := FetchRosters(context.Background(), f, 11, Placement{}, quietLogger())
	if err != nil {
		t.Fatal(err)
	}
	if len(season.Staff) != 2 {
		t.Errorf("staff jobs = %d, want 2", len(season.Staff))
	}
}

// snapshot prints every roster table, sorted, so two imports can be
// compared exactly (timestamps included).
func snapshot(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	queries := []string{
		`SELECT id, code, name, city, nickname, updated_at FROM teams ORDER BY id`,
		`SELECT season_id, team_id, conference FROM season_teams ORDER BY 1, 2`,
		`SELECT id, first_name, last_name, shoots, catches, birthdate, height_in, updated_at FROM players ORDER BY id`,
		`SELECT season_id, player_id, team_id, jersey, position, rookie, active FROM roster_spots ORDER BY 1, 2`,
		`SELECT id, first_name, last_name, updated_at FROM staff ORDER BY id`,
		`SELECT season_id, team_id, staff_id, role FROM team_staff ORDER BY 1, 2, 3, 4`,
	}
	var b strings.Builder
	for _, q := range queries {
		rows, err := pool.Query(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			vals, err := rows.Values()
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintln(&b, vals...)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		b.WriteString("--\n")
	}
	return b.String()
}

func count(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestImportTwiceChangesNothing(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()

	if _, err := Rosters(ctx, twoTeams(), st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	first := snapshot(t, pool)
	if _, err := Rosters(ctx, twoTeams(), st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	if second := snapshot(t, pool); second != first {
		t.Errorf("second import changed the data.\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	for table, want := range map[string]int{"teams": 2, "season_teams": 2, "players": 5, "roster_spots": 5, "staff": 2, "team_staff": 2} {
		if got := count(t, pool, table); got != want {
			t.Errorf("%s rows = %d, want %d", table, got, want)
		}
	}
}

func TestImportMovesTradedPlayerAndDropsDepartures(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	if _, err := Rosters(ctx, twoTeams(), st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}

	// Stacey (33) is traded to Toronto with a new number, Woods (62)
	// leaves the league, and Montréal changes head coach.
	f := twoTeams()
	mtl := f.rosters[3]
	mtl.Players = mtl.Players[:2]
	mtl.Staff = []feed.Staff{{PersonID: 901, FirstName: "New", LastName: "Coach", Role: "Head Coach", TeamID: 3}}
	f.rosters[3] = mtl
	f.rosters[6] = feed.Roster{
		Players: []feed.Player{
			player(61, "Renata", "Fast", feed.RightDefense, "14", 6),
			player(33, "Laura", "Stacey", feed.RightWing, "77", 6),
		},
		Staff: f.rosters[6].Staff,
	}
	sum, err := Rosters(ctx, f, st, 11, Options{}, quietLogger())
	if err != nil {
		t.Fatal(err)
	}
	wantMoved := []store.PlayerChange{{ID: 33, Name: "Laura Stacey", From: "MTL", To: "TOR"}}
	wantDropped := []store.PlayerChange{{ID: 62, Name: "Emma Woods", From: "TOR"}}
	if !slices.Equal(sum.Changes.Moved, wantMoved) || !slices.Equal(sum.Changes.Dropped, wantDropped) || len(sum.Changes.Added) != 0 {
		t.Errorf("changes = %+v, want Stacey moved MTL to TOR and Woods dropped", sum.Changes)
	}

	var team int
	var jersey string
	err = pool.QueryRow(ctx, `SELECT team_id, jersey FROM roster_spots WHERE season_id = 11 AND player_id = 33`).Scan(&team, &jersey)
	if err != nil {
		t.Fatal(err)
	}
	if team != 6 || jersey != "77" {
		t.Errorf("Stacey is on team %d wearing %s, want team 6 wearing 77", team, jersey)
	}
	// Players stay as people (5 rows, no duplicate for Stacey); only
	// the season's spots change.
	if got := count(t, pool, "players"); got != 5 {
		t.Errorf("players rows = %d, want 5 (a trade must not add a player)", got)
	}
	if got := count(t, pool, "roster_spots"); got != 4 {
		t.Errorf("roster_spots rows = %d, want 4 (Woods left)", got)
	}
	var coach int
	if err := pool.QueryRow(ctx, `SELECT staff_id FROM team_staff WHERE season_id = 11 AND team_id = 3`).Scan(&coach); err != nil {
		t.Fatal(err)
	}
	if coach != 901 {
		t.Errorf("Montréal head coach = %d, want 901", coach)
	}
}

func TestFailedImportChangesNothing(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	if _, err := Rosters(ctx, twoTeams(), st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, pool)

	f := twoTeams()
	f.rosters[6] = feed.Roster{} // a feed hiccup: Toronto comes back empty
	if _, err := Rosters(ctx, f, st, 11, Options{}, quietLogger()); err == nil {
		t.Fatal("want an error for an empty roster")
	}
	if after := snapshot(t, pool); after != before {
		t.Errorf("a failed import changed the data.\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestImportLeavesOtherSeasonsAlone(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	if _, err := Rosters(ctx, twoTeams(), st, 8, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	f := twoTeams()
	f.rosters[6] = feed.Roster{Players: []feed.Player{player(61, "Renata", "Fast", feed.RightDefense, "14", 6)}, Staff: f.rosters[6].Staff}
	if _, err := Rosters(ctx, f, st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	var n8, n11 int
	if err := pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE season_id = 8), count(*) FILTER (WHERE season_id = 11) FROM roster_spots`).Scan(&n8, &n11); err != nil {
		t.Fatal(err)
	}
	if n8 != 5 || n11 != 4 {
		t.Errorf("roster spots: season 8 = %d, season 11 = %d; want 5 and 4", n8, n11)
	}
}

// Older rosters often lack details (no birthdate, no height). Importing
// one must not erase what a newer import already saved.
func TestImportKeepsKnownDetailsWhenFeedLeavesThemBlank(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	if _, err := Rosters(ctx, twoTeams(), st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	f := twoTeams()
	for id, r := range f.rosters {
		for i := range r.Players {
			r.Players[i].Height, r.Players[i].Shoots, r.Players[i].Birthdate = "", "", time.Time{}
			r.Players[i].FirstName = ""
		}
		f.rosters[id] = r
	}
	if _, err := Rosters(ctx, f, st, 8, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	var height int
	var first, shoots, birth string
	if err := pool.QueryRow(ctx, `SELECT first_name, height_in, shoots, birthdate::text FROM players WHERE id = 31`).Scan(&first, &height, &shoots, &birth); err != nil {
		t.Fatal(err)
	}
	if first != "Marie-Philip" || height != 68 || shoots != "L" || birth != "1999-03-04" {
		t.Errorf("after a blank import: %s, height %d, shoots %s, born %s; want Marie-Philip, 68, L, 1999-03-04", first, height, shoots, birth)
	}
}

// traded lists Poulin (31) on both Montréal and Toronto, as past seasons'
// rosters do after a mid-season move.
func traded() *fakeFeed {
	f := twoTeams()
	r := f.rosters[6]
	r.Players = append(r.Players, player(31, "Marie-Philip", "Poulin", feed.Center, "29", 6))
	f.rosters[6] = r
	return f
}

func spotTeam(t *testing.T, season store.SeasonRosters, id int) int {
	t.Helper()
	for _, p := range season.Players {
		if p.ID == id {
			return p.TeamID
		}
	}
	return 0
}

func TestPlayerOnTwoTeams(t *testing.T) {
	ctx := context.Background()

	// No games saved yet: she's left off for now.
	season, err := FetchRosters(ctx, traded(), 5, Placement{}, quietLogger())
	if err != nil {
		t.Fatal(err)
	}
	if got := spotTeam(t, season, 31); got != 0 || len(season.Players) != 4 {
		t.Errorf("no games: Poulin placed on team %d, %d players; want left off, 4 players", got, len(season.Players))
	}

	// Her last game was for Toronto: she goes on Toronto, once.
	season, err = FetchRosters(ctx, traded(), 5, Placement{LastTeam: map[int]int{31: 6, 61: 6}}, quietLogger())
	if err != nil {
		t.Fatal(err)
	}
	if got := spotTeam(t, season, 31); got != 6 || len(season.Players) != 5 {
		t.Errorf("last game for TOR: Poulin on team %d, %d players; want team 6 and 5 players", got, len(season.Players))
	}
	season, err = FetchRosters(ctx, traded(), 5, Placement{LastTeam: map[int]int{31: 3}}, quietLogger())
	if err != nil || spotTeam(t, season, 31) != 3 {
		t.Errorf("last game for MTL: err %v, team %d", err, spotTeam(t, season, 31))
	}

	// The season has games but none of hers, or her last game was for a
	// third team: stop rather than guess.
	if _, err := FetchRosters(ctx, traded(), 5, Placement{LastTeam: map[int]int{61: 6}}, quietLogger()); err == nil {
		t.Error("no games of hers in a season with games: want an error")
	}
	if _, err := FetchRosters(ctx, traded(), 5, Placement{LastTeam: map[int]int{31: 9}}, quietLogger()); err == nil {
		t.Error("last game for an unlisted team: want an error")
	}
}

// oldNames is twoTeams as an older season might list it: 2024-style team
// names, a player under an earlier name, a different coach spelling, and
// a detail the newer import lacked.
func oldNames() *fakeFeed {
	f := twoTeams()
	f.teams[0].Name, f.teams[0].Nickname = "PWHL Montreal", ""
	mtl := f.rosters[3]
	mtl.Players[2].LastName = "Old-Name"
	mtl.Staff[0].FirstName = "K."
	f.rosters[3] = mtl
	return f
}

// Teams, players and coaches keep the newest season's details. Importing
// an older season after a newer one adds its roster spots but renames
// nothing; it only fills in details that were missing.
func TestOlderSeasonDoesNotRename(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	newer := twoTeams()
	tor := newer.rosters[6]
	tor.Players[1].Height = "" // Woods has no height this season
	newer.rosters[6] = tor
	if _, err := Rosters(ctx, newer, st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	if _, err := Rosters(ctx, oldNames(), st, 5, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	var team, nickname, last, coach string
	var woodsHeight int
	if err := pool.QueryRow(ctx, `
		SELECT t.name, t.nickname, p.last_name, s.first_name, w.height_in
		FROM teams t, players p, staff s, players w
		WHERE t.id = 3 AND p.id = 33 AND s.id = 900 AND w.id = 62`).Scan(&team, &nickname, &last, &coach, &woodsHeight); err != nil {
		t.Fatal(err)
	}
	if team != "Montréal Victoire" || nickname != "Victoire" || last != "Stacey" || coach != "Kori" {
		t.Errorf("older season renamed rows: team %q %q, player %q, coach %q", team, nickname, last, coach)
	}
	if woodsHeight != 68 {
		t.Errorf("older season didn't fill in a missing height: got %d, want 68", woodsHeight)
	}
	var spots int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM roster_spots WHERE season_id = 5`).Scan(&spots); err != nil {
		t.Fatal(err)
	}
	if spots != 5 {
		t.Errorf("season 5 roster spots = %d, want 5", spots)
	}
}

// The other way round, a newer season's import does rename.
func TestNewerSeasonRenames(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	if _, err := Rosters(ctx, oldNames(), st, 5, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	if _, err := Rosters(ctx, twoTeams(), st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	var team, last, coach string
	if err := pool.QueryRow(ctx, `
		SELECT t.name, p.last_name, s.first_name FROM teams t, players p, staff s
		WHERE t.id = 3 AND p.id = 33 AND s.id = 900`).Scan(&team, &last, &coach); err != nil {
		t.Fatal(err)
	}
	if team != "Montréal Victoire" || last != "Stacey" || coach != "Kori" {
		t.Errorf("newer season didn't rename: team %q, player %q, coach %q", team, last, coach)
	}
	// Re-importing the newest season itself still updates names.
	if _, err := Rosters(ctx, oldNames(), st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT name FROM teams WHERE id = 3`).Scan(&team); err != nil {
		t.Fatal(err)
	}
	if team != "PWHL Montreal" {
		t.Errorf("re-importing the newest season didn't update the team name: %q", team)
	}
}

// withDepth adds n extra Montréal players (IDs 340 up) so tests can drop
// more than a few at once.
func withDepth(f *fakeFeed, n int) *fakeFeed {
	mtl := f.rosters[3]
	for i := range n {
		mtl.Players = append(mtl.Players, player(340+i, "Depth", fmt.Sprintf("Player%02d", i), feed.LeftDefense, fmt.Sprint(40+i), 3))
	}
	f.rosters[3] = mtl
	return f
}

// dropMTL removes the last n Montréal players.
func dropMTL(f *fakeFeed, n int) *fakeFeed {
	mtl := f.rosters[3]
	mtl.Players = mtl.Players[:len(mtl.Players)-n]
	f.rosters[3] = mtl
	return f
}

func TestImportRefusesBigChangesUnlessAllowed(t *testing.T) {
	cases := []struct {
		name   string
		change func(*fakeFeed) *fakeFeed
		reason string
	}{
		{"a team is missing", func(f *fakeFeed) *fakeFeed { f.teams = f.teams[:1]; return f }, "TOR would be removed from the season"},
		{"a team loses 4 players", func(f *fakeFeed) *fakeFeed { return dropMTL(f, 4) }, "MTL would lose 4 players (more than 3)"},
		{"a staff role is missing", func(f *fakeFeed) *fakeFeed {
			tor := f.rosters[6]
			tor.Staff = []feed.Staff{{PersonID: 911, FirstName: "A", LastName: "Manager", Role: "General Manager", TeamID: 6}}
			f.rosters[6] = tor
			return f
		}, "TOR would have no Head Coach"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool := dbtest.New(t)
			st := store.New(pool)
			ctx := context.Background()
			if _, err := Rosters(ctx, withDepth(twoTeams(), 4), st, 11, Options{}, quietLogger()); err != nil {
				t.Fatal(err)
			}
			before := snapshot(t, pool)

			sum, err := Rosters(ctx, tc.change(withDepth(twoTeams(), 4)), st, 11, Options{}, quietLogger())
			if !errors.Is(err, store.ErrBigChange) {
				t.Fatalf("err = %v, want ErrBigChange", err)
			}
			if !strings.Contains(err.Error(), tc.reason) {
				t.Errorf("err = %q, want it to say %q", err, tc.reason)
			}
			if !slices.Contains(sum.Changes.Big(), tc.reason) {
				t.Errorf("refused import's changes give reasons %q, want %q among them", sum.Changes.Big(), tc.reason)
			}
			if snapshot(t, pool) != before {
				t.Error("a refused import changed the data")
			}

			// The same import goes through once a person says the
			// changes are real.
			if _, err := Rosters(ctx, tc.change(withDepth(twoTeams(), 4)), st, 11, Options{AllowBigChanges: true}, quietLogger()); err != nil {
				t.Fatalf("with AllowBigChanges: %v", err)
			}
			if snapshot(t, pool) == before {
				t.Error("an allowed big change saved nothing")
			}
		})
	}
}

// Ordinary roster moves (up to three players a team, a coach replaced in
// the same role) go through without the override.
func TestImportAllowsSmallChanges(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	if _, err := Rosters(ctx, withDepth(twoTeams(), 4), st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	f := dropMTL(withDepth(twoTeams(), 4), 3)
	f.rosters[6] = feed.Roster{
		Players: append(f.rosters[6].Players, player(63, "New", "Signing", feed.LeftWing, "9", 6)),
		Staff:   []feed.Staff{{PersonID: 912, FirstName: "New", LastName: "Coach", Role: "Head Coach", TeamID: 6}},
	}
	sum, err := Rosters(ctx, f, st, 11, Options{}, quietLogger())
	if err != nil {
		t.Fatal(err)
	}
	c := sum.Changes
	if len(c.Dropped) != 3 || len(c.Added) != 1 || c.Added[0].Name != "New Signing" || c.Added[0].To != "TOR" {
		t.Errorf("changes = %+v, want 3 dropped from MTL and New Signing added to TOR", c)
	}
	if len(c.StaffGaps) != 0 || len(c.TeamsDropped) != 0 {
		t.Errorf("a coach swap reported gaps %+v, teams dropped %v", c.StaffGaps, c.TeamsDropped)
	}
}

// Two imports of the same season at once must not interleave: the result
// is one of the two snapshots, never a mix.
func TestConcurrentImportsDontMix(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	a, b := twoTeams(), twoTeams()
	b.teams[0].ID, b.teams[0].Code = 30, "AAA"
	b.teams[1].ID, b.teams[1].Code = 60, "BBB"
	b.rosters = map[int]feed.Roster{30: a.rosters[3], 60: a.rosters[6]}
	errs := make(chan error, 2)
	for _, f := range []*fakeFeed{a, b} {
		go func() {
			_, err := Rosters(ctx, f, st, 11, Options{}, quietLogger())
			errs <- err
		}()
	}
	for range 2 {
		if err := <-errs; err != nil && !errors.Is(err, store.ErrBigChange) {
			t.Error(err)
		}
	}
	if got := count(t, pool, "season_teams"); got != 2 {
		t.Errorf("season has %d teams, want 2 (one whole snapshot)", got)
	}
	if got := count(t, pool, "roster_spots"); got != 5 {
		t.Errorf("season has %d roster spots, want 5", got)
	}
}

// A later season's import with blank staff names must not erase the
// names saved for that person.
func TestImportKeepsKnownStaffNames(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	if _, err := Rosters(ctx, twoTeams(), st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	f := twoTeams()
	f.rosters[3].Staff[0].FirstName, f.rosters[3].Staff[0].LastName = "", ""
	if _, err := Rosters(ctx, f, st, 12, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	var name string
	if err := pool.QueryRow(ctx, `SELECT first_name || ' ' || last_name FROM staff WHERE id = 900`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Kori Cheverie" {
		t.Errorf("staff 900 = %q, want Kori Cheverie", name)
	}
}

// SeasonPlayers lists everyone on a season's rosters with her team code,
// for the projections.
func TestSeasonPlayers(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	f := twoTeams()
	if _, err := Rosters(ctx, f, st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	got, err := st.SeasonPlayers(ctx, 11)
	if err != nil {
		t.Fatal(err)
	}
	want := 0
	for _, r := range f.rosters {
		want += len(r.Players)
	}
	if len(got) != want {
		t.Fatalf("%d players, want %d", len(got), want)
	}
	stacey := false
	for i, p := range got {
		stacey = stacey || p.ID == 33
		if i > 0 && p.ID <= got[i-1].ID {
			t.Errorf("not sorted by ID: %d after %d", p.ID, got[i-1].ID)
		}
		if p.ID == 33 && (p.LastName != "Stacey" || p.TeamCode != "MTL") {
			t.Errorf("Stacey: %+v", p)
		}
	}
	if !stacey {
		t.Error("Stacey (33) missing")
	}
	if none, err := st.SeasonPlayers(ctx, 5); err != nil || len(none) != 0 {
		t.Errorf("season without rosters: %v, %v", none, err)
	}
}

// A roster import waits while any other season's import holds the lock,
// so the newest-season check can't go stale between seasons.
func TestRosterImportsWaitAcrossSeasons(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()

	holder, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Rollback(ctx) }()
	// Stands in for another season's import in progress.
	if _, err := holder.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('pwhfl.rosters'))`); err != nil {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	if _, err := Rosters(short, twoTeams(), st, 5, Options{}, quietLogger()); err == nil {
		t.Fatal("import ran while another import held the lock")
	}
	if err := holder.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := Rosters(ctx, twoTeams(), st, 5, Options{}, quietLogger()); err != nil {
		t.Fatalf("import after the lock was released: %v", err)
	}
}

// A player no newer roster lists may have been added from a box score
// (import-games), so an older season's roster still corrects her name.
func TestOlderSeasonNamesPlayerFromBoxScore(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	newer := twoTeams()
	mtl := newer.rosters[3]
	gone := mtl.Players[0] // not on the newer roster
	mtl.Players = mtl.Players[1:]
	newer.rosters[3] = mtl
	if _, err := Rosters(ctx, newer, st, 11, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	// As import-games would add her: box-score name only.
	if _, err := pool.Exec(ctx, `INSERT INTO players (id, first_name, last_name) VALUES ($1, 'B.', 'Boxscore')`,
		int(gone.ID)); err != nil {
		t.Fatal(err)
	}
	if _, err := Rosters(ctx, oldNames(), st, 5, Options{}, quietLogger()); err != nil {
		t.Fatal(err)
	}
	var first, last string
	if err := pool.QueryRow(ctx, `SELECT first_name, last_name FROM players WHERE id = $1`, int(gone.ID)).
		Scan(&first, &last); err != nil {
		t.Fatal(err)
	}
	if first != string(gone.FirstName) || last != string(gone.LastName) {
		t.Errorf("box-score name kept: got %q %q, want %q %q", first, last, gone.FirstName, gone.LastName)
	}
}
