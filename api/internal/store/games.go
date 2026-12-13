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

// Game is one final game with every player's line.
type Game struct {
	ID            int
	SeasonID      int
	StartAt       time.Time
	HomeTeamID    int
	VisitorTeamID int
	HomeGoals     int
	VisitorGoals  int
	Overtime      bool
	Shootout      bool
	Skaters       []SkaterGame
	Goalies       []GoalieGame // goalies who played; dressed backups are left out
}

// SkaterGame is one skater's stats in one game.
type SkaterGame struct {
	PlayerID int
	// FirstName and LastName are only used to add a player the roster
	// import never saw (for example someone released before the season's
	// rosters were read). Existing player rows are left alone.
	FirstName string
	LastName  string
	TeamID    int
	Position  string
	Jersey    string

	Goals              int
	Assists            int
	PowerPlayGoals     int
	PowerPlayAssists   int
	ShortHandedGoals   int
	ShortHandedAssists int
	GameWinningGoals   int
	Shots              int
	Hits               int
	BlockedShots       int
	PenaltyMinutes     int
	PlusMinus          int
	FaceoffWins        int
	FaceoffAttempts    int
	IceTimeSeconds     *int // nil when the feed has none
}

// Goalie decisions, as stored in goalie_games.decision.
const (
	DecisionWin          = "W"
	DecisionLoss         = "L"   // regulation loss
	DecisionOTLoss       = "OTL" // overtime loss
	DecisionShootoutLoss = "SOL"
)

// GoalieGame is one goalie's stats in one game, all stints combined.
type GoalieGame struct {
	PlayerID  int
	FirstName string // see SkaterGame.FirstName
	LastName  string
	TeamID    int
	Started   bool
	Seconds   int

	ShotsAgainst int
	Saves        int
	GoalsAgainst int
	Decision     string // one of the Decision constants, or "" for none
	Shutout      bool

	ShootoutSaves        int
	ShootoutGoalsAgainst int
	Goals                int
	Assists              int
	PenaltyMinutes       int
}

// ErrSeasonNotImported is returned when a game's season or teams aren't in
// season_teams yet; the roster import for that season has to run first.
var ErrSeasonNotImported = errors.New("store: the game's season and teams aren't saved; import that season's rosters first")

// ReplaceGame saves g and its player lines in one transaction. A game that
// was saved before has its row updated and its player lines replaced, so
// re-importing is safe. It returns the IDs of players it had to add
// because no roster listed them.
func (st *Store) ReplaceGame(ctx context.Context, g Game) (addedPlayers []int, err error) {
	if len(g.Skaters) == 0 || len(g.Goalies) == 0 {
		return nil, fmt.Errorf("store: refusing to save game %d with no skaters or no goalies", g.ID)
	}
	err = pgx.BeginFunc(ctx, st.pool, func(tx pgx.Tx) error {
		addedPlayers = nil // BeginFunc doesn't retry, but keep the result clean

		var teams int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM season_teams WHERE season_id = $1 AND team_id IN ($2, $3)`,
			g.SeasonID, g.HomeTeamID, g.VisitorTeamID).Scan(&teams); err != nil {
			return fmt.Errorf("checking season %d teams: %w", g.SeasonID, err)
		}
		if teams != 2 {
			return fmt.Errorf("game %d (season %d, teams %d and %d): %w", g.ID, g.SeasonID, g.HomeTeamID, g.VisitorTeamID, ErrSeasonNotImported)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO games (id, season_id, start_at, home_team_id, visitor_team_id,
			                   home_goals, visitor_goals, overtime, shootout)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (id) DO UPDATE SET
				season_id = EXCLUDED.season_id, start_at = EXCLUDED.start_at,
				home_team_id = EXCLUDED.home_team_id, visitor_team_id = EXCLUDED.visitor_team_id,
				home_goals = EXCLUDED.home_goals, visitor_goals = EXCLUDED.visitor_goals,
				overtime = EXCLUDED.overtime, shootout = EXCLUDED.shootout, imported_at = now()`,
			g.ID, g.SeasonID, g.StartAt, g.HomeTeamID, g.VisitorTeamID,
			g.HomeGoals, g.VisitorGoals, g.Overtime, g.Shootout); err != nil {
			return fmt.Errorf("saving game %d: %w", g.ID, err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM skater_games WHERE game_id = $1`, g.ID); err != nil {
			return fmt.Errorf("clearing game %d skaters: %w", g.ID, err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM goalie_games WHERE game_id = $1`, g.ID); err != nil {
			return fmt.Errorf("clearing game %d goalies: %w", g.ID, err)
		}

		ensure := func(id int, first, last string) error {
			tag, err := tx.Exec(ctx, `
				INSERT INTO players (id, first_name, last_name) VALUES ($1, $2, $3)
				ON CONFLICT (id) DO NOTHING`, id, first, last)
			if err != nil {
				return fmt.Errorf("adding player %d: %w", id, err)
			}
			if tag.RowsAffected() == 1 {
				addedPlayers = append(addedPlayers, id)
			}
			return nil
		}

		for _, s := range g.Skaters {
			if err := ensure(s.PlayerID, s.FirstName, s.LastName); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO skater_games (game_id, player_id, team_id, position, jersey,
					goals, assists, pp_goals, pp_assists, sh_goals, sh_assists, gw_goals,
					shots, hits, blocked_shots, penalty_minutes, plus_minus,
					faceoff_wins, faceoff_attempts, toi_seconds)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)`,
				g.ID, s.PlayerID, s.TeamID, s.Position, s.Jersey,
				s.Goals, s.Assists, s.PowerPlayGoals, s.PowerPlayAssists, s.ShortHandedGoals, s.ShortHandedAssists,
				s.GameWinningGoals, s.Shots, s.Hits, s.BlockedShots, s.PenaltyMinutes, s.PlusMinus,
				s.FaceoffWins, s.FaceoffAttempts, s.IceTimeSeconds); err != nil {
				return fmt.Errorf("saving game %d skater %d: %w", g.ID, s.PlayerID, err)
			}
		}
		for _, gl := range g.Goalies {
			if err := ensure(gl.PlayerID, gl.FirstName, gl.LastName); err != nil {
				return err
			}
			var decision *string
			if gl.Decision != "" {
				decision = &gl.Decision
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO goalie_games (game_id, player_id, team_id, started, seconds,
					shots_against, saves, goals_against, decision, shutout,
					shootout_saves, shootout_goals_against, goals, assists, penalty_minutes)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
				g.ID, gl.PlayerID, gl.TeamID, gl.Started, gl.Seconds,
				gl.ShotsAgainst, gl.Saves, gl.GoalsAgainst, decision, gl.Shutout,
				gl.ShootoutSaves, gl.ShootoutGoalsAgainst, gl.Goals, gl.Assists, gl.PenaltyMinutes); err != nil {
				return fmt.Errorf("saving game %d goalie %d: %w", g.ID, gl.PlayerID, err)
			}
		}
		return nil
	})
	return addedPlayers, err
}
