-- Teams, players and coaches from the PWHL feed (PWH-15).
--
-- Every table is keyed by the feed's own IDs, so re-running the import
-- updates rows in place instead of adding duplicates. Anything that can
-- change from one season to the next (team, jersey number, position, rookie
-- status, coaching jobs) lives in a per-season table, so past seasons can be
-- imported later without overwriting this one.

-- +goose Up
CREATE TABLE teams (
    id         integer PRIMARY KEY,           -- feed team ID
    code       text NOT NULL UNIQUE,          -- "MTL"
    name       text NOT NULL,                 -- "Montréal Victoire"
    city       text NOT NULL,                 -- "Montréal"
    nickname   text NOT NULL,                 -- "Victoire"
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Which teams played in a season. The feed calls conferences "divisions".
CREATE TABLE season_teams (
    season_id  integer NOT NULL,
    team_id    integer NOT NULL REFERENCES teams (id),
    conference text NOT NULL,
    PRIMARY KEY (season_id, team_id)
);

-- One row per person, whatever team they're on.
CREATE TABLE players (
    id         integer PRIMARY KEY,           -- feed player ID
    first_name text NOT NULL,
    last_name  text NOT NULL,
    shoots     text CHECK (shoots IN ('L', 'R')),
    catches    text CHECK (catches IN ('L', 'R')),  -- goalies only
    birthdate  date,
    height_in  smallint CHECK (height_in BETWEEN 48 AND 84),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- A player's spot on a team for one season. The key is (season, player),
-- so a trade moves the existing row to the new team instead of adding one.
CREATE TABLE roster_spots (
    season_id integer NOT NULL,
    player_id integer NOT NULL REFERENCES players (id),
    team_id   integer NOT NULL,
    jersey    text NOT NULL,                  -- text: "00" and "0" differ
    position  text NOT NULL CHECK (position IN ('F', 'D', 'C', 'LW', 'RW', 'LD', 'RD', 'G')),
    rookie    boolean NOT NULL,
    active    boolean NOT NULL,               -- the feed's own flag; meaning not yet confirmed
    PRIMARY KEY (season_id, player_id),
    FOREIGN KEY (season_id, team_id) REFERENCES season_teams (season_id, team_id)
);
CREATE INDEX roster_spots_team ON roster_spots (season_id, team_id);

-- Coaches and managers.
CREATE TABLE staff (
    id         integer PRIMARY KEY,           -- feed person ID
    first_name text NOT NULL,
    last_name  text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE team_staff (
    season_id integer NOT NULL,
    team_id   integer NOT NULL,
    staff_id  integer NOT NULL REFERENCES staff (id),
    role      text NOT NULL,                  -- "Head Coach", "General Manager"
    PRIMARY KEY (season_id, team_id, staff_id, role),
    FOREIGN KEY (season_id, team_id) REFERENCES season_teams (season_id, team_id)
);

-- +goose Down
DROP TABLE team_staff;
DROP TABLE staff;
DROP TABLE roster_spots;
DROP TABLE players;
DROP TABLE season_teams;
DROP TABLE teams;
