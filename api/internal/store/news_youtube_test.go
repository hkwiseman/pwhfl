// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// A made-up channel ID with the right shape.
const testChannel = "UCabcdefghijklmnopqrstuv"

func TestAddYouTubeSource(t *testing.T) {
	ctx := context.Background()
	st := store.New(dbtest.New(t))

	if err := st.AddYouTubeSource(ctx, "pwhl-youtube", "PWHL on YouTube", testChannel, "https://www.youtube.com/@thepwhl"); err != nil {
		t.Fatal(err)
	}
	sources, err := st.NewsSources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var got *store.NewsSource
	for i := range sources {
		if sources[i].Slug == "pwhl-youtube" {
			got = &sources[i]
		}
	}
	if got == nil {
		t.Fatal("source not saved")
	}
	if got.Kind != store.SourceYouTube || got.YouTubeChannel != testChannel || got.FeedURL != "" || got.Enabled {
		t.Errorf("saved %+v, want a disabled youtube source with the channel and no feed URL", *got)
	}

	bad := []struct{ name, slug, channel, home string }{
		{"handle instead of ID", "a", "@thepwhl", "https://www.youtube.com/@thepwhl"},
		{"short ID", "b", "UCabc", "https://www.youtube.com/@thepwhl"},
		{"http home", "c", testChannel[:23] + "w", "http://www.youtube.com/@thepwhl"},
		{"duplicate slug", "pwhl-youtube", testChannel, "https://www.youtube.com/@thepwhl"},
		{"bad slug", "PWHL YT", testChannel, "https://www.youtube.com/@thepwhl"},
	}
	for _, b := range bad {
		if err := st.AddYouTubeSource(ctx, b.slug, "X", b.channel, b.home); err == nil {
			t.Errorf("%s: saved, want refused", b.name)
		}
	}
}

func TestPurgeStaleVideos(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	st := store.New(pool)
	if err := st.AddYouTubeSource(ctx, "yt", "YT", testChannel, "https://www.youtube.com/@x"); err != nil {
		t.Fatal(err)
	}
	var ytID, rssID int
	if err := pool.QueryRow(ctx, `SELECT id FROM news_sources WHERE slug = 'yt'`).Scan(&ytID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM news_sources WHERE slug = 'pwhl'`).Scan(&rssID); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, err := st.SaveNewsItems(ctx, ytID, []store.NewsItem{
		{URL: "https://www.youtube.com/watch?v=aaaaaaaaaaa", Title: "Old", Kind: "highlight", PublishedAt: now, VideoID: "aaaaaaaaaaa"},
		{URL: "https://www.youtube.com/watch?v=bbbbbbbbbbb", Title: "Fresh", Kind: "press", PublishedAt: now, VideoID: "bbbbbbbbbbb"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveNewsItems(ctx, rssID, []store.NewsItem{
		{URL: "https://www.thepwhl.com/en/news/old", Title: "Old article", Kind: "article", PublishedAt: now},
	}); err != nil {
		t.Fatal(err)
	}
	// The first video and the article were last confirmed 31 days ago.
	if _, err := pool.Exec(ctx, `UPDATE news_items SET refreshed_at = now() - interval '31 days'
		WHERE title IN ('Old', 'Old article')`); err != nil {
		t.Fatal(err)
	}

	n, err := st.PurgeStaleVideos(ctx, now.Add(-30*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("purged %d, want 1", n)
	}
	rows, err := pool.Query(ctx, `SELECT title FROM news_items ORDER BY title`)
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		titles = append(titles, s)
	}
	if len(titles) != 2 || titles[0] != "Fresh" || titles[1] != "Old article" {
		t.Errorf("left %v, want [Fresh Old article] (articles are never purged)", titles)
	}
}
