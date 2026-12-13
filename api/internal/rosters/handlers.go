// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package rosters serves teams and team rosters over HTTP:
//
//	GET /api/teams                 the season's teams
//	GET /api/teams/{code}/roster   one team's players and staff
//
// Both take an optional ?season=ID and default to the newest season that
// has been imported.
package rosters

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Reader is the part of store.Store these handlers use, so tests can pass
// a fake.
type Reader interface {
	LatestSeason(ctx context.Context) (int, error)
	Teams(ctx context.Context, seasonID int) ([]store.Team, error)
	Roster(ctx context.Context, seasonID int, code string) (store.TeamRoster, error)
}

// Team is a team in the JSON responses.
type Team struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	City       string `json:"city"`
	Nickname   string `json:"nickname"`
	Conference string `json:"conference"`
}

// TeamsResponse is the body of GET /api/teams.
type TeamsResponse struct {
	Season int    `json:"season"`
	Teams  []Team `json:"teams"`
}

// Player is a rostered player in the JSON responses. Fields the feed
// didn't give are null.
type Player struct {
	ID        int     `json:"id"`
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	Jersey    string  `json:"jersey"`
	Position  string  `json:"position"`
	Shoots    *string `json:"shoots"`
	Catches   *string `json:"catches"`
	Birthdate *string `json:"birthdate"` // YYYY-MM-DD
	HeightIn  *int    `json:"heightIn"`
	Rookie    bool    `json:"rookie"`
}

// Staff is a coach or manager in the JSON responses.
type Staff struct {
	ID        int    `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Role      string `json:"role"`
}

// RosterResponse is the body of GET /api/teams/{code}/roster.
type RosterResponse struct {
	Season  int      `json:"season"`
	Team    Team     `json:"team"`
	Players []Player `json:"players"`
	Staff   []Staff  `json:"staff"`
}

// codeRE limits team codes to what the league uses, so odd input never
// reaches the database.
var codeRE = regexp.MustCompile(`^[A-Za-z]{2,4}$`)

const timeout = 5 * time.Second

// TeamsHandler serves GET /api/teams.
func TeamsHandler(db Reader, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		season, ok := pickSeason(ctx, w, r, db, logger)
		if !ok {
			return
		}
		teams, err := db.Teams(ctx, season)
		if err != nil {
			serverError(w, logger, "listing teams", err)
			return
		}
		if len(teams) == 0 {
			writeError(w, logger, http.StatusNotFound, "no rosters have been imported for that season")
			return
		}
		out := TeamsResponse{Season: season, Teams: make([]Team, 0, len(teams))}
		for _, t := range teams {
			out.Teams = append(out.Teams, team(t))
		}
		writeJSON(w, logger, http.StatusOK, out)
	})
}

// RosterHandler serves GET /api/teams/{code}/roster.
func RosterHandler(db Reader, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		if !codeRE.MatchString(code) {
			writeError(w, logger, http.StatusNotFound, "no such team")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		season, ok := pickSeason(ctx, w, r, db, logger)
		if !ok {
			return
		}
		roster, err := db.Roster(ctx, season, code)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, logger, http.StatusNotFound, "no such team in that season")
			return
		}
		if err != nil {
			serverError(w, logger, "reading roster", err)
			return
		}
		out := RosterResponse{
			Season: season, Team: team(roster.Team),
			Players: make([]Player, 0, len(roster.Players)), Staff: make([]Staff, 0, len(roster.Staff)),
		}
		for _, p := range roster.Players {
			var birth *string
			if p.Birthdate != nil {
				s := p.Birthdate.Format(time.DateOnly)
				birth = &s
			}
			out.Players = append(out.Players, Player{
				ID: p.ID, FirstName: p.FirstName, LastName: p.LastName, Jersey: p.Jersey,
				Position: p.Position, Shoots: p.Shoots, Catches: p.Catches, Birthdate: birth,
				HeightIn: p.HeightIn, Rookie: p.Rookie,
			})
		}
		for _, m := range roster.Staff {
			out.Staff = append(out.Staff, Staff{ID: m.ID, FirstName: m.FirstName, LastName: m.LastName, Role: m.Role})
		}
		writeJSON(w, logger, http.StatusOK, out)
	})
}

// pickSeason reads ?season=, or falls back to the newest imported season.
// It writes the error response itself and returns false on failure.
func pickSeason(ctx context.Context, w http.ResponseWriter, r *http.Request, db Reader, logger *slog.Logger) (int, bool) {
	if v := r.URL.Query().Get("season"); v != "" {
		season, err := strconv.Atoi(v)
		if err != nil || season <= 0 || season > 10000 {
			writeError(w, logger, http.StatusBadRequest, "season must be a positive whole number")
			return 0, false
		}
		return season, true
	}
	season, err := db.LatestSeason(ctx)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, logger, http.StatusNotFound, "no rosters have been imported yet")
		return 0, false
	}
	if err != nil {
		serverError(w, logger, "finding latest season", err)
		return 0, false
	}
	return season, true
}

func team(t store.Team) Team {
	return Team{Code: t.Code, Name: t.Name, City: t.City, Nickname: t.Nickname, Conference: t.Conference}
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	// Rosters change at most a few times a day; a short cache is plenty.
	if status == http.StatusOK {
		w.Header().Set("Cache-Control", "public, max-age=60")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Error("rosters: writing response", "error", err)
	}
}

func writeError(w http.ResponseWriter, logger *slog.Logger, status int, msg string) {
	writeJSON(w, logger, status, map[string]string{"error": msg})
}

// serverError logs the details and sends the client a generic message.
func serverError(w http.ResponseWriter, logger *slog.Logger, what string, err error) {
	logger.Error("rosters: "+what, "error", err)
	writeError(w, logger, http.StatusInternalServerError, "something went wrong")
}
