// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Someone passing by is distinct from someone who came to see the waiter.
var passingByPhraseIDs = []string{"wait-passes-by"}

// Passers-by caught by perception (docs/plans/food-and-sleep.md, step 11;
// the owner's decisions of 9 December 2026). A townsperson passing close
// can be noticed without stopping a wait. A roll on how sharp
// the senses are (noticing, out of 20) is drawn from the seed each time
// someone comes close. Someone they know is easier to catch, by four, and
// family or someone they like easier still, by eight. Anyone who speaks to
// them, comes into their home, falls or fights still stops it every time.
// When the player is told, they can choose to keep waiting (the terminal's
// `keep waiting`). The same rule holds for anyone waiting.
const (
	passerOutOf = 20 // Noticing is out of this.
)

// Seeded: each draws its own (seeded_number.go).
var (
	passerKnown = seededNumber{"passer known", 3, 5}
	passerDear  = seededNumber{"passer dear", 7, 9}
)

// catchesPasser reports whether someone waiting notices a townsperson going by close.
func (b *Town) catchesPasser(waiter, passer string, tick int64) bool {
	chance := b.noticing(waiter)
	switch {
	case b.isFamily(waiter, passer) || b.likes(waiter, passer):
		chance += b.numberOf(waiter, passerDear)
	case b.recognizes(waiter, passer):
		chance += b.numberOf(waiter, passerKnown)
	}
	return b.chance("passer/"+waiter+"/"+passer, uint64(tick), uint64(passerOutOf), int64(chance))
}
