// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func parseFile(t *testing.T, name string) ([]Entry, Skipped) {
	t.Helper()
	f, err := os.DirFS("testdata").Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	entries, skipped, err := Parse(f)
	if err != nil {
		t.Fatalf("Parse(%s): %v", name, err)
	}
	return entries, skipped
}

func TestParseRSS(t *testing.T) {
	entries, skipped := parseFile(t, "rss_pwhl_style.xml")
	want := []Entry{
		{
			Title:       "Montréal Victoire Sign Forward to a Three-Year Deal",
			URL:         "https://www.thepwhl.com/en/news/2026/december/12/victoire-sign-forward?page=2",
			Teaser:      "The Victoire announced today that they have signed a forward to a three-year contract through 2029.",
			PublishedAt: time.Date(2026, 12, 12, 20, 30, 0, 0, time.UTC),
		},
		{
			Title:       "PWHL Announces 2026–27 Officiating Team",
			URL:         "https://www.thepwhl.com/en/news/officials",
			Teaser:      "The league named its officials for the season. Read more about the crew here.",
			PublishedAt: time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC),
		},
		{
			Title:       "Link only in guid",
			URL:         "https://www.thepwhl.com/en/news/guid-only",
			PublishedAt: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC),
		},
	}
	if len(entries) != len(want) {
		t.Fatalf("got %d entries, want %d: %+v", len(entries), len(want), entries)
	}
	for i := range want {
		if entries[i] != want[i] {
			t.Errorf("entry %d:\n got %+v\nwant %+v", i, entries[i], want[i])
		}
	}
	if want := (Skipped{NoTitle: 1, BadURL: 2, NoDate: 1}); skipped != want {
		t.Errorf("skipped = %+v, want %+v", skipped, want)
	}
}

func TestParseAtom(t *testing.T) {
	entries, _ := parseFile(t, "atom.xml")
	want := []Entry{
		{
			Title:       "Frost & Fleet split weekend series",
			URL:         "https://example.com/2026/12/frost-fleet?id=7",
			Teaser:      "Minnesota won Friday, Boston answered Sunday.",
			PublishedAt: time.Date(2026, 12, 13, 2, 15, 0, 0, time.UTC),
		},
		{
			Title:       "Updated only",
			URL:         "https://example.com/2026/12/updated",
			PublishedAt: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
		},
	}
	if len(entries) != len(want) {
		t.Fatalf("got %d entries, want %d: %+v", len(entries), len(want), entries)
	}
	for i := range want {
		if entries[i] != want[i] {
			t.Errorf("entry %d:\n got %+v\nwant %+v", i, entries[i], want[i])
		}
	}
}

func TestParseHostileFeed(t *testing.T) {
	entries, _ := parseFile(t, "hostile.xml")
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
	e := entries[0]
	// External entities must never be loaded.
	if strings.Contains(e.Title, "root:") || strings.Contains(e.Title, "attacker") {
		t.Fatalf("title loaded an external entity: %q", e.Title)
	}
	if strings.ContainsAny(e.Teaser, "<>") || strings.Contains(e.Teaser, "onerror") {
		t.Errorf("teaser kept markup: %q", e.Teaser)
	}
	if e.Teaser != "Safe text with a zero-width space" {
		t.Errorf("teaser = %q", e.Teaser)
	}
}

func TestParseLatin1(t *testing.T) {
	entries, _ := parseFile(t, "latin1.xml")
	if len(entries) != 1 || entries[0].Title != "Ann-Renée Desbiens makes 40 saves" {
		t.Fatalf("entries = %+v", entries)
	}
}

func TestParseNotAFeed(t *testing.T) {
	_, _, err := Parse(strings.NewReader(`<html><body>Not found</body></html>`))
	if !errors.Is(err, ErrNotFeed) {
		t.Fatalf("err = %v, want ErrNotFeed", err)
	}
}

func TestParseCapsItems(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<rss><channel>`)
	for i := 0; i < MaxItems+20; i++ {
		b.WriteString(`<item><title>T</title><link>https://example.com/` + strings.Repeat("a", i+1) +
			`</link><pubDate>Fri, 11 Dec 2026 10:00:00 GMT</pubDate></item>`)
	}
	b.WriteString(`</channel></rss>`)
	entries, _, err := Parse(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != MaxItems {
		t.Fatalf("got %d entries, want %d", len(entries), MaxItems)
	}
}

func TestTruncate(t *testing.T) {
	long := strings.Repeat("word ", 60)
	got := truncate(long, MaxTeaser)
	if n := utf8.RuneCountInString(got); n > MaxTeaser+1 {
		t.Errorf("truncated to %d characters, want at most %d", n, MaxTeaser+1)
	}
	if !strings.HasSuffix(got, "word…") {
		t.Errorf("should cut at a word break: %q", got[len(got)-20:])
	}
	if got := truncate("short", 10); got != "short" {
		t.Errorf("short text changed: %q", got)
	}
	// Multi-byte characters are counted as characters, not bytes, and
	// never split.
	accents := strings.Repeat("é", 200)
	got = truncate(accents, MaxTeaser)
	if !utf8.ValidString(got) || utf8.RuneCountInString(got) != MaxTeaser+1 {
		t.Errorf("accented text cut badly: %d characters", utf8.RuneCountInString(got))
	}
}

func TestCleanURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://Example.com/a?utm_source=x&UTM_Campaign=y&id=1#frag": "https://example.com/a?id=1",
		"  https://example.com/a?fbclid=1&gclid=2  ":                  "https://example.com/a",
		"https://example.com/a?ref=home":                              "https://example.com/a?ref=home",
	} {
		got, err := CleanURL(in)
		if err != nil || got != want {
			t.Errorf("CleanURL(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{
		"http://example.com/a",
		"javascript:alert(1)",
		"data:text/html,hi",
		"/relative/path",
		"https:///no-host",
		"https://user:pass@example.com/a",
	} {
		if got, err := CleanURL(bad); err == nil {
			t.Errorf("CleanURL(%q) = %q, want an error", bad, got)
		}
	}
}

func TestParseDate(t *testing.T) {
	want := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	for _, s := range []string{
		"Fri, 11 Dec 2026 10:00:00 -0500",
		"Fri, 11 Dec 2026 15:00:00 GMT",
		"Fri, 11 Dec 2026 15:00:00 +0000",
		"11 Dec 2026 15:00:00 +0000",
		"2026-12-11T10:00:00-05:00",
		"2026-12-11T15:00:00Z",
		"2026-12-11T15:00:00",
	} {
		got, ok := parseDate(s)
		if !ok || !got.Equal(want) {
			t.Errorf("parseDate(%q) = %v, %v; want %v", s, got, ok, want)
		}
	}
	for _, s := range []string{"", "yesterday", "12/11/2026"} {
		if _, ok := parseDate(s); ok {
			t.Errorf("parseDate(%q) succeeded, want failure", s)
		}
	}
}
