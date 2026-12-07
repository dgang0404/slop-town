// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Searching over time (docs/plans/depth.md, item 7). From closerLookVersion a
// catalog furnishing can hide a smaller detail than its close one: a hairpin
// down the side of a cushion, a date pencilled in a corner. Each time someone
// examines it within reach and in good light, they may notice it, with a
// seeded chance out of 24 equal to their noticing (twice their perception).
// It is never certain: a sharp eye may still miss it, and looking again tries
// again. Examining is practice, so perception grows with looking. Once found,
// the observer keeps it, and every later look shows it. The same rule holds
// for anyone who examines things.
const closerLookVersion = 199

const noticeOutOf = 24

var closerLookPhraseIDs = []string{"moment-examine-subtle"}

// closerLook is what a look at this target adds for the observer: the smaller
// detail if they have found it or find it now, and whether it was found now.
func (b *Town) closerLook(observer string, actor SpatialEntity, ref string) (line string, found bool) {
	target := b.Entities[ref]
	if b.ContentVersion < closerLookVersion || target.SubtleDetail == "" ||
		!inReach(actor.Placement.Cell, target.Placement.Cell) || b.dimAt(target.Placement.Cell) {
		return "", false
	}
	if !slices.Contains(actor.Noticed, ref) {
		if int(seededSample(b.Seed, "closer-look/"+observer+"/"+ref, uint64(b.now))%noticeOutOf) >= b.noticing(observer) {
			return "", false
		}
		found = true
	}
	return b.fillPhrase("moment-examine-subtle", "Looking closer, you notice "+target.SubtleDetail+".",
		map[string]string{"detail": target.SubtleDetail}), found
}

// validNoticed checks what someone has found by looking closer.
func (b *Town) validNoticed(id string, e SpatialEntity) error {
	if len(e.Noticed) == 0 {
		return nil
	}
	if b.ContentVersion < closerLookVersion || e.Kind != Actor {
		return fmt.Errorf("invalid noticed details for %q", id)
	}
	for i, ref := range e.Noticed {
		if b.Entities[ref].SubtleDetail == "" || slices.Contains(e.Noticed[:i], ref) {
			return fmt.Errorf("invalid noticed detail %q for %q", ref, id)
		}
	}
	return nil
}
