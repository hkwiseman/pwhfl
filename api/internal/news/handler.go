// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hkwiseman/pwhfl/api/internal/store"
)

// Lister is the part of store.Store the news handler uses.
type Lister interface {
	News(ctx context.Context, q store.NewsQuery) ([]store.NewsStory, error)
}

// Story is one item in GET /api/news.
type Story struct {
	ID          int64         `json:"id"`
	Title       string        `json:"title"`
	URL         string        `json:"url"`
	Teaser      *string       `json:"teaser"`
	Kind        string        `json:"kind"` // article, highlight, press or video
	PublishedAt time.Time     `json:"publishedAt"`
	VideoID     *string       `json:"videoId"`
	Source      StorySource   `json:"source"`
	Players     []StoryPlayer `json:"players"`
	Teams       []StoryTeam   `json:"teams"`
}

// StorySource names where a story came from.
type StorySource struct {
	Name    string `json:"name"`
	HomeURL string `json:"homeUrl"`
}

// StoryPlayer is a player tagged on a story.
type StoryPlayer struct {
	ID        int    `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

// StoryTeam is a team tagged on a story.
type StoryTeam struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Response is the body of GET /api/news. Next is the "before" value for
// the next page ("<RFC 3339 time>_<story ID>"), or null when there are no
// more.
type Response struct {
	Stories []Story `json:"stories"`
	Next    *string `json:"next"`
}

// PageSize is how many stories one request returns at most.
const PageSize = 20

var teamCodeRE = regexp.MustCompile(`^[A-Za-z]{2,4}$`)

// Handler serves GET /api/news with optional filters:
//
//	?team=MTL          stories tagged with a team
//	?player=31         stories tagged with a player
//	?type=videos       videos only (type=articles for articles only)
//	?before=...        the next page, from the previous response's "next"
func Handler(db Lister, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v := r.URL.Query()
		q := store.NewsQuery{Limit: PageSize + 1}
		if t := v.Get("team"); t != "" {
			if !teamCodeRE.MatchString(t) {
				writeError(w, logger, http.StatusBadRequest, "team must be a 2-4 letter code")
				return
			}
			q.TeamCode = t
		}
		if p := v.Get("player"); p != "" {
			id, err := strconv.Atoi(p)
			if err != nil || id <= 0 {
				writeError(w, logger, http.StatusBadRequest, "player must be a positive whole number")
				return
			}
			q.PlayerID = id
		}
		switch v.Get("type") {
		case "":
		case "videos":
			q.Videos = new(bool)
			*q.Videos = true
		case "articles":
			q.Videos = new(bool)
		default:
			writeError(w, logger, http.StatusBadRequest, "type must be videos or articles")
			return
		}
		if b := v.Get("before"); b != "" {
			at, id, ok := parseCursor(b)
			if !ok {
				writeError(w, logger, http.StatusBadRequest, "before must be the next value from a previous page")
				return
			}
			q.Before, q.BeforeID = &at, id
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		stories, err := db.News(ctx, q)
		if err != nil {
			logger.Error("news: listing", "error", err)
			writeError(w, logger, http.StatusInternalServerError, "news couldn't be loaded")
			return
		}

		out := Response{Stories: make([]Story, 0, min(len(stories), PageSize))}
		if len(stories) > PageSize {
			stories = stories[:PageSize]
			last := stories[PageSize-1]
			next := last.PublishedAt.UTC().Format(time.RFC3339Nano) + "_" + strconv.FormatInt(last.ID, 10)
			out.Next = &next
		}
		for _, s := range stories {
			out.Stories = append(out.Stories, story(s))
		}
		writeJSON(w, logger, http.StatusOK, out)
	})
}

// parseCursor reads a "<RFC 3339 time>_<story ID>" paging cursor.
func parseCursor(s string) (time.Time, int64, bool) {
	ts, idText, ok := strings.Cut(s, "_")
	if !ok {
		return time.Time{}, 0, false
	}
	at, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return time.Time{}, 0, false
	}
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || id <= 0 {
		return time.Time{}, 0, false
	}
	return at, id, true
}

func story(s store.NewsStory) Story {
	out := Story{
		ID: s.ID, Title: s.Title, URL: s.URL, Kind: s.Kind, PublishedAt: s.PublishedAt.UTC(),
		Source:  StorySource{Name: s.SourceName, HomeURL: s.SourceHome},
		Players: make([]StoryPlayer, 0, len(s.Players)),
		Teams:   make([]StoryTeam, 0, len(s.Teams)),
	}
	if s.Teaser != "" {
		out.Teaser = &s.Teaser
	}
	if s.VideoID != "" {
		out.VideoID = &s.VideoID
	}
	for _, p := range s.Players {
		out.Players = append(out.Players, StoryPlayer{ID: p.ID, FirstName: p.FirstName, LastName: p.LastName})
	}
	for _, t := range s.Teams {
		out.Teams = append(out.Teams, StoryTeam{Code: t.Code, Name: t.Name})
	}
	return out
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	if status == http.StatusOK {
		w.Header().Set("Cache-Control", "public, max-age=60")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Error("news: writing response", "error", err)
	}
}

func writeError(w http.ResponseWriter, logger *slog.Logger, status int, msg string) {
	writeJSON(w, logger, status, map[string]string{"error": msg})
}
