// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Store is what FetchAll needs from the database.
type Store interface {
	NewsSources(ctx context.Context) ([]store.NewsSource, error)
	SaveNewsItems(ctx context.Context, sourceID int, items []store.NewsItem) (int, error)
	RecordNewsFetch(ctx context.Context, sourceID int, etag, lastModified string, fetchErr error) error
	TagNames(ctx context.Context) ([]store.Player, []store.Team, error)
	PurgeStaleVideos(ctx context.Context, cutoff time.Time) (int, error)
}

// Summary counts what one FetchAll did.
type Summary struct {
	Sources int // enabled sources read
	Failed  int
	Added   int // new items saved
	Purged  int // YouTube videos deleted after 30 days without a refresh
}

// FetchAll reads every enabled source once and saves new items.
// Disabled sources are never contacted. YouTube sources are skipped when
// there's no API key. Teasers are dropped for sources that haven't allowed
// them. One source failing doesn't stop the others; its error is saved on
// the source and counted. Last, YouTube videos not refreshed in 30 days
// are deleted, as YouTube's policies require.
func FetchAll(ctx context.Context, st Store, f Fetcher, logger *slog.Logger) (Summary, error) {
	var sum Summary
	sources, err := st.NewsSources(ctx)
	if err != nil {
		return sum, err
	}
	tagger, err := loadTagger(ctx, st)
	if err != nil {
		return sum, err
	}
	for _, src := range sources {
		if !src.Enabled {
			continue
		}
		if ctx.Err() != nil {
			return sum, ctx.Err()
		}
		if src.Kind == store.SourceYouTube {
			if f.YouTube.Key == "" {
				logger.Warn("news source skipped: YOUTUBE_API_KEY is not set", "source", src.Slug)
				continue
			}
			sum.Sources++
			if err := fetchVideos(ctx, st, f.YouTube, src, tagger, &sum, logger); err != nil {
				return sum, err
			}
			continue
		}
		sum.Sources++
		res, err := f.Fetch(ctx, src.FeedURL, src.ETag, src.LastModified)
		if err == nil && !res.NotModified {
			var added int
			added, err = st.SaveNewsItems(ctx, src.ID, toItems(res.Entries, src.TeasersAllowed, tagger))
			sum.Added += added
			logger.Info("news fetched", "source", src.Slug, "items", len(res.Entries), "added", added,
				"skipped_no_title", res.Skipped.NoTitle, "skipped_bad_url", res.Skipped.BadURL,
				"skipped_no_date", res.Skipped.NoDate)
		} else if err == nil {
			logger.Info("news unchanged", "source", src.Slug)
		}
		if err != nil {
			sum.Failed++
			logger.Warn("news fetch failed", "source", src.Slug, "error", err)
		}
		if rerr := st.RecordNewsFetch(ctx, src.ID, res.ETag, res.LastModified, err); rerr != nil {
			return sum, errors.Join(err, rerr)
		}
	}
	purged, err := st.PurgeStaleVideos(ctx, time.Now().Add(-YouTubeRetention))
	if err != nil {
		return sum, err
	}
	sum.Purged = purged
	if purged > 0 {
		logger.Info("stale videos deleted", "count", purged)
	}
	return sum, nil
}

// fetchVideos reads one YouTube channel's latest uploads and saves them.
// A YouTube error is recorded on the source and counted; only a database
// error is returned.
func fetchVideos(ctx context.Context, st Store, yt YouTube, src store.NewsSource, tagger *Tagger, sum *Summary, logger *slog.Logger) error {
	videos, err := yt.LatestUploads(ctx, src.YouTubeChannel)
	if err == nil {
		var added int
		added, err = st.SaveNewsItems(ctx, src.ID, videoItems(videos, src.TeasersAllowed, tagger))
		sum.Added += added
		logger.Info("videos fetched", "source", src.Slug, "items", len(videos), "added", added)
	}
	if err != nil {
		sum.Failed++
		logger.Warn("video fetch failed", "source", src.Slug, "error", err)
	}
	if rerr := st.RecordNewsFetch(ctx, src.ID, "", "", err); rerr != nil {
		return errors.Join(err, rerr)
	}
	return nil
}

// videoItems turns videos into rows, tagged from title and description.
func videoItems(videos []Video, teasers bool, tagger *Tagger) []store.NewsItem {
	items := make([]store.NewsItem, 0, len(videos))
	for _, v := range videos {
		it := store.NewsItem{URL: v.URL(), Title: v.Title, Kind: v.Kind, PublishedAt: v.PublishedAt, VideoID: v.ID}
		it.PlayerIDs, it.TeamIDs = tagger.Tag(v.Title, v.Description)
		if teasers {
			it.Teaser = v.Description
		}
		items = append(items, it)
	}
	return items
}

func loadTagger(ctx context.Context, st Store) (*Tagger, error) {
	players, teams, err := st.TagNames(ctx)
	if err != nil {
		return nil, err
	}
	tp := make([]TagPlayer, len(players))
	for i, p := range players {
		tp[i] = TagPlayer{ID: p.ID, FirstName: p.FirstName, LastName: p.LastName}
	}
	tt := make([]TagTeam, len(teams))
	for i, t := range teams {
		tt[i] = TagTeam{ID: t.ID, Name: t.Name, Nickname: t.Nickname}
	}
	return NewTagger(tp, tt), nil
}

// toItems turns feed entries into rows. Tags come from the headline and
// the teaser, even when the teaser itself isn't shown.
func toItems(entries []Entry, teasers bool, tagger *Tagger) []store.NewsItem {
	items := make([]store.NewsItem, 0, len(entries))
	for _, e := range entries {
		it := store.NewsItem{URL: e.URL, Title: e.Title, Kind: "article", PublishedAt: e.PublishedAt}
		it.PlayerIDs, it.TeamIDs = tagger.Tag(e.Title, e.Teaser)
		if teasers {
			it.Teaser = e.Teaser
		}
		items = append(items, it)
	}
	return items
}
