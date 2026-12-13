// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"context"
	"net/url"
)

// Team is a PWHL team in a given season.
type Team struct {
	ID           int
	Name         string // "Montréal Victoire"
	City         string
	Nickname     string // "Victoire"
	Code         string // "MTL"
	ConferenceID int
	Conference   string // "Eastern Conference"; the feed calls this a division
	LogoURL      string
}

type rawTeams struct {
	SiteKit rawTeamsKit `json:"SiteKit"`
}

type rawTeamsKit struct {
	Teams []rawTeam `json:"Teamsbyseason"`
}

func (rawTeamsKit) feedIgnored() []string { return siteKitIgnored }

type rawTeam struct {
	ID               flexInt    `json:"id"`
	Name             flexString `json:"name"`
	City             flexString `json:"city"`
	Code             flexString `json:"code"`
	Nickname         flexString `json:"nickname"`
	DivisionID       flexInt    `json:"division_id"`
	DivisionLongName flexString `json:"division_long_name"`
	TeamLogoURL      flexString `json:"team_logo_url"`
}

func (rawTeam) feedIgnored() []string { return []string{"team_caption", "division_short_name"} }

func parseTeams(a *auditor, data []byte) ([]Team, error) {
	raw, err := decode[rawTeams](a, "teamsbyseason", data)
	if err != nil {
		return nil, err
	}
	out := make([]Team, 0, len(raw.SiteKit.Teams))
	for _, r := range raw.SiteKit.Teams {
		out = append(out, Team{
			ID: int(r.ID), Name: string(r.Name), City: string(r.City), Nickname: string(r.Nickname),
			Code: string(r.Code), ConferenceID: int(r.DivisionID), Conference: string(r.DivisionLongName),
			LogoURL: string(r.TeamLogoURL),
		})
	}
	return out, nil
}

// Teams lists the teams playing in a season.
func (c *Client) Teams(ctx context.Context, seasonID int) ([]Team, error) {
	data, err := c.get(ctx, url.Values{"feed": {"modulekit"}, "view": {"teamsbyseason"}, "season_id": {itoa(seasonID)}})
	if err != nil {
		return nil, err
	}
	if err := checkEcho("teamsbyseason", data, seasonID, 0); err != nil {
		return nil, err
	}
	return parseTeams(c.audit, data)
}
