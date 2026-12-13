// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// GamesFeed is the part of feed.Client the games import uses.
type GamesFeed interface {
	Schedule(ctx context.Context, seasonID int) ([]feed.ScheduledGame, error)
	GameSummary(ctx context.Context, gameID int) (feed.GameSummary, error)
	GameCenter(ctx context.Context, gameID int) (feed.GameCenter, error)
}

// GameSaver is the part of store.Store the games import uses.
type GameSaver interface {
	ReplaceGame(ctx context.Context, g store.Game) ([]int, error)
}

// GamesSummary says what a games import did.
type GamesSummary struct {
	Scheduled    int   // games on the season's schedule
	NotFinal     int   // skipped because they aren't final yet
	Saved        int   // final games saved
	AddedPlayers []int // players no roster listed, added from box scores
	// Warnings are things worth a look that didn't stop the import, such
	// as the two feed views disagreeing. Each is also logged.
	Warnings []string
}

// Games imports every final game of a season, one game per transaction.
// It stops at the first game it can't fetch, check or save; games saved
// before that stay saved, and running it again picks up where it left off
// (re-saving a game replaces it).
func Games(ctx context.Context, f GamesFeed, s GameSaver, seasonID int, logger *slog.Logger) (GamesSummary, error) {
	var sum GamesSummary
	schedule, err := f.Schedule(ctx, seasonID)
	if err != nil {
		return sum, fmt.Errorf("fetching schedule: %w", err)
	}
	if len(schedule) == 0 {
		return sum, fmt.Errorf("the feed lists no games for season %d", seasonID)
	}
	sum.Scheduled = len(schedule)
	for _, sg := range schedule {
		if sg.SeasonID != seasonID {
			return sum, fmt.Errorf("schedule for season %d lists game %d from season %d", seasonID, sg.ID, sg.SeasonID)
		}
		if !sg.Final {
			sum.NotFinal++
			continue
		}
		box, err := f.GameSummary(ctx, sg.ID)
		if err != nil {
			return sum, fmt.Errorf("fetching game %d box score: %w", sg.ID, err)
		}
		gc, err := f.GameCenter(ctx, sg.ID)
		if err != nil {
			return sum, fmt.Errorf("fetching game %d game center: %w", sg.ID, err)
		}
		g, warnings, err := BuildGame(sg, box, gc)
		if err != nil {
			return sum, err
		}
		for _, w := range warnings {
			logger.Warn(w, "game_id", sg.ID)
			sum.Warnings = append(sum.Warnings, fmt.Sprintf("game %d: %s", sg.ID, w))
		}
		added, err := s.ReplaceGame(ctx, g)
		if err != nil {
			return sum, err
		}
		for _, id := range added {
			logger.Warn("added a player no roster listed", "game_id", sg.ID, "player_id", id)
		}
		sum.AddedPlayers = append(sum.AddedPlayers, added...)
		sum.Saved++
	}
	return sum, nil
}

// Ice time sanity range for one team in one game, as a share of five
// skaters for the whole game. Penalties pull it under 100% and an extra
// attacker pushes it a little over; real games land around 94-97%.
const (
	minTeamIceShare = 0.90
	maxTeamIceShare = 1.01
)

// regulationSeconds is three 20-minute periods.
const regulationSeconds = 3 * 20 * 60

