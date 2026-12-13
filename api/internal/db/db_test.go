// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package db

import (
	"context"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/migrations"
)

// TestMigrate runs against a real Postgres. It is skipped unless
// TEST_DATABASE_URL is set, which CI does and `docker compose` users can do
// by hand. See the README.
func TestMigrate(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping database test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	pool, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}

	// Running twice proves migrations are idempotent: the second run must
	// find nothing to do rather than fail.
	for i := range 2 {
		if err := Migrate(ctx, pool, migrations.FS, logger); err != nil {
			t.Fatalf("migrate run %d: %v", i+1, err)
		}
	}

	var version int64
	err = pool.QueryRow(ctx,
		`SELECT max(version_id) FROM goose_db_version WHERE is_applied`).Scan(&version)
	if err != nil {
		t.Fatalf("reading goose version table: %v", err)
	}
	// The newest migration is the one with the most files before it.
	files, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if version != int64(len(files)) {
		t.Errorf("schema version = %d, want %d (one per migration file)", version, len(files))
	}
}
