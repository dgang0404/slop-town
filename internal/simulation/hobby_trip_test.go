// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// On an evening some townsfolk go out to their hobby's spot in town, the
// same spot for everyone who shares it, stay a while, and are home by nine.
func TestHobbyTripsInTown(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownTown, 0, nil)
	went, arrived := map[string]bool{}, map[string]bool{}
	for minute := range 24 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("t-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		b := c.town
		tick := c.History()[len(c.History())-1].Tick
		for k := 1; k <= b.townsfolkCount(); k++ {
			id := b.TownsfolkID(k)
			e := b.Entities[id]
			if e.TripKind == "" {
				continue
			}
			went[id] = true
			if m := b.ClockMinute(tick); m < tripFrom || m > tripLatest {
				t.Fatal("out on a trip at", m, id)
			}
			if spot := b.hobbySpot(e.TripKind); e.TripUntil > 0 && (e.Placement.Cell == spot || inReach(e.Placement.Cell, spot)) {
				arrived[id] = true
			}
		}
	}
	if len(went) == 0 || len(arrived) == 0 {
		t.Fatal("went", len(went), "arrived", len(arrived))
	}
	b := c.town
	if b.hobbySpot("music") != b.hobbySpot("music") {
		t.Fatal("a hobby's spot moves")
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore:", err)
	}
	t.Log("went", len(went), "arrived", len(arrived))
}
