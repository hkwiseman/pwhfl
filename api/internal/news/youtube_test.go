// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/dbtest"
	"github.com/hkwiseman/pwhfl/api/internal/store"
)

const (
	ytChannel  = "UCabcdefghijklmnopqrstuv"
	ytUploads  = "UUabcdefghijklmnopqrstuv"
	ytTestKey  = "test-key-123"
	ytBadKey   = "secret-key-never-logged"
	ytPlaylist = `{"items": [
	  {"snippet": {"title": "HIGHLIGHTS | Frost vs. Victoire", "description": "Taylor Fox scores twice. <b>Watch</b>"},
	   "contentDetails": {"videoId": "aaaaaaaaaa1", "videoPublishedAt": "2026-12-12T03:00:00Z"},
	   "status": {"privacyStatus": "public"}},
	  {"snippet": {"title": "Postgame Press Conference: Ken Klee", "description": ""},
	   "contentDetails": {"videoId": "aaaaaaaaaa2", "videoPublishedAt": "2026-12-12T04:00:00Z"},
	   "status": {"privacyStatus": "public"}},
	  {"snippet": {"title": "Private video", "description": ""},
	   "contentDetails": {"videoId": "aaaaaaaaaa3"},
	   "status": {"privacyStatus": "private"}},
	  {"snippet": {"title": "Unlisted", "description": ""},
	   "contentDetails": {"videoId": "aaaaaaaaaa4", "videoPublishedAt": "2026-12-12T04:00:00Z"},
	   "status": {"privacyStatus": "unlisted"}},
	  {"snippet": {"title": "Bad ID", "description": ""},
	   "contentDetails": {"videoId": "x\"><script>", "videoPublishedAt": "2026-12-12T04:00:00Z"},
	   "status": {"privacyStatus": "public"}},
	  {"snippet": {"title": "Behind the scenes at media day", "description": ""},
	   "contentDetails": {"videoId": "aaaaaaaaaa5", "videoPublishedAt": "2026-12-11T04:00:00Z"},
	   "status": {"privacyStatus": "public"}},
	  {"snippet": {"title": "Season preview", "description": ""},
	   "contentDetails": {"videoId": "aaaaaaaaaa6", "videoPublishedAt": "2026-12-10T04:00:00Z"},
	   "status": {"privacyStatus": "public"}}
	]}`
)

// ytServer fakes the two Data API endpoints LatestUploads calls.
func ytServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("key") != ytTestKey {
			w.WriteHeader(http.StatusBadRequest)
			// Like the real API, echo the bad key back in the message.
			_, _ = io.WriteString(w, `{"error": {"message": "API key not valid: `+ytBadKey+`"}}`)
			return
		}
		switch r.URL.Path {
		case "/channels":
			if q.Get("id") != ytChannel || q.Get("part") != "contentDetails" {
				_, _ = io.WriteString(w, `{"items": []}`)
				return
			}
			_, _ = io.WriteString(w, `{"items": [{"contentDetails": {"relatedPlaylists": {"uploads": "`+ytUploads+`"}}}]}`)
		case "/playlistItems":
			if q.Get("playlistId") != ytUploads || q.Get("maxResults") != "25" {
				t.Errorf("playlistItems query %v", q)
			}
			_, _ = io.WriteString(w, ytPlaylist)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestLatestUploads(t *testing.T) {
	srv := ytServer(t)
	yt := YouTube{Key: ytTestKey, BaseURL: srv.URL}
	videos, err := yt.LatestUploads(context.Background(), ytChannel)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ id, kind, title string }{
		{"aaaaaaaaaa1", "highlight", "HIGHLIGHTS | Frost vs. Victoire"},
		{"aaaaaaaaaa2", "press", "Postgame Press Conference: Ken Klee"},
		{"aaaaaaaaaa5", "press", "Behind the scenes at media day"},
		{"aaaaaaaaaa6", "video", "Season preview"},
	}
	if len(videos) != len(want) {
		t.Fatalf("got %d videos, want %d (private, unlisted and bad IDs skipped): %+v", len(videos), len(want), videos)
	}
	for i, w := range want {
		v := videos[i]
		if v.ID != w.id || v.Kind != w.kind || v.Title != w.title {
			t.Errorf("video %d = %s %s %q, want %s %s %q", i, v.ID, v.Kind, v.Title, w.id, w.kind, w.title)
		}
	}
	if videos[0].Description != "Taylor Fox scores twice. Watch" {
		t.Errorf("description = %q, want plain text", videos[0].Description)
	}
	if !videos[0].PublishedAt.Equal(time.Date(2026, 12, 12, 3, 0, 0, 0, time.UTC)) {
		t.Errorf("published = %v", videos[0].PublishedAt)
	}
	if got := videos[0].URL(); got != "https://www.youtube.com/watch?v=aaaaaaaaaa1" {
		t.Errorf("URL = %q", got)
	}
}

