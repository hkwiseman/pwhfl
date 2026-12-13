// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// logRecorder is a slog.Handler that keeps every record, so tests can
// check what the auditor logged.
type logRecorder struct {
	mu   sync.Mutex
	recs []string
}

func (h *logRecorder) Enabled(context.Context, slog.Level) bool { return true }
func (h *logRecorder) WithAttrs([]slog.Attr) slog.Handler       { return h }
func (h *logRecorder) WithGroup(string) slog.Handler            { return h }
func (h *logRecorder) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString(r.Message)
	r.Attrs(func(a slog.Attr) bool {
		fmt.Fprintf(&b, " %s=%v", a.Key, a.Value)
		return true
	})
	h.mu.Lock()
	h.recs = append(h.recs, b.String())
	h.mu.Unlock()
	return nil
}

func (h *logRecorder) lines() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.recs...)
}

// newTestAuditor returns an auditor whose warnings are recorded.
func newTestAuditor() (*auditor, *logRecorder) {
	rec := &logRecorder{}
	return &auditor{logger: slog.New(rec)}, rec
}

// fixture reads a saved feed response from testdata.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // G304: test reads its own fixtures
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// noWarnings fails the test if the auditor logged anything: every key in
// our saved responses should be either read or deliberately ignored.
func noWarnings(t *testing.T, rec *logRecorder) {
	t.Helper()
	for _, l := range rec.lines() {
		t.Errorf("unexpected log: %s", l)
	}
}

func eq[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}
