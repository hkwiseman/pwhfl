// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"bytes"
	"strings"
	"testing"
)

func TestAuditLogsUnknownField(t *testing.T) {
	a, rec := newTestAuditor()
	data := bytes.Replace(fixture(t, "seasons.json"),
		[]byte(`"season_id":"11",`), []byte(`"season_id":"11","new_thing":"x",`), 1)
	if _, err := parseSeasons(a, data); err != nil {
		t.Fatal(err)
	}
	assertLogged(t, rec, "unknown field", "SiteKit.Seasons[].new_thing")
}

func TestAuditLogsMissingField(t *testing.T) {
	a, rec := newTestAuditor()
	data := bytes.Replace(fixture(t, "s11/teams.json"), []byte(`"code":"BOS",`), nil, 1)
	teams, err := parseTeams(a, data)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "missing code reads as empty", teams[0].Code, "")
	assertLogged(t, rec, "missing field", "SiteKit.Teamsbyseason[].code")
}

func TestAuditLogsEachSurpriseOnce(t *testing.T) {
	a, rec := newTestAuditor()
	data := bytes.ReplaceAll(fixture(t, "seasons.json"), []byte(`"career":`), []byte(`"extra":1,"career":`))
	for range 3 {
		if _, err := parseSeasons(a, data); err != nil {
			t.Fatal(err)
		}
	}
	eq(t, "log lines", len(rec.lines()), 1)
}

func TestUnknownPositionIsLogged(t *testing.T) {
	a, rec := newTestAuditor()
	data := bytes.Replace(fixture(t, "player_259.json"), []byte(`"position":"RW"`), []byte(`"position":"W"`), 1)
	p, err := parseProfile(a, 259, data)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "position kept as sent", p.Position, Position("W"))
	assertLogged(t, rec, "unknown position", "position=W")
}

func assertLogged(t *testing.T, rec *logRecorder, parts ...string) {
	t.Helper()
	for _, l := range rec.lines() {
		ok := true
		for _, p := range parts {
			ok = ok && strings.Contains(l, p)
		}
		if ok {
			return
		}
	}
	t.Errorf("no log line containing %q; got %q", parts, rec.lines())
}

func TestAuditLogsNullObject(t *testing.T) {
	a, rec := newTestAuditor()
	seasons, err := parseSeasons(a, []byte(`{"SiteKit":null}`))
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "seasons", len(seasons), 0)
	assertLogged(t, rec, "null field", "path=SiteKit")
}