func TestLatestUploadsErrors(t *testing.T) {
	srv := ytServer(t)
	ctx := context.Background()

	if _, err := (YouTube{BaseURL: srv.URL}).LatestUploads(ctx, ytChannel); !errors.Is(err, ErrNoYouTubeKey) {
		t.Errorf("no key: err = %v, want ErrNoYouTubeKey", err)
	}
	if _, err := (YouTube{Key: ytTestKey, BaseURL: srv.URL}).LatestUploads(ctx, "@thepwhl"); err == nil {
		t.Error("handle accepted as a channel ID")
	}
	if _, err := (YouTube{Key: ytTestKey, BaseURL: srv.URL}).LatestUploads(ctx, "UCzzzzzzzzzzzzzzzzzzzzzz"); err == nil {
		t.Error("unknown channel: no error")
	}

	// The API echoes a bad key in its message; it must not reach our error.
	const secret = ytBadKey
	_, err := (YouTube{Key: secret, BaseURL: srv.URL}).LatestUploads(ctx, ytChannel)
	if err == nil || strings.Contains(err.Error(), secret) || !strings.Contains(err.Error(), "HTTP 400") {
		t.Errorf("bad key: err = %v, want HTTP 400 without the key", err)
	}

	// A network failure must not include the request URL, which has the key.
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	_, err = (YouTube{Key: secret, BaseURL: closed.URL}).LatestUploads(ctx, ytChannel)
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Errorf("network error: err = %v, want an error without the key", err)
	}
}

func TestClassifyVideo(t *testing.T) {
	cases := map[string]string{
		"HIGHLIGHTS | Fleet at Sirens":                  "highlight",
		"Game Highlights: Sceptres 3, Charge 2":         "highlight",
		"Postgame Press Conference: Highlights and Q&A": "press",
		"Pre-game media availability":                   "press",
		"Coach's presser after the win":                 "press",
		"Season 3 hype video":                           "video",
		"":                                              "video",
	}
	for title, want := range cases {
		if got := ClassifyVideo(title); got != want {
			t.Errorf("ClassifyVideo(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestFetchAllYouTube(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	st := store.New(pool)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := ytServer(t)

	if err := st.AddYouTubeSource(ctx, "yt", "PWHL", ytChannel, "https://www.youtube.com/@thepwhl"); err != nil {
		t.Fatal(err)
	}
	// Switched off: never contacted, even with a key.
	sum, err := FetchAll(ctx, st, Fetcher{YouTube: YouTube{Key: ytTestKey, BaseURL: srv.URL}}, logger)
	if err != nil || sum.Sources != 0 {
		t.Fatalf("disabled source: sum %+v err %v, want nothing read", sum, err)
	}
	if err := st.EnableNewsSource(ctx, "yt", "test"); err != nil {
		t.Fatal(err)
	}
	// No key: skipped, not counted as a failure.
	sum, err = FetchAll(ctx, st, Fetcher{}, logger)
	if err != nil || sum != (Summary{}) {
		t.Fatalf("no key: sum %+v err %v, want an empty summary", sum, err)
	}

	if _, err := pool.Exec(ctx, `INSERT INTO players (id, first_name, last_name) VALUES (21, 'Taylor', 'Fox')`); err != nil {
		t.Fatal(err)
	}
	f := Fetcher{YouTube: YouTube{Key: ytTestKey, BaseURL: srv.URL}}
	sum, err = FetchAll(ctx, st, f, logger)
	if err != nil {
		t.Fatal(err)
	}
	if sum != (Summary{Sources: 1, Added: 4}) {
		t.Fatalf("summary = %+v, want 1 source, 4 added", sum)
	}
	var kinds string
	var teasers int
	if err := pool.QueryRow(ctx, `SELECT string_agg(kind || ':' || video_id, ',' ORDER BY video_id), count(teaser)
		FROM news_items`).Scan(&kinds, &teasers); err != nil {
		t.Fatal(err)
	}
	if kinds != "highlight:aaaaaaaaaa1,press:aaaaaaaaaa2,press:aaaaaaaaaa5,video:aaaaaaaaaa6" || teasers != 0 {
		t.Errorf("saved %s with %d teasers, want 4 classified videos and no teasers", kinds, teasers)
	}
	var tagged int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM news_item_players WHERE player_id = 21`).Scan(&tagged); err != nil {
		t.Fatal(err)
	}
	if tagged != 1 {
		t.Errorf("Taylor Fox tagged on %d videos, want 1 (named in a description)", tagged)
	}

	// A video last confirmed 31 days ago and no longer in the uploads list
	// is deleted on the next run; the ones still listed are refreshed.
	if _, err := pool.Exec(ctx, `UPDATE news_items SET refreshed_at = now() - interval '31 days'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO news_items (source_id, url, title, kind, published_at, video_id, refreshed_at)
		SELECT id, 'https://www.youtube.com/watch?v=gone0000000', 'Gone', 'video', now(), 'gone0000000', now() - interval '31 days'
		FROM news_sources WHERE slug = 'yt'`); err != nil {
		t.Fatal(err)
	}
	sum, err = FetchAll(ctx, st, f, logger)
	if err != nil {
		t.Fatal(err)
	}
	if sum != (Summary{Sources: 1, Purged: 1}) {
		t.Errorf("second run = %+v, want 1 source, 1 purged", sum)
	}
}
