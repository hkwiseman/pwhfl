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
