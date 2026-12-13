// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		want     Config
		wantErrs []string
	}{
		{
			name: "defaults port to 8080",
			env:  map[string]string{"DATABASE_URL": "postgres://x"},
			want: Config{Port: 8080, DatabaseURL: "postgres://x", NewsPollInterval: 30 * time.Minute},
		},
		{
			name: "reads the YouTube key, trimmed",
			env:  map[string]string{"DATABASE_URL": "postgres://x", "YOUTUBE_API_KEY": " yt-key\n"},
			want: Config{Port: 8080, DatabaseURL: "postgres://x", NewsPollInterval: 30 * time.Minute, YouTubeAPIKey: "yt-key"},
		},
		{
			name: "reads port",
			env:  map[string]string{"PORT": "9000", "DATABASE_URL": "postgres://x"},
			want: Config{Port: 9000, DatabaseURL: "postgres://x", NewsPollInterval: 30 * time.Minute},
		},
		{
			name: "reads feed settings",
			env: map[string]string{ //nolint:gosec // G101: fake values for a test, not credentials
				"DATABASE_URL":  "postgres://x",
				"PWHL_FEED_URL": "https://feed.example/index.php",
				"PWHL_FEED_KEY": "k",
			},
			want: Config{Port: 8080, DatabaseURL: "postgres://x", FeedURL: "https://feed.example/index.php", FeedKey: "k", NewsPollInterval: 30 * time.Minute},
		},
		{
			name: "feed url must be https",
			env:  map[string]string{"DATABASE_URL": "postgres://x", "PWHL_FEED_URL": "http://feed.example"}, //nolint:gosec // G101: fake values

			wantErrs: []string{"PWHL_FEED_URL must start with https://"},
		},
		{
			name: "news polling can be turned off",
			env:  map[string]string{"DATABASE_URL": "postgres://x", "NEWS_POLL_INTERVAL": "off"},
			want: Config{Port: 8080, DatabaseURL: "postgres://x"},
		},
		{
			name: "news polling interval",
			env:  map[string]string{"DATABASE_URL": "postgres://x", "NEWS_POLL_INTERVAL": "1h"},
			want: Config{Port: 8080, DatabaseURL: "postgres://x", NewsPollInterval: time.Hour},
		},
		{
			name:     "news polling too often",
			env:      map[string]string{"DATABASE_URL": "postgres://x", "NEWS_POLL_INTERVAL": "30s"},
			wantErrs: []string{"NEWS_POLL_INTERVAL must be"},
		},
		{
			name:     "news polling not a duration",
			env:      map[string]string{"DATABASE_URL": "postgres://x", "NEWS_POLL_INTERVAL": "often"},
			wantErrs: []string{"NEWS_POLL_INTERVAL must be"},
		},
		{
			name:     "missing database url",
			env:      map[string]string{},
			wantErrs: []string{"DATABASE_URL is required"},
		},
		{
			name:     "reports every problem at once",
			env:      map[string]string{"PORT": "abc"},
			wantErrs: []string{"PORT must be", "DATABASE_URL is required"},
		},
		{
			name:     "port out of range",
			env:      map[string]string{"PORT": "70000", "DATABASE_URL": "postgres://x"},
			wantErrs: []string{"PORT must be"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Load(env(tc.env))
			if len(tc.wantErrs) == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tc.want {
					t.Errorf("got %+v, want %+v", got, tc.want)
				}
				return
			}
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			for _, want := range tc.wantErrs {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
		})
	}
}
