// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// Season totals come from the modulekit "statviewtype" views that the
// league's stats pages are built on: topscorers for skaters and topgoalies
// for goalies. We use them to check our own per-game import, so only the
// counting stats we also store are read.
//
// A player who played for more than one team appears once, with combined
// totals and a per-team breakdown. Players who never dressed are left out.

// SkaterTotals is one skater's regular season totals.
type SkaterTotals struct {
	PlayerID  int
	FirstName string
	LastName  string
	Position  Position // past seasons mix F/D with C/LW/RW/LD/RD
	TeamID    int      // the most recent team
	NumTeams  int
	SkaterStats
	// IceTimeSeconds is the season's total ice time. The feed's own
	// "mm:ss" version of it is wrong for players who changed teams, so it
	// isn't read.
	IceTimeSeconds int
	Hits           int
	BlockedShots   int
	// ByTeam splits the totals by team for a player who changed teams. It
	// is empty when NumTeams is 1. A team she was on without playing a game
	// has no row, so it can be shorter than NumTeams. The breakdown has no
	// ice time, hits or blocked shots.
	ByTeam []SkaterTeamTotals
}

// SkaterTeamTotals is a skater's totals for one team in a season.
type SkaterTeamTotals struct {
	TeamID int
	SkaterStats
}

// SkaterStats are the counting stats found both in a skater's season total
// and in its per-team breakdown.
type SkaterStats struct {
	GamesPlayed        int
	Goals              int
	Assists            int
	PowerPlayGoals     int
	PowerPlayAssists   int
	ShortHandedGoals   int
	ShortHandedAssists int
	GameWinningGoals   int
	Shots              int
	PenaltyMinutes     int
	PlusMinus          int
	FaceoffWins        int
	FaceoffAttempts    int
	ShootoutGoals      int
	ShootoutAttempts   int
}

// GoalieTotals is one goalie's regular season totals.
type GoalieTotals struct {
	PlayerID       int
	FirstName      string
	LastName       string
	TeamID         int // the most recent team
	NumTeams       int
	GamesPlayed    int
	Seconds        int
	ShotsAgainst   int
	Saves          int
	GoalsAgainst   int
	Wins           int
	Losses         int // regulation losses only
	OTLosses       int
	ShootoutLosses int
	Shutouts       int
	// Shootout attempts faced, kept apart from game saves.
	ShootoutSaves        int
	ShootoutGoalsAgainst int
	Goals                int
	Assists              int
	PenaltyMinutes       int
}

type rawTotals[T any] struct {
	SiteKit rawTotalsKit[T] `json:"SiteKit"`
}

type rawTotalsKit[T any] struct {
	Rows []T `json:"Statviewtype"`
}

func (rawTotalsKit[T]) feedIgnored() []string { return siteKitIgnored }

// rawSkaterStats holds the fields shared by a skater's total row and each
// of its per-team rows.
type rawSkaterStats struct {
	GamesPlayed        flexInt `json:"games_played"`
	Goals              flexInt `json:"goals"`
	Assists            flexInt `json:"assists"`
	PowerPlayGoals     flexInt `json:"power_play_goals"`
	PowerPlayAssists   flexInt `json:"power_play_assists"`
	ShortHandedGoals   flexInt `json:"short_handed_goals"`
	ShortHandedAssists flexInt `json:"short_handed_assists"`
	GameWinningGoals   flexInt `json:"game_winning_goals"`
	Shots              flexInt `json:"shots"`
	PenaltyMinutes     flexInt `json:"penalty_minutes"`
	PlusMinus          flexInt `json:"plus_minus"`
	FaceoffWins        flexInt `json:"faceoff_wins"`
	FaceoffAttempts    flexInt `json:"faceoff_attempts"`
	ShootoutGoals      flexInt `json:"shootout_goals"`
	ShootoutAttempts   flexInt `json:"shootout_attempts"`
}

