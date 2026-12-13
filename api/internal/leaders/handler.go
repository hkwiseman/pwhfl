// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package leaders

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Reader is the part of store.Store the handler uses, so tests can pass a
// fake.
type Reader interface {
	LatestGameSeason(ctx context.Context) (int, error)
	SkaterLines(ctx context.Context, seasonID int) ([]store.SkaterLine, error)
	GoalieLines(ctx context.Context, seasonID int) ([]store.GoalieLine, error)
}

// Response is the body of GET /api/leaders. Points are numbers with up to
// two decimals.
type Response struct {
	Season  int          `json:"season"`
	Skaters []SkaterJSON `json:"skaters"`
	Goalies []GoalieJSON `json:"goalies"`
}

// SkaterJSON is a Skater in the response.
type SkaterJSON struct {
	ID                int      `json:"id"`
	FirstName         string   `json:"firstName"`
	LastName          string   `json:"lastName"`
	Position          string   `json:"position"`
	Teams             []string `json:"teams"`
	GamesPlayed       int      `json:"gp"`
	Goals             int      `json:"g"`
	Assists           int      `json:"a"`
	PowerPlayPoints   int      `json:"ppp"`
	ShortHandedPoints int      `json:"shp"`
	Shots             int      `json:"sog"`
	BlockedShots      int      `json:"blk"`
	Hits              int      `json:"hit"`
	FaceoffWins       int      `json:"fow"`
	PenaltyMinutes    int      `json:"pim"`
	HatTricks         int      `json:"hatTricks"`
	Points            float64  `json:"fp"`
	PointsPerGame     float64  `json:"fpPerGame"`
}

// GoalieJSON is a Goalie in the response.
type GoalieJSON struct {
	ID             int      `json:"id"`
	FirstName      string   `json:"firstName"`
	LastName       string   `json:"lastName"`
	Teams          []string `json:"teams"`
	GamesPlayed    int      `json:"gp"`
	GamesStarted   int      `json:"gs"`
	Wins           int      `json:"w"`
	Losses         int      `json:"l"`
	OTLosses       int      `json:"otl"`
	Shutouts       int      `json:"so"`
	Saves          int      `json:"sv"`
	GoalsAgainst   int      `json:"ga"`
	Goals          int      `json:"g"`
	Assists        int      `json:"a"`
	PenaltyMinutes int      `json:"pim"`
	Points         float64  `json:"fp"`
	PointsPerGame  float64  `json:"fpPerGame"`
}

const timeout = 5 * time.Second

// Handler serves GET /api/leaders with the standard scoring.
func Handler(db Reader, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		season, ok := pickSeason(ctx, w, r, db, logger)
		if !ok {
			return
		}
		sk, err := db.SkaterLines(ctx, season)
		if err != nil {
			serverError(w, logger, "reading skater lines", err)
			return
		}
		gl, err := db.GoalieLines(ctx, season)
		if err != nil {
			serverError(w, logger, "reading goalie lines", err)
			return
		}
		if len(sk) == 0 && len(gl) == 0 {
			writeError(w, logger, http.StatusNotFound, "no games have been imported for that season")
			return
		}
		writeJSON(w, logger, http.StatusOK, Build(season, scoring.Default(), sk, gl))
	})
}

// Build scores the lines and shapes the response.
func Build(season int, s scoring.Settings, sk []store.SkaterLine, gl []store.GoalieLine) Response {
	out := Response{Season: season, Skaters: []SkaterJSON{}, Goalies: []GoalieJSON{}}
	for _, k := range Skaters(s, sk) {
		out.Skaters = append(out.Skaters, ToSkaterJSON(k))
	}
	for _, g := range Goalies(s, gl) {
		out.Goalies = append(out.Goalies, ToGoalieJSON(g))
	}
	return out
}

// ToSkaterJSON shapes a Skater for a response.
func ToSkaterJSON(k Skater) SkaterJSON {
	return SkaterJSON{
		ID: k.ID, FirstName: k.FirstName, LastName: k.LastName, Position: k.Position, Teams: k.Teams,
		GamesPlayed: k.GamesPlayed, Goals: k.Goals, Assists: k.Assists,
		PowerPlayPoints: k.PowerPlayPoints, ShortHandedPoints: k.ShortHandedPoints,
		Shots: k.Shots, BlockedShots: k.BlockedShots, Hits: k.Hits, FaceoffWins: k.FaceoffWins,
		PenaltyMinutes: k.PenaltyMinutes, HatTricks: k.HatTricks,
		Points: k.Points.Float64(), PointsPerGame: k.PointsPerGame.Float64(),
	}
}

// ToGoalieJSON shapes a Goalie for a response.
func ToGoalieJSON(g Goalie) GoalieJSON {
	return GoalieJSON{
		ID: g.ID, FirstName: g.FirstName, LastName: g.LastName, Teams: g.Teams,
		GamesPlayed: g.GamesPlayed, GamesStarted: g.GamesStarted,
		Wins: g.Wins, Losses: g.Losses, OTLosses: g.OTLosses, Shutouts: g.Shutouts,
		Saves: g.Saves, GoalsAgainst: g.GoalsAgainst,
		Goals: g.Goals, Assists: g.Assists, PenaltyMinutes: g.PenaltyMinutes,
		Points: g.Points.Float64(), PointsPerGame: g.PointsPerGame.Float64(),
	}
}

// pickSeason reads ?season=, or falls back to the newest season with
// games. It writes the error response itself and returns false on failure.
func pickSeason(ctx context.Context, w http.ResponseWriter, r *http.Request, db Reader, logger *slog.Logger) (int, bool) {
	if v := r.URL.Query().Get("season"); v != "" {
		season, err := strconv.Atoi(v)
		if err != nil || season <= 0 || season > 10000 {
			writeError(w, logger, http.StatusBadRequest, "season must be a positive whole number")
			return 0, false
		}
		return season, true
	}
	season, err := db.LatestGameSeason(ctx)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, logger, http.StatusNotFound, "no games have been imported yet")
		return 0, false
	}
	if err != nil {
		serverError(w, logger, "finding latest season", err)
		return 0, false
	}
	return season, true
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	// Past seasons don't change; a short cache still lets a re-import show
	// up within a minute.
	if status == http.StatusOK {
		w.Header().Set("Cache-Control", "public, max-age=60")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Error("leaders: writing response", "error", err)
	}
}

func writeError(w http.ResponseWriter, logger *slog.Logger, status int, msg string) {
	writeJSON(w, logger, status, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, logger *slog.Logger, what string, err error) {
	logger.Error("leaders: "+what, "error", err)
	writeError(w, logger, http.StatusInternalServerError, "something went wrong")
}
