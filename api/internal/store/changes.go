// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// MaxPlayersLostPerTeam is how many players one team may lose in a single
// import (dropped from the league or moved to another team) before the
// import is treated as a big change and refused without an override.
// Real roster moves come a few at a time; a partial feed response loses a
// whole block of players at once.
const MaxPlayersLostPerTeam = 3

// ErrBigChange is returned, together with the Changes that triggered it,
// when an import would remove a team, leave a team without a staff role it
// had, or cost a team more than MaxPlayersLostPerTeam players, and
// SeasonRosters.AllowBigChanges is false. Nothing is saved.
var ErrBigChange = errors.New("store: refusing a big roster change")

// PlayerChange is one player who joined, left or moved within a season.
// From and To are team codes; From is empty for a new player and To is
// empty for one who left.
type PlayerChange struct {
	ID   int
	Name string
	From string
	To   string
}

// StaffGap is a role a team had in the saved season and no longer has
// anyone in. A coach swapped for another in the same role is not a gap.
type StaffGap struct {
	Team string
	Role string
}

// Changes compares an import with what the season had saved before it.
// The first import of a season lists everyone as added.
type Changes struct {
	Added        []PlayerChange
	Dropped      []PlayerChange
	Moved        []PlayerChange
	TeamsDropped []string
	StaffGaps    []StaffGap
}

// Big lists why the changes count as big, or nothing if they don't.
func (c Changes) Big() []string {
	var reasons []string
	for _, code := range c.TeamsDropped {
		reasons = append(reasons, fmt.Sprintf("%s would be removed from the season", code))
	}
	for _, g := range c.StaffGaps {
		reasons = append(reasons, fmt.Sprintf("%s would have no %s", g.Team, g.Role))
	}
	lost := map[string]int{}
	for _, p := range c.Dropped {
		lost[p.From]++
	}
	for _, p := range c.Moved {
		lost[p.From]++
	}
	codes := make([]string, 0, len(lost))
	for code := range lost {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	for _, code := range codes {
		if n := lost[code]; n > MaxPlayersLostPerTeam {
			reasons = append(reasons, fmt.Sprintf("%s would lose %d players (more than %d)", code, n, MaxPlayersLostPerTeam))
		}
	}
	return reasons
}

type savedSpot struct {
	name   string
	teamID int
}

type teamRole struct {
	teamID int
	role   string
}

// savedSeason is what the database held for a season before an import.
type savedSeason struct {
	teams   map[int]string // season team ID -> code
	players map[int]savedSpot
	roles   map[teamRole]bool
}

// loadSavedSeason reads the season as it stands, inside the import's
// transaction so nothing can change between the read and the write.
func loadSavedSeason(ctx context.Context, tx pgx.Tx, seasonID int) (savedSeason, error) {
	saved := savedSeason{teams: map[int]string{}, players: map[int]savedSpot{}, roles: map[teamRole]bool{}}

	rows, err := tx.Query(ctx, `
		SELECT t.id, t.code FROM season_teams st JOIN teams t ON t.id = st.team_id
		WHERE st.season_id = $1`, seasonID)
	if err != nil {
		return saved, fmt.Errorf("reading saved teams: %w", err)
	}
	var id int
	var code string
	if _, err := pgx.ForEachRow(rows, []any{&id, &code}, func() error {
		saved.teams[id] = code
		return nil
	}); err != nil {
		return saved, fmt.Errorf("reading saved teams: %w", err)
	}

	rows, err = tx.Query(ctx, `
		SELECT p.id, p.first_name || ' ' || p.last_name, rs.team_id
		FROM roster_spots rs JOIN players p ON p.id = rs.player_id
		WHERE rs.season_id = $1`, seasonID)
	if err != nil {
		return saved, fmt.Errorf("reading saved roster spots: %w", err)
	}
	var spot savedSpot
	if _, err := pgx.ForEachRow(rows, []any{&id, &spot.name, &spot.teamID}, func() error {
		saved.players[id] = spot
		return nil
	}); err != nil {
		return saved, fmt.Errorf("reading saved roster spots: %w", err)
	}

	rows, err = tx.Query(ctx, `SELECT DISTINCT team_id, role FROM team_staff WHERE season_id = $1`, seasonID)
	if err != nil {
		return saved, fmt.Errorf("reading saved staff jobs: %w", err)
	}
	var tr teamRole
	if _, err := pgx.ForEachRow(rows, []any{&tr.teamID, &tr.role}, func() error {
		saved.roles[tr] = true
		return nil
	}); err != nil {
		return saved, fmt.Errorf("reading saved staff jobs: %w", err)
	}
	return saved, nil
}

// diffSeason compares an import with the saved season.
func diffSeason(saved savedSeason, s SeasonRosters) Changes {
	var c Changes
	codes := map[int]string{}
	for id, code := range saved.teams {
		codes[id] = code
	}
	inImport := map[int]bool{}
	for _, t := range s.Teams {
		codes[t.ID] = t.Code
		inImport[t.ID] = true
	}
	teamCode := func(id int) string {
		if code, ok := codes[id]; ok {
			return code
		}
		return fmt.Sprintf("team %d", id)
	}

	for id, code := range saved.teams {
		if !inImport[id] {
			c.TeamsDropped = append(c.TeamsDropped, code)
		}
	}

	listed := map[int]bool{}
	for _, p := range s.Players {
		listed[p.ID] = true
		name := strings.TrimSpace(p.FirstName + " " + p.LastName)
		before, had := saved.players[p.ID]
		switch {
		case !had:
			c.Added = append(c.Added, PlayerChange{ID: p.ID, Name: name, To: teamCode(p.TeamID)})
		case before.teamID != p.TeamID:
			c.Moved = append(c.Moved, PlayerChange{ID: p.ID, Name: name, From: teamCode(before.teamID), To: teamCode(p.TeamID)})
		}
	}
	for id, before := range saved.players {
		if !listed[id] {
			c.Dropped = append(c.Dropped, PlayerChange{ID: id, Name: before.name, From: teamCode(before.teamID)})
		}
	}

	roles := map[teamRole]bool{}
	for _, m := range s.Staff {
		roles[teamRole{m.TeamID, m.Role}] = true
	}
	for tr := range saved.roles {
		// A team that is leaving is already reported in TeamsDropped.
		if inImport[tr.teamID] && !roles[tr] {
			c.StaffGaps = append(c.StaffGaps, StaffGap{Team: teamCode(tr.teamID), Role: tr.role})
		}
	}

	byTeamThenName := func(a, b PlayerChange) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	}
	slices.SortFunc(c.Added, byTeamThenName)
	slices.SortFunc(c.Dropped, byTeamThenName)
	slices.SortFunc(c.Moved, byTeamThenName)
	slices.Sort(c.TeamsDropped)
	slices.SortFunc(c.StaffGaps, func(a, b StaffGap) int {
		return cmp.Or(cmp.Compare(a.Team, b.Team), cmp.Compare(a.Role, b.Role))
	})
	return c
}
