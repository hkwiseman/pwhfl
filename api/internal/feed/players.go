// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

// Position is a player's position as the feed reports it. Current data
// splits wingers and defenders by side (C, LW, RW, LD, RD, G). Rosters for
// past seasons (2025-26 and earlier) only say F or D.
type Position string

const (
	Forward      Position = "F"
	Defense      Position = "D"
	Center       Position = "C"
	LeftWing     Position = "LW"
	RightWing    Position = "RW"
	LeftDefense  Position = "LD"
	RightDefense Position = "RD"
	Goalie       Position = "G"
)

// Known reports whether p is one of the positions above.
func (p Position) Known() bool {
	switch p {
	case Forward, Defense, Center, LeftWing, RightWing, LeftDefense, RightDefense, Goalie:
		return true
	}
	return false
}

// IsForward reports whether p is F, C, LW or RW.
func (p Position) IsForward() bool {
	return p == Forward || p == Center || p == LeftWing || p == RightWing
}

// IsDefense reports whether p is D, LD or RD.
func (p Position) IsDefense() bool { return p == Defense || p == LeftDefense || p == RightDefense }

// IsGoalie reports whether p is G.
func (p Position) IsGoalie() bool { return p == Goalie }

// Player is a player from a team roster or a player profile.
type Player struct {
	ID        int
	FirstName string
	LastName  string
	Jersey    string // text, because "00" and "0" are different numbers
	Position  Position
	Shoots    string // "L" or "R"
	Catches   string // goalies only: "L" or "R"
	Birthdate time.Time
	Height    string // as written, e.g. 5'8"
	Rookie    bool
	Active    bool
	TeamID    int // roster: the roster's team; profile: most recent team
	ImageURL  string
}

// Staff is a coach or manager listed on a team roster.
type Staff struct {
	PersonID  int
	FirstName string
	LastName  string
	Role      string // "Head Coach", "General Manager", ...
	TeamID    int
}

// Roster is a team's players and staff for one season.
type Roster struct {
	Players []Player
	Staff   []Staff
}

type rawRoster struct {
	SiteKit rawRosterKit `json:"SiteKit"`
}

type rawRosterKit struct {
	// Roster mixes player objects with one nested array of staff, so it
	// is decoded element by element in parseRoster.
	Roster json.RawMessage `json:"Roster"`
}

func (rawRosterKit) feedIgnored() []string { return siteKitIgnored }

type rawRosterPlayer struct {
	PlayerID    flexInt    `json:"player_id"`
	FirstName   flexString `json:"first_name"`
	LastName    flexString `json:"last_name"`
	Jersey      flexString `json:"tp_jersey_number"`
	Position    flexString `json:"position"`
	Shoots      flexString `json:"shoots"`
	Catches     flexString `json:"catches" feed:"optional"` // goalies only
	Birthdate   flexString `json:"rawbirthdate"`
	Height      flexString `json:"height"`
	Rookie      flexBool   `json:"rookie"`
	Active      flexBool   `json:"active"`
	TeamID      flexInt    `json:"team_id"`
	PlayerImage flexString `json:"player_image"`
}

func (rawRosterPlayer) feedIgnored() []string {
	return []string{
		"id", "playerId", "person_id", "name", "display_name", "phonetic_name",
		"position_id", "birthdate", "birthdate_year", "birthcntry", "birthplace", "birthprov", "birthtown",
		"homecntry", "homeplace", "homeprov", "hometown", "h", "height_hyphenated", "w", "weight",
		"current_team", "latest_team_id", "team_name", "division", "draft_status", "draftinfo",
		"grad_year", "hidden", "isRookie", "nhlteam", "status", "veteran_description", "veteran_status",
	}
}

type rawStaff struct {
	PersonID  flexInt    `json:"person_id"`
	FirstName flexString `json:"first_name"`
	LastName  flexString `json:"last_name"`
	Role      flexString `json:"role"`
	TeamID    flexInt    `json:"team_id"`
}

func (rawStaff) feedIgnored() []string {
	return []string{
		"id", "name", "role_id", "division", "start_date", "end_date",
		"homeprov", "hometown", "is_admin", "jersey_number",
	}
}

