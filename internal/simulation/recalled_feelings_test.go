// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A retold memory brings back its feeling by the person and the memory.
func TestRecalledFeelingsDifferByPersonAndMemory(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < recalledFeelingsVersion {
		t.Fatal("version", b.ContentVersion)
	}
	total := func(id string, m KeptMemory) (sum int, seen map[int]bool) {
		seen = map[int]bool{}
		for seq := range uint64(200) {
			m.Sequence = seq + 1
			s := b.recallSteps(id, m)
			if s < 0 || s > 2 {
				t.Fatal("steps out of range", s)
			}
			sum += s
			seen[s] = true
		}
		return sum, seen
	}
	grief := KeptMemory{Kind: memoryDeath, Feeling: feelLow, Strength: 3}
	withTraits(b, player, func(e *SpatialEntity) { e.Nerves = 9 })
	nervous, seen := total(player, grief)
	if len(seen) < 2 {
		t.Fatal("every memory came back alike", seen)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Nerves = 2 })
	calm, _ := total(player, grief)
	if nervous <= calm {
		t.Fatal("grief didn't come back harder for the nervous", nervous, calm)
	}
	// A strong memory comes back more than a faint one; a settled one less.
	withTraits(b, player, func(e *SpatialEntity) { e.Nerves = 5 })
	faint, _ := total(player, grief)
	strong := grief
	strong.Strength = 6
	fresh, _ := total(player, strong)
	strong.Settled = true
	settled, _ := total(player, strong)
	if fresh <= faint || settled >= fresh {
		t.Fatal("strength or settling ignored", faint, fresh, settled)
	}
	// Irritation comes back more for the prickly than the warm.
	lie := KeptMemory{Kind: memoryLie, Feeling: feelIrritated, Strength: 3}
	withTraits(b, player, func(e *SpatialEntity) { e.Warm = 2 })
	prickly, _ := total(player, lie)
	withTraits(b, player, func(e *SpatialEntity) { e.Warm = 9 })
	warm, _ := total(player, lie)
	if prickly <= warm {
		t.Fatal("irritation came back alike", prickly, warm)
	}
	// An older town brings back one step for everyone.
	b.ContentVersion = unsettlingWaysVersion
	if b.recallSteps(player, strong) != 1 {
		t.Fatal("older town changed")
	}
}
