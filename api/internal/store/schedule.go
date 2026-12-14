// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ScheduleGame is one game on a season's schedule, played or not.
type ScheduleGame struct {
	ID            int
	SeasonID      int
	StartAt       time.Time
	TimeTBD       bool // only the date is known
	HomeTeamID    int
	VisitorTeamID int
	HomeGoals     int // score so far; 0-0 before the game starts
	VisitorGoals  int
	Status        int    // feed status: 1 scheduled, 2 in progress, 4 final
	StatusText    string // "Final OT", "7:00 pm EST", "TBD"
	Started       bool
	Final         bool
	Overtime      bool
	Shootout      bool
	GameType      string // "Regular Season", "Takeover Tour" or ""
	Venue         string
}

// ScheduleChanges says how a schedule import differs from what was saved.
type ScheduleChanges struct {
	Added     []int // game IDs new to the schedule
	Dropped   []int // saved game IDs the import no longer lists
	NewFinals []int // games that became final with this import
	Moved     []int // games whose start time or TBD flag changed
}

// ErrScheduleDrops is returned when an import would remove saved games
// that weren't approved for removal. Nothing is saved.
var ErrScheduleDrops = errors.New("store: the schedule no longer lists some saved games")

// ErrOtherSeasonGame is returned when an import lists a game ID that is
// saved under a different season. Nothing is saved.
var ErrOtherSeasonGame = errors.New("store: a game ID is already saved under another season")

// scheduleLockKey namespaces the per-season advisory lock that serializes
// schedule replacements ("SCHD").
const scheduleLockKey = 0x53434844

// ErrEmptySchedule is returned when asked to save a season with no games,
// which would wipe its schedule.
var ErrEmptySchedule = errors.New("store: refusing to save an empty schedule")

