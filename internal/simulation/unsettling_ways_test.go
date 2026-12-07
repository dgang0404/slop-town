// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Embarrassment and irritation land, grow and last by person and the seed.
func TestUnsettlingFeelingsDifferByPerson(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < unsettlingWaysVersion {
		t.Fatal("version", b.ContentVersion)
	}
	count := func(steps func(string, uint64) int, id string) map[int]int {
		seen := map[int]int{}
		for seq := range uint64(200) {
			seen[steps(id, seq)]++
		}
		return seen
	}
	// A calm person shrugs off about half of what would embarrass them, and
	// never flushes two steps at once.
	withTraits(b, player, func(e *SpatialEntity) { e.Nerves = 2 })
	if seen := count(b.embarrassSteps, player); seen[0] < 60 || seen[1] < 60 || seen[2] != 0 {
		t.Fatal("calm", seen)
	}
	// Nervous people never shrug it off, and some of them flush two steps.
	twice, once := 0, 0
	for _, id := range b.sortedActors() {
		withTraits(b, id, func(e *SpatialEntity) { e.Nerves = 9; e.Warm = 2 })
		seen := count(b.embarrassSteps, id)
		if seen[0] != 0 || len(seen) != 1 {
			t.Fatal("nervous", id, seen)
		}
		twice += seen[2]
		once += seen[1]
		// A prickly person never lets irritation go.
		if seen := count(b.irritateSteps, id); seen[0] != 0 {
			t.Fatal("prickly let it go", id, seen)
		}
	}
	if twice == 0 || once == 0 {
		t.Fatal("nervous people all alike", once, twice)
	}
	// A warm person lets about half of it go.
	withTraits(b, player, func(e *SpatialEntity) { e.Warm = 9 })
	if seen := count(b.irritateSteps, player); seen[0] < 60 || seen[1] < 60 || seen[2] != 0 {
		t.Fatal("warm", seen)
	}
	// How long a step lasts leans by person, within 80 to 120 per cent.
	paces := map[int]bool{}
	for _, id := range b.sortedActors() {
		step := b.unsettledLean(id, 100)
		if step < 80 || step > b.mostUnsettledStep(100) {
			t.Fatal("lean", id, step)
		}
		paces[step] = true
	}
	if len(paces) < 3 {
		t.Fatal("everyone's feelings last alike", paces)
	}
	// An older town keeps one step for everyone, for as long as before.
	b.ContentVersion = residentFramingVersion
	if b.embarrassSteps(player, 0) != 1 || b.irritateSteps(player, 0) != 1 || b.unsettledLean(player, 100) != 100 {
		t.Fatal("older town changed")
	}
}