func (r rawSkaterStats) clean() SkaterStats {
	return SkaterStats{
		GamesPlayed: int(r.GamesPlayed), Goals: int(r.Goals), Assists: int(r.Assists),
		PowerPlayGoals: int(r.PowerPlayGoals), PowerPlayAssists: int(r.PowerPlayAssists),
		ShortHandedGoals: int(r.ShortHandedGoals), ShortHandedAssists: int(r.ShortHandedAssists),
		GameWinningGoals: int(r.GameWinningGoals), Shots: int(r.Shots), PenaltyMinutes: int(r.PenaltyMinutes),
		PlusMinus: int(r.PlusMinus), FaceoffWins: int(r.FaceoffWins), FaceoffAttempts: int(r.FaceoffAttempts),
		ShootoutGoals: int(r.ShootoutGoals), ShootoutAttempts: int(r.ShootoutAttempts),
	}
}

type rawSkaterTotals struct {
	PlayerID     flexInt    `json:"player_id"`
	FirstName    flexString `json:"first_name"`
	LastName     flexString `json:"last_name"`
	Position     flexString `json:"position"`
	LatestTeamID flexInt    `json:"latest_team_id"`
	NumTeams     flexInt    `json:"num_teams"`
	rawSkaterStats
	IceTime      flexInt              `json:"ice_time"`
	Hits         flexInt              `json:"hits"`
	BlockedShots flexInt              `json:"shots_blocked_by_player"`
	IsTotal      flexBool             `json:"is_total" feed:"optional"`       // only on players who changed teams
	ByTeam       []rawSkaterTeamTotal `json:"team_breakdown" feed:"optional"` // only on players who changed teams
}

func (rawSkaterTotals) feedIgnored() []string {
	return []string{
		// Names, bio and links we already get from rosters.
		"name", "shortname", "phonetic_name", "age", "birthdate", "birthdate_year", "birthtown", "birthprov",
		"birthcntry", "hometown", "homeprov", "homecntry", "hometownprov", "homeplace", "height", "weight",
		"shoots", "jersey_number", "rookie", "veteran", "draft_eligible", "active", "last_years_club",
		"suspension_games_remaining", "suspension_indefinite", "logo", "photo", "player_page_link",
		"namelink", "teamlink", "division", "rank",
		// team_id/team_code/team_name duplicate latest_team_id.
		"team_id", "team_code", "team_name",
		// Averages, percentages and sums we can work out ourselves.
		"points", "points_per_game", "power_play_points", "short_handed_points", "shooting_percentage",
		"faceoff_pct", "faceoff_wa", "hits_per_game_avg", "penalty_minutes_per_game", "ice_time_avg",
		"ice_time_per_game_avg", "shootout_percentage",
		// Wrong for players who changed teams (see SkaterTotals.IceTimeSeconds).
		"ice_time_minutes_seconds",
		// Stats the box score doesn't have, so there is nothing to check
		// them against yet.
		"empty_net_goals", "first_goals", "game_tieing_goals", "insurance_goals", "overtime_goals",
		"unassisted_goals", "shootout_winning_goals", "shootout_games_played", "minor_penalties",
		"major_penalties", "shots_on", "loose_ball_recoveries", "caused_turnovers", "turnovers",
	}
}

type rawSkaterTeamTotal struct {
	TeamID flexInt `json:"team_id"`
	rawSkaterStats
}

func (rawSkaterTeamTotal) feedIgnored() []string {
	return []string{
		"player_id", "name", "namelink", "teamlink", "team_code", "team_name", "division", "jersey_number",
		"position", "active", "suspension_games_remaining", "eff_start_date", "eff_end_date",
		"points", "points_per_game", "shooting_percentage", "faceoff_pct", "faceoff_wa",
		"penalty_minutes_per_game", "shootout_percentage",
		"empty_net_goals", "first_goals", "game_tieing_goals", "insurance_goals", "overtime_goals",
		"unassisted_goals", "shootout_winning_goals", "shootout_games_played", "shots_on",
		"loose_ball_recoveries", "caused_turnovers", "turnovers",
	}
}

