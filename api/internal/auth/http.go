// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package auth

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

type ctxKey struct{}

// FromContext returns the signed-in person that Require stored, or nil.
func FromContext(ctx context.Context) *Identity {
	id, _ := ctx.Value(ctxKey{}).(*Identity)
	return id
}

// Require wraps a handler that needs a signed-in person. Signed-out
// requests get 401; if sign-in can't be checked (Kratos down, or checker
// nil because sign-in isn't configured), they get 503. The handler can read
// the person with FromContext.
func Require(checker Checker, logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if checker == nil {
			writeError(w, logger, http.StatusServiceUnavailable, "sign-in is not available right now")
			return
		}
		id, err := checker.Identify(r.Context(), r)
		if err != nil {
			// Details go to the log, never to the client.
			logger.Error("checking sign-in", "error", err)
			writeError(w, logger, http.StatusServiceUnavailable, "sign-in is not available right now")
			return
		}
		if id == nil {
			writeError(w, logger, http.StatusUnauthorized, "sign in to see this")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	})
}

// MeResponse is the body of GET /api/me.
type MeResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// MeHandler answers GET /api/me with the signed-in person. Wrap it in Require.
func MeHandler(logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := FromContext(r.Context())
		if id == nil { // only if someone forgets Require
			writeError(w, logger, http.StatusUnauthorized, "sign in to see this")
			return
		}
		writeJSON(w, logger, http.StatusOK, MeResponse{ID: id.ID, Email: id.Email})
	})
}

func writeError(w http.ResponseWriter, logger *slog.Logger, code int, msg string) {
	writeJSON(w, logger, code, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	// Answers depend on who is asking, so nothing may cache them.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Error("writing response", "error", err)
	}
}
