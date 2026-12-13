// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"slices"
	"strings"
	"unicode"
)

// TagPlayer is a player the tagger can find in a story.
type TagPlayer struct {
	ID        int
	FirstName string
	LastName  string
}

// TagTeam is a team the tagger can find in a story.
type TagTeam struct {
	ID       int
	Name     string // "Montréal Victoire"
	Nickname string // "Victoire"
}

// formerNames lists names a player was known by before, keyed by feed
// player ID, so older headlines still find her.
var formerNames = map[int][]string{
	21: {"Taylor Heise"}, // now Taylor Fox (MIN)
}

// Tagger finds players and teams named in headlines and teasers.
//
// Players are matched only on their full name (or a former full name),
// never on a surname alone, because several players share surnames. A
// full name shared by two players is ambiguous and tags neither. Teams
// match on their full name in any case, or on their nickname when it is
// capitalized, so "Frost" tags Minnesota but "frost" doesn't.
type Tagger struct {
	players map[string][]int // folded full name -> player IDs
	teams   map[string]int   // folded full name -> team ID
	nicks   map[string]int   // nickname as written, accents folded -> team ID
}

// NewTagger builds a Tagger from every known player and team.
func NewTagger(players []TagPlayer, teams []TagTeam) *Tagger {
	t := &Tagger{players: map[string][]int{}, teams: map[string]int{}, nicks: map[string]int{}}
	add := func(name string, id int) {
		key := normalize(name, true)
		if key == "" || slices.Contains(t.players[key], id) {
			return
		}
		t.players[key] = append(t.players[key], id)
	}
	for _, p := range players {
		add(p.FirstName+" "+p.LastName, p.ID)
		for _, n := range formerNames[p.ID] {
			add(n, p.ID)
		}
	}
	for _, tm := range teams {
		if k := normalize(tm.Name, true); k != "" {
			t.teams[k] = tm.ID
		}
		if k := normalize(tm.Nickname, false); k != "" {
			t.nicks[k] = tm.ID
		}
	}
	return t
}

// Tag returns the sorted IDs of players and teams named in the texts.
func (t *Tagger) Tag(texts ...string) (playerIDs, teamIDs []int) {
	var lower, cased []string
	for _, s := range texts {
		lower = append(lower, " "+normalize(s, true)+" ")
		cased = append(cased, " "+normalize(s, false)+" ")
	}
	found := func(hay []string, name string) bool {
		for _, h := range hay {
			if strings.Contains(h, " "+name+" ") {
				return true
			}
		}
		return false
	}
	for name, ids := range t.players {
		if len(ids) == 1 && found(lower, name) && !slices.Contains(playerIDs, ids[0]) {
			playerIDs = append(playerIDs, ids[0])
		}
	}
	for name, id := range t.teams {
		if found(lower, name) && !slices.Contains(teamIDs, id) {
			teamIDs = append(teamIDs, id)
		}
	}
	for nick, id := range t.nicks {
		if found(cased, nick) && !slices.Contains(teamIDs, id) {
			teamIDs = append(teamIDs, id)
		}
	}
	slices.Sort(playerIDs)
	slices.Sort(teamIDs)
	return playerIDs, teamIDs
}

// accentFold maps accented Latin letters to plain ones, covering the
// names on PWHL rosters (French, Nordic, Czech, Slovak, German).
var accentFold = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a", "å", "a", "æ", "ae",
	"ç", "c", "č", "c", "ď", "d", "è", "e", "é", "e", "ê", "e", "ë", "e", "ě", "e",
	"ì", "i", "í", "i", "î", "i", "ï", "i", "ľ", "l", "ĺ", "l", "ł", "l", "ñ", "n", "ň", "n",
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ø", "o", "ŕ", "r", "ř", "r",
	"š", "s", "ß", "ss", "ť", "t", "ù", "u", "ú", "u", "û", "u", "ü", "u", "ů", "u",
	"ý", "y", "ÿ", "y", "ž", "z",
	"À", "A", "Á", "A", "Â", "A", "Ä", "A", "Å", "A", "Æ", "AE", "Ç", "C", "Č", "C",
	"È", "E", "É", "E", "Ê", "E", "Ë", "E", "Í", "I", "Î", "I", "Ï", "I", "Ľ", "L", "Ł", "L",
	"Ñ", "N", "Ó", "O", "Ô", "O", "Ö", "O", "Ø", "O", "Ř", "R", "Š", "S", "Ú", "U", "Ü", "U",
	"Ý", "Y", "Ž", "Z",
)

// normalize folds accents, drops apostrophes and a possessive 's, and
// turns every other non-letter, non-digit into a single space. With lower
// set it also lowercases.
func normalize(s string, lower bool) string {
	s = accentFold.Replace(s)
	if lower {
		s = strings.ToLower(s)
	}
	var b strings.Builder
	space := true
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch {
		case r == '\'' || r == '’' || r == 'ʼ':
			// "Poulin's" -> "Poulin"; "O'Neill" -> "ONeill".
			if i+1 < len(runes) && (runes[i+1] == 's' || runes[i+1] == 'S') &&
				(i+2 == len(runes) || !unicode.IsLetter(runes[i+2])) {
				i++
			}
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			space = false
		default:
			if !space {
				b.WriteByte(' ')
				space = true
			}
		}
	}
	return strings.TrimSpace(b.String())
}
