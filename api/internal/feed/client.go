// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Config holds what the client needs to reach the feed. BaseURL and Key come
// from the app's config (PWHL_FEED_URL and PWHL_FEED_KEY); the rest have
// sensible defaults.
type Config struct {
	// BaseURL is the feed endpoint, for example
	// https://lscluster.hockeytech.com/feed/index.php
	BaseURL string
	// Key is the feed's client key.
	Key string
	// ClientCode picks the league on the shared HockeyTech cluster. Default "pwhl".
	ClientCode string
	// UserAgent is sent with every request. Default "feed-client/1.0".
	UserAgent string
	// MinInterval is the least time between two requests. Default 1s.
	MinInterval time.Duration
	// Timeout bounds each attempt, including reading the body. Default 20s.
	Timeout time.Duration
	// MaxRetries is how many times a failed request is retried. Default 3.
	MaxRetries int
	// RetryBase is the first retry's wait; each retry doubles it. Default 1s.
	RetryBase time.Duration
	// Logger receives unknown/missing field warnings and retry notices.
	// Default slog.Default().
	Logger *slog.Logger
	// HTTPClient is used for requests. Default: a client with Timeout.
	HTTPClient *http.Client
}

// maxBody caps how much of a response we read. The largest real response
// (a full season schedule) is about 330 KB.
const maxBody = 10 << 20

// Client fetches from the feed. It is safe for concurrent use; requests are
// spaced out by MinInterval across all goroutines.
type Client struct {
	cfg   Config
	base  *url.URL
	http  *http.Client
	audit *auditor

	// turn is a one-slot semaphore: whoever holds it is the next to send.
	// lastSend is only touched while holding turn.
	turn     chan struct{}
	lastSend time.Time
}

// New checks cfg, fills in defaults and returns a Client.
func New(cfg Config) (*Client, error) {
	if cfg.BaseURL == "" || cfg.Key == "" {
		return nil, errors.New("feed: BaseURL and Key are required")
	}
	base, err := url.Parse(cfg.BaseURL)
	if err != nil || (base.Scheme != "https" && base.Scheme != "http") || base.Host == "" {
		return nil, fmt.Errorf("feed: BaseURL %q is not an http(s) URL", cfg.BaseURL)
	}
	if cfg.ClientCode == "" {
		cfg.ClientCode = "pwhl"
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = "feed-client/1.0"
	}
	if cfg.MinInterval == 0 {
		cfg.MinInterval = time.Second
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 20 * time.Second
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.RetryBase == 0 {
		cfg.RetryBase = time.Second
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	hc := &http.Client{Timeout: cfg.Timeout}
	if cfg.HTTPClient != nil {
		copied := *cfg.HTTPClient
		hc = &copied
	}
	// Only follow redirects that stay on the configured scheme and host, so
	// a redirect can't send the key elsewhere or downgrade https to http.
	hc.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != base.Scheme || req.URL.Host != base.Host {
			return fmt.Errorf("refusing redirect to %s://%s", req.URL.Scheme, req.URL.Host)
		}
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		return nil
	}
	return &Client{
		cfg: cfg, base: base, http: hc, audit: &auditor{logger: cfg.Logger},
		turn: make(chan struct{}, 1),
	}, nil
}

// get requests the feed with params (plus key, client_code and the fixed
// params) and returns the JSON body with any (...) wrapper removed.
func (c *Client) get(ctx context.Context, params url.Values) ([]byte, error) {
	q := url.Values{}
	for k, v := range params {
		q[k] = v
	}
	q.Set("key", c.cfg.Key)
	q.Set("client_code", c.cfg.ClientCode)
	q.Set("site_id", "0")
	q.Set("lang", "en")
	q.Set("fmt", "json")
	u := *c.base
	u.RawQuery = q.Encode()
	what := params.Get("view") + params.Get("tab") // for errors and logs; never includes the key

	var lastErr error
	for attempt := 0; attempt <= c.cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			wait := c.cfg.RetryBase << (attempt - 1)
			c.cfg.Logger.Info("feed: retrying", "endpoint", what, "attempt", attempt, "wait", wait, "error", lastErr)
			if err := sleep(ctx, wait); err != nil {
				return nil, err
			}
		}
		if err := c.waitTurn(ctx); err != nil {
			return nil, err
		}
		body, retry, err := c.do(ctx, u.String())
		if err == nil {
			return body, nil
		}
		lastErr = fmt.Errorf("feed %s: %w", what, c.scrub(err))
		if !retry {
			return nil, lastErr
		}
	}
	return nil, lastErr
}

// do makes one attempt. retry reports whether the error is worth retrying.
func (c *Client) do(parent context.Context, rawURL string) (body []byte, retry bool, err error) {
	ctx, cancel := context.WithTimeout(parent, c.cfg.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		// Network errors and per-attempt timeouts are usually temporary.
		// If the caller gave up, stop.
		return nil, parent.Err() == nil, redactErr(err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, parent.Err() == nil, redactErr(err)
	}
	if len(data) > maxBody {
		return nil, false, fmt.Errorf("response larger than %d bytes", maxBody)
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return unwrap(data, c.cfg.Key)
}

// unwrap strips the (...) the statviewfeed puts around its JSON and rejects
// bodies that aren't JSON at all, because the feed reports some errors as
// plain text with HTTP 200 (for example "Undefined Tab").
func unwrap(data []byte, key string) ([]byte, bool, error) {
	data = bytes.TrimSpace(data)
	if len(data) >= 2 && data[0] == '(' && data[len(data)-1] == ')' {
		data = bytes.TrimSpace(data[1 : len(data)-1])
	}
	if len(data) == 0 || (data[0] != '{' && data[0] != '[') {
		// The error quotes the body, so remove the key first, before
		// truncating or quoting could split or escape it.
		snippet := bytes.ReplaceAll(data, []byte(key), []byte("REDACTED"))
		if len(snippet) > 80 {
			snippet = snippet[:80]
		}
		return nil, false, fmt.Errorf("response is not JSON: %q", snippet)
	}
	return data, false, nil
}

// waitTurn blocks until MinInterval has passed since the previous request
// was admitted, then records this admission. Callers queue on the turn
// semaphore, so one that gives up (ctx done) while waiting takes no slot.
//
// The spacing is between admissions, not wire sends: a goroutine paused
// between waitTurn and http.Do could send closer than MinInterval to the
// next one. That is fine for a politeness limit, and holding the semaphore
// through Do would serialize requests on the feed's response time.
func (c *Client) waitTurn(ctx context.Context) error {
	select {
	case c.turn <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-c.turn }()
	if err := sleep(ctx, time.Until(c.lastSend.Add(c.cfg.MinInterval))); err != nil {
		return err
	}
	c.lastSend = time.Now()
	return nil
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// scrub removes the key from an error's text. Transport errors can quote a
// redirect's Location header, which may contain it. Context errors are
// returned as they are so callers can still match them with errors.Is.
func (c *Client) scrub(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	if msg := err.Error(); strings.Contains(msg, c.cfg.Key) {
		return errors.New(strings.ReplaceAll(msg, c.cfg.Key, "REDACTED"))
	}
	return err
}

// redactErr drops the request URL from net/http errors, because it contains
// the client key and errors end up in logs.
func redactErr(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("%s: %w", ue.Op, ue.Err)
	}
	return err
}

// itoa is shorthand for building query parameters.
func itoa(n int) string { return strconv.Itoa(n) }
