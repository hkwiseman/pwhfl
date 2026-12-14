// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package players

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/scoring"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Reader is the part of store.Store the handler uses, so tests can pass a
// fake.
type Reader interface {
	PlayerProfile(ctx context.Context, id, seasonID int) (store.PlayerProfile, error)
}

const timeout = 5 * time.Second

// idRE allows feed player IDs: 1 to 9 digits, so the value always fits
// in an int.
var idRE = regexp.MustCompile(`^[0-9]{1,9}$`)

// Handler serves GET /api/players/{id} with the standard scoring.
func Handler(db Reader, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := r.PathValue("id")
		if !idRE.MatchString(raw) {
			writeError(w, logger, http.StatusBadRequest, "player id must be a positive whole number")
			return
		}
		id, _ := strconv.Atoi(raw)
		if id == 0 {
			writeError(w, logger, http.StatusBadRequest, "player id must be a positive whole number")
			return
		}
		season := 0
		if v := r.URL.Query().Get("season"); v != "" {
			s, err := strconv.Atoi(v)
			if err != nil || s <= 0 || s > 10000 {
				writeError(w, logger, http.StatusBadRequest, "season must be a positive whole number")
				return
			}
			season = s
		}

		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		p, err := db.PlayerProfile(ctx, id, season)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, logger, http.StatusNotFound, "no player with that id")
			return
		}
		if err != nil {
			logger.Error("players: reading profile", "id", id, "error", err)
			writeError(w, logger, http.StatusInternalServerError, "something went wrong")
			return
		}
		writeJSON(w, logger, http.StatusOK, Build(scoring.Default(), p))
	})
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	// Same short cache as the leaders and rosters APIs, so a re-import
	// shows up within a minute.
	if status == http.StatusOK {
		w.Header().Set("Cache-Control", "public, max-age=60")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Error("players: writing response", "error", err)
	}
}

func writeError(w http.ResponseWriter, logger *slog.Logger, status int, msg string) {
	writeJSON(w, logger, status, map[string]string{"error": msg})
}