// BuildGame turns one final game's box score and game center view into
// rows to save. It returns an error for anything that means the numbers
// can't be trusted (the score doesn't match the goals, decisions don't add
// up), and warnings for smaller doubts that are worth a look.
func BuildGame(sg feed.ScheduledGame, box feed.GameSummary, gc feed.GameCenter) (store.Game, []string, error) {
	fail := func(format string, args ...any) (store.Game, []string, error) {
		return store.Game{}, nil, fmt.Errorf("game %d: "+format, append([]any{sg.ID}, args...)...)
	}
	switch {
	case box.GameID != sg.ID || gc.GameID != sg.ID:
		return fail("box score is for game %d and game center for game %d", box.GameID, gc.GameID)
	case box.SeasonID != sg.SeasonID:
		return fail("box score is for season %d, schedule says %d", box.SeasonID, sg.SeasonID)
	case !box.Final:
		return fail("the schedule says final but the box score doesn't")
	case !gc.Final:
		// Its ice time would be a mid-game snapshot.
		return fail("the schedule says final but the game center view doesn't")
	case box.HomeTeamID != sg.HomeTeamID || box.VisitorTeamID != sg.VisitorTeamID:
		return fail("box score teams %d vs %d don't match the schedule's %d vs %d",
			box.HomeTeamID, box.VisitorTeamID, sg.HomeTeamID, sg.VisitorTeamID)
	case box.Home.TeamID != box.HomeTeamID || box.Visitor.TeamID != box.VisitorTeamID:
		return fail("box score lineups are for teams %d and %d", box.Home.TeamID, box.Visitor.TeamID)
	case box.HomeGoals != sg.HomeGoals || box.VisitorGoals != sg.VisitorGoals:
		return fail("box score says %d-%d, schedule says %d-%d", box.VisitorGoals, box.HomeGoals, sg.VisitorGoals, sg.HomeGoals)
	case box.HomeGoals == box.VisitorGoals:
		return fail("final score is tied %d-%d", box.HomeGoals, box.HomeGoals)
	case box.Shootout && !box.Overtime:
		return fail("shootout without overtime")
	case box.Start.IsZero():
		return fail("no start time")
	}

	g := store.Game{
		ID: sg.ID, SeasonID: sg.SeasonID, StartAt: box.Start,
		HomeTeamID: box.HomeTeamID, VisitorTeamID: box.VisitorTeamID,
		HomeGoals: box.HomeGoals, VisitorGoals: box.VisitorGoals,
		Overtime: box.Overtime, Shootout: box.Shootout,
	}
	var warnings []string
	warn := func(format string, args ...any) { warnings = append(warnings, fmt.Sprintf(format, args...)) }

	homeWon := box.HomeGoals > box.VisitorGoals
	lossType := store.DecisionLoss
	switch {
	case box.Shootout:
		lossType = store.DecisionShootoutLoss
	case box.Overtime:
		lossType = store.DecisionOTLoss
	}

	// Goals scored on a goalie (not into an empty net), per team scored on.
	goalsOnGoalie := map[int]int{}
	for _, goal := range box.Goals {
		if !goal.EmptyNet {
			if goal.TeamID == box.HomeTeamID {
				goalsOnGoalie[box.VisitorTeamID]++
			} else {
				goalsOnGoalie[box.HomeTeamID]++
			}
		}
	}

	gcTeams := map[int]feed.GameCenterTeam{gc.Home.TeamID: gc.Home, gc.Visitor.TeamID: gc.Visitor}
	seen := map[int]bool{}
	gameLength := regulationSeconds
	var ice, iceTeams []int // per team with any ice time: total skater seconds, team ID
	for _, side := range []struct {
		team  feed.TeamGame
		goals int
		won   bool
	}{
		{box.Home, box.HomeGoals, homeWon},
		{box.Visitor, box.VisitorGoals, !homeWon},
	} {
		teamID := side.team.TeamID
		if len(side.team.Skaters) == 0 {
			return fail("team %d has no skaters", teamID)
		}

		// Skaters, with ice time from the game center.
		gcSkaters := map[int]feed.GameCenterSkater{}
		gcTeam, ok := gcTeams[teamID]
		if !ok {
			warn("game center has no team %d, so its skaters have no ice time", teamID)
		}
		for _, s := range gcTeam.Skaters {
			gcSkaters[s.PlayerID] = s
		}
		skaterGoals, teamIce, withIce := 0, 0, 0
		for _, s := range side.team.Skaters {
			if s.PlayerID <= 0 {
				return fail("team %d has a skater with no player ID", teamID)
			}
			if seen[s.PlayerID] {
				return fail("player %d is listed twice", s.PlayerID)
			}
			seen[s.PlayerID] = true
			if !s.Position.Known() || s.Position.IsGoalie() {
				return fail("skater %d has position %q", s.PlayerID, s.Position)
			}
			row := store.SkaterGame{
				PlayerID: s.PlayerID, FirstName: strings.TrimSpace(s.FirstName), LastName: strings.TrimSpace(s.LastName),
				TeamID: teamID, Position: string(s.Position), Jersey: strings.TrimSpace(s.Jersey),
				Goals: s.Goals, Assists: s.Assists,
				PowerPlayGoals: s.PowerPlayGoals, PowerPlayAssists: s.PowerPlayAssists,
				ShortHandedGoals: s.ShortHandedGoals, ShortHandedAssists: s.ShortHandedAssists,
				GameWinningGoals: s.GameWinningGoals, Shots: s.Shots, Hits: s.Hits, BlockedShots: s.BlockedShots,
				PenaltyMinutes: s.PenaltyMinutes, PlusMinus: s.PlusMinus,
				FaceoffWins: s.FaceoffWins, FaceoffAttempts: s.FaceoffAttempts,
			}
			// The power-play and short-handed splits come from the goal
			// list and the totals from the lineup; if they don't fit, one
			// of the two is wrong and the line can't be trusted.
			if s.PowerPlayAssists+s.ShortHandedAssists > s.Assists || s.PowerPlayGoals+s.ShortHandedGoals > s.Goals {
				return fail("player %d: power-play and short-handed points (%d+%d goals, %d+%d assists) are more than her totals (%d goals, %d assists)",
					s.PlayerID, s.PowerPlayGoals, s.ShortHandedGoals, s.PowerPlayAssists, s.ShortHandedAssists, s.Goals, s.Assists)
			}
			skaterGoals += s.Goals
			if c, ok := gcSkaters[s.PlayerID]; ok {
				if c.IceTimeSeconds >= 0 {
					toi := c.IceTimeSeconds
					row.IceTimeSeconds = &toi
					teamIce += toi
					withIce++
				}
				if d := diffSkater(s, c); d != "" {
					warn("player %d: box score and game center disagree on %s; kept the box score", s.PlayerID, d)
				}
				delete(gcSkaters, s.PlayerID)
			} else if ok {
				warn("player %d is in the box score but not the game center, so has no ice time", s.PlayerID)
			}
			g.Skaters = append(g.Skaters, row)
		}
		for id := range gcSkaters {
			warn("player %d is in the game center but not the box score; not saved", id)
		}

		// Goalies who played. A goalie who left and came back is already
		// one line covering every stint.
		var gameSeconds, wins, losses int
		var goalsAgainst, goalieGoals int
		for _, gl := range side.team.Goalies {
			if gl.Seconds <= 0 {
				if gl.Win || gl.Loss || gl.OTLoss || gl.ShootoutLoss || gl.ShotsAgainst > 0 {
					return fail("goalie %d has no time on ice but has a decision or shots against", gl.PlayerID)
				}
				continue
			}
			if gl.PlayerID <= 0 {
				return fail("team %d has a goalie with no player ID", teamID)
			}
			if seen[gl.PlayerID] {
				return fail("player %d is listed twice", gl.PlayerID)
			}
			seen[gl.PlayerID] = true
			decision, err := decisionOf(gl)
			if err != nil {
				return fail("goalie %d: %v", gl.PlayerID, err)
			}
			switch decision {
			case store.DecisionWin:
				wins++
			case "":
			default:
				losses++
				if decision != lossType {
					return fail("goalie %d has decision %s but the game calls for %s", gl.PlayerID, decision, lossType)
				}
			}
			if gl.Saves+gl.GoalsAgainst != gl.ShotsAgainst {
				return fail("goalie %d: %d saves + %d goals against != %d shots against", gl.PlayerID, gl.Saves, gl.GoalsAgainst, gl.ShotsAgainst)
			}
			if gl.Shutout && gl.GoalsAgainst > 0 {
				return fail("goalie %d has a shutout but allowed %d goals", gl.PlayerID, gl.GoalsAgainst)
			}
			gameSeconds += gl.Seconds
			goalsAgainst += gl.GoalsAgainst
			goalieGoals += gl.Goals
			g.Goalies = append(g.Goalies, store.GoalieGame{
				PlayerID: gl.PlayerID, FirstName: strings.TrimSpace(gl.FirstName), LastName: strings.TrimSpace(gl.LastName),
				TeamID: teamID, Started: gl.Started, Seconds: gl.Seconds,
				ShotsAgainst: gl.ShotsAgainst, Saves: gl.Saves, GoalsAgainst: gl.GoalsAgainst,
				Decision: decision, Shutout: gl.Shutout,
				ShootoutSaves: gl.ShootoutSaves, ShootoutGoalsAgainst: gl.ShootoutGoalsAgainst,
				Goals: gl.Goals, Assists: gl.Assists, PenaltyMinutes: gl.PenaltyMinutes,
			})
		}
		if gameSeconds == 0 {
			return fail("team %d has no goalie with time on ice", teamID)
		}

		// The official score gives a shootout winner one goal that no
		// player scored. A goalie can score too, though it's rare.
		want := side.goals
		if box.Shootout && side.won {
			want--
		}
		if scored := skaterGoals + goalieGoals; scored != want {
			return fail("team %d players scored %d goals but the score gives them %d (before any shootout goal)", teamID, scored, want)
		}
		switch {
		case side.won && (wins != 1 || losses != 0):
			return fail("winning team %d has %d goalie wins and %d losses; want 1 and 0", teamID, wins, losses)
		case !side.won && (wins != 0 || losses != 1):
			return fail("losing team %d has %d goalie wins and %d losses; want 0 and 1", teamID, wins, losses)
		}
		if goalsAgainst != goalsOnGoalie[teamID] {
			warn("team %d goalies allowed %d goals, but the goal list has %d not into an empty net", teamID, goalsAgainst, goalsOnGoalie[teamID])
		}

		gameLength = max(gameLength, gameSeconds)
		if withIce > 0 {
			ice = append(ice, teamIce)
			iceTeams = append(iceTeams, teamID)
		}
	}

	// Five skaters for the whole game is the most ice time a team can have,
	// give or take an extra attacker. A game lasts at least regulation; past
	// that, the goalie seconds of the team that kept its goalie in longer
	// measure the overtime.
	for i, teamIce := range ice {
		share := float64(teamIce) / float64(5*gameLength)
		if share < minTeamIceShare || share > maxTeamIceShare {
			warn("team %d skaters' ice time adds up to %.0f%% of five skaters for the game; the feed's ice time looks off", iceTeams[i], share*100)
		}
	}
	return g, warnings, nil
}

