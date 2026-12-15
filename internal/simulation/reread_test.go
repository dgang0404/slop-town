// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// On the street, the body lies at the quiet far end, not by anyone's door.
func TestTheStreetCrimeIsAtTheFarEnd(t *testing.T) {
	t.Parallel()
	street := 0
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		b := c.town
		if !found || b.Mystery.Place != PlaceStreet {
			continue
		}
		street++
		fell := b.Entities[b.Mystery.Victim].Placement.Cell
		if b.Mystery.FellAt != (CellPosition{}) {
			fell = b.Mystery.FellAt // Carried home since (laying_out.go).
		}
		if fell != b.streetEnd() || !strings.HasPrefix(b.crimePlace(), "the street at the far end of ") {
			t.Fatal(seed, "the body lies at", b.crimePlace())
		}
	}
	if street == 0 {
		t.Fatal("no street crime in 12 towns")
	}
}

// The mystery is drawn after the town's past, and its motive fits what
// happened between culprit and victim, or else needs no past.
func TestTheMotiveFitsThePast(t *testing.T) {
	t.Parallel()
	p := mysteryPack()
	p.Motives = &ListEdit[Motive]{Entries: []Motive{
		{"debt", "owed {victim} money", ""},
		{"quarrel", "never forgave {victim} a quarrel", pastQuarrel},
		{"lie", "never forgave {victim} a lie", pastLie},
	}}
	lists, err := ComposeContent([]Pack{p})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 3, TownTown, 0, -1, lists).town
	if len(b.History) == 0 || b.Mystery == nil {
		t.Fatal("no past, or no mystery")
	}
	culprit, victim := b.Mystery.Culprit, b.Mystery.Victim
	for _, c := range []struct {
		past []PastEvent
		want string
	}{
		{nil, "debt"},
		{[]PastEvent{{Season: 2, Kind: pastQuarrel, Actor: victim, Other: culprit}}, "quarrel"},
		{[]PastEvent{{Season: 2, Kind: pastLie, Actor: victim, Other: culprit}}, "lie"},
		{[]PastEvent{{Season: 2, Kind: pastLie, Actor: culprit, Other: victim}}, "debt"}, // The culprit's own lie is no grievance.
	} {
		b.History = c.past
		for draw := range 5 {
			if got := b.drawMotive(culprit, victim, fmt.Sprint("test/", draw)); got != c.want {
				t.Fatal(c.past, "drew", got)
			}
		}
	}
	if _, err := ComposeContent([]Pack{{Ref: PackRef{"bad", 1}, Themes: p.Themes, Weapons: p.Weapons, MysteryNarration: p.MysteryNarration,
		Motives: &ListEdit[Motive]{Entries: []Motive{{"x", "hated {victim}", "duelled"}}}}}); err == nil {
		t.Fatal("a motive for an unknown past was accepted")
	}
}

// No two people ask for the same thing on the same morning, nor for what
// someone is already asking for.
func TestRequestsDontRepeat(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownVillage, 0, -1, nil)
	asked := 0
	for day := range 4 {
		waitMinutes(t, c, minutesPerDay, fmt.Sprint("day-", day))
		open := map[string]string{}
		for _, q := range c.town.Quests {
			if !q.isErrand() || q.DoneBy != "" || q.Dropped {
				continue
			}
			asked++
			if other, twice := open[q.Want]; twice {
				t.Fatal("two open requests for", q.Want, other, q.ID)
			}
			open[q.Want] = q.ID
		}
	}
	if asked == 0 {
		t.Fatal("nobody asked for anything in four days")
	}
}
