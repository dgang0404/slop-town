// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Townsfolk lend a hand with a held-up delivery (docs/plans/end-goal.md:
// townsfolk can do as much as the player). The player can ask a keeper
// waiting on a delivery whether they can help, fetch it from the supplier
// and hand it over, and be thanked. Townsfolk do the same:
//   - Hearing of it. Someone off work in the shop, or passing close by its
//     door, while its keeper's request is open hears of it, as the player
//     would by asking.
//   - Deciding. Once a day the seed decides whether they offer: a warm
//     person often, a prickly one seldom.
//   - Fetching. They go to where the delivery waits at the supplier, pick it
//     up, then carry it like any carrier: to the shop, and into the hands of
//     someone who works there.
//   - Thanks. Handed to the keeper who asked, it's an errand done, with the
//     keeper's thanks and warmth, as for the player; and it counts toward the
//     link growing steadier (streamlining, supply_chains.go).

const (
	nearDoor = 3 // Squares from a shop's door within which a passer-by hears.
)

// Seeded: each draws its own (seeded_number.go).
var (
	helperWarmthIn = seededNumber{"helper warmth in", 15, 25} // A day's offer: warm out of this many.
)

// lendHands lets townsfolk in a shop hear of its held-up delivery and offer
// to fetch it. Called each minute with the waiting delivery (supplyRounds).
func (b *Town) lendHands(d *Delivery, day int64) {
	if d.Helper != "" {
		return
	}
	i := slices.IndexFunc(b.Quests, func(q Quest) bool { return q.ID == deliveryRequestID(d.To, day) })
	if i < 0 || b.Quests[i].DoneBy != "" || b.Quests[i].Dropped {
		return
	}
	bz := b.chainCustomer(d.To)
	var near []string
	for _, id := range b.peopleOn(bz.Outside.FloorID) { // Passing in the street, close by its door.
		if manhattanDistance(b.Entities[id].Placement.Cell, bz.Outside) <= nearDoor {
			near = append(near, id)
		}
	}
	for _, id := range append(b.peopleOn(d.To), near...) {
		e := b.Entities[id]
		if id == b.playerID() || id == d.Carrier || !b.isTownsfolk(id) && !b.isTownsperson(id) || !e.aware() || e.Carrying != "" || e.HeldUntil > 0 || b.isChild(id) ||
			worksAt(bz, id) || b.onShift(id) && !b.offWork(id, day) ||
			b.canCarryThing(id, d.Item, b.Entities[d.Item], false) != nil { // Nobody offers what they couldn't lift.
			continue
		}
		if !slices.Contains(b.Quests[i].Told, id) {
			b.Quests = slices.Clone(b.Quests)
			b.Quests[i].Told = append(slices.Clip(b.Quests[i].Told), id) // Heard the keeper's trouble.
			if b.chance("chain/lends-hand/"+id, uint64(day), uint64(b.numberOf(id, helperWarmthIn)), int64(e.Warm)) {
				d.Helper = id
				return
			}
		}
	}
}

// takesIn reports whether this is a delivery for where they work: it goes
// straight onto the counter, however heavy it is.
func (b *Town) takesIn(id, item string) bool {
	i := slices.IndexFunc(b.Deliveries, func(d Delivery) bool { return d.Item == item })
	if i < 0 {
		return false
	}
	to := b.chainCustomer(b.Deliveries[i].To)
	return to != nil && worksAt(to, id)
}

// fetchTurn is a helper's move: to the delivery where it waits, to pick it
// up, and then on like any carrier.
func (b *Town) fetchTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	i := slices.IndexFunc(b.Deliveries, func(d Delivery) bool { return d.Helper == id })
	if i < 0 {
		return spatialEffect{}, false
	}
	d := b.Deliveries[i]
	if !d.Waiting {
		return b.deliveryTurn(id, e, act)
	}
	item := b.Entities[d.Item]
	if item.Placement.HolderID != "" || e.Carrying != "" && e.Carrying != d.Item { // One at a time.
		return spatialEffect{}, false
	}
	at, there := e.Placement.Cell, item.Placement.Cell
	if at.FloorID != there.FloorID {
		if b.homeAt(at) != nil || b.businessAt(at) != nil {
			return act(Proposal{Action: ActionGoOut}), true
		}
		if b.businessOn(there.FloorID) != nil {
			return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: there.FloorID}}), true
		}
		// Waiting out on a street: walked to like anywhere else.
	}
	if inReach(at, there) {
		return act(Proposal{Action: ActionTake, Args: ActionArgs{Target: d.Item}}), true
	}
	if effect, ok := b.walkUpTo(id, e, there); ok {
		return effect, true
	}
	return spatialEffect{}, false
}

// pickedUpByHelper makes the helper who picked up a waiting delivery its carrier.
func (b *Town) pickedUpByHelper(d *Delivery) bool {
	if d.Helper == "" || !d.Waiting || b.Entities[d.Item].Placement.HolderID != d.Helper {
		return false
	}
	d.Carrier, d.Waiting = d.Helper, false
	e := b.Entities[d.Helper]
	e.Carrying = d.Item
	b.Entities[d.Helper] = e
	return true
}
