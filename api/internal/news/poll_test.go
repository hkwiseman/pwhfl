// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// countingStore fails every NewsSources call and counts them, so the test
// sees how often Poll ran without a database or network.
type countingStore struct{ calls atomic.Int32 }

func (c *countingStore) NewsSources(context.Context) ([]store.NewsSource, error) {
	c.calls.Add(1)
	return nil, errors.New("database down")
}
func (c *countingStore) SaveNewsItems(context.Context, int, []store.NewsItem) (int, error) {
	return 0, nil
}
func (c *countingStore) RecordNewsFetch(context.Context, int, string, string, error) error {
	return nil
}
func (c *countingStore) PurgeStaleVideos(context.Context, time.Time) (int, error) {
	return 0, nil
}

func (c *countingStore) TagNames(context.Context) ([]store.Player, []store.Team, error) {
	return nil, nil, nil
}

func TestPollRunsAndStops(t *testing.T) {
	st := &countingStore{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		Poll(ctx, st, Fetcher{}, 10*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
		close(done)
	}()

	deadline := time.Now().Add(5 * time.Second)
	for st.calls.Load() < 3 {
		if time.Now().After(deadline) {
			t.Fatalf("Poll ran %d times in 5s; it should keep going after errors", st.calls.Load())
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Poll didn't stop after its context was cancelled")
	}
}