// decisionOf turns a goalie's decision flags into one value.
func decisionOf(gl feed.GoalieLine) (string, error) {
	var out []string
	if gl.Win {
		out = append(out, store.DecisionWin)
	}
	if gl.Loss {
		out = append(out, store.DecisionLoss)
	}
	if gl.OTLoss {
		out = append(out, store.DecisionOTLoss)
	}
	if gl.ShootoutLoss {
		out = append(out, store.DecisionShootoutLoss)
	}
	switch len(out) {
	case 0:
		return "", nil
	case 1:
		return out[0], nil
	}
	return "", fmt.Errorf("more than one decision: %s", strings.Join(out, ", "))
}

// diffSkater names the stats on which the two feed views disagree.
func diffSkater(b feed.SkaterLine, c feed.GameCenterSkater) string {
	var d []string
	for _, f := range []struct {
		name     string
		box, gcv int
	}{
		{"goals", b.Goals, c.Goals}, {"assists", b.Assists, c.Assists}, {"shots", b.Shots, c.Shots},
		{"hits", b.Hits, c.Hits}, {"blocked shots", b.BlockedShots, c.BlockedShots},
		{"penalty minutes", b.PenaltyMinutes, c.PenaltyMinutes}, {"plus/minus", b.PlusMinus, c.PlusMinus},
		{"faceoff wins", b.FaceoffWins, c.FaceoffWins}, {"faceoff attempts", b.FaceoffAttempts, c.FaceoffAttempts},
	} {
		if f.box != f.gcv {
			d = append(d, fmt.Sprintf("%s (%d vs %d)", f.name, f.box, f.gcv))
		}
	}
	return strings.Join(d, ", ")
}
