// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Some things are rarer than others (owner, 22 December 2026): in a big list
// of names, plants, birds or bugs, most are common, some uncommon, and a few
// rare, so a player can come across one they've never seen before and be
// struck by it. A word list says so with a rarity tag; a list with none is
// picked from evenly, as always.
const (
	rarityCommon   = "common"
	rarityUncommon = "uncommon"
	rarityRare     = "rare"
)

// How many times more often a common word comes up than a rare one, and an
// uncommon one.
var rarityWeight = map[string]uint64{rarityCommon: 6, rarityUncommon: 3, rarityRare: 1}

// pickByRarity picks one of choices with the seeded sample: evenly where the
// slot's words carry no rarity, and by their rarity where they do (a word
// with none counts as common).
func (b *Town) pickByRarity(slot string, choices []string, sample uint64) string {
	rarity := map[string]string{}
	for _, w := range b.Words[slot] {
		if r := w.Tags["rarity"]; r != "" {
			rarity[w.Word] = r
		}
	}
	if len(rarity) == 0 {
		return choices[sample%uint64(len(choices))]
	}
	weight := func(word string) uint64 {
		if r, ok := rarity[word]; ok {
			return rarityWeight[r]
		}
		return rarityWeight[rarityCommon]
	}
	var total uint64
	for _, c := range choices {
		total += weight(c)
	}
	at := sample % total
	for _, c := range choices {
		if at < weight(c) {
			return c
		}
		at -= weight(c)
	}
	return choices[len(choices)-1]
}
