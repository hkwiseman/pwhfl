// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package store reads and writes the app's Postgres tables. Queries are
// plain SQL run through pgx; each exported function is one task.
package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store wraps the connection pool.
type Store struct {
	pool *pgxpool.Pool
}

// New returns a Store that uses pool.
func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Team is a row of teams plus that season's conference.
type Team struct {
	ID         int
	Code       string
	Name       string
	City       string
	Nickname   string
	Conference string
}

// Player is a player and their spot on a team for one season. Shoots,
// Catches, Birthdate and HeightIn are nil when the feed doesn't say.
type Player struct {
	ID        int
	FirstName string
	LastName  string
	Shoots    *string
	Catches   *string
	Birthdate *time.Time
	HeightIn  *int

	TeamID   int
	Jersey   string
	Position string
	Rookie   bool
	Active   bool
}

// Staff is a coach or manager's job on a team for one season. A person
// with two jobs on the same team appears twice.
type Staff struct {
	ID        int
	FirstName string
	LastName  string
	TeamID    int
	Role      string
}

// SeasonRosters is everything the import knows about one season.
type SeasonRosters struct {
	SeasonID int
	Teams    []Team
	Players  []Player
	Staff    []Staff

	// AllowBigChanges saves the import even when it removes a team, leaves
	// a team without a staff role, or costs a team more than
	// MaxPlayersLostPerTeam players. Use it after checking the changes are
	// real, not a partial feed response.
	AllowBigChanges bool
}

// ErrEmptySeason is returned when asked to save a season with no teams or
// no players, which would wipe the season's rosters.
var ErrEmptySeason = errors.New("store: refusing to save a season with no teams or players")

