// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// YouTube API limits. Each channel costs 2 quota units per read (one
// channels call, one playlistItems call); 13 channels every 30 minutes is
// about 1,250 of the free 10,000 units a day.
const (
	DefaultYouTubeAPI = "https://www.googleapis.com/youtube/v3"
	youTubePageSize   = 25
	maxYouTubeBytes   = 1 << 20
)

// YouTubeRetention is how long video data may be kept without being
// refreshed (YouTube API Developer Policies III.E.4).
const YouTubeRetention = 30 * 24 * time.Hour

// ErrNoYouTubeKey means YOUTUBE_API_KEY isn't set.
var ErrNoYouTubeKey = errors.New("YOUTUBE_API_KEY is not set")

var (
	channelIDRE = regexp.MustCompile(`^UC[A-Za-z0-9_-]{22}$`)
	playlistRE  = regexp.MustCompile(`^UU[A-Za-z0-9_-]{22}$`)
	videoIDRE   = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
)

// Video is one upload, cleaned and classified.
type Video struct {
	ID          string
	Title       string
	Description string // plain text, cut to MaxTeaser
	Kind        string // "highlight", "press" or "video"
	PublishedAt time.Time
}

// URL is the video's page on YouTube.
func (v Video) URL() string { return "https://www.youtube.com/watch?v=" + v.ID }

// YouTube reads a channel's latest uploads through the YouTube Data API.
type YouTube struct {
	Key     string       // API key; never logged or put in errors
	BaseURL string       // DefaultYouTubeAPI unless testing
	Client  *http.Client // nil means a client with FetchTimeout
}

// LatestUploads returns up to 25 of the channel's newest public videos.
// Private, deleted and not-yet-published entries are skipped.
func (y YouTube) LatestUploads(ctx context.Context, channelID string) ([]Video, error) {
	if y.Key == "" {
		return nil, ErrNoYouTubeKey
	}
	if !channelIDRE.MatchString(channelID) {
		return nil, fmt.Errorf("not a YouTube channel ID: %q", channelID)
	}

	var ch struct {
		Items []struct {
			ContentDetails struct {
				RelatedPlaylists struct {
					Uploads string `json:"uploads"`
				} `json:"relatedPlaylists"`
			} `json:"contentDetails"`
		} `json:"items"`
	}
	if err := y.get(ctx, "channels", url.Values{"part": {"contentDetails"}, "id": {channelID}}, &ch); err != nil {
		return nil, err
	}
	if len(ch.Items) != 1 || !playlistRE.MatchString(ch.Items[0].ContentDetails.RelatedPlaylists.Uploads) {
		return nil, fmt.Errorf("YouTube channel %s not found or has no uploads playlist", channelID)
	}

	var pl struct {
		Items []struct {
			Snippet struct {
				Title       string `json:"title"`
				Description string `json:"description"`
			} `json:"snippet"`
			ContentDetails struct {
				VideoID          string `json:"videoId"`
				VideoPublishedAt string `json:"videoPublishedAt"`
			} `json:"contentDetails"`
			Status struct {
				PrivacyStatus string `json:"privacyStatus"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := y.get(ctx, "playlistItems", url.Values{
		"part":       {"snippet,contentDetails,status"},
		"playlistId": {ch.Items[0].ContentDetails.RelatedPlaylists.Uploads},
		"maxResults": {fmt.Sprint(youTubePageSize)},
	}, &pl); err != nil {
		return nil, err
	}

	var out []Video
	for _, it := range pl.Items {
		id := it.ContentDetails.VideoID
		at, err := time.Parse(time.RFC3339, it.ContentDetails.VideoPublishedAt)
		if it.Status.PrivacyStatus != "public" || !videoIDRE.MatchString(id) || err != nil {
			continue
		}
		title := truncate(PlainText(it.Snippet.Title), MaxTitle)
		if title == "" {
			continue
		}
		out = append(out, Video{
			ID:          id,
			Title:       title,
			Description: truncate(PlainText(it.Snippet.Description), MaxTeaser),
			Kind:        ClassifyVideo(title),
			PublishedAt: at.UTC(),
		})
	}
	return out, nil
}

// get calls one API endpoint. Errors never include the request URL,
// because it carries the API key.
func (y YouTube) get(ctx context.Context, endpoint string, q url.Values, out any) error {
	base := y.BaseURL
	if base == "" {
		base = DefaultYouTubeAPI
	}
	q.Set("key", y.Key)
	ctx, cancel := context.WithTimeout(ctx, FetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return fmt.Errorf("YouTube %s: building request failed", endpoint)
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/json")
	client := y.Client
	if client == nil {
		client = &http.Client{Timeout: FetchTimeout}
	}
	resp, err := client.Do(req)
	if err != nil {
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err // drop the URL, which holds the key
		}
		return fmt.Errorf("YouTube %s: %w", endpoint, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxYouTubeBytes+1))
	if err != nil {
		return fmt.Errorf("YouTube %s: reading response: %w", endpoint, err)
	}
	if len(body) > maxYouTubeBytes {
		return fmt.Errorf("YouTube %s: response larger than 1 MB", endpoint)
	}
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		msg := strings.ReplaceAll(e.Error.Message, y.Key, "[key]")
		return fmt.Errorf("YouTube %s: HTTP %d %s", endpoint, resp.StatusCode, truncate(PlainText(msg), 200))
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("YouTube %s: decoding response: %w", endpoint, err)
	}
	return nil
}

var (
	pressWords     = []string{"press conference", "presser", "postgame", "post-game", "pregame", "pre-game", "media availability", "availability", "media day", "scrum"}
	highlightWords = []string{"highlight"}
)

// ClassifyVideo sorts a video into "press" (press conferences and media
// availabilities), "highlight" (game highlights) or plain "video", from
// its title. Press words win, so "Postgame press conference: highlights
// and reactions" counts as press.
func ClassifyVideo(title string) string {
	t := strings.ToLower(title)
	for _, w := range pressWords {
		if strings.Contains(t, w) {
			return "press"
		}
	}
	for _, w := range highlightWords {
		if strings.Contains(t, w) {
			return "highlight"
		}
	}
	return "video"
}
