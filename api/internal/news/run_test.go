// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"testing"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

func TestFetchAll(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	st := store.New(pool)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	feed, err := os.ReadFile("testdata/rss_pwhl_style.xml")
	if err != nil {
		t.Fatal(err)
	}
	s := &feedServer{robotsCode: http.StatusNotFound, feed: feed}
	srv, f := s.start(t)

	// Point the seeded sources at the test server: "pwhl" enabled with no
	// teasers, "ice-garden" left switched off.
	if _, err := pool.Exec(ctx, `UPDATE news_sources SET feed_url = $1 || '/feed'`, srv.URL); err != nil {
		t.Fatal(err)
	}
	if err := st.EnableNewsSource(ctx, "pwhl", "test"); err != nil {
		t.Fatal(err)
	}
	// The first headline names the Montréal Victoire.
	if _, err := pool.Exec(ctx, `INSERT INTO teams (id, code, name, city, nickname)
		VALUES (3, 'MTL', 'Montréal Victoire', 'Montréal', 'Victoire'), (6, 'TOR', 'Toronto Sceptres', 'Toronto', 'Sceptres')`); err != nil {
		t.Fatal(err)
	}

	sum, err := FetchAll(ctx, st, f, logger)
	if err != nil {
		t.Fatal(err)
	}
	if sum != (Summary{Sources: 1, Added: 3}) {
		t.Fatalf("summary = %+v, want 1 source, 3 added", sum)
	}

	var n, teasers int
	if err := pool.QueryRow(ctx, `SELECT count(*), count(teaser) FROM news_items`).Scan(&n, &teasers); err != nil {
		t.Fatal(err)
	}
	if n != 3 || teasers != 0 {
		t.Errorf("saved %d items with %d teasers, want 3 with none (teasers not allowed)", n, teasers)
	}
	var taggedURL string
	var teamID int
	if err := pool.QueryRow(ctx, `SELECT i.url, t.team_id FROM news_item_teams t JOIN news_items i ON i.id = t.item_id`).Scan(&taggedURL, &teamID); err != nil {
		t.Fatalf("want exactly one team tag: %v", err)
	}
	if teamID != 3 || taggedURL != "https://www.thepwhl.com/en/news/2026/december/12/victoire-sign-forward?page=2" {
		t.Errorf("tagged %s with team %d, want the Victoire signing with 3", taggedURL, teamID)
	}
	src := source(t, st, "pwhl")
	if src.ETag != `"v1"` || src.LastFetchedAt == nil || src.LastError != "" {
		t.Errorf("source after fetch: etag %q fetched %v error %q", src.ETag, src.LastFetchedAt, src.LastError)
	}

	// Second run sends the ETag, gets 304 and adds nothing.
	sum, err = FetchAll(ctx, st, f, logger)
	if err != nil {
		t.Fatal(err)
	}
	if sum != (Summary{Sources: 1}) || s.gotETag != `"v1"` {
		t.Fatalf("second run: %+v, sent etag %q", sum, s.gotETag)
	}

	// With teasers allowed and a fresh fetch, existing rows get teasers
	// and no duplicates are made.
	if _, err := pool.Exec(ctx, `UPDATE news_sources SET teasers_allowed = true, etag = NULL, last_modified = NULL WHERE slug = 'pwhl'`); err != nil {
		t.Fatal(err)
	}
	if sum, err = FetchAll(ctx, st, f, logger); err != nil || sum.Added != 0 {
		t.Fatalf("third run: %+v, %v", sum, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*), count(teaser) FROM news_items`).Scan(&n, &teasers); err != nil {
		t.Fatal(err)
	}
	if n != 3 || teasers != 2 {
		t.Errorf("saved %d items with %d teasers, want 3 with 2", n, teasers)
	}
}

func TestFetchAllRecordsErrors(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	st := store.New(pool)
	s := &feedServer{robotsCode: http.StatusNotFound, feed: []byte("<html>not a feed</html>")}
	srv, f := s.start(t)
	if _, err := pool.Exec(ctx, `UPDATE news_sources SET feed_url = $1 || '/feed'`, srv.URL); err != nil {
		t.Fatal(err)
	}
	if err := st.EnableNewsSource(ctx, "pwhl", "test"); err != nil {
		t.Fatal(err)
	}
	sum, err := FetchAll(ctx, st, f, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if sum.Failed != 1 {
		t.Fatalf("summary = %+v, want 1 failed", sum)
	}
	if src := source(t, st, "pwhl"); src.LastError == "" || src.ETag != "" {
		t.Errorf("source after failure: error %q etag %q", src.LastError, src.ETag)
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
