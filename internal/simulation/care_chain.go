// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Care as a chain (supply chains, "chains beyond goods", care second; owner,
// 24 December 2026): someone falls ill, someone notices, and the hospital
// helps. The base game's ailments are hurts, hunger and exhaustion (owner,
// council and care); the hospital already sees whoever comes, and a passer-by
// already helps someone who's down get there (care.go). The middle link:
//   - Checked on. Someone unwell within reach of a friend or family is
//     noticed, once a day, and told to get seen to: likelier then to go, and
//     a little warmer to the one who cared. Not yet for the player, who
//     decides for themselves when to go; a friend saying so to them needs
//     its own event.

var checkedOnHelps = seededNumber{"checked on helps", 2, 4} // How much likelier someone told to get seen to goes.

// checkedOn is how much likelier someone unwell is to go to the hospital
// for a friend or family having told them to: found once a day, from those
// within reach.
func (b *Town) checkedOn(id string) int {
	e := b.Entities[id]
	day := townDay(b.now)
	if e.CheckedOnDay == day+1 {
		return b.numberOf(id, checkedOnHelps)
	}
	if !b.needsWard(e) {
		return 0
	}
	if who := b.checksOn(id); who != "" {
		e.CheckedOnDay, e.CheckedOnBy = day+1, who
		b.Entities[id] = e
		b.warmTo(id, who)
		return b.numberOf(id, checkedOnHelps)
	}
	return 0
}

// checksOn is a friend or family within reach who'd notice someone unwell.
func (b *Town) checksOn(id string) string {
	e := b.Entities[id]
	for _, other := range b.sortedActors() {
		o := b.Entities[other]
		if other == id || other == b.playerID() || !o.aware() || o.Dead || b.isChild(other) || !inReach(o.Placement.Cell, e.Placement.Cell) || !(b.likes(other, id) || b.isFamily(other, id)) {
			continue
		}
		return other
	}
	return ""
}
