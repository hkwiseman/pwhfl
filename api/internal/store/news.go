// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrNoSource is returned when no news source has the given slug.
var ErrNoSource = errors.New("no news source with that slug")

// ErrNoPermission is returned when enabling a source without saying who
// gave permission.
var ErrNoPermission = errors.New("a permission note is required to enable a news source")

// News source kinds, as stored in news_sources.kind.
const (
	SourceRSS     = "rss"
	SourceYouTube = "youtube"
)

// NewsSource is a publisher feed or YouTube channel we may show items from.
// FeedURL is set for RSS sources and YouTubeChannel for YouTube ones.
type NewsSource struct {
	ID             int
	Slug           string
	Name           string
	Kind           string
	FeedURL        string
	YouTubeChannel string
	HomeURL        string
	TeasersAllowed bool
	Enabled        bool
	PermissionNote string
	ETag           string
	LastModified   string
	LastFetchedAt  *time.Time
	LastError      string
}

// NewsSources lists every source, enabled or not, by slug.
func (st *Store) NewsSources(ctx context.Context) ([]NewsSource, error) {
	rows, err := st.pool.Query(ctx, `
		SELECT id, slug, name, kind, coalesce(feed_url, ''), coalesce(youtube_channel, ''),
		       home_url, teasers_allowed, enabled, coalesce(permission_note, ''),
		       coalesce(etag, ''), coalesce(last_modified, ''), last_fetched_at, coalesce(last_error, '')
		FROM news_sources ORDER BY slug`)
	if err != nil {
		return nil, fmt.Errorf("listing news sources: %w", err)
	}
	defer rows.Close()
	var out []NewsSource
	for rows.Next() {
		var s NewsSource
		if err := rows.Scan(&s.ID, &s.Slug, &s.Name, &s.Kind, &s.FeedURL, &s.YouTubeChannel,
			&s.HomeURL, &s.TeasersAllowed, &s.Enabled, &s.PermissionNote,
			&s.ETag, &s.LastModified, &s.LastFetchedAt, &s.LastError); err != nil {
			return nil, fmt.Errorf("reading news source: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// EnableNewsSource switches a source on and records who gave permission
// (for example "Jane Doe, editor, by email 2026-12-14").
func (st *Store) EnableNewsSource(ctx context.Context, slug, permissionNote string) error {
	note := strings.TrimSpace(permissionNote)
	if note == "" {
		return ErrNoPermission
	}
	tag, err := st.pool.Exec(ctx,
		`UPDATE news_sources SET enabled = true, permission_note = $2 WHERE slug = $1`, slug, note)
	if err != nil {
		return fmt.Errorf("enabling news source %q: %w", slug, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %q", ErrNoSource, slug)
	}
	return nil
}

// DisableNewsSource switches a source off. Its items stop showing at once;
// they stay in the database so turning the source back on restores them.
// The permission note is kept as a record.
func (st *Store) DisableNewsSource(ctx context.Context, slug string) error {
	tag, err := st.pool.Exec(ctx, `UPDATE news_sources SET enabled = false WHERE slug = $1`, slug)
	if err != nil {
		return fmt.Errorf("disabling news source %q: %w", slug, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %q", ErrNoSource, slug)
	}
	return nil
}

// NewsItem is a story or video to save. Teaser and VideoID may be empty.
type NewsItem struct {
	URL         string
	Title       string
	Teaser      string
	Kind        string // "article", "highlight", "press" or "video"
	PublishedAt time.Time
	VideoID     string
	PlayerIDs   []int // players named in it
	TeamIDs     []int // teams named in it
}

// SaveNewsItems adds items from one source. An item whose link is already
// saved keeps its row; its title and teaser are updated (publishers fix
// typos) and its refreshed_at is reset. Returns how many were new.
func (st *Store) SaveNewsItems(ctx context.Context, sourceID int, items []NewsItem) (added int, err error) {
	tx, err := st.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, it := range items {
		var inserted bool
		err := tx.QueryRow(ctx, `
			INSERT INTO news_items (source_id, url, title, teaser, kind, published_at, video_id)
			VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, NULLIF($7, ''))
			ON CONFLICT (url) DO UPDATE SET
				title = EXCLUDED.title, teaser = EXCLUDED.teaser, refreshed_at = now()
			WHERE news_items.source_id = EXCLUDED.source_id
			RETURNING xmax = 0`,
			sourceID, it.URL, it.Title, it.Teaser, it.Kind, it.PublishedAt, it.VideoID).Scan(&inserted)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // another source already has this link; keep the first
		}
		if err != nil {
			return 0, fmt.Errorf("saving news item %s: %w", it.URL, err)
		}
		if inserted {
			added++
		}
		if err := replaceTags(ctx, tx, it); err != nil {
			return 0, err
		}
	}
	return added, tx.Commit(ctx)
}

// RecordNewsFetch saves the outcome of reading a source. On success,
// fetchErr is nil and etag and lastModified are kept for the next
// conditional request; on failure they are left as they were.
func (st *Store) RecordNewsFetch(ctx context.Context, sourceID int, etag, lastModified string, fetchErr error) error {
	var err error
	if fetchErr != nil {
		_, err = st.pool.Exec(ctx,
			`UPDATE news_sources SET last_fetched_at = now(), last_error = $2 WHERE id = $1`,
			sourceID, fetchErr.Error())
	} else {
		_, err = st.pool.Exec(ctx, `
			UPDATE news_sources SET last_fetched_at = now(), last_error = NULL,
				etag = NULLIF($2, ''), last_modified = NULLIF($3, '')
			WHERE id = $1`, sourceID, etag, lastModified)
	}
	if err != nil {
		return fmt.Errorf("recording news fetch: %w", err)
	}
	return nil
}

// replaceTags sets the players and teams of the saved item with it.URL to
// exactly it.PlayerIDs and it.TeamIDs. IDs not in the players or teams
// tables are ignored.
func replaceTags(ctx context.Context, tx pgx.Tx, it NewsItem) error {
	if _, err := tx.Exec(ctx, `
		DELETE FROM news_item_players WHERE item_id = (SELECT id FROM news_items WHERE url = $1)`, it.URL); err != nil {
		return fmt.Errorf("clearing player tags: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		DELETE FROM news_item_teams WHERE item_id = (SELECT id FROM news_items WHERE url = $1)`, it.URL); err != nil {
		return fmt.Errorf("clearing team tags: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO news_item_players (item_id, player_id)
		SELECT i.id, p.id FROM news_items i JOIN players p ON p.id = ANY($2::int[])
		WHERE i.url = $1`, it.URL, it.PlayerIDs); err != nil {
		return fmt.Errorf("tagging players: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO news_item_teams (item_id, team_id)
		SELECT i.id, t.id FROM news_items i JOIN teams t ON t.id = ANY($2::int[])
		WHERE i.url = $1`, it.URL, it.TeamIDs); err != nil {
		return fmt.Errorf("tagging teams: %w", err)
	}
	return nil
}

// TagNames lists every player and team, for finding them in stories.
func (st *Store) TagNames(ctx context.Context) (players []Player, teams []Team, err error) {
	rows, err := st.pool.Query(ctx, `SELECT id, first_name, last_name FROM players ORDER BY id`)
	if err != nil {
		return nil, nil, fmt.Errorf("listing players: %w", err)
	}
	for rows.Next() {
		var p Player
		if err := rows.Scan(&p.ID, &p.FirstName, &p.LastName); err != nil {
			rows.Close()
			return nil, nil, err
		}
		players = append(players, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	rows, err = st.pool.Query(ctx, `SELECT id, code, name, nickname FROM teams ORDER BY id`)
	if err != nil {
		return nil, nil, fmt.Errorf("listing teams: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var t Team
		if err := rows.Scan(&t.ID, &t.Code, &t.Name, &t.Nickname); err != nil {
			return nil, nil, err
		}
		teams = append(teams, t)
	}
	return players, teams, rows.Err()
}

// SetNewsTeasers sets whether a source's teasers may be shown. Turning
// them off also clears teasers already saved from it.
func (st *Store) SetNewsTeasers(ctx context.Context, slug string, allowed bool) error {
	tx, err := st.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id int
	err = tx.QueryRow(ctx,
		`UPDATE news_sources SET teasers_allowed = $2 WHERE slug = $1 RETURNING id`, slug, allowed).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %q", ErrNoSource, slug)
	}
	if err != nil {
		return fmt.Errorf("setting teasers for %q: %w", slug, err)
	}
	if !allowed {
		if _, err := tx.Exec(ctx, `UPDATE news_items SET teaser = NULL WHERE source_id = $1`, id); err != nil {
			return fmt.Errorf("clearing teasers for %q: %w", slug, err)
		}
	}
	return tx.Commit(ctx)
}

// NewsQuery filters the news list. Zero values mean no filter.
type NewsQuery struct {
	TeamCode string // only stories tagged with this team ("MTL")
	PlayerID int    // only stories tagged with this player
	Videos   *bool  // true: videos only; false: articles only
	// Before and BeforeID page through the list: only stories older than
	// the story with this time and ID (ties on time break by ID).
	Before   *time.Time
	BeforeID int64
	Limit    int // at most this many (1-50)
}

// NewsStory is a story or video to show, with its source and tags.
type NewsStory struct {
	ID          int64
	Title       string
	URL         string
	Teaser      string // empty unless the source allows teasers
	Kind        string
	PublishedAt time.Time
	VideoID     string
	SourceName  string
	SourceHome  string
	Players     []Player // ID, FirstName, LastName only
	Teams       []Team   // ID, Code, Name only
}

// News lists stories from enabled sources only, newest first.
func (st *Store) News(ctx context.Context, q NewsQuery) ([]NewsStory, error) {
	if q.Limit < 1 || q.Limit > 50 {
		return nil, fmt.Errorf("news limit must be 1-50, got %d", q.Limit)
	}
	rows, err := st.pool.Query(ctx, `
		SELECT i.id, i.title, i.url, CASE WHEN s.teasers_allowed THEN coalesce(i.teaser, '') ELSE '' END,
		       i.kind, i.published_at, coalesce(i.video_id, ''), s.name, s.home_url
		FROM news_items i JOIN news_sources s ON s.id = i.source_id
		WHERE s.enabled
		  AND ($1 = '' OR EXISTS (SELECT 1 FROM news_item_teams nt JOIN teams t ON t.id = nt.team_id
		                          WHERE nt.item_id = i.id AND t.code = upper($1)))
		  AND ($2 = 0 OR EXISTS (SELECT 1 FROM news_item_players np WHERE np.item_id = i.id AND np.player_id = $2))
		  AND ($3::boolean IS NULL OR (i.video_id IS NOT NULL) = $3)
		  AND ($4::timestamptz IS NULL OR (i.published_at, i.id) < ($4, $6))
		ORDER BY i.published_at DESC, i.id DESC
		LIMIT $5`, q.TeamCode, q.PlayerID, q.Videos, q.Before, q.Limit, q.BeforeID)
	if err != nil {
		return nil, fmt.Errorf("listing news: %w", err)
	}
	var out []NewsStory
	index := map[int64]int{}
	for rows.Next() {
		var s NewsStory
		if err := rows.Scan(&s.ID, &s.Title, &s.URL, &s.Teaser, &s.Kind, &s.PublishedAt, &s.VideoID,
			&s.SourceName, &s.SourceHome); err != nil {
			rows.Close()
			return nil, fmt.Errorf("reading news: %w", err)
		}
		index[s.ID] = len(out)
		out = append(out, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return out, nil
	}
	ids := make([]int64, 0, len(out))
	for _, s := range out {
		ids = append(ids, s.ID)
	}

	rows, err = st.pool.Query(ctx, `
		SELECT np.item_id, p.id, p.first_name, p.last_name
		FROM news_item_players np JOIN players p ON p.id = np.player_id
		WHERE np.item_id = ANY($1) ORDER BY p.last_name, p.first_name`, ids)
	if err != nil {
		return nil, fmt.Errorf("listing news players: %w", err)
	}
	for rows.Next() {
		var item int64
		var p Player
		if err := rows.Scan(&item, &p.ID, &p.FirstName, &p.LastName); err != nil {
			rows.Close()
			return nil, err
		}
		out[index[item]].Players = append(out[index[item]].Players, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = st.pool.Query(ctx, `
		SELECT nt.item_id, t.id, t.code, t.name
		FROM news_item_teams nt JOIN teams t ON t.id = nt.team_id
		WHERE nt.item_id = ANY($1) ORDER BY t.name`, ids)
	if err != nil {
		return nil, fmt.Errorf("listing news teams: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item int64
		var t Team
		if err := rows.Scan(&item, &t.ID, &t.Code, &t.Name); err != nil {
			return nil, err
		}
		out[index[item]].Teams = append(out[index[item]].Teams, t)
	}
	return out, rows.Err()
}

// AddYouTubeSource adds a YouTube channel as a news source, switched off.
// Enable it with EnableNewsSource once its use is cleared. channel is the
// channel ID (UC followed by 22 characters), copied from the channel's
// page, never guessed.
func (st *Store) AddYouTubeSource(ctx context.Context, slug, name, channel, homeURL string) error {
	_, err := st.pool.Exec(ctx, `
		INSERT INTO news_sources (slug, name, kind, youtube_channel, home_url)
		VALUES ($1, $2, 'youtube', $3, $4)`, slug, strings.TrimSpace(name), channel, homeURL)
	if err != nil {
		return fmt.Errorf("adding YouTube source %q: %w", slug, err)
	}
	return nil
}

// PurgeStaleVideos deletes YouTube videos the API hasn't confirmed since
// before cutoff. YouTube's developer policies allow keeping API data for
// 30 days without a refresh; every poll refreshes the videos still in a
// channel's latest uploads, so this removes old, private and deleted ones.
// Articles are never touched. Returns how many were deleted.
func (st *Store) PurgeStaleVideos(ctx context.Context, cutoff time.Time) (int, error) {
	tag, err := st.pool.Exec(ctx,
		`DELETE FROM news_items WHERE video_id IS NOT NULL AND refreshed_at < $1`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("purging stale videos: %w", err)
	}
	return int(tag.RowsAffected()), nil
}
