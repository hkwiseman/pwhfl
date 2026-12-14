// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"context"
	"errors"
	"log/slog"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Store is what FetchAll needs from the database.
type Store interface {
	NewsSources(ctx context.Context) ([]store.NewsSource, error)
	SaveNewsItems(ctx context.Context, sourceID int, items []store.NewsItem) (int, error)
	RecordNewsFetch(ctx context.Context, sourceID int, etag, lastModified string, fetchErr error) error
	TagNames(ctx context.Context) ([]store.Player, []store.Team, error)
}

// Summary counts what one FetchAll did.
type Summary struct {
	Sources int // enabled RSS sources read
	Failed  int
	Added   int // new items saved
}

// FetchAll reads every enabled RSS source once and saves new items.
// Disabled sources are never contacted. Teasers are dropped for sources
// that haven't allowed them. One source failing doesn't stop the others;
// its error is saved on the source and counted.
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
		if !src.Enabled || src.Kind != store.SourceRSS {
			continue
		}
		if ctx.Err() != nil {
			return sum, ctx.Err()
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
	return sum, nil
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
