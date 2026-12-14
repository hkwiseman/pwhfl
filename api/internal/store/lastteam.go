// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// LastGameTeams maps each player with a saved game in the season (skater
// or goalie) to the team of her last one.
func (st *Store) LastGameTeams(ctx context.Context, seasonID int) (map[int]int, error) {
	rows, err := st.pool.Query(ctx, `
		SELECT DISTINCT ON (x.player_id) x.player_id, x.team_id
		FROM (
			SELECT player_id, team_id, game_id FROM skater_games
			UNION ALL
			SELECT player_id, team_id, game_id FROM goalie_games
		) x
		JOIN games g ON g.id = x.game_id
		WHERE g.season_id = $1
		ORDER BY x.player_id, g.start_at DESC, g.id DESC`, seasonID)
	if err != nil {
		return nil, fmt.Errorf("finding each player's last team: %w", err)
	}
	out := map[int]int{}
	var player, team int
	_, err = pgx.ForEachRow(rows, []any{&player, &team}, func() error {
		out[player] = team
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("finding each player's last team: %w", err)
	}
	return out, nil
}
