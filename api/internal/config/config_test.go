// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package config

import (
	"strings"
	"testing"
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
			want: Config{Port: 8080, DatabaseURL: "postgres://x"},
		},
		{
			name: "reads port",
			env:  map[string]string{"PORT": "9000", "DATABASE_URL": "postgres://x"},
			want: Config{Port: 9000, DatabaseURL: "postgres://x"},
		},
		{
			name: "reads feed settings",
			env: map[string]string{ //nolint:gosec // G101: fake values for a test, not credentials
				"DATABASE_URL":  "postgres://x",
				"PWHL_FEED_URL": "https://feed.example/index.php",
				"PWHL_FEED_KEY": "k",
			},
			want: Config{Port: 8080, DatabaseURL: "postgres://x", FeedURL: "https://feed.example/index.php", FeedKey: "k"},
		},
		{
			name: "feed url must be https",
			env:  map[string]string{"DATABASE_URL": "postgres://x", "PWHL_FEED_URL": "http://feed.example"}, //nolint:gosec // G101: fake values

			wantErrs: []string{"PWHL_FEED_URL must start with https://"},
		},
		{
			name: "reads kratos url",
			env:  map[string]string{"DATABASE_URL": "postgres://x", "KRATOS_PUBLIC_URL": "http://kratos:4433"},
			want: Config{Port: 8080, DatabaseURL: "postgres://x", KratosURL: "http://kratos:4433"},
		},
		{
			name:     "kratos url must be http(s)",
			env:      map[string]string{"DATABASE_URL": "postgres://x", "KRATOS_PUBLIC_URL": "kratos:4433"},
			wantErrs: []string{"KRATOS_PUBLIC_URL must start with http:// or https://"},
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
