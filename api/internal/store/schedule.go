// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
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

// ErrScheduleDrops is returned when an import would remove saved games and
// dropping wasn't allowed. Nothing is saved.
var ErrScheduleDrops = errors.New("store: the schedule no longer lists some saved games")

// ErrEmptySchedule is returned when asked to save a season with no games,
// which would wipe its schedule.
var ErrEmptySchedule = errors.New("store: refusing to save an empty schedule")

// ReplaceSeasonSchedule makes schedule_games match games for seasonID, in
// one transaction: games are inserted or updated by ID, and saved games of
// that season that games doesn't list are removed. Every team must already
// be in that season's season_teams (import the rosters first).
//
// Removing saved games is refused with ErrScheduleDrops, and nothing is
// saved, unless allowDrops is true: a feed response that is missing games
// is likelier than real cancellations. The changes are returned either way.
func (st *Store) ReplaceSeasonSchedule(ctx context.Context, seasonID int, games []ScheduleGame, allowDrops bool) (ScheduleChanges, error) {
	var ch ScheduleChanges
	if len(games) == 0 {
		return ch, ErrEmptySchedule
	}
	err := pgx.BeginFunc(ctx, st.pool, func(tx pgx.Tx) error {
		ch = ScheduleChanges{}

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
		if len(ch.Dropped) > 0 && !allowDrops {
			return fmt.Errorf("%w: %v", ErrScheduleDrops, ch.Dropped)
		}

		if len(ch.Dropped) > 0 {
			if _, err := tx.Exec(ctx, `DELETE FROM schedule_games WHERE id = ANY($1)`, ch.Dropped); err != nil {
				return fmt.Errorf("removing dropped games: %w", err)
			}
		}
		for _, g := range games {
			if _, err := tx.Exec(ctx, `
				INSERT INTO schedule_games (id, season_id, start_at, time_tbd, home_team_id, visitor_team_id,
					home_goals, visitor_goals, status, status_text, started, final, overtime, shootout,
					game_type, venue)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
				ON CONFLICT (id) DO UPDATE SET
					season_id = EXCLUDED.season_id, start_at = EXCLUDED.start_at, time_tbd = EXCLUDED.time_tbd,
					home_team_id = EXCLUDED.home_team_id, visitor_team_id = EXCLUDED.visitor_team_id,
					home_goals = EXCLUDED.home_goals, visitor_goals = EXCLUDED.visitor_goals,
					status = EXCLUDED.status, status_text = EXCLUDED.status_text,
					started = EXCLUDED.started, final = EXCLUDED.final,
					overtime = EXCLUDED.overtime, shootout = EXCLUDED.shootout,
					game_type = EXCLUDED.game_type, venue = EXCLUDED.venue, imported_at = now()`,
				g.ID, g.SeasonID, g.StartAt, g.TimeTBD, g.HomeTeamID, g.VisitorTeamID,
				g.HomeGoals, g.VisitorGoals, g.Status, g.StatusText, g.Started, g.Final, g.Overtime, g.Shootout,
				g.GameType, g.Venue); err != nil {
				return fmt.Errorf("saving schedule game %d: %w", g.ID, err)
			}
		}
		return nil
	})
	return ch, err
}

// SeasonSchedule returns a season's saved schedule in start order (ties by
// game ID).
func (st *Store) SeasonSchedule(ctx context.Context, seasonID int) ([]ScheduleGame, error) {
	rows, err := st.pool.Query(ctx, `
		SELECT id, season_id, start_at, time_tbd, home_team_id, visitor_team_id,
		       home_goals, visitor_goals, status, status_text, started, final, overtime, shootout,
		       game_type, venue
		FROM schedule_games WHERE season_id = $1
		ORDER BY start_at, id`, seasonID)
	if err != nil {
		return nil, fmt.Errorf("reading season %d schedule: %w", seasonID, err)
	}
	games, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ScheduleGame, error) {
		var g ScheduleGame
		err := r.Scan(&g.ID, &g.SeasonID, &g.StartAt, &g.TimeTBD, &g.HomeTeamID, &g.VisitorTeamID,
			&g.HomeGoals, &g.VisitorGoals, &g.Status, &g.StatusText, &g.Started, &g.Final, &g.Overtime, &g.Shootout,
			&g.GameType, &g.Venue)
		return g, err
	})
	if err != nil {
		return nil, fmt.Errorf("reading season %d schedule: %w", seasonID, err)
	}
	return games, nil
}
