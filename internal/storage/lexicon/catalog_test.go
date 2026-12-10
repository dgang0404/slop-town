// SPDX-License-Identifier: GPL-3.0-or-later
package lexicon

import (
	"regexp"
	"sort"
	"testing"
)

// Catalog lines keep their apostrophes. Seven rows had lost them (“Luis
// Moreau doesnt remember seeing you”), found replaying the asking printout.
func TestPatternsKeepApostrophes(t *testing.T) {
	c, err := load()
	if err != nil {
		t.Fatal(err)
	}
	missing := regexp.MustCompile(`(?i:\b(dont|doesnt|didnt|isnt|wasnt|arent|werent|couldnt|wouldnt|shouldnt|havent|hasnt|hadnt|youre|theyre|youve|theyve|weve|its you)\b)|\b(Im|Ive|Id|Youd)\b`)
	placeholder := regexp.MustCompile(`\{[^}]*\}`) // {werent} is filled in by the game.
	var ids []string
	for id := range c.patterns {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if body := c.patterns[id]; missing.MatchString(placeholder.ReplaceAllString(body, "")) {
			t.Errorf("%s: %q", id, body)
		}
	}
}

// No workplace staff role is called what the second table's people are, so
// “the clerk” is never two people.
func TestStaffRolesDontClashWithTheTable(t *testing.T) {
	c, err := load()
	if err != nil {
		t.Fatal(err)
	}
	for workplace, posts := range c.staff {
		for _, post := range posts {
			if post.Role == "clerk" || post.Role == "guest" {
				t.Errorf("the %s has a %s", workplace, post.Role)
			}
		}
	}
	if len(c.staff) == 0 {
		t.Fatal("no workplace staff")
	}
}

// A big town draws from forty kinds of business, the first ten of them the
// ones a smaller town keeps to, and each workplace has roles of its own for
// a big town's hands.
func TestBigTownCareers(t *testing.T) {
	kinds, err := StreetBusinesses()
	if err != nil || len(kinds) != 40 || kinds[9].ID != "library" {
		t.Fatal(len(kinds), err)
	}
	workplaces, err := WorkplaceKinds()
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range workplaces {
		c, _ := load()
		if len(c.hands[kind]) < 3 {
			t.Fatal(kind, "has too few roles for hands:", c.hands[kind])
		}
	}
}
