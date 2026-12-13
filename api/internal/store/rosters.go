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
// removed. Other seasons' roster spots and staff jobs are not touched.
//
// Team, player and staff rows are shared by every season, so they keep
// the newest season's details: importing an older season (one below the
// newest season saved) never renames a team or coach, renames a player
// only when no newer season's roster lists her (her name may then have
// come from a box score), and only fills in player details that are
// still missing (birthdate, height, shoots, catches). Otherwise 2024's "PWHL Boston" would replace "Boston
// Fleet", and a player's old name would come back. If anything fails,
// nothing changes.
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
		// One roster import at a time, for any season: a second run waits
		// here until the first commits. That keeps each saved season one
		// whole snapshot, and keeps the newest-season check below from
		// going stale while another season's import writes the shared
		// team, player and staff rows. The lock ends with the transaction.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('pwhfl.rosters'))`); err != nil {
			return fmt.Errorf("locking roster imports: %w", err)
		}

		saved, err := loadSavedSeason(ctx, tx, s.SeasonID)
		if err != nil {
			return err
		}
		var newest int
		if err := tx.QueryRow(ctx, `SELECT COALESCE(max(season_id), 0) FROM season_teams`).Scan(&newest); err != nil {
			return fmt.Errorf("finding the newest saved season: %w", err)
		}
		older := s.SeasonID < newest

		changes = diffSeason(saved, s)
		if reasons := changes.Big(); len(reasons) > 0 && !s.AllowBigChanges {
			return fmt.Errorf("%w in season %d: %s", ErrBigChange, s.SeasonID, strings.Join(reasons, "; "))
		}

		// Teams and the season's team list.
		for _, t := range s.Teams {
			if _, err := tx.Exec(ctx, teamSQL(older),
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
			args := []any{p.ID, p.FirstName, p.LastName, p.Shoots, p.Catches, p.Birthdate, p.HeightIn}
			if older {
				args = append(args, s.SeasonID)
			}
			if _, err := tx.Exec(ctx, playerSQL(older), args...); err != nil {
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
			if _, err := tx.Exec(ctx, staffSQL(older),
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

// ErrNotFound is returned when a requested row doesn't exist.
var ErrNotFound = errors.New("store: not found")

// LatestSeason returns the highest season ID that has teams saved, or
// ErrNotFound when nothing has been imported yet.
func (st *Store) LatestSeason(ctx context.Context) (int, error) {
	var season *int
	if err := st.pool.QueryRow(ctx, `SELECT max(season_id) FROM season_teams`).Scan(&season); err != nil {
		return 0, fmt.Errorf("finding latest season: %w", err)
	}
	if season == nil {
		return 0, ErrNotFound
	}
	return *season, nil
}

// Teams lists a season's teams, sorted by name.
func (st *Store) Teams(ctx context.Context, seasonID int) ([]Team, error) {
	rows, err := st.pool.Query(ctx, `
		SELECT t.id, t.code, t.name, t.city, t.nickname, s.conference
		FROM season_teams s JOIN teams t ON t.id = s.team_id
		WHERE s.season_id = $1
		ORDER BY t.name`, seasonID)
	if err != nil {
		return nil, fmt.Errorf("listing teams: %w", err)
	}
	teams, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Team, error) {
		var t Team
		err := r.Scan(&t.ID, &t.Code, &t.Name, &t.City, &t.Nickname, &t.Conference)
		return t, err
	})
	if err != nil {
		return nil, fmt.Errorf("listing teams: %w", err)
	}
	return teams, nil
}

// TeamRoster is one team's players and staff for a season.
type TeamRoster struct {
	Team    Team
	Players []Player // sorted by jersey number, then last name
	Staff   []Staff  // sorted by role, then last name
}

// Roster returns a team's roster for a season, finding the team by its
// code (case-insensitive). It returns ErrNotFound when that team didn't
// play in that season.
func (st *Store) Roster(ctx context.Context, seasonID int, code string) (TeamRoster, error) {
	var out TeamRoster
	// One read-only snapshot, so an import that commits partway through
	// can't mix the old players with the new staff.
	err := pgx.BeginTxFunc(ctx, st.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var err error
		out, err = readRoster(ctx, tx, seasonID, code)
		return err
	})
	return out, err
}

func readRoster(ctx context.Context, tx pgx.Tx, seasonID int, code string) (TeamRoster, error) {
	var out TeamRoster
	t := &out.Team
	err := tx.QueryRow(ctx, `
		SELECT t.id, t.code, t.name, t.city, t.nickname, s.conference
		FROM season_teams s JOIN teams t ON t.id = s.team_id
		WHERE s.season_id = $1 AND upper(t.code) = upper($2)`, seasonID, code).
		Scan(&t.ID, &t.Code, &t.Name, &t.City, &t.Nickname, &t.Conference)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrNotFound
	}
	if err != nil {
		return out, fmt.Errorf("finding team %q: %w", code, err)
	}

	// Jerseys are text so "00" and "0" stay different. Sort them as
	// numbers (with "00" after "0"), and put anything non-numeric last.
	// Only up to 9 digits are cast, so a strange value can't overflow an
	// integer; longer ones sort with the non-numeric ones.
	rows, err := tx.Query(ctx, `
		SELECT p.id, p.first_name, p.last_name, p.shoots, p.catches, p.birthdate, p.height_in,
		       r.team_id, r.jersey, r.position, r.rookie, r.active
		FROM roster_spots r JOIN players p ON p.id = r.player_id
		WHERE r.season_id = $1 AND r.team_id = $2
		ORDER BY CASE WHEN r.jersey ~ '^[0-9]{1,9}$' THEN r.jersey::integer END NULLS LAST,
		         length(r.jersey), p.last_name, p.first_name, p.id`, seasonID, t.ID)
	if err != nil {
		return out, fmt.Errorf("listing %s players: %w", t.Code, err)
	}
	out.Players, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Player, error) {
		var p Player
		var height *int16
		err := r.Scan(&p.ID, &p.FirstName, &p.LastName, &p.Shoots, &p.Catches, &p.Birthdate, &height,
			&p.TeamID, &p.Jersey, &p.Position, &p.Rookie, &p.Active)
		if height != nil {
			h := int(*height)
			p.HeightIn = &h
		}
		return p, err
	})
	if err != nil {
		return out, fmt.Errorf("listing %s players: %w", t.Code, err)
	}

	rows, err = tx.Query(ctx, `
		SELECT s.id, s.first_name, s.last_name, ts.team_id, ts.role
		FROM team_staff ts JOIN staff s ON s.id = ts.staff_id
		WHERE ts.season_id = $1 AND ts.team_id = $2
		ORDER BY ts.role, s.last_name, s.first_name`, seasonID, t.ID)
	if err != nil {
		return out, fmt.Errorf("listing %s staff: %w", t.Code, err)
	}
	out.Staff, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Staff, error) {
		var m Staff
		err := r.Scan(&m.ID, &m.FirstName, &m.LastName, &m.TeamID, &m.Role)
		return m, err
	})
	if err != nil {
		return out, fmt.Errorf("listing %s staff: %w", t.Code, err)
	}
	return out, nil
}

