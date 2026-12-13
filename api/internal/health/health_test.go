// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package health

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

// slowPinger blocks until the request context is cancelled, to prove the
// handler enforces its timeout instead of hanging.
type slowPinger struct{}

func (slowPinger) Ping(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestHandler(t *testing.T) {
	tests := []struct {
		name     string
		db       Pinger
		wantCode int
		want     Response
	}{
		{
			name:     "database up",
			db:       fakePinger{},
			wantCode: http.StatusOK,
			want:     Response{Status: StatusOK, Database: StatusOK},
		},
		{
			name:     "database down",
			db:       fakePinger{err: errors.New("connection refused")},
			wantCode: http.StatusServiceUnavailable,
			want:     Response{Status: StatusDegraded, Database: StatusUnavailable},
		},
		{
			name:     "database hangs past timeout",
			db:       slowPinger{},
			wantCode: http.StatusServiceUnavailable,
			want:     Response{Status: StatusDegraded, Database: StatusUnavailable},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := Handler(tc.db, 50*time.Millisecond, discardLogger())
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/health", nil))

			if rec.Code != tc.wantCode {
				t.Errorf("status code = %d, want %d", rec.Code, tc.wantCode)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}

			var got Response
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decoding body %q: %v", rec.Body.String(), err)
			}
			if got != tc.want {
				t.Errorf("body = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestHandlerDoesNotLeakErrorDetails(t *testing.T) {
	secret := "password=hunter2 host=db.internal"
	h := Handler(fakePinger{err: errors.New(secret)}, time.Second, discardLogger())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/health", nil))

	if body := rec.Body.String(); strings.Contains(body, "hunter2") || strings.Contains(body, "db.internal") {
		t.Errorf("response body leaks error details: %s", body)
	}
}
