// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// Telling what they saw, someone names their own close family by first name
// from version 230, and everyone else in full; before it, everyone in full.
func TestCloseFamilyByFirstName(t *testing.T) {
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		for _, teller := range slices.Sorted(maps.Keys(b.Notebooks)) {
			for _, fact := range b.Notebooks[teller] {
				if fact.Reported != 0 || !fact.isObservation() || fact.Action == ActionListen || fact.Action == SightHandMovement || b.closeName(teller, fact.Subject) == "" {
					continue
				}
				full, first := b.Entities[fact.Subject].Name, b.closeName(teller, fact.Subject)
				said := b.sightingWordsBy(fact, teller, "town/player", false)
				if !strings.Contains(said, first) || strings.Contains(said, full) {
					t.Fatal(seed, teller, "named their family in full:", said)
				}
				if other := b.sightingWords(fact, "town/player", false); !strings.Contains(other, full) {
					t.Fatal(seed, "told without a teller, the name changed:", other)
				}
				b.ContentVersion = familyNamesVersion - 1
				if old := b.sightingWordsBy(fact, teller, "town/player", false); !strings.Contains(old, full) {
					t.Fatal(seed, "an older town changed:", old)
				}
				return
			}
		}
	}
	t.Fatal("nobody saw their own family in 12 towns")
}
