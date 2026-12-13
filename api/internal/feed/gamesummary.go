// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// GameSummary is one game's box score: final (or current) score, each
// team's skater and goalie lines, and every goal with its situation.
type GameSummary struct {
	GameID        int
	SeasonID      int
	Start         time.Time // scheduled start with its real UTC offset
	Status        GameStatus
	StatusText    string // "Final", "Final OT1", "Final SO", "7:00 PM", ...
	Started       bool
	Final         bool
	HomeTeamID    int
	VisitorTeamID int
	// HomeGoals and VisitorGoals are the official score: a shootout win
	// adds one goal for the winner that no skater is credited with.
	HomeGoals    int
	VisitorGoals int
	Overtime     bool // play went past regulation (true for shootouts too)
	Shootout     bool
	Home         TeamGame
	Visitor      TeamGame
	Goals        []Goal // in game order; shootout goals are not included
}

// TeamGame is one team's side of a box score.
type TeamGame struct {
	TeamID  int
	Skaters []SkaterLine
	// Goalies lists every dressed goalie. A backup who didn't play has
	// Seconds == 0.
	Goalies          []GoalieLine
	PowerPlayGoals   int
	PowerPlayChances int
}

// SkaterLine is one skater's stats for one game.
type SkaterLine struct {
	PlayerID  int
	FirstName string
	LastName  string
	Jersey    string
	Position  Position
	Started   bool // in the starting lineup
	Goals     int
	Assists   int
	// Power-play and short-handed goals come from the box score. The
	// assist counts are worked out from the goal list, which flags each
	// goal's situation.
	PowerPlayGoals     int
	PowerPlayAssists   int
	ShortHandedGoals   int
	ShortHandedAssists int
	GameWinningGoals   int
	Shots              int // shots on goal (they add up to the opposing goalies' shots against)
	Hits               int
	BlockedShots       int // opponents' shots this player blocked
	PenaltyMinutes     int
	PlusMinus          int
	FaceoffWins        int
	FaceoffAttempts    int
}

// GoalieLine is one goalie's stats for one game. When a goalie leaves and
// returns (for an extra attacker or an injury check), the feed lists each
// stint; these numbers cover the whole game.
type GoalieLine struct {
	PlayerID     int
	FirstName    string
	LastName     string
	Jersey       string
	Started      bool
	Seconds      int
	ShotsAgainst int
	Saves        int
	GoalsAgainst int
	// Decisions. A regulation loss, an overtime loss and a shootout loss
	// are separate flags; at most one of the three is set.
	Win          bool
	Loss         bool
	OTLoss       bool
	ShootoutLoss bool
	Shutout      bool
	// Shootout attempts faced, kept apart from game saves.
	ShootoutSaves        int
	ShootoutGoalsAgainst int
	Goals                int
	Assists              int
	PenaltyMinutes       int
}

// Goal is one goal (not counting shootout goals).
type Goal struct {
	Period      int           // 4 and up are overtime
	Elapsed     time.Duration // time into the period
	TeamID      int
	ScorerID    int
	AssistIDs   []int // 0, 1 or 2 player IDs, primary assist first
	PowerPlay   bool
	ShortHanded bool
	EmptyNet    bool
	PenaltyShot bool
	GameWinning bool
}

// --- raw feed types ---

type rawGameSummaryResp struct {
	GC rawGC `json:"GC"`
}

type rawGC struct {
	Gamesummary rawGameSummary `json:"Gamesummary"`
}

func (rawGC) feedIgnored() []string { return []string{"Parameters"} }

type rawGameSummary struct {
	Meta           rawGameMeta                          `json:"meta"`
	DateISO        flexString                           `json:"game_date_iso_8601"`
	StatusValue    flexString                           `json:"status_value"`
	Periods        objOrEmpty[map[string]rawPeriod]     `json:"periods"`
	HomeLineup     objOrEmpty[rawLineup]                `json:"home_team_lineup"`
	VisitorLineup  objOrEmpty[rawLineup]                `json:"visitor_team_lineup"`
	GoalieStints   objOrEmpty[rawSides[rawGoalieStint]] `json:"goalies"`
	Goals          []rawGoal                            `json:"goals"`
	PowerPlayGoals objOrEmpty[rawSideCounts]            `json:"powerPlayGoals"`
	PowerPlayCount objOrEmpty[rawSideCounts]            `json:"powerPlayCount"`
}

