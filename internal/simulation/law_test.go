// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Every sized town has a station kept by officers from the townsfolk, more
// in a bigger town; the keeper minds the desk and answers the station's
// number, and the others walk the streets on their shifts.
func TestTheLaw(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	for _, size := range []string{TownVillage, TownTown, TownLarge} {
		c := townWith(t, 42, size, 0, -1, nil)
		b := c.town
		bz := b.station()
		if b.Law == nil || bz == nil || b.Law.Job != "police constable" || b.Law.Number != "999" {
			t.Fatal(size, "no law")
		}
		if n := len(staffOf(bz)); n != min(b.officersWanted(), n) || n < 1 || size == TownLarge && n != b.officersWanted() {
			t.Fatal(size, "officers", n)
		}
		if b.Career(bz.Worker) != "police constable at the police station" {
			t.Fatal(b.Career(bz.Worker))
		}
		if err := b.Validate(); err != nil {
			t.Fatal(size, err)
		}
		if book := b.contactBook("town/player", ActionCall); book.Details[b.stationPhoneID()] != "999" {
			t.Fatal(size, "the station's number isn't known")
		}
	}
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	bz := c.town.station()
	beat := map[CellPosition]bool{}
	for minute := range 10 * 60 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		for _, id := range c.town.station().Helpers {
			if at := c.town.Entities[id].Placement.Cell; c.town.outdoors(at) {
				beat[at] = true
			}
		}
	}
	if len(beat) < 40 {
		t.Fatal("the officers hardly walked the streets", len(beat))
	}
	// At the desk, the keeper answers the station's number from the street phone.
	b := c.town
	keeper := b.Entities[bz.Worker]
	keeper.Placement.Cell = bz.Entry
	b.Entities[bz.Worker] = keeper
	me := b.Entities[player]
	me.Placement.Cell = b.Entities["town/street-phone"].Placement.Cell
	b.Entities[player] = me
	ring := spatialProposal(c, "ring", ActionCall, ActionArgs{Target: "999"})
	ring.ByName = true
	r := c.Submit(player, ring)
	if r.Status != "accepted" || !strings.Contains(r.Message, "speaking. What's the trouble?") {
		t.Fatal(r.Status, r.Message)
	}
}
