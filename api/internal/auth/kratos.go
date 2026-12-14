// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package auth tells the API who is signed in. Ory Kratos owns accounts and
// sessions (see kratos/README.md at the repo root); this package asks
// Kratos whether a request's session cookie is valid and, if so, whose it is.
//
// Everything fails closed: if Kratos is down or answers in a way we don't
// expect, the request is treated as signed out.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// SessionCookie is the name of Kratos's session cookie (session.cookie.name
// in kratos/kratos.yml).
const SessionCookie = "pwhfl_session"

// maxWhoamiBytes caps how much of Kratos's answer we read. A real session is
// a few KB; anything far bigger is a bug or an attack.
const maxWhoamiBytes = 1 << 20

// Identity is the signed-in person, as much of them as the API needs.
type Identity struct {
	// ID is Kratos's identity ID (a UUID). It never changes, so it is what
	// other tables should store, never the email.
	ID    string
	Email string
}

// Checker looks up the person behind a request. It returns (nil, nil) when
// the request is signed out, and an error only when it couldn't tell.
type Checker interface {
	Identify(ctx context.Context, r *http.Request) (*Identity, error)
}

// Kratos checks sessions with Kratos's public /sessions/whoami endpoint.
type Kratos struct {
	whoami string
	client *http.Client
}

// NewKratos returns a Checker for the Kratos public API at baseURL, for
// example http://kratos:4433. A nil client gets one with a 3 second timeout.
func NewKratos(baseURL string, client *http.Client) (*Kratos, error) {
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("kratos URL must be an http(s) URL, got %q", baseURL)
	}
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	// Never follow redirects: whoami doesn't redirect, so one would be a
	// misconfiguration, and following it could send the cookie elsewhere.
	c := *client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Kratos{whoami: strings.TrimSuffix(u.String(), "/") + "/sessions/whoami", client: &c}, nil
}

// whoamiResponse is the part of Kratos's session object we read.
type whoamiResponse struct {
	Active   *bool `json:"active"` // nil means the answer wasn't a session
	Identity struct {
		ID     string `json:"id"`
		State  string `json:"state"`
		Traits struct {
			Email string `json:"email"`
		} `json:"traits"`
	} `json:"identity"`
}

// Identify implements Checker.
func (k *Kratos) Identify(ctx context.Context, r *http.Request) (*Identity, error) {
	cookie, err := r.Cookie(SessionCookie)
	if err != nil || cookie.Value == "" {
		return nil, nil // no session cookie: signed out, no need to ask
	}

	// The URL is fixed at startup from KRATOS_PUBLIC_URL; nothing from the
	// request goes into it.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, k.whoami, nil) //nolint:gosec // G704: URL comes from config, not the request
	if err != nil {
		return nil, fmt.Errorf("building whoami request: %w", err)
	}
	// Forward only the session cookie, never the browser's other cookies.
	// r.Cookie only returns values made of valid cookie characters, so this
	// can't inject another header or cookie.
	req.Header.Set("Cookie", SessionCookie+"="+cookie.Value)
	req.Header.Set("Accept", "application/json")

	resp, err := k.client.Do(req) //nolint:gosec // G704: URL comes from config, not the request
	if err != nil {
		return nil, fmt.Errorf("asking kratos who is signed in: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		// 401: no valid session. 403: the session needs a second factor
		// (2FA) that hasn't been given yet. Either way, signed out for now.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxWhoamiBytes))
		return nil, nil
	default:
		return nil, fmt.Errorf("kratos whoami answered %s", resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxWhoamiBytes+1))
	if err != nil {
		return nil, fmt.Errorf("reading whoami response: %w", err)
	}
	if len(body) > maxWhoamiBytes {
		return nil, errors.New("kratos whoami response is too large")
	}
	var s whoamiResponse
	if err := json.Unmarshal(body, &s); err != nil {
		return nil, fmt.Errorf("decoding whoami response: %w", err)
	}
	if s.Active == nil {
		return nil, errors.New("kratos whoami answer has no active field")
	}
	if !*s.Active {
		return nil, nil
	}
	if s.Identity.State != "" && s.Identity.State != "active" {
		return nil, nil // the account was turned off
	}
	if s.Identity.ID == "" {
		return nil, errors.New("kratos whoami returned an active session with no identity")
	}
	return &Identity{ID: s.Identity.ID, Email: s.Identity.Traits.Email}, nil
}
