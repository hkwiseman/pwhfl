// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package server wires HTTP routes to their handlers. Keeping this separate
// from main means the full router can be tested without starting a process.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/auth"
	"github.com/hkwiseman/pwhfl/api/internal/health"
	"github.com/hkwiseman/pwhfl/api/internal/leaders"
	"github.com/hkwiseman/pwhfl/api/internal/players"
	"github.com/hkwiseman/pwhfl/api/internal/rosters"
)

// Deps holds everything the routes need. New dependencies (stores, feed
// clients) get added here as later tickets need them.
type Deps struct {
	DB      health.Pinger
	Rosters rosters.Reader
	Leaders leaders.Reader
	Players players.Reader
	// Auth tells who is signed in. Nil means sign-in isn't configured, and
	// routes that need it answer 503.
	Auth   auth.Checker
	Logger *slog.Logger
}

// NewRouter returns the API's routes. It uses the standard library's
// ServeMux, which has supported method and path patterns since Go 1.22.
func NewRouter(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /api/health", health.Handler(d.DB, 2*time.Second, d.Logger))
	mux.Handle("GET /api/teams", rosters.TeamsHandler(d.Rosters, d.Logger))
	mux.Handle("GET /api/teams/{code}/roster", rosters.RosterHandler(d.Rosters, d.Logger))
	mux.Handle("GET /api/leaders", leaders.Handler(d.Leaders, d.Logger))
	mux.Handle("GET /api/players/{id}", players.Handler(d.Players, d.Logger))
	mux.Handle("GET /api/me", auth.Require(d.Auth, d.Logger, auth.MeHandler(d.Logger)))
	return mux
}