// ReplaceSeasonSchedule makes schedule_games match games for seasonID, in
// one transaction: games are inserted or updated by ID, and saved games of
// that season that games doesn't list are removed. Every team must already
// be in that season's season_teams (import the rosters first).
//
// Removing saved games is refused with ErrScheduleDrops, and nothing is
// saved, unless every game it would remove is in allowDrops: a feed
// response that is missing games is likelier than real cancellations, and
// approving the exact IDs means a later, different response can't remove
// games nobody reviewed. A game ID saved under another season is refused
// with ErrOtherSeasonGame. The changes are returned either way, but they
// were only saved when the error is nil.
//
// Replacements of the same season run one at a time (a transaction-scoped
// advisory lock), so two imports can't each save part of a schedule.
func (st *Store) ReplaceSeasonSchedule(ctx context.Context, seasonID int, games []ScheduleGame, allowDrops []int) (ScheduleChanges, error) {
	var ch ScheduleChanges
	if len(games) == 0 {
		return ch, ErrEmptySchedule
	}
	err := pgx.BeginFunc(ctx, st.pool, func(tx pgx.Tx) error {
		ch = ScheduleChanges{}

		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1, $2)`, scheduleLockKey, seasonID); err != nil {
			return fmt.Errorf("locking season %d schedule: %w", seasonID, err)
		}

		teams := map[int]bool{}
		rows, err := tx.Query(ctx, `SELECT team_id FROM season_teams WHERE season_id = $1`, seasonID)
		if err != nil {
			return fmt.Errorf("reading season %d teams: %w", seasonID, err)
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[int])
		if err != nil {
			return fmt.Errorf("reading season %d teams: %w", seasonID, err)
		}
		for _, id := range ids {
			teams[id] = true
		}

		type savedGame struct {
			start   time.Time
			tbd     bool
			final   bool
			present bool
		}
		saved := map[int]*savedGame{}
		rows, err = tx.Query(ctx, `SELECT id, start_at, time_tbd, final FROM schedule_games WHERE season_id = $1`, seasonID)
		if err != nil {
			return fmt.Errorf("reading saved schedule: %w", err)
		}
		var (
			id    int
			start time.Time
			tbd   bool
			final bool
		)
		if _, err := pgx.ForEachRow(rows, []any{&id, &start, &tbd, &final}, func() error {
			saved[id] = &savedGame{start: start, tbd: tbd, final: final}
			return nil
		}); err != nil {
			return fmt.Errorf("reading saved schedule: %w", err)
		}

		gameIDs := make([]int, 0, len(games))
		for _, g := range games {
			gameIDs = append(gameIDs, g.ID)
		}
		rows, err = tx.Query(ctx, `
			SELECT id, season_id FROM schedule_games WHERE id = ANY($1) AND season_id <> $2 ORDER BY id`, gameIDs, seasonID)
		if err != nil {
			return fmt.Errorf("checking game seasons: %w", err)
		}
		var otherID, otherSeason int
		var others []string
		if _, err := pgx.ForEachRow(rows, []any{&otherID, &otherSeason}, func() error {
			others = append(others, fmt.Sprintf("game %d is saved under season %d", otherID, otherSeason))
			return nil
		}); err != nil {
			return fmt.Errorf("checking game seasons: %w", err)
		}
		if len(others) > 0 {
			return fmt.Errorf("%w: %s", ErrOtherSeasonGame, strings.Join(others, "; "))
		}

		seen := map[int]bool{}
		for _, g := range games {
			switch {
			case g.SeasonID != seasonID:
				return fmt.Errorf("store: game %d is from season %d, not %d", g.ID, g.SeasonID, seasonID)
			case seen[g.ID]:
				return fmt.Errorf("store: game %d is listed twice", g.ID)
			case !teams[g.HomeTeamID] || !teams[g.VisitorTeamID]:
				return fmt.Errorf("game %d (season %d, teams %d and %d): %w", g.ID, seasonID, g.HomeTeamID, g.VisitorTeamID, ErrSeasonNotImported)
			}
			seen[g.ID] = true
			if s, ok := saved[g.ID]; ok {
				s.present = true
				if !s.start.Equal(g.StartAt) || s.tbd != g.TimeTBD {
					ch.Moved = append(ch.Moved, g.ID)
				}
				if g.Final && !s.final {
					ch.NewFinals = append(ch.NewFinals, g.ID)
				}
			} else {
				ch.Added = append(ch.Added, g.ID)
				if g.Final {
					ch.NewFinals = append(ch.NewFinals, g.ID)
				}
			}
		}
		for id, s := range saved {
			if !s.present {
				ch.Dropped = append(ch.Dropped, id)
			}
		}
		for _, l := range [][]int{ch.Added, ch.Dropped, ch.NewFinals, ch.Moved} {
			slices.Sort(l)
		}
		var unapproved []int
		for _, id := range ch.Dropped {
			if !slices.Contains(allowDrops, id) {
				unapproved = append(unapproved, id)
			}
		}
		if len(unapproved) > 0 {
			return fmt.Errorf("%w: %v", ErrScheduleDrops, unapproved)
		}

		if len(ch.Dropped) > 0 {
			if _, err := tx.Exec(ctx, `DELETE FROM schedule_games WHERE season_id = $1 AND id = ANY($2)`, seasonID, ch.Dropped); err != nil {
				return fmt.Errorf("removing dropped games: %w", err)
			}
		}
		for _, g := range games {
			// The WHERE keeps another season's row untouched even when that
			// season's import committed it after the check above (the locks
			// are per season). Zero rows then means the ID belongs elsewhere.
			tag, err := tx.Exec(ctx, `
				INSERT INTO schedule_games (id, season_id, start_at, time_tbd, home_team_id, visitor_team_id,
					home_goals, visitor_goals, status, status_text, started, final, overtime, shootout,
					game_type, venue)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
				ON CONFLICT (id) DO UPDATE SET
					start_at = EXCLUDED.start_at, time_tbd = EXCLUDED.time_tbd,
					home_team_id = EXCLUDED.home_team_id, visitor_team_id = EXCLUDED.visitor_team_id,
					home_goals = EXCLUDED.home_goals, visitor_goals = EXCLUDED.visitor_goals,
					status = EXCLUDED.status, status_text = EXCLUDED.status_text,
					started = EXCLUDED.started, final = EXCLUDED.final,
					overtime = EXCLUDED.overtime, shootout = EXCLUDED.shootout,
					game_type = EXCLUDED.game_type, venue = EXCLUDED.venue, imported_at = now()
				WHERE schedule_games.season_id = EXCLUDED.season_id`,
				g.ID, g.SeasonID, g.StartAt, g.TimeTBD, g.HomeTeamID, g.VisitorTeamID,
				g.HomeGoals, g.VisitorGoals, g.Status, g.StatusText, g.Started, g.Final, g.Overtime, g.Shootout,
				g.GameType, g.Venue)
			if err != nil {
				return fmt.Errorf("saving schedule game %d: %w", g.ID, err)
			}
			if tag.RowsAffected() == 0 {
				return fmt.Errorf("%w: game %d was saved under another season during this import", ErrOtherSeasonGame, g.ID)
			}
		}
		return nil
	})
	return ch, err
}

// SeasonSchedule returns a season's saved schedule in start order (ties by
// game ID).
func (st *Store) SeasonSchedule(ctx context.Context, seasonID int) ([]ScheduleGame, error) {
	games, err := scheduleGames(ctx, st.pool, seasonID)
	if err != nil {
		return nil, fmt.Errorf("reading season %d schedule: %w", seasonID, err)
	}
	return games, nil
}

func scheduleGames(ctx context.Context, q querier, seasonID int) ([]ScheduleGame, error) {
	rows, err := q.Query(ctx, `
		SELECT id, season_id, start_at, time_tbd, home_team_id, visitor_team_id,
		       home_goals, visitor_goals, status, status_text, started, final, overtime, shootout,
		       game_type, venue
		FROM schedule_games WHERE season_id = $1
		ORDER BY start_at, id`, seasonID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (ScheduleGame, error) {
		var g ScheduleGame
		err := r.Scan(&g.ID, &g.SeasonID, &g.StartAt, &g.TimeTBD, &g.HomeTeamID, &g.VisitorTeamID,
			&g.HomeGoals, &g.VisitorGoals, &g.Status, &g.StatusText, &g.Started, &g.Final, &g.Overtime, &g.Shootout,
			&g.GameType, &g.Venue)
		return g, err
	})
}

// ScheduleView is a season's schedule with every team it needs, read
// together so that a result and its teams' conferences always match.
type ScheduleView struct {
	// Teams are the season's teams, sorted by name, plus any team that
	// has a saved game but was later dropped from the season by a roster
	// correction (with Conference ""), so no saved result goes missing.
	Teams []Team
	Games []ScheduleGame // in start order, ties by game ID
}

// SeasonScheduleView reads a season's teams and schedule from one
// database snapshot.
func (st *Store) SeasonScheduleView(ctx context.Context, seasonID int) (ScheduleView, error) {
	var v ScheduleView
	err := pgx.BeginTxFunc(ctx, st.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT t.id, t.code, t.name, t.city, t.nickname, coalesce(s.conference, '')
			FROM teams t
			LEFT JOIN season_teams s ON s.team_id = t.id AND s.season_id = $1
			WHERE s.team_id IS NOT NULL
			   OR t.id IN (SELECT home_team_id FROM schedule_games WHERE season_id = $1
			               UNION SELECT visitor_team_id FROM schedule_games WHERE season_id = $1)
			ORDER BY t.name, t.id`, seasonID)
		if err != nil {
			return err
		}
		v.Teams, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Team, error) {
			var t Team
			err := r.Scan(&t.ID, &t.Code, &t.Name, &t.City, &t.Nickname, &t.Conference)
			return t, err
		})
		if err != nil {
			return err
		}
		v.Games, err = scheduleGames(ctx, tx, seasonID)
		return err
	})
	if err != nil {
		return ScheduleView{}, fmt.Errorf("reading season %d schedule: %w", seasonID, err)
	}
	return v, nil
}

// LatestScheduleSeason returns the newest season with a saved schedule,
// or ErrNotFound when there is none. A season whose rosters are imported
// but whose schedule isn't yet doesn't count.
func (st *Store) LatestScheduleSeason(ctx context.Context) (int, error) {
	var season *int
	if err := st.pool.QueryRow(ctx, `SELECT max(season_id) FROM schedule_games`).Scan(&season); err != nil {
		return 0, fmt.Errorf("finding latest schedule season: %w", err)
	}
	if season == nil {
		return 0, ErrNotFound
	}
	return *season, nil
}
