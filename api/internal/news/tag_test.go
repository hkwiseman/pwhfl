// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"slices"
	"testing"
)

func testTagger() *Tagger {
	return NewTagger(
		[]TagPlayer{
			{ID: 31, FirstName: "Marie-Philip", LastName: "Poulin"},
			{ID: 40, FirstName: "Ann-Renée", LastName: "Desbiens"},
			{ID: 21, FirstName: "Taylor", LastName: "Fox"}, // formerly Taylor Heise
			{ID: 50, FirstName: "Kendall", LastName: "Coyne Schofield"},
			{ID: 60, FirstName: "Sarah", LastName: "Nurse"},
			{ID: 61, FirstName: "Abby", LastName: "Nurse"}, // same surname, different player
			{ID: 70, FirstName: "Emma", LastName: "Maltais"},
			{ID: 71, FirstName: "Jamie", LastName: "Lee Rattray"},
			{ID: 80, FirstName: "Sam", LastName: "Smith"},
			{ID: 81, FirstName: "Sam", LastName: "Smith"}, // two players, same full name
			{ID: 90, FirstName: "Kristýna", LastName: "Kaltounková"},
		},
		[]TagTeam{
			{ID: 1, Name: "Boston Fleet", Nickname: "Fleet"},
			{ID: 2, Name: "Minnesota Frost", Nickname: "Frost"},
			{ID: 3, Name: "Montréal Victoire", Nickname: "Victoire"},
			{ID: 5, Name: "Ottawa Charge", Nickname: "Charge"},
			{ID: 6, Name: "Toronto Sceptres", Nickname: "Sceptres"},
		},
	)
}

func TestTag(t *testing.T) {
	tg := testTagger()
	for _, c := range []struct {
		name    string
		texts   []string
		players []int
		teams   []int
	}{
		{"full name and team name",
			[]string{"Marie-Philip Poulin scores twice as Montréal Victoire beat Toronto"}, []int{31}, []int{3}},
		{"accents left off",
			[]string{"Ann-Renee Desbiens and the Montreal Victoire"}, []int{40}, []int{3}},
		{"possessive and curly apostrophe",
			[]string{"Desbiens stops 30 in Ann-Renée Desbiens’s 20th win"}, []int{40}, nil},
		{"surname alone tags nobody",
			[]string{"Poulin, Desbiens lead the way"}, nil, nil},
		{"shared surname needs the first name",
			[]string{"Sarah Nurse returns; Nurse had been out three weeks"}, []int{60}, nil},
		{"former name",
			[]string{"Taylor Heise named to all-star team"}, []int{21}, nil},
		{"two-word surname",
			[]string{"Kendall Coyne Schofield reaches 100 points"}, []int{50}, nil},
		{"first name plus first word of surname is not a match",
			[]string{"Jamie Lee signs with Ottawa"}, nil, nil},
		{"ambiguous full name tags neither",
			[]string{"Sam Smith scores"}, nil, nil},
		{"Czech accents",
			[]string{"Kristyna Kaltounkova traded"}, []int{90}, nil},
		{"capitalized nickname tags the team",
			[]string{"Frost top Fleet in overtime"}, nil, []int{1, 2}},
		{"lowercase common words don't",
			[]string{"Morning frost and a fleet of buses as fans charge the gates"}, nil, nil},
		{"name inside a longer word doesn't count",
			[]string{"Emma Maltaisson is not a player"}, nil, nil},
		{"teaser counts too",
			[]string{"Weekend recap", "Emma Maltais had a goal for the Sceptres."}, []int{70}, []int{6}},
		{"ALL CAPS headline",
			[]string{"MARIE-PHILIP POULIN SIGNS EXTENSION WITH MONTRÉAL VICTOIRE"}, []int{31}, []int{3}},
	} {
		t.Run(c.name, func(t *testing.T) {
			players, teams := tg.Tag(c.texts...)
			if !slices.Equal(players, c.players) || !slices.Equal(teams, c.teams) {
				t.Errorf("Tag(%q) = players %v teams %v, want %v %v", c.texts, players, teams, c.players, c.teams)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"Marie-Philip Poulin's": "marie philip poulin",
		"  O’Neill,  Kristýna ": "oneill kristyna",
		"Hello—world!":          "hello world",
	} {
		if got := normalize(in, true); got != want {
			t.Errorf("normalize(%q) = %q, want %q", in, got, want)
		}
	}
}