type rawGoalieTotals struct {
	PlayerID             flexInt    `json:"player_id"`
	FirstName            flexString `json:"first_name"`
	LastName             flexString `json:"last_name"`
	LatestTeamID         flexInt    `json:"latest_team_id"`
	NumTeams             flexInt    `json:"num_teams"`
	GamesPlayed          flexInt    `json:"games_played"`
	Seconds              flexInt    `json:"seconds_played"`
	ShotsAgainst         flexInt    `json:"shots"`
	Saves                flexInt    `json:"saves"`
	GoalsAgainst         flexInt    `json:"goals_against"`
	Wins                 flexInt    `json:"wins"`
	RegulationLosses     flexInt    `json:"regulation_losses"`
	OTLosses             flexInt    `json:"ot_losses"`
	ShootoutLosses       flexInt    `json:"shootout_losses"`
	Shutouts             flexInt    `json:"shutouts"`
	ShootoutSaves        flexInt    `json:"shootout_saves"`
	ShootoutGoalsAgainst flexInt    `json:"shootout_goals_against"`
	Goals                flexInt    `json:"goals"`
	Assists              flexInt    `json:"assists"`
	PenaltyMinutes       flexInt    `json:"penalty_minutes"`
}

// No goalie changed teams in 2025-26, so we haven't seen a goalie's
// team_breakdown. If one turns up, the auditor logs it as an unknown field.
func (rawGoalieTotals) feedIgnored() []string {
	return []string{
		"name", "shortname", "phonetic_name", "age", "birthdate", "birthdate_year", "birthtown", "birthprov",
		"birthcntry", "hometown", "homeprov", "homecntry", "hometownprov", "homeplace", "height", "weight",
		"shoots", "catches", "jersey_number", "rookie", "veteran", "draft_eligible", "active", "position",
		"suspension_games_remaining", "suspension_indefinite", "logo", "photo", "player_page_link",
		"namelink", "teamlink", "division", "rank", "start_date", "has_games_played",
		"team_id", "team_code", "team_name",
		// Always 0 for goalies; seconds_played is their time.
		"ice_time", "ice_time_avg",
		// Formatted or derived from fields we read.
		"minutes_played", "minutes_played_g", "points", "save_percentage", "goals_against_average",
		"shots_against_average", "shootout_percentage", "shootout_attempts",
		// "losses" equals regulation_losses; the others split or sum wins and losses.
		"losses", "total_losses", "non_reg_losses", "regulation_wins", "ot_wins", "non_reg_wins",
		"shootout_wins", "ot", "ties", "shootout_games_played",
		"empty_net_goals_against", "loose_ball_recoveries", "caused_turnovers", "turnovers",
	}
}

func parseSkaterTotals(a *auditor, data []byte) ([]SkaterTotals, error) {
	raw, err := decode[rawTotals[rawSkaterTotals]](a, "topscorers", data)
	if err != nil {
		return nil, err
	}
	out := make([]SkaterTotals, 0, len(raw.SiteKit.Rows))
	seen := make(map[int]bool, len(raw.SiteKit.Rows))
	for _, r := range raw.SiteKit.Rows {
		id := int(r.PlayerID)
		if id <= 0 {
			return nil, fmt.Errorf("feed topscorers: row without a player ID (%s %s)", r.FirstName, r.LastName)
		}
		if seen[id] {
			return nil, fmt.Errorf("feed topscorers: player %d listed twice", id)
		}
		seen[id] = true
		s := SkaterTotals{
			PlayerID: id, FirstName: string(r.FirstName), LastName: string(r.LastName),
			Position: Position(r.Position), TeamID: int(r.LatestTeamID), NumTeams: int(r.NumTeams),
			SkaterStats:    r.clean(),
			IceTimeSeconds: int(r.IceTime), Hits: int(r.Hits), BlockedShots: int(r.BlockedShots),
		}
		for _, t := range r.ByTeam {
			s.ByTeam = append(s.ByTeam, SkaterTeamTotals{TeamID: int(t.TeamID), SkaterStats: t.clean()})
		}
		out = append(out, s)
	}
	return out, nil
}

