// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testKey = "test-key-123"

// newTestClient points a Client at handler with short timings.
func newTestClient(t *testing.T, handler http.HandlerFunc, mod func(*Config)) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	cfg := Config{
		BaseURL: srv.URL + "/feed/index.php", Key: testKey,
		MinInterval: time.Millisecond, RetryBase: time.Millisecond, Timeout: 2 * time.Second,
		Logger: slog.New(&logRecorder{}),
	}
	if mod != nil {
		mod(&cfg)
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNewValidatesConfig(t *testing.T) {
	for _, cfg := range []Config{
		{},
		{BaseURL: "https://example.test/feed"},
		{Key: "k"},
		{BaseURL: "ftp://example.test/feed", Key: "k"},
		{BaseURL: "not a url", Key: "k"},
	} {
		if _, err := New(cfg); err == nil {
			t.Errorf("New(%+v): want error", cfg)
		}
	}
}

func TestRequestShape(t *testing.T) {
	var got *http.Request
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		_, _ = w.Write(fixtureBytes(t, "seasons.json"))
	}, nil)
	seasons, err := c.Seasons(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "seasons", len(seasons), 11)
	q := got.URL.Query()
	eq(t, "path", got.URL.Path, "/feed/index.php")
	eq(t, "feed", q.Get("feed"), "modulekit")
	eq(t, "view", q.Get("view"), "seasons")
	eq(t, "key", q.Get("key"), testKey)
	eq(t, "client_code", q.Get("client_code"), "pwhl")
	eq(t, "fmt", q.Get("fmt"), "json")
	eq(t, "user agent", got.Header.Get("User-Agent"), "feed-client/1.0")
}

func TestUnwrapsParentheses(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("(" + string(fixtureBytes(t, "s11/teams.json")) + ")\n"))
	}, nil)
	teams, err := c.Teams(context.Background(), 11)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "teams", len(teams), 12)
}

func TestErrorWithHTTP200(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte("Undefined Tab"))
	}, nil)
	_, err := c.Teams(context.Background(), 11)
	if err == nil || !strings.Contains(err.Error(), "Undefined Tab") {
		t.Fatalf("want error quoting the body, got %v", err)
	}
	eq(t, "calls (no retry)", calls.Load(), int32(1))
}

func TestRetriesServerErrors(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write(fixtureBytes(t, "seasons.json"))
	}, nil)
	if _, err := c.Seasons(context.Background()); err != nil {
		t.Fatal(err)
	}
	eq(t, "calls", calls.Load(), int32(3))
}

func TestGivesUpAfterMaxRetries(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}, func(cfg *Config) { cfg.MaxRetries = 2 })
	_, err := c.Seasons(context.Background())
	if err == nil || !strings.Contains(err.Error(), "HTTP 503") {
		t.Fatalf("want HTTP 503 error, got %v", err)
	}
	eq(t, "calls (1 + 2 retries)", calls.Load(), int32(3))
}

func TestDoesNotRetryClientErrors(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}, nil)
	if _, err := c.Seasons(context.Background()); err == nil {
		t.Fatal("want error")
	}
	eq(t, "calls", calls.Load(), int32(1))
}

func TestRetriesTimeouts(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			time.Sleep(200 * time.Millisecond) // longer than Timeout below
		}
		_, _ = w.Write(fixtureBytes(t, "seasons.json"))
	}, func(cfg *Config) { cfg.Timeout = 50 * time.Millisecond })
	if _, err := c.Seasons(context.Background()); err != nil {
		t.Fatal(err)
	}
	eq(t, "calls", calls.Load(), int32(2))
}

func TestErrorsDoNotLeakKey(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {}, func(cfg *Config) {
		cfg.MaxRetries = 1
	})
	// Point at a closed port so the request itself fails.
	c.base.Host = "127.0.0.1:1"
	_, err := c.Seasons(context.Background())
	if err == nil {
		t.Fatal("want error")
	}
	if strings.Contains(err.Error(), testKey) {
		t.Errorf("error contains the key: %v", err)
	}
}

