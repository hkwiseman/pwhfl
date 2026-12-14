// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package importer

import (
	"context"
	"fmt"

	"github.com/hkwiseman/pwhfl/api/internal/feed"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// ScheduleFeed is the part of feed.Client the schedule import uses.
type ScheduleFeed interface {
	Schedule(ctx context.Context, seasonID int) ([]feed.ScheduledGame, error)
}

// ScheduleSaver is the part of store.Store the schedule import uses.
type ScheduleSaver interface {
	ReplaceSeasonSchedule(ctx context.Context, seasonID int, games []store.ScheduleGame, allowDrops []int) (store.ScheduleChanges, error)
}

// ScheduleSummary says what a schedule import did.
type ScheduleSummary struct {
	Games   int // games saved
	Final   int // of those, final
	Changes store.ScheduleChanges
}

// Schedule saves every game on a season's schedule, played or not. It
// checks each game first and saves nothing if any looks wrong. Saved games
// the feed no longer lists are only removed when every one of them is in
// allowDrops (the IDs an earlier, refused run listed).
func Schedule(ctx context.Context, f ScheduleFeed, s ScheduleSaver, seasonID int, allowDrops []int) (ScheduleSummary, error) {
	var sum ScheduleSummary
	sched, err := f.Schedule(ctx, seasonID)
	if err != nil {
		return sum, fmt.Errorf("fetching schedule: %w", err)
	}
	if len(sched) == 0 {
		return sum, fmt.Errorf("the feed lists no games for season %d", seasonID)
	}
	games := make([]store.ScheduleGame, 0, len(sched))
	for _, sg := range sched {
		g, err := BuildScheduleGame(seasonID, sg)
		if err != nil {
			return sum, err
		}
		games = append(games, g)
		if g.Final {
			sum.Final++
		}
	}
	sum.Changes, err = s.ReplaceSeasonSchedule(ctx, seasonID, games, allowDrops)
	if err != nil {
		return sum, err
	}
	sum.Games = len(games)
	return sum, nil
}

// BuildScheduleGame checks one schedule entry and turns it into a row to
// save. It returns an error for anything that would put a wrong result in
// the standings.
func BuildScheduleGame(seasonID int, sg feed.ScheduledGame) (store.ScheduleGame, error) {
	fail := func(format string, args ...any) (store.ScheduleGame, error) {
		return store.ScheduleGame{}, fmt.Errorf("schedule game %d: "+format, append([]any{sg.ID}, args...)...)
	}
	switch {
	case sg.ID <= 0:
		return fail("no game ID")
	case sg.SeasonID != seasonID:
		return fail("is from season %d, not %d", sg.SeasonID, seasonID)
	case sg.HomeTeamID <= 0 || sg.VisitorTeamID <= 0:
		return fail("missing a team (home %d, visitor %d)", sg.HomeTeamID, sg.VisitorTeamID)
	case sg.HomeTeamID == sg.VisitorTeamID:
		return fail("team %d plays itself", sg.HomeTeamID)
	case sg.Start.IsZero():
		return fail("no start date")
	case sg.HomeGoals < 0 || sg.VisitorGoals < 0:
		return fail("negative score %d-%d", sg.VisitorGoals, sg.HomeGoals)
	case sg.Final && !sg.Started:
		return fail("final but never started")
	case sg.Final && sg.Status != feed.StatusFinal:
		return fail("final flag set but status is %d", sg.Status)
	case !sg.Final && sg.Status == feed.StatusFinal:
		return fail("status is final but the final flag isn't set")
	case sg.Final && sg.HomeGoals == sg.VisitorGoals:
		return fail("final score is tied %d-%d", sg.HomeGoals, sg.VisitorGoals)
	case sg.Shootout && !sg.Overtime:
		return fail("shootout without overtime")
	case sg.Final && sg.Shootout && abs(sg.HomeGoals-sg.VisitorGoals) != 1:
		// The shootout winner gets one goal on a tied score.
		return fail("shootout final %d-%d isn't won by one goal", sg.VisitorGoals, sg.HomeGoals)
	case !sg.Started && (sg.HomeGoals != 0 || sg.VisitorGoals != 0):
		return fail("not started but the score is %d-%d", sg.VisitorGoals, sg.HomeGoals)
	}
	return store.ScheduleGame{
		ID: sg.ID, SeasonID: sg.SeasonID, StartAt: sg.Start, TimeTBD: sg.TimeTBD,
		HomeTeamID: sg.HomeTeamID, VisitorTeamID: sg.VisitorTeamID,
		HomeGoals: sg.HomeGoals, VisitorGoals: sg.VisitorGoals,
		Status: int(sg.Status), StatusText: sg.StatusText,
		Started: sg.Started, Final: sg.Final, Overtime: sg.Overtime, Shootout: sg.Shootout,
		GameType: sg.GameType, Venue: sg.Venue,
	}, nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
