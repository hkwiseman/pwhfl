// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeChecker struct {
	id  *Identity
	err error
}

func (f fakeChecker) Identify(context.Context, *http.Request) (*Identity, error) { return f.id, f.err }

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestRequireAndMe(t *testing.T) {
	ann := &Identity{ID: "id-1", Email: "ann@example.com"}
	tests := []struct {
		name     string
		checker  Checker
		wantCode int
		wantBody string
	}{
		{"signed in", fakeChecker{id: ann}, http.StatusOK, `{"id":"id-1","email":"ann@example.com"}`},
		{"signed out", fakeChecker{}, http.StatusUnauthorized, `{"error":"sign in to see this"}`},
		{"kratos down", fakeChecker{err: errors.New("dial tcp: refused")}, http.StatusServiceUnavailable, `{"error":"sign-in is not available right now"}`},
		{"not configured", nil, http.StatusServiceUnavailable, `{"error":"sign-in is not available right now"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Require(tc.checker, discard, MeHandler(discard)).ServeHTTP(rec,
				httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/me", nil))
			if rec.Code != tc.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantCode)
			}
			var got any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("body %q: %v", rec.Body.String(), err)
			}
			if gb, _ := json.Marshal(got); string(gb) != mustCompact(tc.wantBody) {
				t.Errorf("body = %s, want %s", gb, tc.wantBody)
			}
			if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", cc)
			}
		})
	}
}

func TestMeWithoutRequire(t *testing.T) {
	rec := httptest.NewRecorder()
	MeHandler(discard).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func mustCompact(s string) string {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		panic(err)
	}
	b, _ := json.Marshal(v)
	return string(b)
}
