-- News headlines and videos from outside publishers (PWH-35).
--
-- We only keep what a link-out card needs: headline, link, date and, where
-- the publisher allows it, a short teaser. Never article bodies. A source is
-- shown on the site only while it is enabled, and it can only be enabled
-- once the publisher's permission is written down in permission_note.

-- +goose Up
CREATE TABLE news_sources (
    id               serial PRIMARY KEY,
    slug             text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name             text NOT NULL CHECK (name <> ''),
    kind             text NOT NULL CHECK (kind IN ('rss', 'youtube')),
    -- RSS or Atom URL for kind 'rss'; NULL for YouTube channels.
    feed_url         text CHECK (feed_url LIKE 'https://%'),
    -- YouTube channel ID (UC...) for kind 'youtube'.
    youtube_channel  text CHECK (youtube_channel ~ '^UC[A-Za-z0-9_-]{22}$'),
    home_url         text NOT NULL CHECK (home_url LIKE 'https://%'),
    -- Show the feed's own excerpt (cut short) under the headline.
    teasers_allowed  boolean NOT NULL DEFAULT false,
    enabled          boolean NOT NULL DEFAULT false,
    -- Who agreed, when, and where the email is kept. Required to enable;
    -- blank or whitespace-only notes are refused. The class lists Unicode
    -- spaces by hand (the same set as Go's unicode.IsSpace), because \S
    -- depends on the database's collation and lets a no-break space through.
    permission_note  text CHECK (permission_note ~ '[^[:space:]\u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]'),
    -- Conditional-request headers from the last successful fetch.
    etag             text,
    last_modified    text,
    last_fetched_at  timestamptz,
    last_error       text,
    created_at       timestamptz NOT NULL DEFAULT now(),
    CHECK (NOT enabled OR permission_note IS NOT NULL),
    CHECK ((kind = 'rss') = (feed_url IS NOT NULL)),
    CHECK ((kind = 'youtube') = (youtube_channel IS NOT NULL))
);

CREATE TABLE news_items (
    id            bigserial PRIMARY KEY,
    source_id     integer NOT NULL REFERENCES news_sources (id) ON DELETE CASCADE,
    -- Link with tracking parameters removed. One story is kept once, even
    -- when a feed re-posts it with a new date.
    url           text NOT NULL UNIQUE CHECK (url LIKE 'https://%'),
    title         text NOT NULL CHECK (title <> '' AND length(title) <= 300),
    -- Plain text, already cut to length. NULL when the source doesn't allow
    -- teasers or the feed has none.
    teaser        text CHECK (length(teaser) <= 200),
    -- 'article' is a link to a written story. 'highlight', 'press' (press
    -- conference) and 'video' are all YouTube videos and need a video_id.
    kind          text NOT NULL CHECK (kind IN ('article', 'highlight', 'press', 'video')),
    published_at  timestamptz NOT NULL,
    -- YouTube video ID, for the embedded player.
    video_id      text CHECK (video_id ~ '^[A-Za-z0-9_-]{11}$'),
    fetched_at    timestamptz NOT NULL DEFAULT now(),
    -- Last time the source confirmed this item. YouTube data older than 30
    -- days must be refreshed or deleted.
    refreshed_at  timestamptz NOT NULL DEFAULT now(),
    CHECK ((kind = 'article') = (video_id IS NULL))
);
CREATE INDEX news_items_published ON news_items (published_at DESC);
CREATE INDEX news_items_source ON news_items (source_id);

-- Players and teams a story mentions, so it can show on their pages.
CREATE TABLE news_item_players (
    item_id    bigint NOT NULL REFERENCES news_items (id) ON DELETE CASCADE,
    player_id  integer NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    PRIMARY KEY (item_id, player_id)
);
CREATE INDEX news_item_players_player ON news_item_players (player_id);

CREATE TABLE news_item_teams (
    item_id  bigint NOT NULL REFERENCES news_items (id) ON DELETE CASCADE,
    team_id  integer NOT NULL REFERENCES teams (id) ON DELETE CASCADE,
    PRIMARY KEY (item_id, team_id)
);
CREATE INDEX news_item_teams_team ON news_item_teams (team_id);

-- Launch sources, all switched off until permission is recorded.
INSERT INTO news_sources (slug, name, kind, feed_url, home_url, teasers_allowed) VALUES
    ('pwhl', 'PWHL', 'rss', 'https://www.thepwhl.com/en/feed', 'https://www.thepwhl.com', false),
    ('ice-garden', 'The Ice Garden', 'rss', 'https://www.theicegarden.com/rss/current.xml', 'https://www.theicegarden.com', false);

-- +goose Down
DROP TABLE news_item_teams;
DROP TABLE news_item_players;
DROP TABLE news_items;
DROP TABLE news_sources;
