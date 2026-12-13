// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package projections

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"sort"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/leaders"
	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// RegularSeasons are the feed's regular-season IDs, newest first. Only
// these are used as history: playoff (9) and preseason (10) games would
// skew per-game rates if they were ever imported.
var RegularSeasons = []int{11, 8, 5, 1}

// Reader is the part of store.Store the handler uses, so tests can pass a
// fake.
type Reader interface {
	LatestSeason(ctx context.Context) (int, error)
	SeasonPlayers(ctx context.Context, seasonID int) ([]store.RosterPlayer, error)
	SeasonLines(ctx context.Context, seasonID int) (store.SeasonLines, error)
}

// Response is the body of GET /api/projections. Points and rates are
// numbers with up to two (points) or three (rates) decimals.
type Response struct {
	Season  int          `json:"season"`  // the season projected
	BasedOn []int        `json:"basedOn"` // past seasons used, most recent first
	Games   int          `json:"games"`   // games in the projected season
	Players []PlayerJSON `json:"players"` // sorted by projected FP/G, best first
}

// PlayerJSON is one player's projection.
type PlayerJSON struct {
	ID            int              `json:"id"`
	FirstName     string           `json:"firstName"`
	LastName      string           `json:"lastName"`
	Position      string           `json:"position"`
	Team          string           `json:"team"`
	Estimate      bool             `json:"estimate"` // rookie average, no PWHL history
	History       []SeasonJSON     `json:"history"`
	PointsPerGame float64          `json:"fpPerGame"`
	SeasonPoints  float64          `json:"fp"`
	Skater        *SkaterRatesJSON `json:"skater,omitempty"`
	ShootingPct   *float64         `json:"shootingPct,omitempty"`
	Goalie        *GoalieRatesJSON `json:"goalie,omitempty"`
}

// SeasonJSON is one past season of a player's history.
type SeasonJSON struct {
	Season        int     `json:"season"`
	GamesPlayed   int     `json:"gp"`
	PointsPerGame float64 `json:"fpPerGame"`
}

// SkaterRatesJSON and GoalieRatesJSON are per-game rates, rounded to three
// decimals.
type (
	SkaterRatesJSON struct {
		Goals             float64 `json:"g"`
		Assists           float64 `json:"a"`
		PowerPlayPoints   float64 `json:"ppp"`
		ShortHandedPoints float64 `json:"shp"`
		Shots             float64 `json:"sog"`
		BlockedShots      float64 `json:"blk"`
		Hits              float64 `json:"hit"`
		FaceoffWins       float64 `json:"fow"`
		PenaltyMinutes    float64 `json:"pim"`
		HatTricks         float64 `json:"hatTricks"`
	}
	GoalieRatesJSON struct {
		Wins           float64 `json:"w"`
		OTLosses       float64 `json:"otl"`
		Shutouts       float64 `json:"so"`
		Saves          float64 `json:"sv"`
		GoalsAgainst   float64 `json:"ga"`
		Goals          float64 `json:"g"`
		Assists        float64 `json:"a"`
		PenaltyMinutes float64 `json:"pim"`
	}
)

const timeout = 5 * time.Second

// Handler serves GET /api/projections: every player on the newest
// season's rosters, projected from the regular seasons before it, with the
// standard scoring and DefaultParams.
func Handler(db Reader, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		season, err := db.LatestSeason(ctx)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, logger, http.StatusNotFound, "no rosters have been imported yet")
			return
		}
		if err != nil {
			serverError(w, logger, "finding latest season", err)
			return
		}
		players, err := db.SeasonPlayers(ctx, season)
		if err != nil {
			serverError(w, logger, "reading players", err)
			return
		}
		s := scoring.Default()
		p := DefaultParams()
		var history []Season
		for _, id := range RegularSeasons {
			if id >= season || len(history) == len(p.Weights) {
				continue
			}
			lines, err := db.SeasonLines(ctx, id)
			if err != nil {
				serverError(w, logger, "reading season lines", err)
				return
			}
			if len(lines.Skaters) == 0 && len(lines.Goalies) == 0 {
				continue // not imported
			}
			history = append(history, Season{ID: id,
				Skaters: leaders.Skaters(s, lines.Skaters), Goalies: leaders.Goalies(s, lines.Goalies)})
		}
		if len(history) == 0 {
			writeError(w, logger, http.StatusNotFound, "no past seasons have been imported yet")
			return
		}
		writeJSON(w, logger, http.StatusOK, Build(season, s, p, history, players))
	})
}

