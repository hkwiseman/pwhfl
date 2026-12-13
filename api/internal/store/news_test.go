// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

func TestNewsSourcesStartDisabled(t *testing.T) {
	st := store.New(dbtest.New(t))
	sources, err := st.NewsSources(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// The two launch feeds, in slug order.
	want := []struct{ slug, feed string }{
		{"ice-garden", "https://www.theicegarden.com/rss/current.xml"},
		{"pwhl", "https://www.thepwhl.com/en/feed"},
	}
	if len(sources) != len(want) {
		t.Fatalf("got %d sources, want %d: %+v", len(sources), len(want), sources)
	}
	for i, s := range sources {
		if s.Enabled {
			t.Errorf("%s is enabled; every source must start switched off", s.Slug)
		}
		if s.PermissionNote != "" {
			t.Errorf("%s has a permission note %q before anyone agreed", s.Slug, s.PermissionNote)
		}
		if s.TeasersAllowed {
			t.Errorf("%s allows teasers before anyone agreed", s.Slug)
		}
		if s.Slug != want[i].slug || s.Kind != store.SourceRSS || s.FeedURL != want[i].feed {
			t.Errorf("source %d: %s kind %q feed %q, want %s rss %q", i, s.Slug, s.Kind, s.FeedURL, want[i].slug, want[i].feed)
		}
	}
}

func TestEnableNeedsPermission(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	st := store.New(pool)

	if err := st.EnableNewsSource(ctx, "pwhl", "  "); !errors.Is(err, store.ErrNoPermission) {
		t.Fatalf("blank note: err = %v, want ErrNoPermission", err)
	}
	// The table refuses it too, so a hand-written UPDATE can't skip the note.
	if _, err := pool.Exec(ctx, `UPDATE news_sources SET enabled = true WHERE slug = 'pwhl'`); err == nil {
		t.Fatal("database enabled a source with no permission note")
	}
	// Whitespace-only notes, including Unicode spaces that Postgres' \S
	// misses under some collations. Go's TrimSpace must agree they're blank.
	for _, note := range []string{" \t\n", "\u00a0", "\u3000\u2009", "\u202f\u0085\u2028"} {
		if strings.TrimSpace(note) != "" {
			t.Fatalf("%q: Go doesn't count it as blank; fix the test", note)
		}
		if _, err := pool.Exec(ctx, `UPDATE news_sources SET enabled = true, permission_note = $1 WHERE slug = 'pwhl'`, note); err == nil {
			t.Errorf("database enabled a source with the whitespace-only note %q", note)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE news_sources SET permission_note = $1 WHERE slug = 'pwhl'`, "\u00a0Jane Doe\u00a0"); err != nil {
		t.Errorf("note with text between no-break spaces refused: %v", err)
	}
	if err := st.EnableNewsSource(ctx, "nope", "x"); !errors.Is(err, store.ErrNoSource) {
		t.Fatalf("unknown slug: err = %v, want ErrNoSource", err)
	}

	note := "Test Person, by email 2026-12-14"
	if err := st.EnableNewsSource(ctx, "pwhl", note); err != nil {
		t.Fatal(err)
	}
	s := source(t, st, "pwhl")
	if !s.Enabled || s.PermissionNote != note {
		t.Fatalf("after enable: enabled %v note %q", s.Enabled, s.PermissionNote)
	}

	if err := st.DisableNewsSource(ctx, "pwhl"); err != nil {
		t.Fatal(err)
	}
	s = source(t, st, "pwhl")
	if s.Enabled || s.PermissionNote != note {
		t.Fatalf("after disable: enabled %v note %q (note should be kept)", s.Enabled, s.PermissionNote)
	}
	if err := st.DisableNewsSource(ctx, "nope"); !errors.Is(err, store.ErrNoSource) {
		t.Fatalf("unknown slug: err = %v, want ErrNoSource", err)
	}
}

func TestNewsItemChecks(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	var id int
	if err := pool.QueryRow(ctx, `SELECT id FROM news_sources WHERE slug = 'pwhl'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	insert := func(url, kind string, videoID any) error {
		_, err := pool.Exec(ctx, `
			INSERT INTO news_items (source_id, url, title, kind, published_at, video_id)
			VALUES ($1, $2, 'Headline', $3, now(), $4)`, id, url, kind, videoID)
		return err
	}
	if err := insert("https://example.com/a", "article", nil); err != nil {
		t.Fatalf("valid article: %v", err)
	}
	for _, c := range []struct {
		name, url, kind string
		videoID         any
	}{
		{"same link twice", "https://example.com/a", "article", nil},
		{"plain http link", "http://example.com/b", "article", nil},
		{"javascript link", "javascript:alert(1)", "article", nil},
		{"article with a video", "https://example.com/c", "article", "dQw4w9WgXcQ"},
		{"video without an ID", "https://example.com/d", "highlight", nil},
		{"bad video ID", "https://example.com/e", "highlight", "x\"><script>"},
	} {
		if err := insert(c.url, c.kind, c.videoID); err == nil {
			t.Errorf("%s: database accepted it", c.name)
		}
	}
}

func source(t *testing.T, st *store.Store, slug string) store.NewsSource {
	t.Helper()
	all, err := st.NewsSources(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range all {
		if s.Slug == slug {
			return s
		}
	}
	t.Fatalf("no source %q", slug)
	return store.NewsSource{}
}

func TestSetNewsTeasers(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	st := store.New(pool)
	if _, err := pool.Exec(ctx, `
		INSERT INTO news_items (source_id, url, title, teaser, kind, published_at)
		SELECT id, 'https://example.com/a', 'Headline', 'A teaser', 'article', now()
		FROM news_sources WHERE slug = 'pwhl'`); err != nil {
		t.Fatal(err)
	}
	if err := st.SetNewsTeasers(ctx, "pwhl", true); err != nil {
		t.Fatal(err)
	}
	if !source(t, st, "pwhl").TeasersAllowed {
		t.Fatal("teasers not allowed after SetNewsTeasers(true)")
	}
	if err := st.SetNewsTeasers(ctx, "pwhl", false); err != nil {
		t.Fatal(err)
	}
	var teasers int
	if err := pool.QueryRow(ctx, `SELECT count(teaser) FROM news_items`).Scan(&teasers); err != nil {
		t.Fatal(err)
	}
	if source(t, st, "pwhl").TeasersAllowed || teasers != 0 {
		t.Fatalf("after turning teasers off: allowed %v, %d teasers kept", source(t, st, "pwhl").TeasersAllowed, teasers)
	}
	if err := st.SetNewsTeasers(ctx, "nope", true); !errors.Is(err, store.ErrNoSource) {
		t.Fatalf("unknown slug: err = %v, want ErrNoSource", err)
	}
}
