// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package schedule serves the season schedule and standings over HTTP:
//
//	GET /api/schedule    every game of the season, played or not
//	GET /api/standings   the league table, and each conference's
//
// Both take an optional ?season=ID and default to the newest season with
// a saved schedule. /api/schedule also takes ?team=CODE to list one
// team's games.
package schedule

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/standings"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Reader is the part of store.Store these handlers use.
type Reader interface {
	LatestScheduleSeason(ctx context.Context) (int, error)
	SeasonScheduleView(ctx context.Context, seasonID int) (store.ScheduleView, error)
}

// Team names a team in the JSON responses.
type Team struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Game states in the JSON responses.
const (
	StateScheduled = "scheduled"
	StateLive      = "live"
	StateFinal     = "final"
)

// Game is one game in GET /api/schedule.
type Game struct {
	ID int `json:"id"`
	// Start is in UTC (RFC 3339). When TimeTBD is true only its date, in
	// Eastern time, is meaningful.
	Start   time.Time `json:"start"`
	TimeTBD bool      `json:"timeTbd"`
	Home    Team      `json:"home"`
	Visitor Team      `json:"visitor"`
	// Goals are null until the game starts.
	HomeGoals    *int   `json:"homeGoals"`
	VisitorGoals *int   `json:"visitorGoals"`
	State        string `json:"state"`      // scheduled, live or final
	StatusText   string `json:"statusText"` // the feed's own label: "Final OT", "7:00 pm EST"
	Overtime     bool   `json:"overtime"`
	Shootout     bool   `json:"shootout"`
	// Takeover is true for Takeover Tour games, played away from the home
	// team's arena.
	Takeover bool   `json:"takeover"`
	Venue    string `json:"venue"`
}

// ScheduleResponse is the body of GET /api/schedule.
type ScheduleResponse struct {
	Season int    `json:"season"`
	Games  []Game `json:"games"`
}

// Row is one team's line in GET /api/standings. Wins and losses are split
// by how the game ended; the league's own table folds shootouts into its
// OTW and OTL columns.
type Row struct {
	Rank           int  `json:"rank"`
	Team           Team `json:"team"`
	GamesPlayed    int  `json:"gp"`
	RegulationWins int  `json:"regulationWins"`
	OvertimeWins   int  `json:"overtimeWins"`
	ShootoutWins   int  `json:"shootoutWins"`
	OvertimeLosses int  `json:"overtimeLosses"`
	ShootoutLosses int  `json:"shootoutLosses"`
	Losses         int  `json:"losses"`
	Points         int  `json:"points"`
	GoalsFor       int  `json:"goalsFor"`
	GoalsAgainst   int  `json:"goalsAgainst"`
}

// Table is a named, ranked list of rows.
type Table struct {
	Name string `json:"name"`
	Rows []Row  `json:"rows"`
}

// StandingsResponse is the body of GET /api/standings. Conferences is
// empty for a season without conferences (2025-26 had none).
type StandingsResponse struct {
	Season      int     `json:"season"`
	League      Table   `json:"league"`
	Conferences []Table `json:"conferences"`
}

var codeRE = regexp.MustCompile(`^[A-Za-z]{2,4}$`)

const timeout = 5 * time.Second

// ScheduleHandler serves GET /api/schedule.
func ScheduleHandler(db Reader, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query, ok := parseQuery(w, r, logger)
		if !ok {
			return
		}
		code := query.Get("team")
		if code != "" && !codeRE.MatchString(code) {
			writeError(w, logger, http.StatusBadRequest, "team must be a team code like MTL")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		season, teams, games, ok := load(ctx, w, query, db, logger)
		if !ok {
			return
		}
		byID := make(map[int]store.Team, len(teams))
		teamID := 0
		for _, t := range teams {
			byID[t.ID] = t
			if strings.EqualFold(t.Code, code) {
				teamID = t.ID
			}
		}
		if code != "" && teamID == 0 {
			writeError(w, logger, http.StatusNotFound, "no such team in that season")
			return
		}
		out := ScheduleResponse{Season: season, Games: make([]Game, 0, len(games))}
		for _, g := range games {
			if teamID != 0 && g.HomeTeamID != teamID && g.VisitorTeamID != teamID {
				continue
			}
			out.Games = append(out.Games, game(g, byID))
		}
		writeJSON(w, logger, http.StatusOK, out)
	})
}

