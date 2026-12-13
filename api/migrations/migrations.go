// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package migrations holds the database schema as numbered .sql files.
//
// The files are compiled into the API binary with go:embed, so the image
// always carries the exact schema it was built and tested against. Add a new
// migration as the next number, for example 00002_create_teams.sql, and never
// edit one that has already been merged.
package migrations

import "embed"

// FS contains every migration file in this directory.
//
//go:embed *.sql
var FS embed.FS