// Build projects the players and shapes the response.
func Build(season int, s scoring.Settings, p Params, history []Season, players []store.RosterPlayer) Response {
	targets := make([]Target, 0, len(players))
	for _, pl := range players {
		targets = append(targets, Target{ID: pl.ID, FirstName: pl.FirstName, LastName: pl.LastName,
			Position: pl.Position, Team: pl.TeamCode})
	}
	out := Response{Season: season, Games: p.Games, Players: []PlayerJSON{}}
	for _, h := range history {
		out.BasedOn = append(out.BasedOn, h.ID)
	}
	for _, pr := range Project(s, p, history, targets) {
		j := PlayerJSON{
			ID: pr.ID, FirstName: pr.FirstName, LastName: pr.LastName, Position: pr.Position, Team: pr.Team,
			Estimate: pr.Estimate, History: []SeasonJSON{},
			PointsPerGame: pr.PointsPerGame.Float64(), SeasonPoints: pr.SeasonPoints.Float64(),
		}
		for _, h := range pr.History {
			j.History = append(j.History, SeasonJSON{Season: h.Season, GamesPlayed: h.GamesPlayed,
				PointsPerGame: h.PointsPerGame.Float64()})
		}
		if r := pr.Skater; r != nil {
			j.Skater = &SkaterRatesJSON{
				Goals: round3(r.Goals), Assists: round3(r.Assists), PowerPlayPoints: round3(r.PowerPlayPoints),
				ShortHandedPoints: round3(r.ShortHandedPoints), Shots: round3(r.Shots),
				BlockedShots: round3(r.BlockedShots), Hits: round3(r.Hits), FaceoffWins: round3(r.FaceoffWins),
				PenaltyMinutes: round3(r.PenaltyMinutes), HatTricks: round3(r.HatTricks),
			}
			pct := round3(pr.ShootingPct)
			j.ShootingPct = &pct
		}
		if r := pr.Goalie; r != nil {
			j.Goalie = &GoalieRatesJSON{
				Wins: round3(r.Wins), OTLosses: round3(r.OTLosses), Shutouts: round3(r.Shutouts),
				Saves: round3(r.Saves), GoalsAgainst: round3(r.GoalsAgainst), Goals: round3(r.Goals),
				Assists: round3(r.Assists), PenaltyMinutes: round3(r.PenaltyMinutes),
			}
		}
		out.Players = append(out.Players, j)
	}
	sort.SliceStable(out.Players, func(i, k int) bool {
		a, b := out.Players[i], out.Players[k]
		if a.PointsPerGame != b.PointsPerGame {
			return a.PointsPerGame > b.PointsPerGame
		}
		if a.LastName != b.LastName {
			return a.LastName < b.LastName
		}
		return a.ID < b.ID
	})
	return out
}

func round3(x float64) float64 { return math.Round(x*1000) / 1000 }

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	if status == http.StatusOK {
		w.Header().Set("Cache-Control", "public, max-age=60")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Error("projections: writing response", "error", err)
	}
}

func writeError(w http.ResponseWriter, logger *slog.Logger, status int, msg string) {
	writeJSON(w, logger, status, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, logger *slog.Logger, what string, err error) {
	logger.Error("projections: "+what, "error", err)
	writeError(w, logger, http.StatusInternalServerError, "something went wrong")
}
