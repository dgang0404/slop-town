// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// In a sized town, a townsperson the waiter knows, stopping a wait by
// passing beside them, is told as what happened: “Lina Rossi passes close
// by.”, not “Lina Rossi comes up to you.” Townsfolk walk only to a shop, to
// work and home (outings.go), never to someone, so in the seed-42 watching
// printout seven people “came up” to the player and none said a word. The
// wait still stops, so a player waiting on the street can catch them; whether
// passing by should stop a wait at all is the owner's to decide (depth.md).
var passingByPhraseIDs = []string{"wait-passes-by"}

// Passers-by caught by perception (docs/plans/food-and-sleep.md, step 11;
// the owner's decisions of 9 December 2026). A townsperson passing close
// stops a wait only if the one waiting notices them: a roll on how sharp
// their senses are (noticing, out of 20), drawn from the seed for each time
// someone comes close. Someone they know is easier to catch, by four, and
// family or someone they like easier still, by eight. Anyone who speaks to
// them, comes into their home, falls or fights still stops it every time.
// When the player is told, they can choose to keep waiting (the terminal's
// `keep waiting`). The same rule holds for anyone waiting.
const (
	passerOutOf = 20 // Noticing is out of this.
	passerKnown = 4
	passerDear  = 8
)

// catchesPasser reports whether someone waiting notices a townsperson going by close.
func (b *Town) catchesPasser(waiter, passer string, tick int64) bool {
	chance := b.noticing(waiter)
	switch {
	case b.isFamily(waiter, passer) || b.likes(waiter, passer):
		chance += passerDear
	case b.recognizes(waiter, passer):
		chance += passerKnown
	}
	return int(seededSample(b.Seed, "passer/"+waiter+"/"+passer, uint64(tick))%passerOutOf) < chance
}
