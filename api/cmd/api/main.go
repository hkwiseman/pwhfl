// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Command api is the PWHL Fantasy HTTP API.
//
// It reads its settings from the environment (see internal/config), connects
// to Postgres, applies any pending migrations, and serves HTTP until it receives SIGINT or SIGTERM, at which
// point it stops accepting requests and lets in-flight ones finish.
//
// Run with a command name to do a one-off job instead of serving:
//
//	api import-rosters -season 11   # load teams, players and coaches from the feed
//	api import-games -season 8      # load every final game's box score (rosters first)
//	api verify-games -season 8      # compare the saved games with the feed's season totals
//	api backtest-projections -target 8 -history 5,1   # how well the projections would have done
//
// For a past season with mid-season moves, run import-rosters, then
// import-games, then import-rosters again: players the feed lists on two
// teams are left off until their games are saved, then placed on the team
// of their last game (see importer.Placement).
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hkwiseman/pwhfl/api/internal/config"
	"github.com/hkwiseman/pwhfl/api/internal/db"
	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/importer"
	"github.com/hkwiseman/pwhfl/api/internal/leaders"
	"github.com/hkwiseman/pwhfl/api/internal/projections"
	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/server"
	"github.com/hkwiseman/pwhfl/api/internal/store"
	"github.com/hkwiseman/pwhfl/api/migrations"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Cancel ctx when Docker (SIGTERM) or Ctrl-C (SIGINT) asks us to stop.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	var err error
	switch {
	case len(os.Args) < 2:
		err = serve(ctx, logger)
	case os.Args[1] == "import-rosters":
		err = importRosters(ctx, logger, os.Args[2:])
	case os.Args[1] == "import-games":
		err = importGames(ctx, logger, os.Args[2:])
	case os.Args[1] == "verify-games":
		err = verifyGames(ctx, logger, os.Args[2:])
	case os.Args[1] == "backtest-projections":
		err = backtestProjections(ctx, logger, os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q (try: import-rosters, import-games, verify-games, backtest-projections)", os.Args[1])
	}
	stop()
	if err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

// connect loads config, opens the Postgres pool and, when migrate is true,
// applies any pending migrations. The caller closes the pool.
func connect(ctx context.Context, logger *slog.Logger, migrate bool) (config.Config, *pgxpool.Pool, error) {
	cfg, err := config.FromEnv()
	if err != nil {
		return cfg, nil, fmt.Errorf("loading config: %w", err)
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return cfg, nil, err
	}
	if !migrate {
		return cfg, pool, nil
	}
	// Bring the schema up to date first. If this fails the API exits, and
	// Docker restarts it once Postgres is ready.
	if err := db.Migrate(ctx, pool, migrations.FS, logger); err != nil {
		pool.Close()
		return cfg, nil, err
	}
	return cfg, pool, nil
}

// importRosters loads one season's teams, players and coaches from the
// feed. Safe to re-run: it updates rows in place.
func importRosters(ctx context.Context, logger *slog.Logger, args []string) error {
	flags := flag.NewFlagSet("import-rosters", flag.ContinueOnError)
	season := flags.Int("season", 0, "feed season ID, for example 11 for the 2026-27 regular season")
	allowBig := flags.Bool("allow-big-changes", false,
		fmt.Sprintf("save even if a team is removed, loses a staff role, or loses more than %d players", store.MaxPlayersLostPerTeam))
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *season <= 0 || flags.NArg() > 0 {
		return errors.New("usage: api import-rosters -season ID [-allow-big-changes]")
	}

	cfg, pool, err := connect(ctx, logger, true)
	if err != nil {
		return err
	}
	defer pool.Close()

	client, err := feed.New(feed.Config{BaseURL: cfg.FeedURL, Key: cfg.FeedKey, Logger: logger})
	if err != nil {
		return fmt.Errorf("PWHL_FEED_URL and PWHL_FEED_KEY must be set to import: %w", err)
	}
	sum, err := importer.Rosters(ctx, client, store.New(pool), *season, importer.Options{AllowBigChanges: *allowBig}, logger)
	logChanges(logger, sum.Changes)
	if errors.Is(err, store.ErrBigChange) {
		logger.Error("nothing was saved; if the changes listed above are real, run again with -allow-big-changes")
	}
	if err != nil {
		return fmt.Errorf("importing season %d rosters: %w", *season, err)
	}
	logger.Info("imported rosters", "season", *season, "teams", sum.Teams, "players", sum.Players, "staff_jobs", sum.Staff,
		"added", len(sum.Changes.Added), "dropped", len(sum.Changes.Dropped), "moved", len(sum.Changes.Moved))
	return nil
}

// importGames loads every final game of one season, with each player's
// line. The season's rosters must be imported first. Safe to re-run: a
// game saved before is replaced.
func importGames(ctx context.Context, logger *slog.Logger, args []string) error {
	flags := flag.NewFlagSet("import-games", flag.ContinueOnError)
	season := flags.Int("season", 0, "feed season ID, for example 8 for the 2025-26 regular season")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *season <= 0 || flags.NArg() > 0 {
		return errors.New("usage: api import-games -season ID")
	}

	cfg, pool, err := connect(ctx, logger, true)
	if err != nil {
		return err
	}
	defer pool.Close()

	client, err := feed.New(feed.Config{BaseURL: cfg.FeedURL, Key: cfg.FeedKey, Logger: logger})
	if err != nil {
		return fmt.Errorf("PWHL_FEED_URL and PWHL_FEED_KEY must be set to import: %w", err)
	}
	sum, err := importer.Games(ctx, client, store.New(pool), *season, logger)
	logger.Info("games import", "season", *season, "scheduled", sum.Scheduled, "not_final", sum.NotFinal,
		"saved", sum.Saved, "players_added", len(sum.AddedPlayers), "warnings", len(sum.Warnings))
	if err != nil {
		return fmt.Errorf("importing season %d games (%d saved before the error; re-running is safe): %w", *season, sum.Saved, err)
	}
	return nil
}

// verifyGames adds up each player's saved games for a season and compares
// every stat with the feed's season totals. Each difference is logged; any
// difference (other than ice time, which the feed only has approximately)
// makes the command fail.
func verifyGames(ctx context.Context, logger *slog.Logger, args []string) error {
	flags := flag.NewFlagSet("verify-games", flag.ContinueOnError)
	season := flags.Int("season", 0, "feed season ID, for example 8 for the 2025-26 regular season")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *season <= 0 || flags.NArg() > 0 {
		return errors.New("usage: api verify-games -season ID")
	}

	// Verifying only reads, so it never changes the schema; run
	// import-games (or start the API) first.
	cfg, pool, err := connect(ctx, logger, false)
	if err != nil {
		return err
	}
	defer pool.Close()

	client, err := feed.New(feed.Config{BaseURL: cfg.FeedURL, Key: cfg.FeedKey, Logger: logger})
	if err != nil {
		return fmt.Errorf("PWHL_FEED_URL and PWHL_FEED_KEY must be set to verify: %w", err)
	}
	r, err := importer.Verify(ctx, client, store.New(pool), *season)
	if err != nil {
		return err
	}
	for _, m := range r.Mismatches {
		logger.Warn("mismatch", "player_id", m.PlayerID, "name", m.Name, "team_id", m.TeamID,
			"stat", m.Stat, "ours", m.Ours, "feed", m.Feed)
	}
	for _, m := range r.IceTime {
		logger.Info("ice time differs", "player_id", m.PlayerID, "name", m.Name,
			"ours_s", m.Ours, "feed_s", m.Feed, "diff_s", m.Ours-m.Feed)
	}
	for _, m := range r.Shootout {
		logger.Info("shootout stat differs", "player_id", m.PlayerID, "name", m.Name,
			"stat", m.Stat, "ours", m.Ours, "feed", m.Feed)
	}
	for _, m := range r.UncheckedSplits {
		logger.Info("team split not checked", "player_id", m.PlayerID, "name", m.Name, "team_id", m.TeamID,
			"stat", m.Stat, "ours", m.Ours, "feed", m.Feed)
	}
	logger.Info("verified season", "season", *season, "games", r.Games, "skaters", r.SkatersChecked,
		"goalies", r.GoaliesChecked, "stats_compared", r.StatsChecked, "mismatches", len(r.Mismatches),
		"ice_time_differences", len(r.IceTime), "shootout_differences", len(r.Shootout), "unchecked_team_splits", len(r.UncheckedSplits))
	if !r.OK() {
		return fmt.Errorf("%d stats differ from the feed's season totals (listed above)", len(r.Mismatches))
	}
	return nil
}

// backtestProjections projects a past season from the seasons before it
// and logs the error per position group, next to the naive guess "same as
// last season". With -grid it tries a range of regression strengths.
func backtestProjections(ctx context.Context, logger *slog.Logger, args []string) error {
	flags := flag.NewFlagSet("backtest-projections", flag.ContinueOnError)
	target := flags.Int("target", 0, "season to project, for example 8 for 2025-26")
	historyFlag := flags.String("history", "", "earlier seasons, most recent first, for example 5,1")
	minGP := flags.Int("min-gp", 10, "only check players with at least this many games in the target season")
	grid := flags.Bool("grid", false, "try several values of K, KShots and KGoalie")
	if err := flags.Parse(args); err != nil {
		return err
	}
	usage := errors.New("usage: api backtest-projections -target ID -history ID[,ID...] [-min-gp N] [-grid]")
	if *target <= 0 || flags.NArg() > 0 {
		return usage
	}
	history, err := parseHistory(*historyFlag, *target)
	if err != nil {
		return fmt.Errorf("%w\n%w", err, usage)
	}

	_, pool, err := connect(ctx, logger, false)
	if err != nil {
		return err
	}
	defer pool.Close()
	st := store.New(pool)
	s := scoring.Default()
	load := func(id int) (projections.Season, seasonSpan, error) {
		l, err := st.SeasonLines(ctx, id)
		if err != nil {
			return projections.Season{}, seasonSpan{}, err
		}
		span, ok := spanOf(id, l)
		if !ok {
			return projections.Season{}, seasonSpan{}, fmt.Errorf("season %d has no saved games", id)
		}
		return projections.Season{ID: id, Skaters: leaders.Skaters(s, l.Skaters), Goalies: leaders.Goalies(s, l.Goalies)}, span, nil
	}
	actual, targetSpan, err := load(*target)
	if err != nil {
		return err
	}
	var past []projections.Season
	var spans []seasonSpan
	for _, id := range history {
		season, span, err := load(id)
		if err != nil {
			return err
		}
		past = append(past, season)
		spans = append(spans, span)
	}
	if err := checkChronology(targetSpan, spans); err != nil {
		return err
	}

	params := []projections.Params{projections.DefaultParams()}
	if *grid {
		params = nil
		// Weights are most recent season first. 10,1,1 is close to "last
		// season only" without dropping players whose history is older.
		for _, w := range [][]float64{{3, 2, 1}, {5, 2, 1}, {1, 1, 1}, {10, 1, 1}} {
			for _, k := range []float64{0, 10, 20, 30, 45, 60, 90} {
				for _, ks := range []float64{0, 75, 150, 300, 600} {
					p := projections.DefaultParams()
					p.Weights = w
					p.K, p.KShots, p.KGoalie = k, ks, k
					params = append(params, p)
				}
			}
		}
	}
	for _, p := range params {
		res := projections.Backtest(s, p, past, actual, *minGP)
		if len(res.Rows) == 0 {
			return fmt.Errorf("no player in season %d has %d or more games: nothing to check", *target, *minGP)
		}
		for _, g := range []projections.Group{projections.Forwards, projections.Defenders, projections.Goalies} {
			r := res.Groups[g]
			logger.Info("backtest", "group", string(g), "k", p.K, "k_shots", p.KShots, "weights", p.Weights,
				"players", r.Players, "returning", r.Returning, "model_mae", metric(r.Returning, r.ModelMAE),
				"last_season_mae", metric(r.Returning, r.LastSeasonMAE), "model_bias", metric(r.Returning, r.ModelBias),
				"last_season_bias", metric(r.Returning, r.LastSeasonBias),
				"history_older_only", r.ReturningOther, "rookies", r.Rookies,
				"rookie_mae", metric(r.Rookies, r.RookieMAE), "rookie_bias", metric(r.Rookies, r.RookieBias))
		}
		if !*grid {
			logMisses(logger, res.Rows, actual)
		}
	}
	return nil
}

// logMisses prints the ten largest misses per group, to see what the
// method gets wrong.
func logMisses(logger *slog.Logger, rows []projections.BacktestRow, actual projections.Season) {
	names := map[int]string{}
	for _, x := range actual.Skaters {
		names[x.ID] = x.FirstName + " " + x.LastName
	}
	for _, x := range actual.Goalies {
		names[x.ID] = x.FirstName + " " + x.LastName
	}
	sorted := slices.Clone(rows)
	slices.SortStableFunc(sorted, func(a, b projections.BacktestRow) int {
		return cmp.Compare(math.Abs(b.Projected-b.Actual), math.Abs(a.Projected-a.Actual))
	})
	shown := map[projections.Group]int{}
	for _, r := range sorted {
		if shown[r.Group] == 10 {
			continue
		}
		shown[r.Group]++
		logger.Info("miss", "group", string(r.Group), "player_id", r.ID, "name", names[r.ID], "estimate", r.Estimate, "rookie", r.Rookie,
			"projected", round3(r.Projected), "actual", round3(r.Actual), "diff", round3(r.Projected-r.Actual))
	}
}

func round3(x float64) float64 { return math.Round(x*1000) / 1000 }

// metric is an average over n players, or "n/a" when there were none, so
// an empty group doesn't read as a perfect score of 0.
func metric(n int, x float64) any {
	if n == 0 {
		return "n/a"
	}
	return round3(x)
}

// maxAddedToList keeps a season's first import (where everyone is new)
// from printing hundreds of lines.
const maxAddedToList = 20

// logChanges prints one line per roster change so an import can be checked
// at a glance.
func logChanges(logger *slog.Logger, c store.Changes) {
	for _, code := range c.TeamsDropped {
		logger.Warn("team removed", "team", code)
	}
	for _, g := range c.StaffGaps {
		logger.Warn("staff role left empty", "team", g.Team, "role", g.Role)
	}
	for _, p := range c.Dropped {
		logger.Info("player dropped", "id", p.ID, "name", p.Name, "from", p.From)
	}
	for _, p := range c.Moved {
		logger.Info("player moved", "id", p.ID, "name", p.Name, "from", p.From, "to", p.To)
	}
	if len(c.Added) > maxAddedToList {
		logger.Info("players added", "count", len(c.Added))
		return
	}
	for _, p := range c.Added {
		logger.Info("player added", "id", p.ID, "name", p.Name, "to", p.To)
	}
}

// serve runs the HTTP API until ctx is cancelled.
func serve(ctx context.Context, logger *slog.Logger) error {
	cfg, pool, err := connect(ctx, logger, true)
	if err != nil {
		return err
	}
	defer pool.Close()
	st := store.New(pool)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           server.NewRouter(server.Deps{DB: pool, Rosters: st, Leaders: st, Projections: st, Logger: logger}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("api listening", "port", cfg.Port)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutting down: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
