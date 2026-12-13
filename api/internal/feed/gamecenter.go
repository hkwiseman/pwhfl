// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// The game center view (statviewfeed gameSummary) is what thepwhl.com's game
// pages show. Its per-skater stats mostly repeat the gc box score, but it is
// the only per-game source of skater ice time. We read ice time plus the
// stats both views share, so the import can check that the two agree.

// GameCenter is the part of a game center response we use.
type GameCenter struct {
	GameID   int
	SeasonID int
	Final    bool
	Home     GameCenterTeam
	Visitor  GameCenterTeam
}

// GameCenterTeam is one team's skaters in the game center view.
type GameCenterTeam struct {
	TeamID  int
	Skaters []GameCenterSkater
}

// GameCenterSkater is one skater's line in the game center view.
type GameCenterSkater struct {
	PlayerID int
	Position Position
	// IceTimeSeconds is -1 when the feed has no ice time for the skater.
	IceTimeSeconds  int
	Goals           int
	Assists         int
	Shots           int
	Hits            int
	BlockedShots    int
	PenaltyMinutes  int
	PlusMinus       int
	FaceoffWins     int
	FaceoffAttempts int
}

type rawGameCenter struct {
	Details rawGCDetails `json:"details"`
	Home    rawGCTeam    `json:"homeTeam"`
	Visitor rawGCTeam    `json:"visitingTeam"`
}

func (rawGameCenter) feedIgnored() []string {
	return []string{
		"referees", "linesmen", "scorekeepers", "mostValuablePlayers", "featuredPlayer",
		"hasShootout", "shootoutDetails", "periods", "penaltyShots",
	}
}

type rawGCDetails struct {
	ID       flexInt  `json:"id"`
	SeasonID flexInt  `json:"seasonId"`
	Final    flexBool `json:"final"`
}

func (rawGCDetails) feedIgnored() []string {
	return []string{
		"GameDateISO8601", "attendance", "date", "duration", "endTime", "floHockeyUrl", "gameNumber",
		"gameReportUrl", "mvpType", "publicNotes", "startTime", "started", "status", "textBoxscoreUrl",
		"ticketsUrl", "venue",
	}
}

type rawGCTeam struct {
	Info    rawGCTeamInfo `json:"info"`
	Skaters []rawGCSkater `json:"skaters"`
}

// Goalies are skipped: the gc box score has their full lines, including
// decisions, which this view lacks.
func (rawGCTeam) feedIgnored() []string {
	return []string{"stats", "media", "coaches", "goalies", "goalieLog", "seasonStats"}
}

type rawGCTeamInfo struct {
	ID flexInt `json:"id"`
}

func (rawGCTeamInfo) feedIgnored() []string {
	return []string{"name", "city", "nickname", "abbreviation", "logo", "divisionName"}
}

type rawGCSkater struct {
	Info  rawGCSkaterInfo  `json:"info"`
	Stats rawGCSkaterStats `json:"stats"`
}

func (rawGCSkater) feedIgnored() []string { return []string{"starting", "status"} }

type rawGCSkaterInfo struct {
	ID       flexInt    `json:"id"`
	Position flexString `json:"position"`
}

func (rawGCSkaterInfo) feedIgnored() []string {
	return []string{"firstName", "lastName", "jerseyNumber", "birthDate", "playerImageURL"}
}

type rawGCSkaterStats struct {
	TOI             flexString `json:"toi"`
	Goals           flexInt    `json:"goals"`
	Assists         flexInt    `json:"assists"`
	Shots           flexInt    `json:"shots"`
	Hits            flexInt    `json:"hits"`
	BlockedShots    flexInt    `json:"blockedShots"`
	PenaltyMinutes  flexInt    `json:"penaltyMinutes"`
	PlusMinus       flexInt    `json:"plusMinus"`
	FaceoffWins     flexInt    `json:"faceoffWins"`
	FaceoffAttempts flexInt    `json:"faceoffAttempts"`
}

func (rawGCSkaterStats) feedIgnored() []string { return []string{"points"} }

// maxIceTime is a sanity bound on one skater's ice time in one game. The
// bound is 3 hours, far longer than any real game.
const maxIceTime = 3 * 60 * 60

// parseIceTime reads "mm:ss" (minutes may run past 59) into seconds. It
// returns -1 for an empty value.
func parseIceTime(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return -1, nil
	}
	m, sec, ok := strings.Cut(s, ":")
	mi, err1 := strconv.Atoi(m)
	si, err2 := strconv.Atoi(sec)
	if !ok || err1 != nil || err2 != nil || mi < 0 || si < 0 || si > 59 || len(sec) != 2 {
		return 0, fmt.Errorf("ice time %q is not mm:ss", s)
	}
	// Compare minutes before multiplying, so a huge value can't overflow.
	if mi > maxIceTime/60 || mi*60+si > maxIceTime {
		return 0, fmt.Errorf("ice time %q is longer than any game", s)
	}
	return mi*60 + si, nil
}

func parseGameCenter(a *auditor, data []byte) (GameCenter, error) {
	raw, err := decode[rawGameCenter](a, "gamecenter", data)
	if err != nil {
		return GameCenter{}, err
	}
	g := GameCenter{
		GameID: int(raw.Details.ID), SeasonID: int(raw.Details.SeasonID), Final: bool(raw.Details.Final),
	}
	for _, side := range []struct {
		raw rawGCTeam
		out *GameCenterTeam
	}{{raw.Home, &g.Home}, {raw.Visitor, &g.Visitor}} {
		side.out.TeamID = int(side.raw.Info.ID)
		for _, s := range side.raw.Skaters {
			toi, err := parseIceTime(string(s.Stats.TOI))
			if err != nil {
				return GameCenter{}, fmt.Errorf("feed gamecenter: game %d player %d: %w", g.GameID, int(s.Info.ID), err)
			}
			sk := GameCenterSkater{
				PlayerID: int(s.Info.ID), Position: Position(s.Info.Position), IceTimeSeconds: toi,
				Goals: int(s.Stats.Goals), Assists: int(s.Stats.Assists), Shots: int(s.Stats.Shots),
				Hits: int(s.Stats.Hits), BlockedShots: int(s.Stats.BlockedShots),
				PenaltyMinutes: int(s.Stats.PenaltyMinutes), PlusMinus: int(s.Stats.PlusMinus),
				FaceoffWins: int(s.Stats.FaceoffWins), FaceoffAttempts: int(s.Stats.FaceoffAttempts),
			}
			checkPosition(a, "gamecenter", sk.PlayerID, sk.Position)
			side.out.Skaters = append(side.out.Skaters, sk)
		}
	}
	return g, nil
}

// GameCenter fetches the game center view of one game. Ice time is filled
// in once the game is final.
func (c *Client) GameCenter(ctx context.Context, gameID int) (GameCenter, error) {
	data, err := c.get(ctx, url.Values{"feed": {"statviewfeed"}, "view": {"gameSummary"}, "game_id": {itoa(gameID)}})
	if err != nil {
		return GameCenter{}, err
	}
	g, err := parseGameCenter(c.audit, data)
	if err != nil {
		return g, err
	}
	if g.GameID != gameID {
		return g, fmt.Errorf("feed gamecenter: asked for game %d, response is for game %d", gameID, g.GameID)
	}
	return g, nil
}