func parseRoster(a *auditor, data []byte) (Roster, error) {
	raw, err := decode[rawRoster](a, "roster", data)
	if err != nil {
		return Roster{}, err
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw.SiteKit.Roster, &items); err != nil {
		return Roster{}, fmt.Errorf("feed roster: decoding Roster: %w", err)
	}
	var out Roster
	for _, item := range items {
		switch {
		case len(item) > 0 && item[0] == '{':
			r, err := decode[rawRosterPlayer](a, "roster", item)
			if err != nil {
				return Roster{}, err
			}
			p := Player{
				ID: int(r.PlayerID), FirstName: string(r.FirstName), LastName: string(r.LastName),
				Jersey: string(r.Jersey), Position: Position(r.Position), Shoots: string(r.Shoots),
				Catches: string(r.Catches), Height: string(r.Height), Rookie: bool(r.Rookie),
				Active: bool(r.Active), TeamID: int(r.TeamID), ImageURL: string(r.PlayerImage),
			}
			if p.Birthdate, err = parseDate(r.Birthdate); err != nil {
				return Roster{}, fmt.Errorf("feed roster: player %d birthdate: %w", p.ID, err)
			}
			checkPosition(a, "roster", p.ID, p.Position)
			out.Players = append(out.Players, p)
		case len(item) > 0 && item[0] == '[':
			staff, err := decode[[]rawStaff](a, "roster", item)
			if err != nil {
				return Roster{}, err
			}
			for _, s := range staff {
				out.Staff = append(out.Staff, Staff{
					PersonID: int(s.PersonID), FirstName: string(s.FirstName), LastName: string(s.LastName),
					Role: string(s.Role), TeamID: int(s.TeamID),
				})
			}
		default:
			a.warn("feed: unexpected roster entry", "endpoint", "roster", "start", string(item[:min(len(item), 20)]))
		}
	}
	return out, nil
}

// checkPosition logs positions we don't recognize, so a new code (for
// example a plain "D") gets noticed instead of quietly matching nothing.
func checkPosition(a *auditor, endpoint string, playerID int, p Position) {
	if !p.Known() {
		a.warn("feed: unknown position", "endpoint", endpoint, "player_id", playerID, "position", string(p))
	}
}

// Roster fetches a team's roster for a season.
func (c *Client) Roster(ctx context.Context, seasonID, teamID int) (Roster, error) {
	data, err := c.get(ctx, url.Values{
		"feed": {"modulekit"}, "view": {"roster"}, "season_id": {itoa(seasonID)}, "team_id": {itoa(teamID)},
	})
	if err != nil {
		return Roster{}, err
	}
	if err := checkEcho("roster", data, seasonID, teamID); err != nil {
		return Roster{}, err
	}
	return parseRoster(c.audit, data)
}

type rawProfile struct {
	SiteKit rawProfileKit `json:"SiteKit"`
}

type rawProfileKit struct {
	Player rawProfilePlayer `json:"Player"`
}

func (rawProfileKit) feedIgnored() []string { return siteKitIgnored }

type rawProfilePlayer struct {
	FirstName    flexString `json:"first_name"`
	LastName     flexString `json:"last_name"`
	Jersey       flexString `json:"jersey_number"`
	Position     flexString `json:"position"`
	Shoots       flexString `json:"shoots"`
	Catches      flexString `json:"catches"`
	Birthdate    flexString `json:"birthdate"`
	Height       flexString `json:"height"`
	Rookie       flexBool   `json:"rookie"`
	Active       flexBool   `json:"active"`
	TeamID       flexInt    `json:"most_recent_team_id"`
	PrimaryImage flexString `json:"primary_image"`
}

func (rawProfilePlayer) feedIgnored() []string {
	return []string{
		"name", "bio", "birthcntry", "birthprov", "birthtown", "homecntry", "homeprov", "hometown",
		"careerhigh", "current_team", "division", "draft", "draft_type", "weight",
		"most_recent_team_code", "most_recent_team_name",
	}
}

func parseProfile(a *auditor, playerID int, data []byte) (Player, error) {
	raw, err := decode[rawProfile](a, "player", data)
	if err != nil {
		return Player{}, err
	}
	r := raw.SiteKit.Player
	p := Player{
		ID: playerID, FirstName: string(r.FirstName), LastName: string(r.LastName),
		Jersey: string(r.Jersey), Position: Position(r.Position), Shoots: string(r.Shoots),
		Catches: string(r.Catches), Height: string(r.Height), Rookie: bool(r.Rookie),
		Active: bool(r.Active), TeamID: int(r.TeamID), ImageURL: string(r.PrimaryImage),
	}
	if p.Birthdate, err = parseDate(r.Birthdate); err != nil {
		return Player{}, fmt.Errorf("feed player %d birthdate: %w", playerID, err)
	}
	checkPosition(a, "player", p.ID, p.Position)
	return p, nil
}

// Player fetches one player's profile. The profile doesn't repeat the ID,
// so it is filled in from playerID.
func (c *Client) Player(ctx context.Context, playerID int) (Player, error) {
	data, err := c.get(ctx, url.Values{
		"feed": {"modulekit"}, "view": {"player"}, "category": {"profile"}, "player_id": {itoa(playerID)},
	})
	if err != nil {
		return Player{}, err
	}
	return parseProfile(c.audit, playerID, data)
}
