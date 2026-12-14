// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// feedServer serves robots.txt and a feed over TLS, and records the
// conditional headers it was sent.
type feedServer struct {
	robots     string
	robotsCode int
	feed       []byte
	gotETag    string
	gotSince   string
	gotAgent   string
}

func (s *feedServer) start(t *testing.T) (*httptest.Server, Fetcher) {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			if s.robotsCode != 0 {
				w.WriteHeader(s.robotsCode)
				return
			}
			_, _ = w.Write([]byte(s.robots))
		case "/feed":
			s.gotETag = r.Header.Get("If-None-Match")
			s.gotSince = r.Header.Get("If-Modified-Since")
			s.gotAgent = r.Header.Get("User-Agent")
			if s.gotETag == `"v1"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"v1"`)
			w.Header().Set("Last-Modified", "Sat, 12 Dec 2026 20:00:00 GMT")
			_, _ = w.Write(s.feed)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, Fetcher{Client: srv.Client()}
}

func TestFetchConditional(t *testing.T) {
	feed, err := os.ReadFile("testdata/rss_pwhl_style.xml")
	if err != nil {
		t.Fatal(err)
	}
	s := &feedServer{robotsCode: http.StatusNotFound, feed: feed}
	srv, f := s.start(t)
	ctx := context.Background()

	res, err := f.Fetch(ctx, srv.URL+"/feed", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 3 || res.ETag != `"v1"` || res.NotModified {
		t.Fatalf("first fetch: %d entries, etag %q, notModified %v", len(res.Entries), res.ETag, res.NotModified)
	}
	if s.gotAgent != UserAgent {
		t.Errorf("User-Agent = %q, want %q", s.gotAgent, UserAgent)
	}

	res, err = f.Fetch(ctx, srv.URL+"/feed", res.ETag, res.LastModified)
	if err != nil {
		t.Fatal(err)
	}
	if !res.NotModified || len(res.Entries) != 0 || res.ETag != `"v1"` {
		t.Fatalf("second fetch: notModified %v, %d entries, etag %q", res.NotModified, len(res.Entries), res.ETag)
	}
	if s.gotSince != "Sat, 12 Dec 2026 20:00:00 GMT" {
		t.Errorf("If-Modified-Since = %q", s.gotSince)
	}
}

func TestFetchRefusesBigFeeds(t *testing.T) {
	s := &feedServer{robotsCode: http.StatusNotFound, feed: []byte(strings.Repeat(" ", MaxFeedBytes+1))}
	srv, f := s.start(t)
	if _, err := f.Fetch(context.Background(), srv.URL+"/feed", "", ""); !errors.Is(err, ErrTooBig) {
		t.Fatalf("err = %v, want ErrTooBig", err)
	}
}

func TestFetchHonorsRobots(t *testing.T) {
	s := &feedServer{robots: "User-agent: *\nDisallow: /feed\n", feed: []byte("<rss/>")}
	srv, f := s.start(t)
	if _, err := f.Fetch(context.Background(), srv.URL+"/feed", "", ""); !errors.Is(err, ErrDisallowed) {
		t.Fatalf("err = %v, want ErrDisallowed", err)
	}
	if s.gotAgent != "" {
		t.Error("the feed was requested even though robots.txt disallows it")
	}
}

func TestFetchRobotsServerError(t *testing.T) {
	s := &feedServer{robotsCode: http.StatusServiceUnavailable}
	srv, f := s.start(t)
	if _, err := f.Fetch(context.Background(), srv.URL+"/feed", "", ""); err == nil {
		t.Fatal("want an error when robots.txt can't be read")
	}
}

func TestFetchNeedsHTTPS(t *testing.T) {
	if _, err := (Fetcher{}).Fetch(context.Background(), "http://example.com/feed", "", ""); err == nil {
		t.Fatal("want an error for an http feed URL")
	}
}

func TestRobotsAllows(t *testing.T) {
	const robots = `
# comment
User-agent: *
Disallow: /private/
Disallow: /*.pdf$
Allow: /private/feed

User-agent: BadBot
User-agent: OtherBot
Disallow: /
`
	for path, want := range map[string]bool{
		"/en/feed":            true,
		"/private/page":       false,
		"/private/feed":       true, // longer Allow wins
		"/files/report.pdf":   false,
		"/files/report.pdf?x": true, // $ anchors the end
	} {
		if got := RobotsAllows(strings.NewReader(robots), "pwhfl-news", path); got != want {
			t.Errorf("%s: allowed = %v, want %v", path, got, want)
		}
	}

	// A group naming us replaces the "*" rules.
	named := "User-agent: *\nDisallow: /\n\nUser-agent: pwhfl-news\nAllow: /\n"
	if !RobotsAllows(strings.NewReader(named), "pwhfl-news", "/feed") {
		t.Error("our own group should win over *")
	}
	if RobotsAllows(strings.NewReader("User-agent: *\nDisallow: /\n"), "pwhfl-news", "/feed") {
		t.Error("Disallow: / should block everything")
	}
	if !RobotsAllows(strings.NewReader("User-agent: *\nDisallow:\n"), "pwhfl-news", "/feed") {
		t.Error("an empty Disallow allows everything")
	}
}
