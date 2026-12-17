// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// Only the townsfolk keep visits, and only from the outings' version.
func TestBrokenOutingIsRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*Town){
		"player visiting": func(b *Town) { withTraits(b, b.playerID(), func(e *SpatialEntity) { e.VisitedDay = 1 }) },
		"negative":        func(b *Town) { withTraits(b, b.TownsfolkID(1), func(e *SpatialEntity) { e.VisitUntil = -1 }) },
	} {
		b := townOf(t, 42, TownVillage, 0, nil).town
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// Someone tired from walking only the street beyond the corner, where steps
// aren't tracked, still loads from a save, at every minute of the day.
func TestATownLoadsAllDay(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownCustom, 7, nil)
	for minute := range 600 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		if !restores(t, c.town, c) {
			t.Fatal("the town doesn't load at minute", minute, c.town.Validate())
		}
	}
}

// The largest town a player can choose plays a day and loads from its save.
func TestTheLargestTown(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownCustom, MaxPopulation, nil)
	if len(c.town.Census()) != MaxPopulation {
		t.Fatal(len(c.town.Census()))
	}
	for minute := range 600 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		if minute%10 == 0 && !restores(t, c.town, c) {
			t.Fatal("the town doesn't load at minute", minute, c.town.Validate())
		}
	}
}
