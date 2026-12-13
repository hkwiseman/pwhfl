// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package health reports whether the API and the things it depends on are up.
package health

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// Pinger is anything that can tell us it is reachable. The Postgres pool
// satisfies it, and tests can pass a fake.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Status values used in the response body.
const (
	StatusOK          = "ok"
	StatusDegraded    = "degraded"
	StatusUnavailable = "unavailable"
)

// Response is the JSON body returned by the health endpoint.
type Response struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// Handler returns an http.Handler that pings the database and reports the
// result. It answers 200 when everything is up and 503 when the database is
// not, so a load balancer or Docker health check can act on the status code
// alone. Error details go to the log, never to the client.
func Handler(db Pinger, timeout time.Duration, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		resp := Response{Status: StatusOK, Database: StatusOK}
		code := http.StatusOK

		if err := db.Ping(ctx); err != nil {
			logger.Warn("health check: database ping failed", "error", err)
			resp = Response{Status: StatusDegraded, Database: StatusUnavailable}
			code = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(code)
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			logger.Error("health check: writing response", "error", err)
		}
	})
}
