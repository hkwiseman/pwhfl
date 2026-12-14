// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// PlayerBio is a player's details plus their newest roster spot. Season,
// TeamCode, TeamName, Jersey and Position are empty when the player has
// no roster spot in any season.
type PlayerBio struct {
	ID        int
	FirstName string
	LastName  string
	Shoots    *string
	Catches   *string
	Birthdate *time.Time
	HeightIn  *int

	Season   int
	TeamCode string
	TeamName string
	Jersey   string
	Position string
	Rookie   bool
}

// GameResult is the game a line came from, seen from the player's team.
type GameResult struct {
	Home          bool
	OpponentCode  string
	TeamGoals     int // official score, so a shootout win counts one extra goal
	OpponentGoals int
	Overtime      bool // true for shootouts too
	Shootout      bool
}

// SkaterLogLine is one of a skater's saved games with its result.
type SkaterLogLine struct {
	SkaterLine
	GameResult
}

// GoalieLogLine is one of a goalie's saved games with its result.
type GoalieLogLine struct {
	GoalieLine
	GameResult
	ShotsAgainst int
	Seconds      int
}

// PlayerProfile is everything the player page shows.
type PlayerProfile struct {
	Bio     PlayerBio
	Seasons []int // seasons with saved games, newest first
	Season  int   // the season Skater and Goalie are from; 0 when she has no games
	Skater  []SkaterLogLine
	Goalie  []GoalieLogLine
}

// PlayerProfile reads a player's details and their games in one season,
// all from one snapshot. A seasonID of 0 means the newest season she has
// games in. It returns ErrNotFound when there is no such player; a player
// with no games in the season gets empty game lists.
func (st *Store) PlayerProfile(ctx context.Context, id, seasonID int) (PlayerProfile, error) {
	var out PlayerProfile
	err := pgx.BeginTxFunc(ctx, st.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var err error
		if out.Bio, err = playerBio(ctx, tx, id); err != nil {
			return err
		}
		if out.Seasons, err = playerGameSeasons(ctx, tx, id); err != nil {
			return err
		}
		out.Season = seasonID
		if seasonID == 0 {
			if len(out.Seasons) == 0 {
				return nil
			}
			out.Season = out.Seasons[0]
		}
		if out.Skater, err = playerSkaterGames(ctx, tx, id, out.Season); err != nil {
			return err
		}
		out.Goalie, err = playerGoalieGames(ctx, tx, id, out.Season)
		return err
	})
	return out, err
}

func playerBio(ctx context.Context, tx pgx.Tx, id int) (PlayerBio, error) {
	var b PlayerBio
	var height *int16
	var season *int
	var code, name, jersey, position *string
	var rookie *bool
	err := tx.QueryRow(ctx, `
		SELECT p.id, p.first_name, p.last_name, p.shoots, p.catches, p.birthdate, p.height_in,
		       r.season_id, t.code, t.name, r.jersey, r.position, r.rookie
		FROM players p
		LEFT JOIN LATERAL (
			SELECT * FROM roster_spots rs WHERE rs.player_id = p.id
			ORDER BY rs.season_id DESC LIMIT 1
		) r ON true
		LEFT JOIN teams t ON t.id = r.team_id
		WHERE p.id = $1`, id).
		Scan(&b.ID, &b.FirstName, &b.LastName, &b.Shoots, &b.Catches, &b.Birthdate, &height,
			&season, &code, &name, &jersey, &position, &rookie)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNotFound
	}
	if err != nil {
		return b, fmt.Errorf("reading player %d: %w", id, err)
	}
	if height != nil {
		h := int(*height)
		b.HeightIn = &h
	}
	if season != nil {
		b.Season = *season
		b.TeamCode, b.TeamName, b.Jersey, b.Position, b.Rookie = *code, *name, *jersey, *position, *rookie
	}
	return b, nil
}

func playerGameSeasons(ctx context.Context, tx pgx.Tx, id int) ([]int, error) {
	rows, err := tx.Query(ctx, `
		SELECT DISTINCT g.season_id FROM games g
		WHERE g.id IN (SELECT game_id FROM skater_games WHERE player_id = $1
		               UNION SELECT game_id FROM goalie_games WHERE player_id = $1)
		ORDER BY g.season_id DESC`, id)
	if err != nil {
		return nil, fmt.Errorf("listing player %d seasons: %w", id, err)
	}
	seasons, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return nil, fmt.Errorf("listing player %d seasons: %w", id, err)
	}
	return seasons, nil
}

