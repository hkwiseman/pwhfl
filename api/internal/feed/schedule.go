// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// GameStatus is the feed's numeric game state.
type GameStatus int

// Values seen in real responses. Others may exist; they are kept as numbers.
const (
	StatusScheduled  GameStatus = 1
	StatusInProgress GameStatus = 2
	StatusFinal      GameStatus = 4
)

// ScheduledGame is one game from a season schedule.
type ScheduledGame struct {
	ID       int
	SeasonID int
	// Start is the scheduled start with its real UTC offset. When TimeTBD
	// is true the clock part is a placeholder.
	Start         time.Time
	TimeTBD       bool
	HomeTeamID    int
	VisitorTeamID int
	// HomeGoals and VisitorGoals are the official score, so a shootout
	// win counts as one extra goal for the winner.
	HomeGoals    int
	VisitorGoals int
	Status       GameStatus
	Started      bool
	Final        bool
	Overtime     bool // the game went past regulation (true for shootouts too)
	Shootout     bool
	StatusText   string // "Final OT", "7:00 pm EST", ...
	// GameType is "Regular Season", "Takeover Tour" (a home game moved to
	// a neutral city) or "" (the feed leaves most 2026-27 games blank).
	GameType string
	// Venue is the arena, usually with its city after a bar:
	// "Climate Pledge Arena | Seattle". Empty when the feed has none.
	Venue string
}

type rawSchedule struct {
	SiteKit rawScheduleKit `json:"SiteKit"`
}

type rawScheduleKit struct {
	Schedule []rawScheduledGame `json:"Schedule"`
}

func (rawScheduleKit) feedIgnored() []string { return siteKitIgnored }

type rawScheduledGame struct {
	GameID     flexInt    `json:"game_id"`
	SeasonID   flexInt    `json:"season_id"`
	DateISO    flexString `json:"GameDateISO8601"`
	TimeTBD    flexBool   `json:"time_tbd"`
	DateTBD    flexBool   `json:"date_tbd"`
	HomeTeam   flexInt    `json:"home_team"`
	VisitTeam  flexInt    `json:"visiting_team"`
	HomeGoals  flexInt    `json:"home_goal_count"`
	VisitGoals flexInt    `json:"visiting_goal_count"`
	Status     flexInt    `json:"status"`
	Started    flexBool   `json:"started"`
	Final      flexBool   `json:"final"`
	Overtime   flexBool   `json:"overtime"`
	// Shootout is "0" for no shootout, otherwise "1" or "2" (in real data
	// 1 went with home wins and 2 with visitor wins; we only use it as a flag).
	Shootout   flexBool   `json:"shootout"`
	GameStatus flexString `json:"game_status"`
	GameType   flexString `json:"game_type"`
	VenueName  flexString `json:"venue_name"`
}

func (rawScheduledGame) feedIgnored() []string {
	// date_time_played is skipped on purpose: it is local time wrongly
	// marked as UTC ("2026-12-12T14:00:00Z" for a 2 pm Eastern game).
	// GameDateISO8601 has the correct offset.
	return []string{
		"id", "date_time_played", "date_played", "date", "date_with_day", "schedule_time", "scheduled_time",
		"timezone", "quick_score", "period", "period_trans", "game_clock", "intermission", "game_number",
		"game_letter", "if_necessary", "use_shootouts", "schedule_notes", "notes_text",
		"attendance", "location", "venue_url", "venue_location", "last_modified",
		"home_team_name", "home_team_code", "home_team_nickname", "home_team_city",
		"home_team_division_long", "home_team_division_short",
		"visiting_team_name", "visiting_team_code", "visiting_team_nickname", "visiting_team_city",
		"visiting_team_division_long", "visiting_team_division_short",
		"tickets_url", "home_audio_url", "visiting_audio_url", "broadcasters", "mobile_calendar",
		"flo_core_event_id", "flo_live_event_id", "htv_game_id", "uses_spalk_rc", "client_code",
	}
}

func parseSchedule(a *auditor, data []byte) ([]ScheduledGame, error) {
	raw, err := decode[rawSchedule](a, "schedule", data)
	if err != nil {
		return nil, err
	}
	out := make([]ScheduledGame, 0, len(raw.SiteKit.Schedule))
	for _, r := range raw.SiteKit.Schedule {
		start, err := time.Parse(time.RFC3339, string(r.DateISO))
		if err != nil {
			return nil, fmt.Errorf("feed schedule: game %d start: %w", r.GameID, err)
		}
		out = append(out, ScheduledGame{
			ID: int(r.GameID), SeasonID: int(r.SeasonID), Start: start, TimeTBD: bool(r.TimeTBD || r.DateTBD),
			HomeTeamID: int(r.HomeTeam), VisitorTeamID: int(r.VisitTeam),
			HomeGoals: int(r.HomeGoals), VisitorGoals: int(r.VisitGoals),
			Status: GameStatus(r.Status), Started: bool(r.Started), Final: bool(r.Final),
			Overtime: bool(r.Overtime), Shootout: bool(r.Shootout), StatusText: string(r.GameStatus),
			GameType: strings.TrimSpace(string(r.GameType)), Venue: strings.TrimSpace(string(r.VenueName)),
		})
	}
	return out, nil
}

// Schedule fetches every game in a season.
func (c *Client) Schedule(ctx context.Context, seasonID int) ([]ScheduledGame, error) {
	data, err := c.get(ctx, url.Values{"feed": {"modulekit"}, "view": {"schedule"}, "season_id": {itoa(seasonID)}})
	if err != nil {
		return nil, err
	}
	return parseSchedule(c.audit, data)
}
