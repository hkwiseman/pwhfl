// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// seedNews saves two teams, two players and stories from an enabled source
// (pwhl, no teasers) and a disabled one (ice-garden). Story n is published
// n hours before base, except story 21, which shares story 20's time.
func seedNews(t *testing.T, pool *pgxpool.Pool, base time.Time) {
	t.Helper()
	ctx := context.Background()
	st := store.New(pool)
	for _, q := range []string{
		`INSERT INTO teams (id, code, name, city, nickname) VALUES
			(3, 'MTL', 'Montréal Victoire', 'Montréal', 'Victoire'), (2, 'MIN', 'Minnesota Frost', 'Minnesota', 'Frost')`,
		`INSERT INTO players (id, first_name, last_name) VALUES (31, 'Marie-Philip', 'Poulin'), (21, 'Taylor', 'Fox')`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.EnableNewsSource(ctx, "pwhl", "test"); err != nil {
		t.Fatal(err)
	}
	ids := map[string]int{}
	for _, s := range mustSources(t, st) {
		ids[s.Slug] = s.ID
	}
	var pwhl []store.NewsItem
	for n := 1; n <= 25; n++ {
		it := store.NewsItem{
			URL: fmt.Sprintf("https://www.thepwhl.com/en/news/%d", n), Title: fmt.Sprintf("Story %d", n),
			Teaser: "Hidden teaser", Kind: "article", PublishedAt: base.Add(-time.Duration(n) * time.Hour),
		}
		switch n {
		case 1:
			it.PlayerIDs, it.TeamIDs = []int{31}, []int{3}
		case 2:
			it.Kind, it.VideoID, it.TeamIDs = "highlight", "abcdefghijk", []int{2}
		case 3:
			it.PlayerIDs = []int{21}
		case 21:
			// Same time as story 20, so the first page ends between two
			// stories published together.
			it.PublishedAt = base.Add(-20 * time.Hour)
		}
		pwhl = append(pwhl, it)
	}
	if _, err := st.SaveNewsItems(ctx, ids["pwhl"], pwhl); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveNewsItems(ctx, ids["ice-garden"], []store.NewsItem{{
		URL: "https://www.theicegarden.com/a", Title: "From a disabled source", Kind: "article",
		PublishedAt: base, TeamIDs: []int{3},
	}}); err != nil {
		t.Fatal(err)
	}
}

func mustSources(t *testing.T, st *store.Store) []store.NewsSource {
	t.Helper()
	s, err := st.NewsSources(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func get(t *testing.T, h http.Handler, query string) (int, Response) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/news"+query, nil))
	var body Response
	if rec.Code == http.StatusOK {
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
	}
	return rec.Code, body
}

func titles(r Response) []string {
	var out []string
	for _, s := range r.Stories {
		out = append(out, s.Title)
	}
	return out
}

func TestNewsHandler(t *testing.T) {
	pool := dbtest.New(t)
	base := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	seedNews(t, pool, base)
	h := Handler(store.New(pool), slog.New(slog.NewTextHandler(io.Discard, nil)))

	code, page1 := get(t, h, "")
	if code != http.StatusOK || len(page1.Stories) != PageSize || page1.Next == nil {
		t.Fatalf("first page: code %d, %d stories, next %v", code, len(page1.Stories), page1.Next)
	}
	first := page1.Stories[0]
	if first.Title != "Story 1" || first.Teaser != nil || !first.PublishedAt.Equal(base.Add(-time.Hour)) ||
		first.Source.Name != "PWHL" || first.URL != "https://www.thepwhl.com/en/news/1" {
		t.Errorf("first story = %+v", first)
	}
	if len(first.Players) != 1 || first.Players[0].ID != 31 || len(first.Teams) != 1 || first.Teams[0].Code != "MTL" {
		t.Errorf("first story tags: players %+v teams %+v", first.Players, first.Teams)
	}
	for _, s := range page1.Stories {
		if s.Title == "From a disabled source" {
			t.Fatal("a disabled source's story was listed")
		}
	}

	_, page2 := get(t, h, "?before="+url.QueryEscape(*page1.Next))
	// Of the two stories at the same time, the higher ID comes first, so
	// story 21 ends page 1 and story 20 starts page 2; neither is skipped.
	if last := page1.Stories[PageSize-1].Title; last != "Story 21" {
		t.Errorf("first page ends with %q, want Story 21", last)
	}
	if got := titles(page2); fmt.Sprint(got) != "[Story 20 Story 22 Story 23 Story 24 Story 25]" || page2.Next != nil {
		t.Errorf("second page = %v, next %v", got, page2.Next)
	}

	for query, want := range map[string][]string{
		"?team=mtl":           {"Story 1"},
		"?team=MIN":           {"Story 2"},
		"?player=21":          {"Story 3"},
		"?type=videos":        {"Story 2"},
		"?team=TOR":           nil,
		"?team=MTL&player=21": nil,
	} {
		code, r := get(t, h, query)
		got := titles(r)
		if code != http.StatusOK || fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: code %d, stories %v, want %v", query, code, got, want)
		}
	}
	if _, r := get(t, h, "?type=videos"); len(r.Stories) == 1 && (r.Stories[0].VideoID == nil || *r.Stories[0].VideoID != "abcdefghijk") {
		t.Errorf("video story has video ID %v", r.Stories[0].VideoID)
	}
	if _, r := get(t, h, "?type=articles"); len(r.Stories) != PageSize || r.Stories[1].Title != "Story 3" {
		t.Errorf("articles: %v", titles(r))
	}

	// Teasers show once the source allows them.
	if err := store.New(pool).SetNewsTeasers(context.Background(), "pwhl", true); err != nil {
		t.Fatal(err)
	}
	if _, r := get(t, h, "?player=31"); r.Stories[0].Teaser == nil || *r.Stories[0].Teaser != "Hidden teaser" {
		t.Errorf("teaser after allowing = %v", r.Stories[0].Teaser)
	}

	for _, bad := range []string{"?team=M", "?team=TOOLONG", "?player=x", "?player=-1", "?type=podcasts", "?before=yesterday", "?before=2026-12-13T00:00:00Z", "?before=2026-12-13T00:00:00Z_x"} {
		if code, _ := get(t, h, bad); code != http.StatusBadRequest {
			t.Errorf("%s: code %d, want 400", bad, code)
		}
	}
}
