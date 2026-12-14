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
//	api import-schedule -season 11  # load every game on the schedule, played or not (rosters first)
//	api fetch-news                  # read every enabled news feed once
//	api news-sources                # list news sources and their status
//	api enable-source -slug pwhl -permission "who agreed, when" [-teasers]
//	api disable-source -slug pwhl   # stop showing a source at once
//	api add-youtube-source -slug pwhl-youtube -name "PWHL" -channel UC... -home https://www.youtube.com/@...
//
// For a past season with mid-season moves, run import-rosters, then
// import-games, then import-rosters again: players the feed lists on two
// teams are left off until their games are saved, then placed on the team
// of their last game (see importer.Placement).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hkwiseman/pwhfl/api/internal/config"
	"github.com/hkwiseman/pwhfl/api/internal/db"
	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/importer"
	"github.com/hkwiseman/pwhfl/api/internal/news"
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
	case os.Args[1] == "import-schedule":
		err = importSchedule(ctx, logger, os.Args[2:])
	case os.Args[1] == "fetch-news":
		err = fetchNews(ctx, logger, os.Args[2:])
	case os.Args[1] == "news-sources":
		err = newsSources(ctx, logger, os.Args[2:])
	case os.Args[1] == "enable-source":
		err = enableSource(ctx, logger, os.Args[2:])
	case os.Args[1] == "disable-source":
		err = disableSource(ctx, logger, os.Args[2:])
	case os.Args[1] == "add-youtube-source":
		err = addYouTubeSource(ctx, logger, os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q (try: import-rosters, import-games, verify-games, import-schedule, fetch-news, news-sources, enable-source, disable-source)", os.Args[1])
		err = fmt.Errorf("unknown command %q (try: import-rosters, import-games, verify-games, import-schedule, fetch-news)", os.Args[1])
		err = fmt.Errorf("unknown command %q (try: import-rosters, import-games, verify-games, fetch-news, news-sources, enable-source, disable-source)", os.Args[1])
		err = fmt.Errorf("unknown command %q (try: import-rosters, import-games, verify-games, fetch-news, news-sources, enable-source, disable-source, add-youtube-source)", os.Args[1])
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

// importSchedule loads every game on one season's schedule, played or
// not. The season's rosters must be imported first. Safe to re-run.
func importSchedule(ctx context.Context, logger *slog.Logger, args []string) error {
	flags := flag.NewFlagSet("import-schedule", flag.ContinueOnError)
	season := flags.Int("season", 0, "feed season ID, for example 11 for the 2026-27 regular season")
	allowDrops := flags.String("allow-drops", "",
		"comma-separated game IDs that may be removed (the ones a refused run listed); any other missing game still stops the import")
	if err := flags.Parse(args); err != nil {
		return err
	}
	drops, err := parseIDs(*allowDrops)
	if *season <= 0 || flags.NArg() > 0 || err != nil {
		return errors.New("usage: api import-schedule -season ID [-allow-drops ID,ID,...]")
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
	sum, err := importer.Schedule(ctx, client, store.New(pool), *season, drops)
	if err != nil {
		// Nothing was saved, so the changes are only what this run found.
		for _, id := range sum.Changes.Dropped {
			logger.Warn("not saved: game no longer on the schedule", "game_id", id)
		}
		if errors.Is(err, store.ErrScheduleDrops) {
			logger.Error("nothing was saved; if the games listed above really were cancelled, run again with -allow-drops and exactly those IDs")
		}
		return fmt.Errorf("importing season %d schedule: %w", *season, err)
	}
	for _, id := range sum.Changes.Dropped {
		logger.Info("removed game no longer on the schedule", "game_id", id)
	}
	for _, id := range sum.Changes.Moved {
		logger.Info("saved new start time", "game_id", id)
	}
	logger.Info("imported schedule", "season", *season, "games", sum.Games, "final", sum.Final,
		"added", len(sum.Changes.Added), "dropped", len(sum.Changes.Dropped),
		"new_finals", len(sum.Changes.NewFinals), "moved", len(sum.Changes.Moved))
	return nil
}

// parseIDs reads a comma-separated list of positive game IDs ("" is none).
func parseIDs(s string) ([]int, error) {
	var ids []int
	for part := range strings.SplitSeq(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.Atoi(part)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("%q is not a game ID", part)
		}
		ids = append(ids, id)
	}
	return ids, nil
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

// fetchNews reads every enabled news feed once and saves new items.
// Sources that are switched off are never contacted.
func fetchNews(ctx context.Context, logger *slog.Logger, args []string) error {
	if len(args) > 0 {
		return errors.New("usage: api fetch-news")
	}
	cfg, pool, err := connect(ctx, logger, true)
	if err != nil {
		return err
	}
	defer pool.Close()
	sum, err := news.FetchAll(ctx, store.New(pool), newsFetcher(cfg), logger)
	if err != nil {
		return fmt.Errorf("fetching news: %w", err)
	}
	logger.Info("news fetch done", "sources", sum.Sources, "failed", sum.Failed, "added", sum.Added, "purged", sum.Purged)
	return nil
}

// newsSources prints every news source with its status.
func newsSources(ctx context.Context, logger *slog.Logger, args []string) error {
	if len(args) > 0 {
		return errors.New("usage: api news-sources")
	}
	_, pool, err := connect(ctx, logger, true)
	if err != nil {
		return err
	}
	defer pool.Close()
	sources, err := store.New(pool).NewsSources(ctx)
	if err != nil {
		return err
	}
	for _, s := range sources {
		logger.Info("news source", "slug", s.Slug, "name", s.Name, "kind", s.Kind, "enabled", s.Enabled,
			"teasers", s.TeasersAllowed, "permission", s.PermissionNote, "last_fetched_at", s.LastFetchedAt,
			"last_error", s.LastError)
	}
	return nil
}

// enableSource switches a news source on. A permission note saying who
// agreed, and when, is required.
func enableSource(ctx context.Context, logger *slog.Logger, args []string) error {
	flags := flag.NewFlagSet("enable-source", flag.ContinueOnError)
	slug := flags.String("slug", "", "source slug, from api news-sources")
	note := flags.String("permission", "", `who gave permission and when, for example "Jane Doe, editor, email 2026-12-14"`)
	teasers := flags.Bool("teasers", false, "also show the feed's short excerpt under each headline")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *slug == "" || flags.NArg() > 0 {
		return errors.New(`usage: api enable-source -slug SLUG -permission "who agreed, when" [-teasers]`)
	}
	_, pool, err := connect(ctx, logger, true)
	if err != nil {
		return err
	}
	defer pool.Close()
	st := store.New(pool)
	if err := st.EnableNewsSource(ctx, *slug, *note); err != nil {
		return err
	}
	if err := st.SetNewsTeasers(ctx, *slug, *teasers); err != nil {
		return err
	}
	logger.Info("news source enabled", "slug", *slug, "teasers", *teasers)
	return nil
}

// disableSource switches a news source off. Its items stop showing on the
// next request; nothing is deleted.
func disableSource(ctx context.Context, logger *slog.Logger, args []string) error {
	flags := flag.NewFlagSet("disable-source", flag.ContinueOnError)
	slug := flags.String("slug", "", "source slug, from api news-sources")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *slug == "" || flags.NArg() > 0 {
		return errors.New("usage: api disable-source -slug SLUG")
	}
	_, pool, err := connect(ctx, logger, true)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := store.New(pool).DisableNewsSource(ctx, *slug); err != nil {
		return err
	}
	logger.Info("news source disabled", "slug", *slug)
	return nil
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
		Handler:           server.NewRouter(server.Deps{DB: pool, Rosters: st, Leaders: st, News: st, Logger: logger}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if cfg.NewsPollInterval > 0 {
		go news.Poll(ctx, store.New(pool), newsFetcher(cfg), cfg.NewsPollInterval, logger)
	} else {
		logger.Info("news polling is off (NEWS_POLL_INTERVAL=off)")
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

// newsFetcher reads RSS feeds and, when YOUTUBE_API_KEY is set, YouTube.
func newsFetcher(cfg config.Config) news.Fetcher {
	return news.Fetcher{YouTube: news.YouTube{Key: cfg.YouTubeAPIKey}}
}

// addYouTubeSource adds a YouTube channel as a news source, switched off.
// Copy the channel ID (UC...) from the channel's About page; handles like
// @thepwhl are refused.
func addYouTubeSource(ctx context.Context, logger *slog.Logger, args []string) error {
	flags := flag.NewFlagSet("add-youtube-source", flag.ContinueOnError)
	slug := flags.String("slug", "", "short lowercase name, for example pwhl-youtube")
	name := flags.String("name", "", "name shown on the news page, for example PWHL")
	channel := flags.String("channel", "", "YouTube channel ID: UC followed by 22 characters")
	home := flags.String("home", "", "channel page, https://www.youtube.com/@...")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *slug == "" || *name == "" || *channel == "" || *home == "" || flags.NArg() > 0 {
		return errors.New("usage: api add-youtube-source -slug SLUG -name NAME -channel CHANNEL_ID -home CHANNEL_URL")
	}
	_, pool, err := connect(ctx, logger, true)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := store.New(pool).AddYouTubeSource(ctx, *slug, *name, *channel, *home); err != nil {
		return err
	}
	logger.Info("YouTube source added, switched off; enable it with enable-source", "slug", *slug)
	return nil
}
