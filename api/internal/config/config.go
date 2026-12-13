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
	// KratosURL is Ory Kratos's public API, which the API asks who is
	// signed in (for example http://kratos:4433). Optional: without it,
	// routes that need a signed-in person answer 503.
	KratosURL string
}

// Load reads settings using getenv (os.Getenv in production, a map in tests).
// It returns an error naming every missing or invalid setting at once, so a
// misconfigured deploy fails fast with one clear message.
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	cfg := Config{Port: 8080}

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

	cfg.KratosURL = getenv("KRATOS_PUBLIC_URL")
	if cfg.KratosURL != "" && !strings.HasPrefix(cfg.KratosURL, "http://") && !strings.HasPrefix(cfg.KratosURL, "https://") {
		errs = append(errs, fmt.Errorf("KRATOS_PUBLIC_URL must start with http:// or https://, got %q", cfg.KratosURL))
	}

	return cfg, errors.Join(errs...)
}

// FromEnv loads settings from the process environment.
func FromEnv() (Config, error) { return Load(os.Getenv) }