// ReplaceSeasonRosters makes the database match s for s.SeasonID, in one
// transaction: teams, players and staff are inserted or updated by ID (a
// player detail the feed left blank never erases one we already have), and
// roster spots and staff jobs for that season that are not in s are
// removed. Other seasons' roster spots and staff jobs are not touched, but
// team, player and staff rows are shared by every season, so their details
// (names, heights) always show the last import that filled them in,
// whichever season it was. If anything fails, nothing changes.
//
// It returns how the import differs from what was saved. When those
// changes are big (see Changes.Big) and s.AllowBigChanges is false, it
// saves nothing and returns the changes with an ErrBigChange error, so
// a partial feed response can't quietly wipe part of a season.
func (st *Store) ReplaceSeasonRosters(ctx context.Context, s SeasonRosters) (Changes, error) {
	if len(s.Teams) == 0 || len(s.Players) == 0 {
		return Changes{}, ErrEmptySeason
	}
	var changes Changes
	err := pgx.BeginFunc(ctx, st.pool, func(tx pgx.Tx) error {
		// One import per season at a time: a second run waits here until
		// the first commits, so the saved season is always one whole
		// snapshot, never a mix of two. The lock ends with the transaction.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('pwhfl.season_rosters'), $1)`, s.SeasonID); err != nil {
			return fmt.Errorf("locking season %d: %w", s.SeasonID, err)
		}

		saved, err := loadSavedSeason(ctx, tx, s.SeasonID)
		if err != nil {
			return err
		}
		changes = diffSeason(saved, s)
		if reasons := changes.Big(); len(reasons) > 0 && !s.AllowBigChanges {
			return fmt.Errorf("%w in season %d: %s", ErrBigChange, s.SeasonID, strings.Join(reasons, "; "))
		}

		// Teams and the season's team list.
		for _, t := range s.Teams {
			if _, err := tx.Exec(ctx, `
				INSERT INTO teams (id, code, name, city, nickname)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (id) DO UPDATE SET
					code = EXCLUDED.code, name = EXCLUDED.name, city = EXCLUDED.city,
					nickname = EXCLUDED.nickname, updated_at = now()
				WHERE (teams.code, teams.name, teams.city, teams.nickname)
					IS DISTINCT FROM (EXCLUDED.code, EXCLUDED.name, EXCLUDED.city, EXCLUDED.nickname)`,
				t.ID, t.Code, t.Name, t.City, t.Nickname); err != nil {
				return fmt.Errorf("saving team %d (%s): %w", t.ID, t.Code, err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO season_teams (season_id, team_id, conference)
				VALUES ($1, $2, $3)
				ON CONFLICT (season_id, team_id) DO UPDATE SET conference = EXCLUDED.conference`,
				s.SeasonID, t.ID, t.Conference); err != nil {
				return fmt.Errorf("saving season team %d: %w", t.ID, err)
			}
		}

		// Clear the season's roster spots and staff jobs first, so players
		// and coaches who left are gone, then add back everyone listed. A
		// team that left the league keeps its row in teams for history.
		if _, err := tx.Exec(ctx, `DELETE FROM roster_spots WHERE season_id = $1`, s.SeasonID); err != nil {
			return fmt.Errorf("clearing roster spots: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM team_staff WHERE season_id = $1`, s.SeasonID); err != nil {
			return fmt.Errorf("clearing staff jobs: %w", err)
		}
		teamIDs := make([]int, 0, len(s.Teams))
		for _, t := range s.Teams {
			teamIDs = append(teamIDs, t.ID)
		}
		// Only reachable for a team the import doesn't list, which the
		// big-change check refuses unless AllowBigChanges is set.
		if _, err := tx.Exec(ctx, `
			DELETE FROM season_teams WHERE season_id = $1 AND NOT (team_id = ANY($2))`,
			s.SeasonID, teamIDs); err != nil {
			return fmt.Errorf("clearing teams that left: %w", err)
		}

		for _, p := range s.Players {
			if _, err := tx.Exec(ctx, `
				INSERT INTO players (id, first_name, last_name, shoots, catches, birthdate, height_in)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
				ON CONFLICT (id) DO UPDATE SET
					first_name = COALESCE(NULLIF(EXCLUDED.first_name, ''), players.first_name),
					last_name = EXCLUDED.last_name,
					shoots = COALESCE(EXCLUDED.shoots, players.shoots),
					catches = COALESCE(EXCLUDED.catches, players.catches),
					birthdate = COALESCE(EXCLUDED.birthdate, players.birthdate),
					height_in = COALESCE(EXCLUDED.height_in, players.height_in),
					updated_at = now()
				WHERE (players.first_name, players.last_name, players.shoots, players.catches,
				       players.birthdate, players.height_in)
					IS DISTINCT FROM (COALESCE(NULLIF(EXCLUDED.first_name, ''), players.first_name), EXCLUDED.last_name,
					       COALESCE(EXCLUDED.shoots, players.shoots), COALESCE(EXCLUDED.catches, players.catches),
					       COALESCE(EXCLUDED.birthdate, players.birthdate), COALESCE(EXCLUDED.height_in, players.height_in))`,
				p.ID, p.FirstName, p.LastName, p.Shoots, p.Catches, p.Birthdate, p.HeightIn); err != nil {
				return fmt.Errorf("saving player %d: %w", p.ID, err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO roster_spots (season_id, player_id, team_id, jersey, position, rookie, active)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				s.SeasonID, p.ID, p.TeamID, p.Jersey, p.Position, p.Rookie, p.Active); err != nil {
				return fmt.Errorf("saving roster spot for player %d: %w", p.ID, err)
			}
		}

		for _, m := range s.Staff {
			if _, err := tx.Exec(ctx, `
				INSERT INTO staff (id, first_name, last_name)
				VALUES ($1, $2, $3)
				ON CONFLICT (id) DO UPDATE SET
					first_name = COALESCE(NULLIF(EXCLUDED.first_name, ''), staff.first_name),
					last_name = COALESCE(NULLIF(EXCLUDED.last_name, ''), staff.last_name),
					updated_at = now()
				WHERE (staff.first_name, staff.last_name)
					IS DISTINCT FROM (COALESCE(NULLIF(EXCLUDED.first_name, ''), staff.first_name),
					                  COALESCE(NULLIF(EXCLUDED.last_name, ''), staff.last_name))`,
				m.ID, m.FirstName, m.LastName); err != nil {
				return fmt.Errorf("saving staff %d: %w", m.ID, err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO team_staff (season_id, team_id, staff_id, role)
				VALUES ($1, $2, $3, $4)`,
				s.SeasonID, m.TeamID, m.ID, m.Role); err != nil {
				return fmt.Errorf("saving staff job for %d: %w", m.ID, err)
			}
		}
		return nil
	})
	return changes, err
}
