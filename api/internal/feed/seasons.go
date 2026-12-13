// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

// Season is one PWHL season, such as "2026-27 Regular Season". Regular
// seasons, preseasons and playoffs are separate seasons in the feed.
type Season struct {
	ID        int
	Name      string // "2026-27 Regular Season"
	ShortName string // "2026-27 Reg"
	Playoff   bool
	// Career is true for seasons that count toward career stats (regular
	// seasons and playoffs, not preseason).
	Career bool
	Start  time.Time // date only, no time zone
	End    time.Time
}

type rawSeasons struct {
	SiteKit rawSeasonsKit `json:"SiteKit"`
}

type rawSeasonsKit struct {
	Seasons []rawSeason `json:"Seasons"`
}

func (rawSeasonsKit) feedIgnored() []string { return siteKitIgnored }

type rawSeason struct {
	SeasonID   flexInt    `json:"season_id"`
	SeasonName flexString `json:"season_name"`
	ShortName  flexString `json:"shortname"`
	Career     flexBool   `json:"career"`
	Playoff    flexBool   `json:"playoff"`
	StartDate  flexString `json:"start_date"`
	EndDate    flexString `json:"end_date"`
}

func parseSeasons(a *auditor, data []byte) ([]Season, error) {
	raw, err := decode[rawSeasons](a, "seasons", data)
	if err != nil {
		return nil, err
	}
	out := make([]Season, 0, len(raw.SiteKit.Seasons))
	for _, r := range raw.SiteKit.Seasons {
		start, err := parseDate(r.StartDate)
		if err != nil {
			return nil, fmt.Errorf("feed seasons: season %d start: %w", r.SeasonID, err)
		}
		end, err := parseDate(r.EndDate)
		if err != nil {
			return nil, fmt.Errorf("feed seasons: season %d end: %w", r.SeasonID, err)
		}
		out = append(out, Season{
			ID: int(r.SeasonID), Name: string(r.SeasonName), ShortName: string(r.ShortName),
			Playoff: bool(r.Playoff), Career: bool(r.Career), Start: start, End: end,
		})
	}
	return out, nil
}

// Seasons lists every season, newest first (the feed's order).
func (c *Client) Seasons(ctx context.Context) ([]Season, error) {
	data, err := c.get(ctx, url.Values{"feed": {"modulekit"}, "view": {"seasons"}})
	if err != nil {
		return nil, err
	}
	return parseSeasons(c.audit, data)
}