// resultColumns picks out the GameResult for the line's team. The query
// must alias games as g and the line's table as x.
const resultColumns = `
	x.team_id = g.home_team_id,
	o.code,
	CASE WHEN x.team_id = g.home_team_id THEN g.home_goals ELSE g.visitor_goals END,
	CASE WHEN x.team_id = g.home_team_id THEN g.visitor_goals ELSE g.home_goals END,
	g.overtime, g.shootout`

const opponentJoin = `
	JOIN teams o ON o.id = CASE WHEN x.team_id = g.home_team_id THEN g.visitor_team_id ELSE g.home_team_id END`

// playerSkaterGames returns a skater's saved games in a season, oldest
// first.
func playerSkaterGames(ctx context.Context, tx pgx.Tx, id, seasonID int) ([]SkaterLogLine, error) {
	rows, err := tx.Query(ctx, `
		SELECT g.id, g.start_at, x.player_id, p.first_name, p.last_name, t.code, x.position,
		       x.goals, x.assists, x.pp_goals, x.pp_assists, x.sh_goals, x.sh_assists,
		       x.shots, x.hits, x.blocked_shots, x.penalty_minutes, x.faceoff_wins,`+resultColumns+`
		FROM skater_games x
		JOIN games g ON g.id = x.game_id
		JOIN players p ON p.id = x.player_id
		JOIN teams t ON t.id = x.team_id`+opponentJoin+`
		WHERE x.player_id = $1 AND g.season_id = $2
		ORDER BY g.start_at, g.id`, id, seasonID)
	if err != nil {
		return nil, fmt.Errorf("reading player %d skater games: %w", id, err)
	}
	games, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (SkaterLogLine, error) {
		var s SkaterLogLine
		l, g := &s.SkaterLine, &s.GameResult
		err := r.Scan(&l.GameID, &l.StartAt, &l.PlayerID, &l.FirstName, &l.LastName, &l.TeamCode, &l.Position,
			&l.Goals, &l.Assists, &l.PowerPlayGoals, &l.PowerPlayAssists, &l.ShortHandedGoals, &l.ShortHandedAssists,
			&l.Shots, &l.Hits, &l.BlockedShots, &l.PenaltyMinutes, &l.FaceoffWins,
			&g.Home, &g.OpponentCode, &g.TeamGoals, &g.OpponentGoals, &g.Overtime, &g.Shootout)
		return s, err
	})
	if err != nil {
		return nil, fmt.Errorf("reading player %d skater games: %w", id, err)
	}
	return games, nil
}

// playerGoalieGames returns a goalie's saved games in a season, oldest
// first.
func playerGoalieGames(ctx context.Context, tx pgx.Tx, id, seasonID int) ([]GoalieLogLine, error) {
	rows, err := tx.Query(ctx, `
		SELECT g.id, g.start_at, x.player_id, p.first_name, p.last_name, t.code,
		       x.started, x.saves, x.goals_against, COALESCE(x.decision, ''), x.shutout,
		       x.goals, x.assists, x.penalty_minutes, x.shots_against, x.seconds,`+resultColumns+`
		FROM goalie_games x
		JOIN games g ON g.id = x.game_id
		JOIN players p ON p.id = x.player_id
		JOIN teams t ON t.id = x.team_id`+opponentJoin+`
		WHERE x.player_id = $1 AND g.season_id = $2
		ORDER BY g.start_at, g.id`, id, seasonID)
	if err != nil {
		return nil, fmt.Errorf("reading player %d goalie games: %w", id, err)
	}
	games, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (GoalieLogLine, error) {
		var s GoalieLogLine
		l, g := &s.GoalieLine, &s.GameResult
		err := r.Scan(&l.GameID, &l.StartAt, &l.PlayerID, &l.FirstName, &l.LastName, &l.TeamCode,
			&l.Started, &l.Saves, &l.GoalsAgainst, &l.Decision, &l.Shutout,
			&l.Goals, &l.Assists, &l.PenaltyMinutes, &s.ShotsAgainst, &s.Seconds,
			&g.Home, &g.OpponentCode, &g.TeamGoals, &g.OpponentGoals, &g.Overtime, &g.Shootout)
		return s, err
	})
	if err != nil {
		return nil, fmt.Errorf("reading player %d goalie games: %w", id, err)
	}
	return games, nil
}
