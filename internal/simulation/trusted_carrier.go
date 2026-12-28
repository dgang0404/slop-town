// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// A supplier short of a carrier asks someone they trust (supply chains,
// "townsfolk as the player"; owner, 24 December 2026). When the day's carrier
// is late or off, the delivery is set aside at the supplier for anyone to
// take (supply_chains.go), and passers-by at the other end hear of it from
// the keeper waiting there (chain_helpers.go). New, the supplier's side:
//   - Townsfolk. The supplier's keeper, at work, asks the free person there
//     or by the door they trust most, if they trust them at all. Each is
//     asked once a day, and says yes by the seed and how warm they are; then
//     they fetch it and carry it like any helper.
//   - The player. Nothing is announced: asked "Is there anything I can help
//     you with?", a keeper who trusts them asks them to take it, and the
//     request is theirs as if the shop waiting for it had asked.

var (
	trustedCarrierIn = seededNumber{"trusted carrier in", 10, 16} // A yes, asked to carry: warm out of this many.
)

// supplierKeeper is the keeper of the shop where a waiting delivery is set
// aside, at work there, or "".
func (b *Town) supplierKeeper(d *Delivery) string {
	item := b.Entities[d.Item]
	if !d.Waiting || d.Helper != "" || item.Placement.HolderID != "" {
		return ""
	}
	bz := b.businessOn(item.Placement.Cell.FloorID)
	if bz == nil || bz.Worker == "" {
		return ""
	}
	k := b.Entities[bz.Worker]
	if !k.aware() || k.Dead || !b.seekThere(bz.FloorID, k.Placement.Cell) {
		return ""
	}
	return bz.Worker
}

// freeToCarry reports whether someone could take a delivery on just now.
func (b *Town) freeToCarry(id string, day int64) bool {
	e := b.Entities[id]
	return e.Kind == Actor && e.aware() && !e.Dead && e.Carrying == "" && e.HeldUntil == 0 && !b.isChild(id) && (!b.onShift(id) || b.offWork(id, day))
}

// askTrusted has the supplier's keeper ask the townsperson there they trust
// most to carry a waiting delivery. Called each minute with it (supplyRounds).
func (b *Town) askTrusted(d *Delivery, day int64) {
	keeper := b.supplierKeeper(d)
	if keeper == "" {
		return
	}
	bz := b.businessOn(b.Entities[d.Item].Placement.Cell.FloorID)
	k := b.Entities[keeper]
	best := ""
	near := b.peopleOn(bz.FloorID)
	for _, id := range b.peopleOn(bz.Outside.FloorID) {
		if manhattanDistance(b.Entities[id].Placement.Cell, bz.Outside) <= nearDoor {
			near = append(near, id)
		}
	}
	for _, id := range near {
		if id == keeper || id == d.Carrier || id == b.playerID() || // Not the one who is late with it.
			slices.Contains(d.Asked, id) || !b.freeToCarry(id, day) || k.Trust[id] < trustedLevel || b.canCarryThing(id, d.Item, b.Entities[d.Item], false) != nil {
			continue
		}
		if best == "" || k.Trust[id] > k.Trust[best] {
			best = id
		}
	}
	if best == "" {
		return
	}
	d.Asked = append(slices.Clip(d.Asked), best)
	if b.chance("chain/trusted/"+best, uint64(day), uint64(b.numberOf(best, trustedCarrierIn)), int64(b.Entities[best].Warm)+2) {
		d.Helper = best
	}
}

// carryAsk is what a supplier's keeper says to someone they trust who asks
// if they can help, with a delivery waiting and its shop's request open: the
// request, and its ID; or "" for none.
func (b *Town) carryAsk(speaker, listener string) (string, string) {
	day := townDay(b.now)
	if !b.freeToCarry(speaker, day) || b.Entities[listener].Trust[speaker] < trustedLevel {
		return "", ""
	}
	for i := range b.Deliveries {
		d := &b.Deliveries[i]
		if b.supplierKeeper(d) != listener {
			continue
		}
		q := slices.IndexFunc(b.Quests, func(q Quest) bool { return q.ID == deliveryRequestID(d.To, day) && q.DoneBy == "" && !q.Dropped })
		if q < 0 {
			continue
		}
		vars := map[string]string{"item": b.Entities[d.Item].Name, "place": b.placeName(d.To)}
		return b.fillPhrase("help-ask-carry", "Our carrier can't take the {item} to {place} today. Would you? It's waiting here.", vars), b.Quests[q].ID
	}
	return "", ""
}
