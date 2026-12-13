// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package news reads publishers' RSS and Atom feeds into link-out cards:
// headline, cleaned link, date and an optional short teaser.
//
// Everything a feed gives us is treated as untrusted text. Titles and
// teasers are stripped to plain text, links must be https, and nothing
// from a feed is ever rendered as HTML. Go's encoding/xml never loads
// external entities or DTDs, so a hostile feed can't read files or make
// the server fetch other URLs.
package news

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Limits on what we keep from a feed item.
const (
	MaxTitle  = 300 // characters; longer titles are cut
	MaxTeaser = 160 // characters, before the trailing ellipsis
	MaxItems  = 100 // items read from one feed
)

// Entry is one feed item, cleaned and ready to save.
type Entry struct {
	Title       string
	URL         string // https, tracking parameters removed
	Teaser      string // plain text, at most MaxTeaser characters plus "…"; may be empty
	PublishedAt time.Time
}

// Skipped counts feed items that were left out, by reason, so the fetch
// log shows when a feed changes shape.
type Skipped struct {
	NoTitle int
	BadURL  int
	NoDate  int
}

// ErrNotFeed means the document is neither RSS 2.0 nor Atom.
var ErrNotFeed = errors.New("not an RSS or Atom feed")

// The parts of RSS 2.0 and Atom we read. Both are decoded from the same
// document; only one will have items.
type rawFeed struct {
	XMLName xml.Name
	Items   []rawItem  `xml:"channel>item"` // RSS 2.0
	Entries []rawEntry `xml:"entry"`        // Atom
}

type rawItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	DCDate      string `xml:"http://purl.org/dc/elements/1.1/ date"`
}

type rawEntry struct {
	Title string `xml:"title"`
	Links []struct {
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr"`
	} `xml:"link"`
	Summary   string `xml:"summary"`
	Published string `xml:"published"`
	Updated   string `xml:"updated"`
}

// Parse reads an RSS 2.0 or Atom document. Items without a usable title,
// https link or date are skipped and counted.
func Parse(r io.Reader) ([]Entry, Skipped, error) {
	var skipped Skipped
	d := xml.NewDecoder(r)
	// Feeds often use HTML entities like &nbsp; and &rsquo; that plain XML
	// doesn't define.
	d.Strict = false
	d.Entity = xml.HTMLEntity
	d.CharsetReader = charsetReader

	var f rawFeed
	if err := d.Decode(&f); err != nil {
		return nil, skipped, fmt.Errorf("reading feed: %w", err)
	}

	type candidate struct{ title, link, teaser, date string }
	var cands []candidate
	switch strings.ToLower(f.XMLName.Local) {
	case "rss":
		for _, it := range f.Items {
			link := it.Link
			if link == "" && looksLikeURL(it.GUID) {
				link = it.GUID
			}
			date := it.PubDate
			if date == "" {
				date = it.DCDate
			}
			cands = append(cands, candidate{it.Title, link, it.Description, date})
		}
	case "feed":
		for _, e := range f.Entries {
			var link string
			for _, l := range e.Links {
				if l.Rel == "" || l.Rel == "alternate" {
					link = l.Href
					break
				}
			}
			date := e.Published
			if date == "" {
				date = e.Updated
			}
			cands = append(cands, candidate{e.Title, link, e.Summary, date})
		}
	default:
		return nil, skipped, ErrNotFeed
	}

	var out []Entry
	for _, c := range cands {
		if len(out) == MaxItems {
			break
		}
		title := truncate(PlainText(c.title), MaxTitle)
		if title == "" {
			skipped.NoTitle++
			continue
		}
		u, err := CleanURL(c.link)
		if err != nil {
			skipped.BadURL++
			continue
		}
		at, ok := parseDate(c.date)
		if !ok {
			skipped.NoDate++
			continue
		}
		out = append(out, Entry{
			Title:       title,
			URL:         u,
			Teaser:      truncate(PlainText(c.teaser), MaxTeaser),
			PublishedAt: at,
		})
	}
	return out, skipped, nil
}

func looksLikeURL(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")
}

// PlainText turns feed text (which may hold HTML, sometimes escaped twice)
// into one line of plain text: tags removed, entities decoded, whitespace
// collapsed, control characters dropped.
func PlainText(s string) string {
	// Unescape first so escaped markup like &lt;p&gt; becomes a tag we can
	// strip, then once more for entities that were inside it.
	s = html.UnescapeString(s)
	s = stripTags(s)
	s = html.UnescapeString(s)
	var b strings.Builder
	space := false
	for _, r := range s {
		switch {
		case r == utf8.RuneError:
			continue
		case unicode.IsSpace(r):
			space = true
			continue
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(r)
	}
	return b.String()
}

// stripTags removes anything between < and >, plus the contents of script
// and style elements. Output is never rendered as HTML, so this only has
// to keep markup out of the text, not make it safe.
func stripTags(s string) string {
	lower := strings.ToLower(s)
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '<' {
			b.WriteByte(s[i])
			i++
			continue
		}
		for _, el := range []string{"script", "style"} {
			if strings.HasPrefix(lower[i+1:], el) {
				if end := strings.Index(lower[i:], "</"+el); end >= 0 {
					i += end
				}
			}
		}
		end := strings.IndexByte(s[i:], '>')
		if end < 0 {
			break // unclosed tag: drop the rest
		}
		i += end + 1
		b.WriteByte(' ') // "<p>a</p><p>b</p>" reads "a b"
	}
	return b.String()
}

// truncate cuts s to at most n characters, at a word break when there is
// one in the last third, and adds an ellipsis when it cut anything.
func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)[:n]
	cut := string(r)
	if i := strings.LastIndexByte(cut, ' '); i > len(cut)*2/3 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:-–—") + "…"
}

// trackingParams are query parameters that only identify where a click
// came from. Removing them lets the same story from two links match.
var trackingParams = map[string]bool{
	"fbclid": true, "gclid": true, "mc_cid": true, "mc_eid": true, "igshid": true,
}

// CleanURL checks that raw is an absolute https link with a host, and
// removes tracking parameters and the #fragment.
func CleanURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	if u.Scheme != "https" || u.Host == "" || u.User != nil {
		return "", fmt.Errorf("link must be https with a host: %q", raw)
	}
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(strings.ToLower(k), "utm_") || trackingParams[strings.ToLower(k)] {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	u.Fragment = ""
	u.RawFragment = ""
	u.Host = strings.ToLower(u.Host)
	return u.String(), nil
}

var dateLayouts = []string{
	time.RFC1123Z,
	time.RFC1123,
	"Mon, 2 Jan 2006 15:04:05 -0700",
	"Mon, 2 Jan 2006 15:04:05 MST",
	"2 Jan 2006 15:04:05 -0700",
	"Mon, 02 Jan 2006 15:04 -0700",
	time.RFC3339,
	time.RFC3339Nano,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
}

// parseDate reads the date formats feeds use in practice. A date without
// a zone is taken as UTC.
func parseDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// charsetReader handles the non-UTF-8 encodings feeds commonly declare.
// ISO-8859-1 maps byte for byte onto the first 256 code points.
func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(charset) {
	case "utf-8", "utf8", "us-ascii", "ascii":
		return input, nil
	case "iso-8859-1", "latin1", "latin-1":
		b, err := io.ReadAll(input)
		if err != nil {
			return nil, err
		}
		var out bytes.Buffer
		for _, c := range b {
			out.WriteRune(rune(c))
		}
		return &out, nil
	}
	return nil, fmt.Errorf("unsupported feed encoding %q", charset)
}