func (rawGameSummary) feedIgnored() []string {
	return []string{
		"txt_title", "txt_scoring", "txt_total", "txt_shots", "game_ident", "game_date", "game_length",
		"status_title", "shootout", "home", "visitor", "home_division", "home_division_id",
		"visitor_division", "visitor_division_id", "mvp_type", "mvps", "venue",
		"referee1", "referee2", "linesman1", "linesman2", "officialsOnIce", "officialsOffIce",
		"homeShootout", "visitorShootout", "shootoutDetail", "benchGoalCount", "penalties", "coaches",
		"pimBench", "goalCount", "assistCount", "pointsCount", "pimTotal", "infCount",
		"shotsByPeriod", "goalsByPeriod", "penaltyshots", "totalFaceoffs", "totalHits", "totalGoals",
		"totalShots", "totalShotsOn",
	}
}

type rawGameMeta struct {
	ID         flexInt  `json:"id"`
	SeasonID   flexInt  `json:"season_id"`
	HomeTeam   flexInt  `json:"home_team"`
	VisitTeam  flexInt  `json:"visiting_team"`
	HomeGoals  flexInt  `json:"home_goal_count"`
	VisitGoals flexInt  `json:"visiting_goal_count"`
	Status     flexInt  `json:"status"`
	Started    flexBool `json:"started"`
	Final      flexBool `json:"final"`
	Shootout   flexBool `json:"shootout"`
}

func (rawGameMeta) feedIgnored() []string {
	return []string{
		"12_hour_end_time_without_seconds", "12_hour_start_time_without_seconds", "attendance", "capacity",
		"created", "date_played", "date_tbd", "end_time", "end_time_without_seconds", "featured_player_id",
		"flo_core_event_id", "flo_live_event_id", "forfeit", "game_clock", "game_length", "game_letter",
		"game_number", "home_assistant_coach1", "home_assistant_coach2", "home_audio_url", "home_audio_url_fr",
		"home_coach", "home_goals_actual", "home_manager", "home_team_notes", "home_video_url",
		"home_video_url_fr", "home_webcast_url", "home_webcast_url_fr", "htv_game_id", "if_necessary",
		"imported_id", "last_modified", "league_game_notes", "league_id", "length", "location",
		"mvp1", "mvp2", "mvp3", "pending_final", "period", "private_notes", "public_notes", "quick_score",
		"schedule_notes", "schedule_notes_fr", "schedule_time", "shootout_first_shooter_home",
		"start_time", "start_time_without_seconds", "tickets_url", "tickets_url_fr", "time_tbd",
		"timezone", "timezone_short", "tournament_id", "type_id", "uses_spalk_rc",
		"visiting_assistant_coach1", "visiting_assistant_coach2", "visiting_audio_url",
		"visiting_audio_url_fr", "visiting_coach", "visiting_goals_actual", "visiting_manager",
		"visiting_team_notes", "visiting_video_url", "visiting_video_url_fr", "visiting_webcast_url",
		"visiting_webcast_url_fr", "watch_now_droid_url", "watch_now_url",
		// meta.overtime appears in some HockeyTech leagues but is null or
		// absent for the PWHL even in overtime games; we use periods instead.
		"overtime",
	}
}

type rawPeriod struct {
	ID flexInt `json:"id"`
}

func (rawPeriod) feedIgnored() []string {
	return []string{"period_id", "length", "long_name", "short_name", "mandatory", "sort_order"}
}

type rawSides[T any] struct {
	Home    []T `json:"home"`
	Visitor []T `json:"visitor"`
}

type rawSideCounts struct {
	Home    flexInt `json:"home"`
	Visitor flexInt `json:"visitor"`
}

type rawLineup struct {
	Players []rawLineupSkater `json:"players"`
	Goalies []rawLineupGoalie `json:"goalies"`
}

type rawLineupSkater struct {
	PlayerID        flexInt    `json:"player_id"`
	FirstName       flexString `json:"first_name"`
	LastName        flexString `json:"last_name"`
	Jersey          flexString `json:"jersey_number"`
	PositionStr     flexString `json:"position_str"`
	Start           flexBool   `json:"start"`
	Goals           flexInt    `json:"goals"`
	Assists         flexInt    `json:"assists"`
	PowerPlayGoals  flexInt    `json:"power_play_goals"`
	ShortHanded     flexInt    `json:"short_handed_goals"`
	GameWinningGoal flexInt    `json:"game_winning_goal"`
	Shots           flexInt    `json:"shots"`
	Hits            flexInt    `json:"hits"`
	BlockedByPlayer flexInt    `json:"shots_blocked_by_player"`
	PIM             flexInt    `json:"pim"`
	PlusMinus       flexInt    `json:"plusminus"`
	FaceoffWins     flexInt    `json:"faceoff_wins"`
	FaceoffAttempts flexInt    `json:"faceoff_attempts"`
}

