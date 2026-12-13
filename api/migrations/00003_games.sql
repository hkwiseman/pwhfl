-- Final games and per-game player stats from the PWHL feed (PWH-19).
--
-- Rows hold raw counts only (goals, shots, saves, seconds...), never fantasy
-- points, so scoring can change without re-importing. Every table is keyed by
-- the feed's IDs; re-importing a game replaces its player rows.

-- +goose Up
CREATE TABLE games (
    id              integer PRIMARY KEY,      -- feed game ID
    season_id       integer NOT NULL,
    start_at        timestamptz NOT NULL,     -- scheduled start
    home_team_id    integer NOT NULL,
    visitor_team_id integer NOT NULL,
    -- Official score: a shootout win adds one goal for the winner that no
    -- skater is credited with.
    home_goals      smallint NOT NULL CHECK (home_goals >= 0),
    visitor_goals   smallint NOT NULL CHECK (visitor_goals >= 0),
    overtime        boolean NOT NULL,         -- went past regulation (true for shootouts too)
    shootout        boolean NOT NULL,
    imported_at     timestamptz NOT NULL DEFAULT now(),
    CHECK (home_team_id <> visitor_team_id),
    CHECK (home_goals <> visitor_goals),      -- PWHL games can't end tied
    CHECK (overtime OR NOT shootout),
    -- Teams, not season_teams: a roster correction that drops a team from
    -- a season must not be blocked by (or delete) games already played.
    -- Saving a game still requires both teams in season_teams (see
    -- store.ReplaceGame).
    FOREIGN KEY (home_team_id) REFERENCES teams (id),
    FOREIGN KEY (visitor_team_id) REFERENCES teams (id)
);
CREATE INDEX games_season ON games (season_id, start_at);

-- One row per skater who dressed for a game.
CREATE TABLE skater_games (
    game_id         integer NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    player_id       integer NOT NULL REFERENCES players (id),
    team_id         integer NOT NULL,         -- team she played for in this game
    position        text NOT NULL CHECK (position IN ('F', 'D', 'C', 'LW', 'RW', 'LD', 'RD')),
    jersey          text NOT NULL,
    goals           smallint NOT NULL CHECK (goals >= 0),
    assists         smallint NOT NULL CHECK (assists >= 0),
    pp_goals        smallint NOT NULL CHECK (pp_goals >= 0),
    pp_assists      smallint NOT NULL CHECK (pp_assists >= 0),
    sh_goals        smallint NOT NULL CHECK (sh_goals >= 0),
    sh_assists      smallint NOT NULL CHECK (sh_assists >= 0),
    gw_goals        smallint NOT NULL CHECK (gw_goals IN (0, 1)),
    shots           smallint NOT NULL CHECK (shots >= 0),
    hits            smallint NOT NULL CHECK (hits >= 0),
    blocked_shots   smallint NOT NULL CHECK (blocked_shots >= 0),
    penalty_minutes smallint NOT NULL CHECK (penalty_minutes >= 0),
    plus_minus      smallint NOT NULL,
    faceoff_wins    smallint NOT NULL CHECK (faceoff_wins >= 0),
    faceoff_attempts smallint NOT NULL CHECK (faceoff_attempts >= faceoff_wins),
    -- From the game center view, which is approximate: in a few games a
    -- team's skaters add up to noticeably more or less than five skaters
    -- for the whole game. NULL when the feed has none. A skater who dressed
    -- but never got on the ice has 0 and still counts as a game played.
    toi_seconds     integer CHECK (toi_seconds BETWEEN 0 AND 10800),
    PRIMARY KEY (game_id, player_id),
    CHECK (pp_goals + sh_goals <= goals),
    CHECK (gw_goals <= goals),
    CHECK (pp_assists + sh_assists <= assists)
);
CREATE INDEX skater_games_player ON skater_games (player_id);

-- One row per goalie who played in a game (a dressed backup who never went
-- in has no row). A goalie who left and came back has one row covering
-- every stint.
CREATE TABLE goalie_games (
    game_id         integer NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    player_id       integer NOT NULL REFERENCES players (id),
    team_id         integer NOT NULL,
    started         boolean NOT NULL,
    seconds         integer NOT NULL CHECK (seconds BETWEEN 1 AND 10800),
    shots_against   smallint NOT NULL CHECK (shots_against >= 0),
    saves           smallint NOT NULL CHECK (saves >= 0),
    goals_against   smallint NOT NULL CHECK (goals_against >= 0),
    -- W, L (regulation), OTL or SOL; NULL when the decision went to the
    -- other goalie.
    decision        text CHECK (decision IN ('W', 'L', 'OTL', 'SOL')),
    shutout         boolean NOT NULL,
    -- Shootout attempts faced, kept apart from game saves.
    shootout_saves  smallint NOT NULL CHECK (shootout_saves >= 0),
    shootout_goals_against smallint NOT NULL CHECK (shootout_goals_against >= 0),
    goals           smallint NOT NULL CHECK (goals >= 0),
    assists         smallint NOT NULL CHECK (assists >= 0),
    penalty_minutes smallint NOT NULL CHECK (penalty_minutes >= 0),
    PRIMARY KEY (game_id, player_id),
    CHECK (saves + goals_against = shots_against),
    CHECK (NOT shutout OR goals_against = 0)
);
CREATE INDEX goalie_games_player ON goalie_games (player_id);

-- +goose Down
DROP TABLE goalie_games;
DROP TABLE skater_games;
DROP TABLE games;
