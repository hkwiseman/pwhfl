// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Limits for one feed request.
const (
	MaxFeedBytes  = 2 << 20 // 2 MB
	FetchTimeout  = 10 * time.Second
	UserAgent     = "pwhfl-news/1.0 (+https://github.com/hkwiseman/pwhfl)"
	maxRobotsSize = 256 << 10
)

// ErrTooBig means the feed was larger than MaxFeedBytes.
var ErrTooBig = errors.New("feed is larger than 2 MB")

// ErrDisallowed means the site's robots.txt asks bots not to read the feed.
var ErrDisallowed = errors.New("robots.txt disallows this feed")

// Fetcher downloads feeds politely: it identifies itself, sends the
// previous ETag and Last-Modified so unchanged feeds cost one small
// response, honors robots.txt, and caps size and time.
type Fetcher struct {
	Client *http.Client // nil means a client with FetchTimeout
	// YouTube reads YouTube sources. With no Key, they are skipped.
	YouTube YouTube
}

// Result is a fetched feed. NotModified is true when the server said
// nothing changed since the given ETag or Last-Modified; Entries is empty.
type Result struct {
	Entries      []Entry
	Skipped      Skipped
	ETag         string
	LastModified string
	NotModified  bool
}

func (f Fetcher) client() *http.Client {
	if f.Client != nil {
		return f.Client
	}
	return &http.Client{Timeout: FetchTimeout}
}

// Fetch reads feedURL. etag and lastModified come from the previous
// successful fetch and may be empty.
func (f Fetcher) Fetch(ctx context.Context, feedURL, etag, lastModified string) (Result, error) {
	u, err := url.Parse(feedURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return Result{}, fmt.Errorf("feed URL must be https: %q", feedURL)
	}
	ok, err := f.robotsAllow(ctx, u)
	if err != nil {
		return Result{}, err
	}
	if !ok {
		return Result{}, ErrDisallowed
	}

	ctx, cancel := context.WithTimeout(ctx, FetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml;q=0.9, text/xml;q=0.8")
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if lastModified != "" {
		req.Header.Set("If-Modified-Since", lastModified)
	}
	resp, err := f.client().Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("fetching %s: %w", feedURL, err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusNotModified:
		return Result{ETag: etag, LastModified: lastModified, NotModified: true}, nil
	case resp.StatusCode != http.StatusOK:
		return Result{}, fmt.Errorf("fetching %s: HTTP %d", feedURL, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxFeedBytes+1))
	if err != nil {
		return Result{}, fmt.Errorf("reading %s: %w", feedURL, err)
	}
	if len(body) > MaxFeedBytes {
		return Result{}, ErrTooBig
	}
	entries, skipped, err := Parse(strings.NewReader(string(body)))
	if err != nil {
		return Result{}, fmt.Errorf("%s: %w", feedURL, err)
	}
	return Result{
		Entries:      entries,
		Skipped:      skipped,
		ETag:         resp.Header.Get("ETag"),
		LastModified: resp.Header.Get("Last-Modified"),
	}, nil
}

// robotsAllow reads the site's robots.txt and checks the feed's path
// against the rules for our user agent, or for "*" when none name us.
// A missing robots.txt (any 4xx) allows everything; a server error
// is returned so we try again later rather than guess.
func (f Fetcher) robotsAllow(ctx context.Context, feed *url.URL) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, FetchTimeout)
	defer cancel()
	robots := url.URL{Scheme: feed.Scheme, Host: feed.Host, Path: "/robots.txt"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, robots.String(), nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := f.client().Do(req)
	if err != nil {
		return false, fmt.Errorf("fetching %s: %w", robots.String(), err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		return true, nil
	case resp.StatusCode != http.StatusOK:
		return false, fmt.Errorf("fetching %s: HTTP %d", robots.String(), resp.StatusCode)
	}
	path := feed.EscapedPath()
	if path == "" {
		path = "/"
	}
	if feed.RawQuery != "" {
		path += "?" + feed.RawQuery
	}
	return RobotsAllows(io.LimitReader(resp.Body, maxRobotsSize), "pwhfl-news", path), nil
}

// RobotsAllows applies robots.txt rules to path for agent. It follows
// RFC 9309: the group naming the agent wins over "*", and the longest
// matching Allow or Disallow rule decides (Allow wins a tie). Wildcards
// (* and a trailing $) are supported.
func RobotsAllows(r io.Reader, agent, path string) bool {
	type rule struct {
		allow   bool
		pattern string
	}
	agent = strings.ToLower(agent)
	var mine, star []rule
	var haveMine bool
	var groupAgents []string
	inRules := false
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)
		switch key {
		case "user-agent":
			if inRules {
				groupAgents = nil
				inRules = false
			}
			groupAgents = append(groupAgents, strings.ToLower(val))
		case "allow", "disallow":
			inRules = true
			if val == "" {
				continue // "Disallow:" with no path allows everything
			}
			rl := rule{key == "allow", val}
			for _, a := range groupAgents {
				switch {
				case a == "*":
					star = append(star, rl)
				case strings.Contains(agent, a):
					mine = append(mine, rl)
					haveMine = true
				}
			}
		}
	}
	rules := star
	if haveMine {
		rules = mine
	}
	best, allowed := -1, true
	for _, rl := range rules {
		if robotsMatch(rl.pattern, path) {
			if n := len(rl.pattern); n > best || (n == best && rl.allow) {
				best, allowed = n, rl.allow
			}
		}
	}
	return allowed
}

// robotsMatch reports whether path matches a robots.txt pattern, where *
// matches any run of characters and a final $ anchors the end.
func robotsMatch(pattern, path string) bool {
	anchored := strings.HasSuffix(pattern, "$")
	pattern = strings.TrimSuffix(pattern, "$")
	expr := "^" + strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*")
	if anchored {
		expr += "$"
	}
	re, err := regexp.Compile(expr)
	return err == nil && re.MatchString(path)
}
