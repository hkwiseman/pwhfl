// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package auth

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeKratos serves /sessions/whoami with the given status and body, and
// records the Cookie header it was sent.
func fakeKratos(t *testing.T, status int, body string) (*httptest.Server, *atomic.Value, *atomic.Int32) {
	t.Helper()
	var cookie atomic.Value
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/sessions/whoami" || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		cookie.Store(r.Header.Get("Cookie"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &cookie, &calls
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // G304: test reads its own fixtures
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// signedIn is a browser request carrying a session cookie and some others,
// as a browser sends them (a Cookie header has names and values only).
func signedIn(t *testing.T) *http.Request {
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/me", nil)
	r.Header.Set("Cookie", "theme=dark; "+SessionCookie+"=sess-abc; csrf_token_x=secret")
	return r
}

func newKratos(t *testing.T, url string) *Kratos {
	t.Helper()
	k, err := NewKratos(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestIdentifyValidSession(t *testing.T) {
	// whoami.json is a real answer captured from Kratos v26.2.0.
	srv, cookie, _ := fakeKratos(t, http.StatusOK, fixture(t, "whoami.json"))
	id, err := newKratos(t, srv.URL+"/").Identify(t.Context(), signedIn(t))
	if err != nil {
		t.Fatal(err)
	}
	want := Identity{ID: "68928ffc-48ae-41b7-8d64-5f458f0f67dd", Email: "fixture@example.com"}
	if id == nil || *id != want {
		t.Fatalf("Identify = %+v, want %+v", id, want)
	}
	if got := cookie.Load(); got != SessionCookie+"=sess-abc" {
		t.Errorf("Kratos was sent Cookie %q, want only the session cookie", got)
	}
}

func TestIdentifySignedOut(t *testing.T) {
	inactive := strings.Replace(fixture(t, "whoami.json"), `"active": true`, `"active": false`, 1)
	disabled := strings.Replace(fixture(t, "whoami.json"), `"state": "active"`, `"state": "inactive"`, 1)
	aal2 := `{"error":{"id":"session_aal2_required","code":403,"status":"Forbidden"}}`

	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"no valid session", http.StatusUnauthorized, fixture(t, "whoami_401.json")},
		{"second factor still needed", http.StatusForbidden, aal2},
		{"inactive session", http.StatusOK, inactive},
		{"account turned off", http.StatusOK, disabled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv, _, _ := fakeKratos(t, tc.status, tc.body)
			id, err := newKratos(t, srv.URL).Identify(t.Context(), signedIn(t))
			if err != nil || id != nil {
				t.Fatalf("Identify = %+v, %v; want nil, nil", id, err)
			}
		})
	}
}

func TestIdentifyNoCookieSkipsKratos(t *testing.T) {
	srv, _, calls := fakeKratos(t, http.StatusOK, fixture(t, "whoami.json"))
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/me", nil)
	r.Header.Set("Cookie", "theme=dark")
	id, err := newKratos(t, srv.URL).Identify(t.Context(), r)
	if err != nil || id != nil {
		t.Fatalf("Identify = %+v, %v; want nil, nil", id, err)
	}
	if calls.Load() != 0 {
		t.Errorf("Kratos was called %d times without a session cookie", calls.Load())
	}
}

func TestIdentifyErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"server error", http.StatusInternalServerError, `{"error":{}}`},
		{"unexpected redirect", http.StatusFound, ``},
		{"not JSON", http.StatusOK, `<html>proxy error</html>`},
		{"active but no identity", http.StatusOK, `{"active":true,"identity":{}}`},
		{"empty object", http.StatusOK, `{}`},
		{"null", http.StatusOK, `null`},
		{"too large", http.StatusOK, `{"active":true,"x":"` + strings.Repeat("a", maxWhoamiBytes) + `"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv, _, _ := fakeKratos(t, tc.status, tc.body)
			id, err := newKratos(t, srv.URL).Identify(t.Context(), signedIn(t))
			if err == nil || id != nil {
				t.Fatalf("Identify = %+v, %v; want an error", id, err)
			}
		})
	}
}

func TestIdentifyDoesNotFollowRedirects(t *testing.T) {
	var elsewhere atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		elsewhere.Add(1)
	}))
	defer other.Close()
	srv := httptest.NewServer(http.RedirectHandler(other.URL+"/sessions/whoami", http.StatusTemporaryRedirect))
	defer srv.Close()

	if _, err := newKratos(t, srv.URL).Identify(t.Context(), signedIn(t)); err == nil {
		t.Error("want an error for a redirect")
	}
	if elsewhere.Load() != 0 {
		t.Error("the redirect was followed, sending the session cookie elsewhere")
	}
}

func TestIdentifyTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()
	k, err := NewKratos(srv.URL, &http.Client{Timeout: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, err := k.Identify(t.Context(), signedIn(t)); err == nil {
		t.Error("want a timeout error")
	}
	if time.Since(start) > time.Second {
		t.Error("Identify didn't give up at the client timeout")
	}
}

func TestNewKratosRejectsBadURLs(t *testing.T) {
	for _, u := range []string{"", "kratos:4433", "ftp://kratos", "http://", "://x"} {
		if _, err := NewKratos(u, nil); err == nil {
			t.Errorf("NewKratos(%q) succeeded, want an error", u)
		}
	}
}
