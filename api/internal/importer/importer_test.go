package importer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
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
	season, err := FetchRosters(context.Background(), twoTeams(), 11, quietLogger())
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
		"player on two teams": func(f *fakeFeed) {
			r := f.rosters[6]
			r.Players = append(r.Players, player(31, "Marie-Philip", "Poulin", feed.Center, "29", 6))
			f.rosters[6] = r
		},
		"unknown position":    func(f *fakeFeed) { f.rosters[6].Players[0].Position = "W" },
		"duplicate team code": func(f *fakeFeed) { f.teams[1].Code = "MTL" },
		"no teams":            func(f *fakeFeed) { f.teams = nil },
		"roster fetch fails":  func(f *fakeFeed) { delete(f.rosters, 6) },
	}
	for name, breakIt := range cases {
		t.Run(name, func(t *testing.T) {
			f := twoTeams()
			breakIt(f)
			if _, err := FetchRosters(context.Background(), f, 11, quietLogger()); err == nil {
				t.Error("want an error, got none")
			}
		})
	}
}

func TestFetchRostersSkipsRepeatedStaffJob(t *testing.T) {
	f := twoTeams()
	r := f.rosters[3]
	r.Staff = append(r.Staff, r.Staff[0])
	f.rosters[3] = r
	season, err := FetchRosters(context.Background(), f, 11, quietLogger())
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

	if _, err := Rosters(ctx, twoTeams(), st, 11, quietLogger()); err != nil {
		t.Fatal(err)
	}
	first := snapshot(t, pool)
	if _, err := Rosters(ctx, twoTeams(), st, 11, quietLogger()); err != nil {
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
	if _, err := Rosters(ctx, twoTeams(), st, 11, quietLogger()); err != nil {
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
	if _, err := Rosters(ctx, f, st, 11, quietLogger()); err != nil {
		t.Fatal(err)
	}

	var team int
	var jersey string
	err := pool.QueryRow(ctx, `SELECT team_id, jersey FROM roster_spots WHERE season_id = 11 AND player_id = 33`).Scan(&team, &jersey)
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
	if _, err := Rosters(ctx, twoTeams(), st, 11, quietLogger()); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, pool)

	f := twoTeams()
	f.rosters[6] = feed.Roster{} // a feed hiccup: Toronto comes back empty
	if _, err := Rosters(ctx, f, st, 11, quietLogger()); err == nil {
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
	if _, err := Rosters(ctx, twoTeams(), st, 8, quietLogger()); err != nil {
		t.Fatal(err)
	}
	f := twoTeams()
	f.rosters[6] = feed.Roster{Players: []feed.Player{player(61, "Renata", "Fast", feed.RightDefense, "14", 6)}, Staff: f.rosters[6].Staff}
	if _, err := Rosters(ctx, f, st, 11, quietLogger()); err != nil {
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
	if _, err := Rosters(ctx, twoTeams(), st, 11, quietLogger()); err != nil {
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
	if _, err := Rosters(ctx, f, st, 8, quietLogger()); err != nil {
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

func TestImportRefusesToDropATeam(t *testing.T) {
	pool := dbtest.New(t)
	st := store.New(pool)
	ctx := context.Background()
	if _, err := Rosters(ctx, twoTeams(), st, 11, quietLogger()); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, pool)
	f := twoTeams()
	f.teams = f.teams[:1] // a partial team list: Toronto is missing
	_, err := Rosters(ctx, f, st, 11, quietLogger())
	if !errors.Is(err, store.ErrFewerTeams) {
		t.Fatalf("err = %v, want ErrFewerTeams", err)
	}
	if snapshot(t, pool) != before {
		t.Error("a refused import changed the data")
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
			_, err := Rosters(ctx, f, st, 11, quietLogger())
			errs <- err
		}()
	}
	for range 2 {
		if err := <-errs; err != nil && !errors.Is(err, store.ErrFewerTeams) {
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
	if _, err := Rosters(ctx, twoTeams(), st, 11, quietLogger()); err != nil {
		t.Fatal(err)
	}
	f := twoTeams()
	f.rosters[3].Staff[0].FirstName, f.rosters[3].Staff[0].LastName = "", ""
	if _, err := Rosters(ctx, f, st, 12, quietLogger()); err != nil {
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
