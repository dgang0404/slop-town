// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// First names rarely repeat (owner request, 2 December 2026): in a village
// or a town nobody shares a first name, and in the largest town a first name
// repeats only once the list has run out.
func TestFirstNamesRarelyRepeat(t *testing.T) {
	t.Parallel()
	for seed := range int64(40) {
		for _, size := range []string{TownVillage, TownTown} {
			b := townWith(t, seed, size, 0, -1, nil).town
			seen := map[string]string{}
			for n := 1; n <= b.townsfolkCount(); n++ {
				name := b.Entities[b.TownsfolkID(n)].Name
				first, _, _ := strings.Cut(name, " ")
				if other, ok := seen[first]; ok {
					t.Fatal(seed, size, "two people called", first+":", other, "and", name)
				}
				seen[first] = name
			}
		}
	}
	for seed := range int64(3) {
		b := townWith(t, seed, TownCustom, MaxPopulation, -1, nil).town
		firsts := map[string]int{}
		for n := 1; n <= b.townsfolkCount(); n++ {
			first, _, _ := strings.Cut(b.Entities[b.TownsfolkID(n)].Name, " ")
			firsts[first]++
		}
		if want := min(len(givenNames), b.townsfolkCount()); len(firsts) < want-4 {
			t.Fatal(seed, "only", len(firsts), "first names among", b.townsfolkCount(), "people, with", len(givenNames), "to draw on")
		}
	}
}
