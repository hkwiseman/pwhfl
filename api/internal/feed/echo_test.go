// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import "testing"

func TestCheckEcho(t *testing.T) {
	roster := fixture(t, "s11/roster_t3.json") // echoes season 11, team 3
	if err := checkEcho("roster", roster, 11, 3); err != nil {
		t.Errorf("matching echo: %v", err)
	}
	if err := checkEcho("roster", roster, 8, 3); err == nil {
		t.Error("wrong season accepted")
	}
	if err := checkEcho("roster", roster, 11, 6); err == nil {
		t.Error("wrong team accepted")
	}
	teams := fixture(t, "s11/teams.json") // echoes season 11, no team
	if err := checkEcho("teamsbyseason", teams, 11, 0); err != nil {
		t.Errorf("teams echo: %v", err)
	}
	if err := checkEcho("roster", []byte(`{"SiteKit":{}}`), 11, 0); err == nil {
		t.Error("missing echo accepted")
	}
}