func (rawLineupSkater) feedIgnored() []string {
	// shots_on is not shots on goal (shots is; it matches the goalies'
	// shots against). shots_blocked counts this player's shots that an
	// opponent blocked. icings and offsides are always null.
	return []string{"person_id", "position", "rookie", "status", "shots_on", "shots_blocked", "icings", "offsides"}
}

type rawLineupGoalie struct {
	PlayerID     flexInt    `json:"player_id"`
	FirstName    flexString `json:"first_name"`
	LastName     flexString `json:"last_name"`
	Jersey       flexString `json:"jersey_number"`
	Start        flexBool   `json:"start"`
	Seconds      flexInt    `json:"seconds"`
	ShotsAgainst flexInt    `json:"shots_against"`
	Saves        flexInt    `json:"saves"`
	GoalsAgainst flexInt    `json:"goals_against"`
	Goals        flexInt    `json:"goals"`
	Assists      flexInt    `json:"assists"`
	PIM          flexInt    `json:"pim"`
}

func (rawLineupGoalie) feedIgnored() []string {
	return []string{"person_id", "position", "position_str", "rookie", "status", "shots", "time"}
}

// rawGoalieStint is one goalie stint from the "goalies" list. Stat columns
// cover the stint; decision columns (win, loss, ...) repeat the game result
// on every stint.
type rawGoalieStint struct {
	PlayerID      flexInt  `json:"player_id"`
	Seconds       flexInt  `json:"seconds"`
	ShotsAgainst  flexInt  `json:"shots_against"`
	Saves         flexInt  `json:"saves"`
	GoalsAgainst  flexInt  `json:"goals_against"`
	Win           flexBool `json:"win"`
	Loss          flexBool `json:"loss"`
	OTLoss        flexBool `json:"ot_loss"`
	ShootoutLoss  flexBool `json:"shootout_loss"`
	Shutout       flexBool `json:"shutout"`
	ShootoutSaves flexInt  `json:"shootout_saves"`
	ShootoutGA    flexInt  `json:"shootout_goals_against"`
}

func (rawGoalieStint) feedIgnored() []string {
	return []string{
		"id", "first_name", "last_name", "tie", "secs", "secs_mmss",
		"period_start", "period_end", "time_start", "time_end",
	}
}

type rawGoal struct {
	PeriodID    flexInt                   `json:"period_id"`
	Seconds     flexInt                   `json:"s"`
	TeamID      flexInt                   `json:"team_id"`
	Scorer      objOrEmpty[rawGoalPlayer] `json:"goal_scorer"`
	Assist1     objOrEmpty[rawGoalPlayer] `json:"assist1_player"`
	Assist2     objOrEmpty[rawGoalPlayer] `json:"assist2_player"`
	PowerPlay   flexBool                  `json:"power_play"`
	ShortHanded flexBool                  `json:"short_handed"`
	EmptyNet    flexBool                  `json:"empty_net"`
	PenaltyShot flexBool                  `json:"penalty_shot"`
	GameWinning flexBool                  `json:"game_winning"`
}

func (rawGoal) feedIgnored() []string {
	// goal_type repeats the flags as text ("PP", "EN"); time repeats s.
	return []string{
		"event", "home", "time", "goal_type", "game_tieing", "insurance_goal", "scorer_goal_num",
		"location_set", "x_location", "y_location", "plus", "minus",
	}
}

type rawGoalPlayer struct {
	PlayerID flexInt `json:"player_id"`
}

func (rawGoalPlayer) feedIgnored() []string {
	return []string{"first_name", "last_name", "jersey_number", "team_id", "team_code"}
}

// objOrEmpty decodes a JSON object into V, and also accepts null, [] and
// "" as "nothing here". The feed sends [] in place of an empty object
// before a game has lineups, and null for lists with no entries.
type objOrEmpty[T any] struct {
	V T
}

func (o *objOrEmpty[T]) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	switch string(b) {
	case "null", "[]", `""`:
		var zero T
		o.V = zero
		return nil
	}
	return json.Unmarshal(b, &o.V)
}

