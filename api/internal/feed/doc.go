// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package feed fetches and parses data from the HockeyTech/LeagueStat feed
// that thepwhl.com is built on. It is the only place the app talks to the
// feed, so the rest of the code works with the plain Go types defined here
// (Season, Team, Player, ScheduledGame, GameSummary) and never sees the feed's
// own JSON.
//
// The feed is unofficial and undocumented, so this package is defensive:
//
//   - Numbers arrive as JSON strings, numbers or "+1"-style text; the flex
//     types in num.go accept all of these.
//   - Keys the package doesn't know about, and expected keys that are
//     missing, are logged (see audit.go), so a format change shows up in the
//     logs instead of silently turning into zeros.
//   - Requests are rate limited, retried with backoff and time out (see
//     client.go).
//
// Each endpoint has its own file with three parts: the raw structs that mirror
// the feed's JSON, a parse function that turns raw bytes into the clean types,
// and a Client method that fetches and parses. Tests run the parse functions
// on real responses saved under testdata/.
package feed
