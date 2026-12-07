// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Recalled feelings differ by person and memory (docs/plans/depth.md, item 5).
// Telling a kept memory brings its feeling back. From recalledFeelingsVersion
// how much comes back depends on:
//   - the memory: a strong one (strength 4 or more) brings back a step more,
//     and one that has settled (kept a week) a step less;
//   - the person: grief and embarrassment come back harder for the nervous
//     and softer for the calm; pleasure more for the warm and less for the
//     prickly; irritation more for the prickly and less for the warm;
//   - a seeded lean for this person and this memory.
//
// It brings back none to two steps. At none, the memory is told without
// stirring them. Older towns bring back one step for everyone.
const recalledFeelingsVersion = 197

func (b *Town) recallSteps(id string, m KeptMemory) int {
	if b.ContentVersion < recalledFeelingsVersion {
		return 1
	}
	steps := 1
	if m.Strength >= 4 {
		steps++
	}
	if m.Settled {
		steps--
	}
	e := b.Entities[id]
	nervous, calm := e.Nerves >= focusedLevel, e.Nerves > 0 && e.Nerves <= calmLevel
	switch m.Feeling {
	case feelLow, feelEmbarrassed:
		steps += lean(nervous, calm)
	case feelPleased:
		steps += lean(b.warm(id), b.prickly(id))
	case feelIrritated:
		steps += lean(b.prickly(id), b.warm(id))
	}
	switch seededSample(b.Seed, fmt.Sprintf("recall/%s/%d", id, m.Tick), m.Sequence) % 4 {
	case 0:
		steps++
	case 1:
		steps--
	}
	return min(max(steps, 0), 2)
}

// lean is a step more when more is true, a step less when less is.
func lean(more, less bool) int {
	switch {
	case more:
		return 1
	case less:
		return -1
	}
	return 0
}
