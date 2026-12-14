// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package importer copies data from the PWHL feed into the database.
//
// It turns the feed package's types into the store package's rows, checks
// them along the way, and hands the store a whole season at once so a
// failed import never leaves half a season behind.
package importer

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// teamCodeRE is what a team code must look like after upper-casing. The
// roster API accepts the same shape.
var teamCodeRE = regexp.MustCompile(`^[A-Z]{2,4}$`)

// Feed is the part of feed.Client the roster import uses. Tests can pass a
// feed.Client pointed at saved responses.
type Feed interface {
	Teams(ctx context.Context, seasonID int) ([]feed.Team, error)
	Roster(ctx context.Context, seasonID, teamID int) (feed.Roster, error)
}

// Saver is the part of store.Store the roster import uses.
type Saver interface {
	ReplaceSeasonRosters(ctx context.Context, s store.SeasonRosters) (store.Changes, error)
	LastGameTeams(ctx context.Context, seasonID int) (map[int]int, error)
}

// Placement settles players the feed lists on more than one team in a
// season, which past seasons do after mid-season moves. Each such player
// goes on the team of her last saved game that season. If the season has
// no saved games yet, she's left off the season's roster (her games still
// import, and add her as a player), and running import-rosters again after
// import-games places her. If the season has games but none of hers, the
// import stops rather than guess.
type Placement struct {
	LastTeam map[int]int // player ID -> team ID of her last saved game this season
}

// Options adjusts an import.
type Options struct {
	// AllowBigChanges saves an import that removes a team, leaves a team
	// without a staff role, or costs a team more than
	// store.MaxPlayersLostPerTeam players. Without it those imports are
	// refused (store.ErrBigChange) so a partial feed response can't wipe
	// part of a season.
	AllowBigChanges bool
}

// Summary counts what an import saved and lists how it changed the season.
type Summary struct {
	Teams   int
	Players int
	Staff   int // staff jobs (a person with two roles counts twice)
	Changes store.Changes
}

// Rosters fetches the season's teams and every team's roster, checks them,
// and saves them in one go. Nothing is saved if any team fails. When the
// save is refused as a big change, the returned Summary still lists the
// changes so they can be reviewed.
func Rosters(ctx context.Context, f Feed, s Saver, seasonID int, opts Options, logger *slog.Logger) (Summary, error) {
	last, err := s.LastGameTeams(ctx, seasonID)
	if err != nil {
		return Summary{}, err
	}
	season, err := FetchRosters(ctx, f, seasonID, Placement{LastTeam: last}, logger)
	if err != nil {
		return Summary{}, err
	}
	season.AllowBigChanges = opts.AllowBigChanges
	changes, err := s.ReplaceSeasonRosters(ctx, season)
	if err != nil {
		return Summary{Changes: changes}, err
	}
	return Summary{Teams: len(season.Teams), Players: len(season.Players), Staff: len(season.Staff), Changes: changes}, nil
}

