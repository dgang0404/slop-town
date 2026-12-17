// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// Some flats are over shops, their street doors beside the shops'. Those
// living there wake in the flat, go down through the hall to go out, come
// back up on getting home, and are asleep up there at night. A flat whose
// door isn't beside its shop is refused on loading.
func TestFlatsOverShops(t *testing.T) {
	t.Parallel()
	var c *Coordinator
	var flat Home
	for seed := int64(1); seed <= 20 && flat.Over == ""; seed++ {
		c = townWith(t, seed, TownVillage, 0, -1, nil)
		for _, h := range c.town.Homes {
			if h.Over != "" && len(h.household()) == 1 {
				flat = h
			}
		}
	}
	if flat.Over == "" {
		t.Fatal("no flat over a shop in twenty villages")
	}
	b, id := c.town, flat.Owner
	shop := b.businessOn(flat.Over)
	if door, shopDoor := b.Entities[flat.Door].Placement.Cell, b.Entities[shop.Door].Placement.Cell; door.X != shopDoor.X || door.Y-shopDoor.Y != 1 && shopDoor.Y-door.Y != 1 {
		t.Fatal("the flat's door isn't beside the shop's", door, shopDoor)
	}
	if flat.Entry.FloorID != flat.OtherFloorID || b.Entities[id].Placement.Cell.FloorID != flat.FloorID {
		t.Fatal("not in at the hall, or not waking in the flat", flat.Entry, b.Entities[id].Placement.Cell)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected a save with a flat over a shop")
	}
	went := func(kind string, floor string) bool {
		return slices.ContainsFunc(c.History(), func(e Event) bool {
			return e.ActorID == id && e.Kind == kind && (floor == "" || e.Payload.Destination.FloorID == floor)
		})
	}
	for minute := 0; ; minute++ { // To three in the morning.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		if c.town.ClockMinute(c.clock.Tick()) == 3*60 {
			break
		}
	}
	if !went("actor_moved", flat.OtherFloorID) || !went("actor_went_out", "") || !went("actor_went_home", flat.OtherFloorID) || !went("actor_moved", flat.FloorID) {
		t.Fatal("no day down the stairs, out, home and up again")
	}
	if e := c.town.Entities[id]; !e.Asleep || e.Placement.Cell.FloorID != flat.FloorID {
		t.Fatal("not asleep in the flat at three", e.Asleep, e.Placement.Cell)
	}
	b = c.town
	for i := range b.Homes { // Over a shop further along: refused.
		if b.Homes[i].Owner == id {
			for j := range b.Businesses {
				if bz := &b.Businesses[j]; bz.Number != shop.Number && !b.isGraveyard(bz) {
					b.Homes[i].Over = bz.FloorID
					if restores(t, b, c) && bz.Number != b.Homes[i].Number+2 && bz.Number != b.Homes[i].Number-2 {
						t.Fatal("accepted a flat over a shop it isn't beside")
					}
				}
			}
		}
	}
}
