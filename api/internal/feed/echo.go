// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"encoding/json"
	"fmt"
)

// The feed repeats the request's parameters in SiteKit.Parameters. Teams
// and Roster check that echo, so a response meant for another season or
// team (a cache or proxy mix-up, say) is refused rather than saved under
// the IDs we asked for.
type rawEcho struct {
	SiteKit struct {
		Parameters struct {
			SeasonID *flexInt `json:"season_id"`
			TeamID   *flexInt `json:"team_id"`
		} `json:"Parameters"`
	} `json:"SiteKit"`
}

// checkEcho fails unless the response echoes seasonID, and teamID when it
// is not zero.
func checkEcho(endpoint string, data []byte, seasonID, teamID int) error {
	var e rawEcho
	if err := json.Unmarshal(data, &e); err != nil {
		return fmt.Errorf("feed %s: reading echoed parameters: %w", endpoint, err)
	}
	p := e.SiteKit.Parameters
	if p.SeasonID == nil || int(*p.SeasonID) != seasonID {
		return fmt.Errorf("feed %s: asked for season %d, response is for season %v", endpoint, seasonID, show(p.SeasonID))
	}
	if teamID != 0 && (p.TeamID == nil || int(*p.TeamID) != teamID) {
		return fmt.Errorf("feed %s: asked for team %d, response is for team %v", endpoint, teamID, show(p.TeamID))
	}
	return nil
}

func show(n *flexInt) any {
	if n == nil {
		return "(missing)"
	}
	return int(*n)
}
