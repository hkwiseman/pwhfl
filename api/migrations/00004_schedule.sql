-- Every game on a season's schedule, played or not (PWH-46).
--
-- This is the schedule as the feed lists it, refreshed by
-- `api import-schedule`. It is kept apart from games (PWH-19), which only
-- holds final games with every player's line: a schedule row is cheap to
-- refresh many times a day, a box score import is not. Standings are worked
-- out from the final rows here.

-- +goose Up
CREATE TABLE schedule_games (
    id              integer PRIMARY KEY,      -- feed game ID (same IDs as games)
    season_id       integer NOT NULL,
    -- Scheduled start, read from GameDateISO8601 (date_time_played is local
    -- time wrongly marked UTC). When time_tbd is true only the date is
    -- known and the clock part is a placeholder.
    start_at        timestamptz NOT NULL,
    time_tbd        boolean NOT NULL,
    home_team_id    integer NOT NULL,
    visitor_team_id integer NOT NULL,
    -- Score so far; 0-0 before a game starts. In a final game a shootout
    -- win counts as one extra goal for the winner, as in the official score.
    home_goals      smallint NOT NULL CHECK (home_goals >= 0),
    visitor_goals   smallint NOT NULL CHECK (visitor_goals >= 0),
    status          smallint NOT NULL,        -- feed status: 1 scheduled, 2 in progress, 4 final
    status_text     text NOT NULL,            -- "Final OT", "7:00 pm EST", "TBD"
    started         boolean NOT NULL,
    final           boolean NOT NULL,
    overtime        boolean NOT NULL,         -- went past regulation (true for shootouts too)
    shootout        boolean NOT NULL,
    game_type       text NOT NULL,            -- "Regular Season", "Takeover Tour" or ""
    venue           text NOT NULL,            -- "Climate Pledge Arena | Seattle" or ""
    imported_at     timestamptz NOT NULL DEFAULT now(),
    CHECK (home_team_id <> visitor_team_id),
    CHECK (overtime OR NOT shootout),
    CHECK (started OR NOT final),
    CHECK (NOT final OR home_goals <> visitor_goals),  -- PWHL games can't end tied
    -- Teams, not season_teams, for the same reason as games: a roster
    -- correction must not be blocked by the schedule. Saving a schedule
    -- still requires every team in season_teams, so standings can group
    -- them by conference (see store.ReplaceSeasonSchedule).
    FOREIGN KEY (home_team_id) REFERENCES teams (id),
    FOREIGN KEY (visitor_team_id) REFERENCES teams (id)
);
CREATE INDEX schedule_games_season ON schedule_games (season_id, start_at);

-- +goose Down
DROP TABLE schedule_games;