// FetchRosters reads and checks a season from the feed without saving it.
// Players listed on more than one team are settled with place.
func FetchRosters(ctx context.Context, f Feed, seasonID int, place Placement, logger *slog.Logger) (store.SeasonRosters, error) {
	out := store.SeasonRosters{SeasonID: seasonID}

	teams, err := f.Teams(ctx, seasonID)
	if err != nil {
		return out, fmt.Errorf("fetching teams: %w", err)
	}
	if len(teams) == 0 {
		return out, fmt.Errorf("the feed lists no teams for season %d", seasonID)
	}
	codes := map[string]int{}
	for _, t := range teams {
		// Codes are stored upper case and must look like the league's (MTL,
		// NY), because the site finds teams by code in its addresses.
		code := strings.ToUpper(strings.TrimSpace(t.Code))
		if t.ID <= 0 || code == "" || strings.TrimSpace(t.Name) == "" {
			return out, fmt.Errorf("team %d has a missing ID, code or name", t.ID)
		}
		if !teamCodeRE.MatchString(code) {
			return out, fmt.Errorf("team %d has the code %q; expected 2 to 4 letters", t.ID, t.Code)
		}
		if other, dup := codes[code]; dup {
			return out, fmt.Errorf("teams %d and %d share the code %s", other, t.ID, code)
		}
		codes[code] = t.ID
		out.Teams = append(out.Teams, store.Team{
			ID: t.ID, Code: code, Name: strings.TrimSpace(t.Name), City: strings.TrimSpace(t.City),
			Nickname: strings.TrimSpace(t.Nickname), Conference: strings.TrimSpace(t.Conference),
		})
	}

	listed := map[int][]store.Player{} // player ID -> one row per team listing her
	var order []int                    // player IDs in the order first listed
	teamCode := map[int]string{}
	for _, t := range out.Teams {
		teamCode[t.ID] = t.Code
	}
	for _, t := range out.Teams {
		roster, err := f.Roster(ctx, seasonID, t.ID)
		if err != nil {
			return out, fmt.Errorf("fetching %s roster: %w", t.Code, err)
		}
		// An empty roster is far more likely a feed hiccup than a real
		// team with no players, and saving it would wipe the team.
		if len(roster.Players) == 0 {
			return out, fmt.Errorf("the feed returned no players for %s; nothing was saved", t.Code)
		}
		for _, p := range roster.Players {
			for _, prev := range listed[p.ID] {
				if prev.TeamID == t.ID {
					return out, fmt.Errorf("player %d (%s %s) is listed twice on %s", p.ID, p.FirstName, p.LastName, t.Code)
				}
			}
			row, err := playerRow(p, t, logger)
			if err != nil {
				return out, err
			}
			if len(listed[p.ID]) == 0 {
				order = append(order, p.ID)
			}
			listed[p.ID] = append(listed[p.ID], row)
		}

		// Every team lists a GM and a head coach. No staff at all looks
		// like a partial response, and saving it would delete them.
		if len(roster.Staff) == 0 {
			return out, fmt.Errorf("the feed returned no staff for %s; nothing was saved", t.Code)
		}
		seenJob := map[string]bool{}
		for _, s := range roster.Staff {
			role := strings.TrimSpace(s.Role)
			if s.PersonID <= 0 || role == "" {
				return out, fmt.Errorf("%s staff entry %q %q has no ID or role", t.Code, s.FirstName, s.LastName)
			}
			key := fmt.Sprintf("%d|%s", s.PersonID, role)
			if seenJob[key] {
				continue // the feed sometimes repeats an entry; one row is enough
			}
			seenJob[key] = true
			out.Staff = append(out.Staff, store.Staff{
				ID: s.PersonID, FirstName: strings.TrimSpace(s.FirstName), LastName: strings.TrimSpace(s.LastName),
				TeamID: t.ID, Role: role,
			})
		}
	}

	for _, id := range order {
		rows := listed[id]
		if len(rows) == 1 {
			out.Players = append(out.Players, rows[0])
			continue
		}
		codes := make([]string, len(rows))
		for i, r := range rows {
			codes[i] = teamCode[r.TeamID]
		}
		name := rows[0].FirstName + " " + rows[0].LastName
		lastTeam, played := place.LastTeam[id]
		switch {
		case played:
			i := slices.IndexFunc(rows, func(r store.Player) bool { return r.TeamID == lastTeam })
			if i < 0 {
				return out, fmt.Errorf("player %d (%s) is listed on %s, but her last game this season was for team %d",
					id, name, strings.Join(codes, " and "), lastTeam)
			}
			logger.Info("player listed on more than one team; using the team of her last game",
				"player_id", id, "name", name, "listed", codes, "team", teamCode[lastTeam])
			out.Players = append(out.Players, rows[i])
		case len(place.LastTeam) == 0:
			logger.Warn("player listed on more than one team and the season has no saved games; "+
				"left off the roster until import-rosters runs again after import-games",
				"player_id", id, "name", name, "listed", codes)
		default:
			return out, fmt.Errorf("player %d (%s) is listed on %s and has no saved games this season, so her team can't be told",
				id, name, strings.Join(codes, " and "))
		}
	}
	return out, nil
}

func playerRow(p feed.Player, t store.Team, logger *slog.Logger) (store.Player, error) {
	if p.ID <= 0 || strings.TrimSpace(p.LastName) == "" {
		return store.Player{}, fmt.Errorf("%s roster has a player with no ID or last name (ID %d)", t.Code, p.ID)
	}
	if !p.Position.Known() {
		return store.Player{}, fmt.Errorf("player %d (%s %s) has an unknown position %q", p.ID, p.FirstName, p.LastName, p.Position)
	}
	if p.TeamID != 0 && p.TeamID != t.ID {
		// The roster we asked for is the source of truth for the team.
		logger.Warn("roster player lists a different team", "player_id", p.ID, "roster_team", t.ID, "player_team", p.TeamID)
	}
	row := store.Player{
		ID: p.ID, FirstName: strings.TrimSpace(p.FirstName), LastName: strings.TrimSpace(p.LastName),
		Shoots: hand(p.Shoots), TeamID: t.ID, Jersey: strings.TrimSpace(p.Jersey),
		Position: string(p.Position), Rookie: p.Rookie, Active: p.Active,
	}
	if p.Position.IsGoalie() {
		row.Catches = hand(p.Catches)
	}
	if !p.Birthdate.IsZero() {
		d := time.Date(p.Birthdate.Year(), p.Birthdate.Month(), p.Birthdate.Day(), 0, 0, 0, 0, time.UTC)
		row.Birthdate = &d
	}
	if h, ok := ParseHeight(p.Height); ok {
		row.HeightIn = &h
	} else if strings.TrimSpace(p.Height) != "" {
		logger.Warn("unrecognized height; saving none", "player_id", p.ID, "height", p.Height)
	}
	return row, nil
}

// hand returns "L" or "R", or nil for anything else.
func hand(s string) *string {
	switch v := strings.ToUpper(strings.TrimSpace(s)); v {
	case "L", "R":
		return &v
	}
	return nil
}
