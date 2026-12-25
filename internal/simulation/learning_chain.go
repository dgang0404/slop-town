// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// Learning as a chain (supply chains, "chains beyond goods", learning last;
// owner, 24 December 2026): the books, a teacher, and a learner. Lessons
// and reading already exist (teaching.go, pupils.go, reading.go). New:
//   - When the teacher's link breaks (nobody in reach knows more, or the
//     teacher has taught all they know), the subject is kept to read up on.
//   - The books take over. A sitting at the library or a bookshop then goes
//     over the next step of it, as if it had been explained, and the subject
//     is set down. Reading at home has no books on it.
// The same for the player and the townsfolk.

// wantsToReadUp keeps a subject someone couldn't be taught to read up on.
func (b *Town) wantsToReadUp(id, key string) {
	e, ok := b.Entities[id]
	if !ok || e.Kind != Actor || len(b.Rules.Skills[key].Steps) == 0 || e.Teaching.Heard[key] >= len(b.Rules.Skills[key].Steps) {
		return
	}
	e.ReadUp = key
	b.Entities[id] = e
}

// readUp lets a sitting among books go over the next step of the subject
// someone meant to read up on.
func (b *Town) readUp(e *SpatialEntity) {
	key := e.ReadUp
	if key == "" {
		return
	}
	bz := b.businessAt(e.Placement.Cell)
	if bz == nil {
		return
	}
	if k := b.kindOf(bz).ID; k != "library" && k != "bookshop" {
		return
	}
	h := maps.Clone(e.Teaching.Heard)
	if h == nil {
		h = map[string]int{}
	}
	if h[key] < len(b.Rules.Skills[key].Steps) {
		h[key]++
	}
	e.Teaching.Heard = h
	e.ReadUp = ""
}