func parseGoalieTotals(a *auditor, data []byte) ([]GoalieTotals, error) {
	raw, err := decode[rawTotals[rawGoalieTotals]](a, "topgoalies", data)
	if err != nil {
		return nil, err
	}
	out := make([]GoalieTotals, 0, len(raw.SiteKit.Rows))
	seen := make(map[int]bool, len(raw.SiteKit.Rows))
	for _, r := range raw.SiteKit.Rows {
		id := int(r.PlayerID)
		if id <= 0 {
			return nil, fmt.Errorf("feed topgoalies: row without a player ID (%s %s)", r.FirstName, r.LastName)
		}
		if seen[id] {
			return nil, fmt.Errorf("feed topgoalies: player %d listed twice", id)
		}
		seen[id] = true
		out = append(out, GoalieTotals{
			PlayerID: id, FirstName: string(r.FirstName), LastName: string(r.LastName),
			TeamID: int(r.LatestTeamID), NumTeams: int(r.NumTeams), GamesPlayed: int(r.GamesPlayed),
			Seconds: int(r.Seconds), ShotsAgainst: int(r.ShotsAgainst), Saves: int(r.Saves),
			GoalsAgainst: int(r.GoalsAgainst), Wins: int(r.Wins), Losses: int(r.RegulationLosses),
			OTLosses: int(r.OTLosses), ShootoutLosses: int(r.ShootoutLosses), Shutouts: int(r.Shutouts),
			ShootoutSaves: int(r.ShootoutSaves), ShootoutGoalsAgainst: int(r.ShootoutGoalsAgainst),
			Goals: int(r.Goals), Assists: int(r.Assists), PenaltyMinutes: int(r.PenaltyMinutes),
		})
	}
	return out, nil
}

// totalsLimit is far above any season's player count, so one request
// returns everyone. A response that fills it is treated as cut off.
const totalsLimit = 1000

func (c *Client) statview(ctx context.Context, view string, seasonID int) ([]byte, error) {
	data, err := c.get(ctx, url.Values{
		"feed": {"modulekit"}, "view": {"statviewtype"}, "type": {view},
		"season_id": {itoa(seasonID)}, "first": {"0"}, "limit": {itoa(totalsLimit)},
	})
	if err != nil {
		return nil, err
	}
	if err := checkEcho(view, data, seasonID, 0); err != nil {
		return nil, err
	}
	// Both views share one envelope, so make sure this is the one we asked
	// for and not, say, goalies returned for a skaters request.
	var echo struct {
		SiteKit struct {
			Parameters struct {
				Type string `json:"type"`
			} `json:"Parameters"`
		} `json:"SiteKit"`
	}
	if err := json.Unmarshal(data, &echo); err != nil {
		return nil, fmt.Errorf("feed %s: reading echoed parameters: %w", view, err)
	}
	if got := echo.SiteKit.Parameters.Type; got != view {
		return nil, fmt.Errorf("feed %s: response is for view %q", view, got)
	}
	return data, nil
}

// checkTotalsCount rejects an empty list (which would make every player
// look unmatched) and one that fills the request limit (which may be cut off).
func checkTotalsCount(view string, n int) error {
	switch {
	case n == 0:
		return fmt.Errorf("feed %s: no players in the response", view)
	case n >= totalsLimit:
		return fmt.Errorf("feed %s: %d rows fills the limit, so the list may be cut off", view, n)
	}
	return nil
}

// SkaterTotals returns every skater's totals for a season.
func (c *Client) SkaterTotals(ctx context.Context, seasonID int) ([]SkaterTotals, error) {
	data, err := c.statview(ctx, "topscorers", seasonID)
	if err != nil {
		return nil, err
	}
	out, err := parseSkaterTotals(c.audit, data)
	if err != nil {
		return nil, err
	}
	return out, checkTotalsCount("topscorers", len(out))
}

// GoalieTotals returns every goalie's totals for a season.
func (c *Client) GoalieTotals(ctx context.Context, seasonID int) ([]GoalieTotals, error) {
	data, err := c.statview(ctx, "topgoalies", seasonID)
	if err != nil {
		return nil, err
	}
	out, err := parseGoalieTotals(c.audit, data)
	if err != nil {
		return nil, err
	}
	return out, checkTotalsCount("topgoalies", len(out))
}
