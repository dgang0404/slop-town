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

// openToAsked reports whether someone would consider a casual date they've
// been asked on. Asking takes being drawn to the person; saying yes to one
// date takes only being someone who could come to fancy them, since a first
// date is a way to get to know somebody. How well they like them already
// weighs on the answer (saysYesToDate), and committing to each other asks as
// much as before (willing).
func (b *Town) openToAsked(id, other string, day int64) bool {
	if b.openToDate(id, other, day) {
		return true
	}
	r := b.Entities[id].Bonds[other]
	return b.courtshipFree(id) && b.courtshipFree(other) && !r.AtOdds && !r.Estranged && day > r.RefusedUntil &&
		b.canFancy(id, other)
}

// saysYesToDate is the check someone makes when asked on a casual date: a
// d20 with how they feel about the one asking, against a number of their
// own, higher for the careful. Whether they could say yes at all is decided
// first (openToAsked), and no roll gets past that.
func (b *Town) saysYesToDate(id, asker string, day int64) bool {
	if !b.openToAsked(id, asker, day) || b.distrusts(id, asker) {
		return false
	}
	e, a := b.Entities[id], b.Entities[asker]
	liking := min(e.Affection[asker]-likedLevel+1, 5) // Below nothing for someone they hardly know.
	drawn := min(e.DrawnTo[asker], 5)
	hoping, manner := 0, 0
	if g, ok := b.hoping(id); ok && g.ID == goalLove {
		hoping = b.rangeFor("date/hoping/"+id, 2, 4)
	}
	if b.ToneReception(asker, id, "gently") == "bristled" {
		manner = -2 - modifier(e.Nerves)
	}
	leaning := min(3, max(-3, b.loveShift(id, asker, "casual")+b.loveShift(asker, id, "casual")))
	target := b.rangeFor("date/target/"+id, 8, 12) + modifier(e.Careful)
	return b.check("date/answer/"+id+"/"+asker, uint64(day), target,
		liking, drawn, e.Trust[asker]/2, modifier(e.Warm), modifier(b.charmNow(a)), e.Mood, hoping, manner, leaning)
}

// sensesNoHope reports whether someone can tell that this person could never
// fancy them, and so doesn't ask: a check of how perceptive they are. They
// read each person rightly or they don't, until they've asked and been told.
func (b *Town) sensesNoHope(id, other string) bool {
	return !b.canFancy(other, id) && !b.willing(other, id, townDay(b.now)) && // Some would for the company alone.
		(b.Entities[id].Bonds[other].RefusedUntil > 0 || b.check("date/reads/"+id+"/"+other, 0, b.rangeFor("date/shows/"+other, 5, 11), modifier(b.Entities[id].Perception), modifier(b.Entities[other].Outgoing)))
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
		// Either may still hold an old plan the other has since replaced.
		t, theirs := b.Entities[id].OutTogether, b.Entities[z].OutTogether
		if r.LastDate != 0 || r.Offer == "casual" || r.Offer == walkOutIntent ||
			t != nil && t.Other == z && t.Topic == "casual" || theirs != nil && theirs.Other == id && theirs.Topic == "casual" {
			b.stopDating(id, z)
		}
	}
}