func TestRateLimit(t *testing.T) {
	var times []time.Time
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		times = append(times, time.Now())
		_, _ = w.Write(fixtureBytes(t, "seasons.json"))
	}, func(cfg *Config) { cfg.MinInterval = 100 * time.Millisecond })
	for range 3 {
		if _, err := c.Seasons(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	for i := 1; i < len(times); i++ {
		// Allow a little scheduling slack below the interval.
		if gap := times[i].Sub(times[i-1]); gap < 90*time.Millisecond {
			t.Errorf("requests %d and %d only %v apart", i-1, i, gap)
		}
	}
}

func TestContextCancelStopsWaiting(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}, func(cfg *Config) { cfg.RetryBase = time.Hour })
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := c.Seasons(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want deadline exceeded, got %v", err)
	}
	if time.Since(start) > time.Second {
		t.Error("did not stop promptly")
	}
}

// fixtureBytes is fixture for use inside handlers.
func fixtureBytes(t *testing.T, name string) []byte { return fixture(t, name) }

func TestCanceledCallsDoNotHoldSlots(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixtureBytes(t, "seasons.json"))
	}, func(cfg *Config) { cfg.MinInterval = 200 * time.Millisecond })
	if _, err := c.Seasons(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Many callers give up while waiting for their turn...
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for range 50 {
		if _, err := c.Seasons(canceled); !errors.Is(err, context.Canceled) {
			t.Fatalf("want canceled, got %v", err)
		}
	}
	// ...and the next live call waits only for the one real request before it.
	start := time.Now()
	if _, err := c.Seasons(context.Background()); err != nil {
		t.Fatal(err)
	}
	if waited := time.Since(start); waited > time.Second {
		t.Errorf("live call waited %v; canceled calls held slots", waited)
	}
}

func TestConcurrentSendsAreSpaced(t *testing.T) {
	var mu sync.Mutex
	var times []time.Time
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		times = append(times, time.Now())
		mu.Unlock()
		_, _ = w.Write(fixtureBytes(t, "seasons.json"))
	}, func(cfg *Config) { cfg.MinInterval = 50 * time.Millisecond })
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if _, err := c.Seasons(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	sort.Slice(times, func(i, j int) bool { return times[i].Before(times[j]) })
	for i := 1; i < len(times); i++ {
		if gap := times[i].Sub(times[i-1]); gap < 40*time.Millisecond {
			t.Errorf("sends %d and %d only %v apart", i-1, i, gap)
		}
	}
}

func TestRefusesRedirectToOtherHost(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("request followed a redirect to another host")
	}))
	t.Cleanup(other.Close)
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/steal?"+r.URL.RawQuery, http.StatusFound) //nolint:gosec // G710: the test deliberately redirects elsewhere
	}, func(cfg *Config) { cfg.MaxRetries = 1 })
	_, err := c.Seasons(context.Background())
	if err == nil || !strings.Contains(err.Error(), "refusing redirect") {
		t.Fatalf("want refused redirect, got %v", err)
	}
}

func TestNonJSONErrorRedactsKey(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("bad key " + testKey))
	}, nil)
	_, err := c.Seasons(context.Background())
	if err == nil {
		t.Fatal("want error")
	}
	if strings.Contains(err.Error(), testKey) || !strings.Contains(err.Error(), "REDACTED") {
		t.Errorf("key not redacted: %v", err)
	}
}

func TestNonJSONErrorRedactsKeyBeforeTruncating(t *testing.T) {
	// The key straddles the 80-byte snippet limit: truncating first would
	// leave its first 5 bytes ("test-") in the message.
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", 75) + testKey))
	}, nil)
	_, err := c.Seasons(context.Background())
	if err == nil || strings.Contains(err.Error(), testKey[:5]) {
		t.Errorf("key fragment in error: %v", err)
	}
}
