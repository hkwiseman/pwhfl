// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package store

import (
	"slices"
	"testing"
)

func TestDiffSeason(t *testing.T) {
	saved := savedSeason{
		teams: map[int]string{3: "MTL", 6: "TOR", 9: "VAN"},
		players: map[int]savedSpot{
			31: {"Marie-Philip Poulin", 3},
			33: {"Laura Stacey", 3},
			62: {"Emma Woods", 6},
			91: {"Vancouver Player", 9},
		},
		roles: map[teamRole]bool{{3, "Head Coach"}: true, {6, "Head Coach"}: true, {6, "General Manager"}: true, {9, "Head Coach"}: true},
	}
	s := SeasonRosters{
		Teams: []Team{{ID: 3, Code: "MTL"}, {ID: 6, Code: "TOR"}},
		Players: []Player{
			{ID: 31, FirstName: "Marie-Philip", LastName: "Poulin", TeamID: 3},
			{ID: 33, FirstName: "Laura", LastName: "Stacey", TeamID: 6},
			{ID: 70, FirstName: "New", LastName: "Player", TeamID: 6},
		},
		Staff: []Staff{{ID: 1, TeamID: 3, Role: "Head Coach"}, {ID: 2, TeamID: 6, Role: "Head Coach"}},
	}
	c := diffSeason(saved, s)

	if want := []PlayerChange{{ID: 70, Name: "New Player", To: "TOR"}}; !slices.Equal(c.Added, want) {
		t.Errorf("Added = %+v, want %+v", c.Added, want)
	}
	if want := []PlayerChange{{ID: 33, Name: "Laura Stacey", From: "MTL", To: "TOR"}}; !slices.Equal(c.Moved, want) {
		t.Errorf("Moved = %+v, want %+v", c.Moved, want)
	}
	if want := []PlayerChange{{ID: 62, Name: "Emma Woods", From: "TOR"}, {ID: 91, Name: "Vancouver Player", From: "VAN"}}; !slices.Equal(c.Dropped, want) {
		t.Errorf("Dropped = %+v, want %+v", c.Dropped, want)
	}
	if want := []string{"VAN"}; !slices.Equal(c.TeamsDropped, want) {
		t.Errorf("TeamsDropped = %v, want %v", c.TeamsDropped, want)
	}
	// VAN's head coach is covered by the team being dropped, not listed
	// again as a gap.
	if want := []StaffGap{{"TOR", "General Manager"}}; !slices.Equal(c.StaffGaps, want) {
		t.Errorf("StaffGaps = %+v, want %+v", c.StaffGaps, want)
	}
	if want := []string{"VAN would be removed from the season", "TOR would have no General Manager"}; !slices.Equal(c.Big(), want) {
		t.Errorf("Big() = %q, want %q", c.Big(), want)
	}
}

func TestBigCountsMovesAndDropsTogether(t *testing.T) {
	c := Changes{
		Dropped: []PlayerChange{{ID: 1, From: "MTL"}, {ID: 2, From: "MTL"}},
		Moved:   []PlayerChange{{ID: 3, From: "MTL", To: "TOR"}},
	}
	if got := c.Big(); len(got) != 0 {
		t.Errorf("3 players lost: Big() = %q, want none", got)
	}
	c.Moved = append(c.Moved, PlayerChange{ID: 4, From: "MTL", To: "BOS"})
	if want := []string{"MTL would lose 4 players (more than 3)"}; !slices.Equal(c.Big(), want) {
		t.Errorf("4 players lost: Big() = %q, want %q", c.Big(), want)
	}
}
