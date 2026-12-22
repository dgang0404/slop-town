// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// Some things are rarer than others (owner, 22 December 2026): in a big list
// of names, plants, birds or bugs, most are common, some uncommon, and a few
// rare, so a player can come across one they've never seen before and be
// struck by it. A word list says so with a rarity tag; a list with none is
// picked from evenly, as always.
const (
	rarityCommon   = "common"
	rarityUncommon = "uncommon"
	rarityRare     = "rare"
	rarityVeryRare = "very-rare" // The owner's own name, for one (names.sql).
)

// How many times more often a common word comes up than a rare one, and an
// uncommon one.
var rarityWeight = map[string]uint64{rarityCommon: 18, rarityUncommon: 9, rarityRare: 3, rarityVeryRare: 1}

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

// pickName draws one of a list of names with a seeded sample: evenly where
// no name has a rarity (a pack's list, or a save's from before), by rarity
// where some do.
func pickName(names []NameEntry, sample uint64) NameEntry {
	weight := func(n NameEntry) uint64 {
		if w, ok := rarityWeight[n.Rarity]; ok {
			return w
		}
		return rarityWeight[rarityCommon]
	}
	var total uint64
	for _, n := range names {
		if n.Rarity != "" {
			total = 1
			break
		}
	}
	if total == 0 {
		return names[sample%uint64(len(names))]
	}
	total = 0
	for _, n := range names {
		total += weight(n)
	}
	at := sample % total
	for _, n := range names {
		if at < weight(n) {
			return n
		}
		at -= weight(n)
	}
	return names[len(names)-1]
}

// withRarity marks a name list's names by the word store's rarity lists
// (words-given_names_rare and the like, names.sql), adding any name a
// rarity list has that the main list doesn't.
func withRarity(names []NameEntry, read func(string) []NameEntry, list string) []NameEntry {
	at := map[string]int{}
	for i, n := range names {
		at[n.ID] = i
	}
	for _, rarity := range []string{rarityUncommon, rarityRare, rarityVeryRare} {
		for _, n := range read(list + "_" + strings.ReplaceAll(rarity, "-", "_")) {
			n.Rarity = rarity
			if i, ok := at[n.ID]; ok {
				names[i].Rarity = rarity
			} else if len(names) < maxListEntries {
				at[n.ID] = len(names)
				names = append(names, n)
			}
		}
	}
	return names
}
