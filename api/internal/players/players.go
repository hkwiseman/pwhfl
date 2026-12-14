// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package players serves one player's profile over HTTP:
//
//	GET /api/players/{id}?season=ID
//
// The profile has the player's details, the seasons she has games in, her
// fantasy totals for one season and a log of that season's games with the
// fantasy points of each. Without ?season it uses the newest season she
// has games in. Totals come from the leaders package, so the profile and
// the leaders table always agree.
package players

import (
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/leaders"
	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Response is the body of GET /api/players/{id}. Season is null and both
// stat sections are null when the player has no saved games; a section is
// null when she has no games of that kind in the season.
type Response struct {
	Player  Player  `json:"player"`
	Seasons []int   `json:"seasons"`
	Season  *int    `json:"season"`
	Skater  *Skater `json:"skater"`
	Goalie  *Goalie `json:"goalie"`
}

// Player is the player's details and newest roster spot. Fields the feed
// didn't give, and the roster fields of a player who was never on a
// roster, are null.
type Player struct {
	ID        int     `json:"id"`
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	Shoots    *string `json:"shoots"`
	Catches   *string `json:"catches"`
	Birthdate *string `json:"birthdate"` // YYYY-MM-DD
	HeightIn  *int    `json:"heightIn"`
	Roster    *Roster `json:"roster"`
}

// Roster is the player's spot on a team in the newest season she was
// rostered.
type Roster struct {
	Season   int    `json:"season"`
	TeamCode string `json:"teamCode"`
	TeamName string `json:"teamName"`
	Jersey   string `json:"jersey"`
	Position string `json:"position"`
	Rookie   bool   `json:"rookie"`
}

// Skater is a skater's season: totals plus each game, oldest first.
type Skater struct {
	Totals leaders.SkaterJSON `json:"totals"`
	Games  []SkaterGame       `json:"games"`
}

// Goalie is a goalie's season: totals plus each game, oldest first.
type Goalie struct {
	Totals leaders.GoalieJSON `json:"totals"`
	Games  []GoalieGame       `json:"games"`
}

// Game is how one game went for the player's team.
type Game struct {
	GameID        int    `json:"gameId"`
	StartAt       string `json:"startAt"` // RFC 3339, UTC
	Team          string `json:"team"`
	Opponent      string `json:"opponent"`
	Home          bool   `json:"home"`
	Result        string `json:"result"` // "W" or "L" for her team
	TeamGoals     int    `json:"teamGoals"`
	OpponentGoals int    `json:"opponentGoals"`
	Overtime      bool   `json:"overtime"` // true for shootouts too
	Shootout      bool   `json:"shootout"`
}

// SkaterGame is one row of a skater's game log.
type SkaterGame struct {
	Game
	Position          string  `json:"position"`
	Goals             int     `json:"g"`
	Assists           int     `json:"a"`
	PowerPlayPoints   int     `json:"ppp"`
	ShortHandedPoints int     `json:"shp"`
	Shots             int     `json:"sog"`
	BlockedShots      int     `json:"blk"`
	Hits              int     `json:"hit"`
	FaceoffWins       int     `json:"fow"`
	PenaltyMinutes    int     `json:"pim"`
	Points            float64 `json:"fp"`
}

// GoalieGame is one row of a goalie's game log.
type GoalieGame struct {
	Game
	Started        bool    `json:"started"`
	Decision       string  `json:"decision"` // W, L, OTL, SOL, or "" when the other goalie got it
	Seconds        int     `json:"seconds"`
	ShotsAgainst   int     `json:"sa"`
	Saves          int     `json:"sv"`
	GoalsAgainst   int     `json:"ga"`
	Shutout        bool    `json:"so"`
	Goals          int     `json:"g"`
	Assists        int     `json:"a"`
	PenaltyMinutes int     `json:"pim"`
	Points         float64 `json:"fp"`
}

// Build scores a profile with s and shapes the response.
func Build(s scoring.Settings, p store.PlayerProfile) Response {
	b := p.Bio
	out := Response{
		Player: Player{
			ID: b.ID, FirstName: b.FirstName, LastName: b.LastName,
			Shoots: b.Shoots, Catches: b.Catches, HeightIn: b.HeightIn,
		},
		Seasons: p.Seasons,
	}
	if out.Seasons == nil {
		out.Seasons = []int{}
	}
	if b.Birthdate != nil {
		d := b.Birthdate.Format(time.DateOnly)
		out.Player.Birthdate = &d
	}
	if b.Season != 0 {
		out.Player.Roster = &Roster{
			Season: b.Season, TeamCode: b.TeamCode, TeamName: b.TeamName,
			Jersey: b.Jersey, Position: b.Position, Rookie: b.Rookie,
		}
	}
	if p.Season != 0 {
		season := p.Season
		out.Season = &season
	}

	if len(p.Skater) > 0 {
		lines := make([]store.SkaterLine, len(p.Skater))
		sk := &Skater{Games: make([]SkaterGame, len(p.Skater))}
		for i, g := range p.Skater {
			lines[i] = g.SkaterLine
			sk.Games[i] = SkaterGame{
				Game:     game(g.GameID, g.StartAt, g.TeamCode, g.GameResult),
				Position: g.Position,
				Goals:    g.Goals, Assists: g.Assists,
				PowerPlayPoints:   g.PowerPlayGoals + g.PowerPlayAssists,
				ShortHandedPoints: g.ShortHandedGoals + g.ShortHandedAssists,
				Shots:             g.Shots, BlockedShots: g.BlockedShots, Hits: g.Hits,
				FaceoffWins: g.FaceoffWins, PenaltyMinutes: g.PenaltyMinutes,
				Points: leaders.SkaterGamePoints(s, g.SkaterLine).Float64(),
			}
		}
		sk.Totals = leaders.ToSkaterJSON(leaders.Skaters(s, lines)[0])
		out.Skater = sk
	}

	if len(p.Goalie) > 0 {
		lines := make([]store.GoalieLine, len(p.Goalie))
		gk := &Goalie{Games: make([]GoalieGame, len(p.Goalie))}
		for i, g := range p.Goalie {
			lines[i] = g.GoalieLine
			gk.Games[i] = GoalieGame{
				Game:     game(g.GameID, g.StartAt, g.TeamCode, g.GameResult),
				Started:  g.Started,
				Decision: g.Decision,
				Seconds:  g.Seconds, ShotsAgainst: g.ShotsAgainst, Saves: g.Saves, GoalsAgainst: g.GoalsAgainst,
				Shutout: g.Shutout, Goals: g.Goals, Assists: g.Assists, PenaltyMinutes: g.PenaltyMinutes,
				Points: leaders.GoalieGamePoints(s, g.GoalieLine).Float64(),
			}
		}
		gk.Totals = leaders.ToGoalieJSON(leaders.Goalies(s, lines)[0])
		out.Goalie = gk
	}
	return out
}

func game(id int, start time.Time, team string, r store.GameResult) Game {
	result := "L"
	if r.TeamGoals > r.OpponentGoals {
		result = "W"
	}
	return Game{
		GameID: id, StartAt: start.UTC().Format(time.RFC3339), Team: team,
		Opponent: r.OpponentCode, Home: r.Home, Result: result,
		TeamGoals: r.TeamGoals, OpponentGoals: r.OpponentGoals,
		Overtime: r.Overtime, Shootout: r.Shootout,
	}
}