// StandingsHandler serves GET /api/standings.
func StandingsHandler(db Reader, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query, ok := parseQuery(w, r, logger)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		season, teams, games, ok := load(ctx, w, query, db, logger)
		if !ok {
			return
		}
		league := standings.Compute(teams, games)
		out := StandingsResponse{Season: season, League: table("League", league), Conferences: []Table{}}
		var names []string
		seen := map[string]bool{}
		for _, t := range teams {
			if t.Conference != "" && !seen[t.Conference] {
				seen[t.Conference] = true
				names = append(names, t.Conference)
			}
		}
		if len(names) > 1 {
			slices.Sort(names) // Eastern before Western
			for _, n := range names {
				out.Conferences = append(out.Conferences, table(n, standings.Conference(league, n, games)))
			}
		}
		writeJSON(w, logger, http.StatusOK, out)
	})
}

// parseQuery parses the query string, answering 400 itself when it is
// malformed (url.Values.Get would silently drop a bad parameter and fall
// back to a default).
func parseQuery(w http.ResponseWriter, r *http.Request, logger *slog.Logger) (url.Values, bool) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeError(w, logger, http.StatusBadRequest, "the query string is malformed")
		return nil, false
	}
	return query, true
}

// load reads the season, its teams and its schedule (from one snapshot),
// writing the error response itself and returning false on failure.
func load(ctx context.Context, w http.ResponseWriter, query url.Values, db Reader, logger *slog.Logger) (int, []store.Team, []store.ScheduleGame, bool) {
	season, ok := pickSeason(ctx, w, query, db, logger)
	if !ok {
		return 0, nil, nil, false
	}
	view, err := db.SeasonScheduleView(ctx, season)
	if err != nil {
		serverError(w, logger, "reading schedule", err)
		return 0, nil, nil, false
	}
	teams, games := view.Teams, view.Games
	if len(games) == 0 {
		writeError(w, logger, http.StatusNotFound, "no schedule has been imported for that season")
		return 0, nil, nil, false
	}
	return season, teams, games, true
}

func game(g store.ScheduleGame, teams map[int]store.Team) Game {
	out := Game{
		ID: g.ID, Start: g.StartAt.UTC(), TimeTBD: g.TimeTBD,
		Home: teamRef(teams[g.HomeTeamID]), Visitor: teamRef(teams[g.VisitorTeamID]),
		State: StateScheduled, StatusText: g.StatusText,
		Overtime: g.Overtime, Shootout: g.Shootout,
		Takeover: strings.EqualFold(g.GameType, "Takeover Tour"), Venue: g.Venue,
	}
	if g.Started {
		hg, vg := g.HomeGoals, g.VisitorGoals
		out.HomeGoals, out.VisitorGoals = &hg, &vg
		out.State = StateLive
	}
	if g.Final {
		out.State = StateFinal
	}
	return out
}

func table(name string, rows []standings.Row) Table {
	out := Table{Name: name, Rows: make([]Row, 0, len(rows))}
	for i, r := range rows {
		out.Rows = append(out.Rows, Row{
			Rank: i + 1, Team: teamRef(r.Team), GamesPlayed: r.GamesPlayed,
			RegulationWins: r.RegulationWins, OvertimeWins: r.OvertimeWins, ShootoutWins: r.ShootoutWins,
			OvertimeLosses: r.OvertimeLosses, ShootoutLosses: r.ShootoutLosses, Losses: r.Losses,
			Points: r.Points, GoalsFor: r.GoalsFor, GoalsAgainst: r.GoalsAgainst,
		})
	}
	return out
}

func teamRef(t store.Team) Team { return Team{Code: t.Code, Name: t.Name} }

// pickSeason reads ?season=, or falls back to the newest season with a
// saved schedule (not the newest roster import, which comes first).
func pickSeason(ctx context.Context, w http.ResponseWriter, query url.Values, db Reader, logger *slog.Logger) (int, bool) {
	if v := query.Get("season"); v != "" {
		season, err := strconv.Atoi(v)
		if err != nil || season <= 0 || season > 10000 {
			writeError(w, logger, http.StatusBadRequest, "season must be a positive whole number")
			return 0, false
		}
		return season, true
	}
	season, err := db.LatestScheduleSeason(ctx)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, logger, http.StatusNotFound, "no schedule has been imported yet")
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
	// Results come in a few times a day; a short cache is plenty.
	if status == http.StatusOK {
		w.Header().Set("Cache-Control", "public, max-age=60")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Error("schedule: writing response", "error", err)
	}
}

func writeError(w http.ResponseWriter, logger *slog.Logger, status int, msg string) {
	writeJSON(w, logger, status, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, logger *slog.Logger, what string, err error) {
	logger.Error("schedule: "+what, "error", err)
	writeError(w, logger, http.StatusInternalServerError, "something went wrong")
}