// auditInner tells the auditor to check the wrapped type.
func (objOrEmpty[T]) auditInner() reflect.Type { return reflect.TypeFor[T]() }

// --- conversion ---

func parseGameSummary(a *auditor, data []byte) (GameSummary, error) {
	resp, err := decode[rawGameSummaryResp](a, "gamesummary", data)
	if err != nil {
		return GameSummary{}, err
	}
	r := resp.GC.Gamesummary
	m := r.Meta
	g := GameSummary{
		GameID: int(m.ID), SeasonID: int(m.SeasonID),
		Status: GameStatus(m.Status), StatusText: strings.TrimSpace(string(r.StatusValue)),
		Started: bool(m.Started), Final: bool(m.Final),
		HomeTeamID: int(m.HomeTeam), VisitorTeamID: int(m.VisitTeam),
		HomeGoals: int(m.HomeGoals), VisitorGoals: int(m.VisitGoals),
		Shootout: bool(m.Shootout),
	}
	if r.DateISO != "" {
		if g.Start, err = time.Parse(time.RFC3339, string(r.DateISO)); err != nil {
			return GameSummary{}, fmt.Errorf("feed gamesummary %d: start: %w", g.GameID, err)
		}
	}
	for key := range r.Periods.V {
		if n, err := strconv.Atoi(key); err == nil && n > 3 {
			g.Overtime = true
		}
	}

	for _, rg := range r.Goals {
		goal := Goal{
			Period: int(rg.PeriodID), Elapsed: time.Duration(rg.Seconds) * time.Second,
			TeamID: int(rg.TeamID), ScorerID: int(rg.Scorer.V.PlayerID),
			PowerPlay: bool(rg.PowerPlay), ShortHanded: bool(rg.ShortHanded), EmptyNet: bool(rg.EmptyNet),
			PenaltyShot: bool(rg.PenaltyShot), GameWinning: bool(rg.GameWinning),
		}
		for _, as := range []objOrEmpty[rawGoalPlayer]{rg.Assist1, rg.Assist2} {
			if id := int(as.V.PlayerID); id != 0 {
				goal.AssistIDs = append(goal.AssistIDs, id)
			}
		}
		g.Goals = append(g.Goals, goal)
	}

	g.Home = buildTeamGame(a, g, g.HomeTeamID, r.HomeLineup.V, r.GoalieStints.V.Home,
		int(r.PowerPlayGoals.V.Home), int(r.PowerPlayCount.V.Home))
	g.Visitor = buildTeamGame(a, g, g.VisitorTeamID, r.VisitorLineup.V, r.GoalieStints.V.Visitor,
		int(r.PowerPlayGoals.V.Visitor), int(r.PowerPlayCount.V.Visitor))
	return g, nil
}

