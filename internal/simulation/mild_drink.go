// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// Mild drink (docs/plans/mods.md). A pub's ale loosens someone a little for
// a while: a touch more outgoing, and a merry line. It never makes anyone
// drunk, and it never lasts. Tea and coffee do nothing of the kind. The same
// for the player and the townsfolk.

func looseningDrink(item SpatialEntity) bool {
	return item.Drink && strings.Contains(strings.ToLower(item.Name), "ale")
}

func (b *Town) loose(id string) bool {
	return b.Entities[id].LooseUntil > b.now
}

// outgoingNow is how outgoing someone is at this minute. A mild drink adds
// one step, and never past the top of the scale.
func (b *Town) outgoingNow(id string) int {
	e := b.Entities[id]
	if b.loose(id) && e.Outgoing < maxOutgoing {
		return e.Outgoing + 1
	}
	return e.Outgoing
}

// loosen starts or renews the short while after a pub drink. A second drink
// does not add a further step.
func (b *Town) loosen(id string, e *SpatialEntity) {
	mins := b.rangeFor("drink/loose/"+id, 45, 90)
	until := b.now + int64(mins)
	if until > e.LooseUntil {
		e.LooseUntil = until
	}
}

func (b *Town) merryLine() string {
	return b.phrase("drink-merry", "You feel a little lighter.")
}
