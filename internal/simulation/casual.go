// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A date is time together, not an agreement about seeing other people.
// A first date can be appealing before someone is ready to commit.
func (b *Town) openToDate(id, other string, day int64) bool {
	if !b.courtshipFree(id) || !b.courtshipFree(other) {
		return false
	}
	e := b.Entities[id]
	r := e.Bonds[other]
	if r.AtOdds || r.Estranged || day <= r.RefusedUntil {
		return false
	}
	if b.canFancy(id, other) && e.DrawnTo[other] > 0 && b.likes(id, other) {
		return true
	}
	return b.willing(id, other, day)
}

func (b *Town) canInviteOnDate(a, z string) bool {
	return len(b.Businesses) > 0 && b.openToDate(a, z, townDay(b.now)) && b.freeForTrip(a) && b.freeForTrip(z)
}

// Changing plans or choosing one partner must never turn an existing
// invitation into a secret date, or erase an independent friendship.
func (b *Town) stopDating(a, z string) {
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		id, other := pair[0], pair[1]
		e := b.Entities[id]
		if trip := e.OutTogether; trip != nil && trip.Other == other && trip.Topic == "casual" {
			e.OutTogether = nil
			b.Entities[id] = e
		}
		if r := e.Bonds[other]; r.LastDate != 0 || r.Offer == "casual" || r.Offer == walkOutIntent {
			b.changeBond(id, other, func(r *Bond) {
				r.LastDate = 0
				if r.Offer == "casual" || r.Offer == walkOutIntent {
					r.Offer = ""
					r.OfferTick = 0
				}
			})
		}
	}
}

func (b *Town) closeOtherDates(id string) {
	for _, z := range b.sortedActors() {
		if id == z {
			continue
		}
		r := b.Entities[id].Bonds[z]
		t := b.Entities[id].OutTogether
		if r.LastDate != 0 || r.Offer == "casual" || r.Offer == walkOutIntent || t != nil && t.Other == z && t.Topic == "casual" {
			b.stopDating(id, z)
		}
	}
}