// The upserts for shared rows. A newer (or the newest) season updates
// them; an older season only adds rows we don't have and, for players,
// fills in details that are still missing (and names no newer roster
// gave). See ReplaceSeasonRosters.

func teamSQL(older bool) string {
	if older {
		return `
			INSERT INTO teams (id, code, name, city, nickname)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (id) DO NOTHING`
	}
	return `
			INSERT INTO teams (id, code, name, city, nickname)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (id) DO UPDATE SET
				code = EXCLUDED.code, name = EXCLUDED.name, city = EXCLUDED.city,
				nickname = EXCLUDED.nickname, updated_at = now()
			WHERE (teams.code, teams.name, teams.city, teams.nickname)
				IS DISTINCT FROM (EXCLUDED.code, EXCLUDED.name, EXCLUDED.city, EXCLUDED.nickname)`
}

func playerSQL(older bool) string {
	if older {
		// $8 is the season being imported. A name is kept when a newer
		// season's roster has her (that roster named her); otherwise the
		// name may have come from a box score, so this roster's name wins.
		const named = `EXISTS (SELECT 1 FROM roster_spots r WHERE r.player_id = players.id AND r.season_id > $8)`
		return `
			INSERT INTO players (id, first_name, last_name, shoots, catches, birthdate, height_in)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (id) DO UPDATE SET
				first_name = CASE WHEN ` + named + ` THEN players.first_name
					ELSE COALESCE(NULLIF(EXCLUDED.first_name, ''), players.first_name) END,
				last_name = CASE WHEN ` + named + ` THEN players.last_name ELSE EXCLUDED.last_name END,
				shoots = COALESCE(players.shoots, EXCLUDED.shoots),
				catches = COALESCE(players.catches, EXCLUDED.catches),
				birthdate = COALESCE(players.birthdate, EXCLUDED.birthdate),
				height_in = COALESCE(players.height_in, EXCLUDED.height_in),
				updated_at = now()
			WHERE (players.shoots IS NULL AND EXCLUDED.shoots IS NOT NULL)
				OR (players.catches IS NULL AND EXCLUDED.catches IS NOT NULL)
				OR (players.birthdate IS NULL AND EXCLUDED.birthdate IS NOT NULL)
				OR (players.height_in IS NULL AND EXCLUDED.height_in IS NOT NULL)
				OR (NOT ` + named + ` AND (
					(EXCLUDED.first_name <> '' AND players.first_name IS DISTINCT FROM EXCLUDED.first_name)
					OR players.last_name IS DISTINCT FROM EXCLUDED.last_name))`
	}
	return `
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
				       COALESCE(EXCLUDED.birthdate, players.birthdate), COALESCE(EXCLUDED.height_in, players.height_in))`
}

func staffSQL(older bool) string {
	if older {
		return `
			INSERT INTO staff (id, first_name, last_name)
			VALUES ($1, $2, $3)
			ON CONFLICT (id) DO NOTHING`
	}
	return `
			INSERT INTO staff (id, first_name, last_name)
			VALUES ($1, $2, $3)
			ON CONFLICT (id) DO UPDATE SET
				first_name = COALESCE(NULLIF(EXCLUDED.first_name, ''), staff.first_name),
				last_name = COALESCE(NULLIF(EXCLUDED.last_name, ''), staff.last_name),
				updated_at = now()
			WHERE (staff.first_name, staff.last_name)
				IS DISTINCT FROM (COALESCE(NULLIF(EXCLUDED.first_name, ''), staff.first_name),
				                  COALESCE(NULLIF(EXCLUDED.last_name, ''), staff.last_name))`
}
