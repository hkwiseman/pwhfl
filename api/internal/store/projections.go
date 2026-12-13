// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// RosterPlayer is one player on a season's rosters, as the projections
// need her: name, position and team.
type RosterPlayer struct {
	ID        int
	FirstName string
	LastName  string
	Position  string // C, LW, RW, LD, RD, F, D or G
	TeamCode  string
}

// SeasonPlayers lists everyone on a season's rosters, sorted by ID.
func (st *Store) SeasonPlayers(ctx context.Context, seasonID int) ([]RosterPlayer, error) {
	rows, err := st.pool.Query(ctx, `
		SELECT p.id, p.first_name, p.last_name, r.position, t.code
		FROM roster_spots r
		JOIN players p ON p.id = r.player_id
		JOIN teams t ON t.id = r.team_id
		WHERE r.season_id = $1
		ORDER BY p.id`, seasonID)
	if err != nil {
		return nil, fmt.Errorf("reading season %d players: %w", seasonID, err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (RosterPlayer, error) {
		var p RosterPlayer
		err := r.Scan(&p.ID, &p.FirstName, &p.LastName, &p.Position, &p.TeamCode)
		return p, err
	})
}
