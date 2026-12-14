// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package config reads the API's settings from environment variables, so the
// same image runs locally and in production with different values.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds every setting the API reads at startup.
type Config struct {
	// Port is the TCP port the HTTP server listens on.
	Port int
	// DatabaseURL is a Postgres connection string, for example
	// postgres://user:pass@host:5432/dbname?sslmode=disable
	DatabaseURL string
	// FeedURL and FeedKey reach the PWHL stats feed (see internal/feed).
	// Both are optional until something imports from the feed; the feed
	// client refuses to start without them.
	FeedURL string
	FeedKey string
	// NewsPollInterval is how often the server reads enabled news feeds.
	// Zero turns polling off. Set with NEWS_POLL_INTERVAL ("30m", "1h" or
	// "off"); the default is 30 minutes and the shortest allowed is 5.
	NewsPollInterval time.Duration
	// YouTubeAPIKey reads YouTube channels for the news page (YOUTUBE_API_KEY).
	// Optional: without it, YouTube sources are skipped. Never log it.
	YouTubeAPIKey string
}

// DefaultNewsPoll and MinNewsPoll bound NEWS_POLL_INTERVAL.
const (
	DefaultNewsPoll = 30 * time.Minute
	MinNewsPoll     = 5 * time.Minute
)

// Load reads settings using getenv (os.Getenv in production, a map in tests).
// It returns an error naming every missing or invalid setting at once, so a
// misconfigured deploy fails fast with one clear message.
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	cfg := Config{Port: 8080, NewsPollInterval: DefaultNewsPoll}

	if v := getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			errs = append(errs, fmt.Errorf("PORT must be a number from 1 to 65535, got %q", v))
		} else {
			cfg.Port = p
		}
	}

	cfg.DatabaseURL = getenv("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}

	cfg.FeedURL = getenv("PWHL_FEED_URL")
	cfg.FeedKey = getenv("PWHL_FEED_KEY")
	if cfg.FeedURL != "" && !strings.HasPrefix(cfg.FeedURL, "https://") {
		errs = append(errs, fmt.Errorf("PWHL_FEED_URL must start with https://, got %q", cfg.FeedURL))
	}

	cfg.YouTubeAPIKey = strings.TrimSpace(getenv("YOUTUBE_API_KEY"))

	switch v := getenv("NEWS_POLL_INTERVAL"); v {
	case "":
	case "off":
		cfg.NewsPollInterval = 0
	default:
		d, err := time.ParseDuration(v)
		if err != nil || d < MinNewsPoll {
			errs = append(errs, fmt.Errorf("NEWS_POLL_INTERVAL must be \"off\" or a duration of at least 5m, got %q", v))
		} else {
			cfg.NewsPollInterval = d
		}
	}

	return cfg, errors.Join(errs...)
}

// FromEnv loads settings from the process environment.
func FromEnv() (Config, error) { return Load(os.Getenv) }