func buildTeamGame(a *auditor, g GameSummary, teamID int, lu rawLineup, stints []rawGoalieStint, ppGoals, ppChances int) TeamGame {
	tg := TeamGame{TeamID: teamID, PowerPlayGoals: ppGoals, PowerPlayChances: ppChances}

	// Count power-play and short-handed assists from the goal list.
	ppa, sha := map[int]int{}, map[int]int{}
	goalsFor := 0
	for _, goal := range g.Goals {
		if goal.TeamID != teamID {
			continue
		}
		goalsFor++
		for _, id := range goal.AssistIDs {
			if goal.PowerPlay {
				ppa[id]++
			}
			if goal.ShortHanded {
				sha[id]++
			}
		}
	}

	skaterGoals := 0
	for _, p := range lu.Players {
		s := SkaterLine{
			PlayerID: int(p.PlayerID), FirstName: string(p.FirstName), LastName: string(p.LastName),
			Jersey: string(p.Jersey), Position: Position(p.PositionStr), Started: bool(p.Start),
			Goals: int(p.Goals), Assists: int(p.Assists),
			PowerPlayGoals: int(p.PowerPlayGoals), PowerPlayAssists: ppa[int(p.PlayerID)],
			ShortHandedGoals: int(p.ShortHanded), ShortHandedAssists: sha[int(p.PlayerID)],
			GameWinningGoals: int(p.GameWinningGoal), Shots: int(p.Shots), Hits: int(p.Hits),
			BlockedShots: int(p.BlockedByPlayer), PenaltyMinutes: int(p.PIM), PlusMinus: int(p.PlusMinus),
			FaceoffWins: int(p.FaceoffWins), FaceoffAttempts: int(p.FaceoffAttempts),
		}
		checkPosition(a, "gamesummary", s.PlayerID, s.Position)
		skaterGoals += s.Goals
		tg.Skaters = append(tg.Skaters, s)
	}
	if skaterGoals != goalsFor {
		a.warn("feed: skater goals don't match goal list", "game_id", g.GameID, "team_id", teamID,
			"skater_goals", skaterGoals, "goal_list", goalsFor)
	}

	// Merge stints per goalie: add up the stat columns, and take each
	// decision flag if any stint has it.
	type merged struct {
		rawGoalieStint
		stints, seconds, sa, sv, ga, soSV, soGA int
	}
	byID := map[int]*merged{}
	for _, st := range stints {
		id := int(st.PlayerID)
		m := byID[id]
		if m == nil {
			m = &merged{}
			byID[id] = m
		}
		m.seconds += int(st.Seconds)
		m.sa += int(st.ShotsAgainst)
		m.sv += int(st.Saves)
		m.ga += int(st.GoalsAgainst)
		// Shootout numbers are game totals that the feed repeats on every
		// stint, like the decision flags, so they are taken once rather
		// than added up. Stints that disagree mean we've misread the feed.
		if m.stints > 0 && (m.soSV != int(st.ShootoutSaves) || m.soGA != int(st.ShootoutGA)) {
			a.warn("feed: goalie stints disagree on shootout saves or goals against", "game_id", g.GameID,
				"player_id", id, "saves", []int{m.soSV, int(st.ShootoutSaves)}, "goals_against", []int{m.soGA, int(st.ShootoutGA)})
		}
		m.soSV = max(m.soSV, int(st.ShootoutSaves))
		m.soGA = max(m.soGA, int(st.ShootoutGA))
		m.stints++
		m.Win = m.Win || st.Win
		m.Loss = m.Loss || st.Loss
		m.OTLoss = m.OTLoss || st.OTLoss
		m.ShootoutLoss = m.ShootoutLoss || st.ShootoutLoss
		m.Shutout = m.Shutout || st.Shutout
	}

	for _, p := range lu.Goalies {
		gl := GoalieLine{
			PlayerID: int(p.PlayerID), FirstName: string(p.FirstName), LastName: string(p.LastName),
			Jersey: string(p.Jersey), Started: bool(p.Start), Seconds: int(p.Seconds),
			ShotsAgainst: int(p.ShotsAgainst), Saves: int(p.Saves), GoalsAgainst: int(p.GoalsAgainst),
			Goals: int(p.Goals), Assists: int(p.Assists), PenaltyMinutes: int(p.PIM),
		}
		if m := byID[gl.PlayerID]; m != nil {
			gl.Win, gl.Loss, gl.OTLoss = bool(m.Win), bool(m.Loss), bool(m.OTLoss)
			gl.ShootoutLoss, gl.Shutout = bool(m.ShootoutLoss), bool(m.Shutout)
			gl.ShootoutSaves, gl.ShootoutGoalsAgainst = m.soSV, m.soGA
			// The lineup row already totals the stints; if the two
			// disagree, the feed is mid-update or has changed.
			if m.seconds != gl.Seconds || m.sa != gl.ShotsAgainst || m.sv != gl.Saves || m.ga != gl.GoalsAgainst {
				a.warn("feed: goalie stints don't add up to lineup totals", "game_id", g.GameID,
					"player_id", gl.PlayerID, "stint_seconds", m.seconds, "lineup_seconds", gl.Seconds,
					"stint_saves", m.sv, "lineup_saves", gl.Saves)
			}
			delete(byID, gl.PlayerID)
		}
		tg.Goalies = append(tg.Goalies, gl)
	}
	for id := range byID {
		a.warn("feed: goalie has stints but no lineup row", "game_id", g.GameID, "player_id", id)
	}
	return tg
}

// GameSummary fetches one game's box score. It works for games that haven't
// started (empty lineups), are in progress, or are final.
func (c *Client) GameSummary(ctx context.Context, gameID int) (GameSummary, error) {
	data, err := c.get(ctx, url.Values{"feed": {"gc"}, "tab": {"gamesummary"}, "game_id": {itoa(gameID)}})
	if err != nil {
		return GameSummary{}, err
	}
	return parseGameSummary(c.audit, data)
}
