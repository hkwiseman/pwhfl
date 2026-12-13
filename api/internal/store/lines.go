// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// SkaterLine is one skater's saved game, with what's needed to show and
// score it. Fantasy points are worked out by the caller (see the scoring
// package), never stored.
type SkaterLine struct {
	GameID    int
	StartAt   time.Time
	PlayerID  int
	FirstName string
	LastName  string
	TeamCode  string // team she played for in this game
	Position  string // as listed for this game

	Goals              int
	Assists            int
	PowerPlayGoals     int
	PowerPlayAssists   int
	ShortHandedGoals   int
	ShortHandedAssists int
	Shots              int
	Hits               int
	BlockedShots       int
	PenaltyMinutes     int
	FaceoffWins        int
}

// GoalieLine is one goalie's saved game (all stints together).
type GoalieLine struct {
	GameID    int
	StartAt   time.Time
	PlayerID  int
	FirstName string
	LastName  string
	TeamCode  string

	Started        bool
	Saves          int
	GoalsAgainst   int
	Decision       string // a Decision constant, or "" for none
	Shutout        bool
	Goals          int
	Assists        int
	PenaltyMinutes int
}

// LatestGameSeason returns the highest season ID with at least one saved
// game, or ErrNotFound when no games are saved.
func (st *Store) LatestGameSeason(ctx context.Context) (int, error) {
	var season *int
	if err := st.pool.QueryRow(ctx, `SELECT max(season_id) FROM games`).Scan(&season); err != nil {
		return 0, fmt.Errorf("finding latest season with games: %w", err)
	}
	if season == nil {
		return 0, ErrNotFound
	}
	return *season, nil
}

// SeasonLines is every skater and goalie game line of one season.
type SeasonLines struct {
	Skaters []SkaterLine
	Goalies []GoalieLine
}

// SeasonLines reads a season's skater and goalie lines from one read-only
// snapshot, so an import that commits between the two reads can't mix
// old skater lines with new goalie lines.
func (st *Store) SeasonLines(ctx context.Context, seasonID int) (SeasonLines, error) {
	var out SeasonLines
	err := pgx.BeginTxFunc(ctx, st.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var err error
		if out.Skaters, err = skaterLines(ctx, tx, seasonID); err != nil {
			return err
		}
		out.Goalies, err = goalieLines(ctx, tx, seasonID)
		return err
	})
	return out, err
}

// querier is what the line reads need: the pool or a transaction.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// SkaterLines returns every skater game line of a season, ordered by
// player, then game start.
func (st *Store) SkaterLines(ctx context.Context, seasonID int) ([]SkaterLine, error) {
	return skaterLines(ctx, st.pool, seasonID)
}

func skaterLines(ctx context.Context, q querier, seasonID int) ([]SkaterLine, error) {
	rows, err := q.Query(ctx, `
		SELECT g.id, g.start_at, s.player_id, p.first_name, p.last_name, t.code, s.position,
		       s.goals, s.assists, s.pp_goals, s.pp_assists, s.sh_goals, s.sh_assists,
		       s.shots, s.hits, s.blocked_shots, s.penalty_minutes, s.faceoff_wins
		FROM skater_games s
		JOIN games g ON g.id = s.game_id
		JOIN players p ON p.id = s.player_id
		JOIN teams t ON t.id = s.team_id
		WHERE g.season_id = $1
		ORDER BY s.player_id, g.start_at, g.id`, seasonID)
	if err != nil {
		return nil, fmt.Errorf("reading skater lines: %w", err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (SkaterLine, error) {
		var l SkaterLine
		err := r.Scan(&l.GameID, &l.StartAt, &l.PlayerID, &l.FirstName, &l.LastName, &l.TeamCode, &l.Position,
			&l.Goals, &l.Assists, &l.PowerPlayGoals, &l.PowerPlayAssists, &l.ShortHandedGoals, &l.ShortHandedAssists,
			&l.Shots, &l.Hits, &l.BlockedShots, &l.PenaltyMinutes, &l.FaceoffWins)
		return l, err
	})
}

// GoalieLines returns every goalie game line of a season, ordered by
// player, then game start.
func (st *Store) GoalieLines(ctx context.Context, seasonID int) ([]GoalieLine, error) {
	return goalieLines(ctx, st.pool, seasonID)
}

func goalieLines(ctx context.Context, q querier, seasonID int) ([]GoalieLine, error) {
	rows, err := q.Query(ctx, `
		SELECT g.id, g.start_at, gg.player_id, p.first_name, p.last_name, t.code,
		       gg.started, gg.saves, gg.goals_against, COALESCE(gg.decision, ''), gg.shutout,
		       gg.goals, gg.assists, gg.penalty_minutes
		FROM goalie_games gg
		JOIN games g ON g.id = gg.game_id
		JOIN players p ON p.id = gg.player_id
		JOIN teams t ON t.id = gg.team_id
		WHERE g.season_id = $1
		ORDER BY gg.player_id, g.start_at, g.id`, seasonID)
	if err != nil {
		return nil, fmt.Errorf("reading goalie lines: %w", err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (GoalieLine, error) {
		var l GoalieLine
		err := r.Scan(&l.GameID, &l.StartAt, &l.PlayerID, &l.FirstName, &l.LastName, &l.TeamCode,
			&l.Started, &l.Saves, &l.GoalsAgainst, &l.Decision, &l.Shutout,
			&l.Goals, &l.Assists, &l.PenaltyMinutes)
		return l, err
	})
}
