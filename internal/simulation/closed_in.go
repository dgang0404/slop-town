// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "github.com/dgang0404/slop-town/internal/simulation/catalog"

// Why nobody leaves (docs/plans/procedural-towns.md, owner, 14 December
// 2026). A town is a whole world: nobody comes or goes. The seed picks one
// reason from those the setting has, an island, a walled city, a valley
// ringed by mountains, and the town's words follow it. In the base game it's
// gentle: a fact of life people are used to. Its edge, the shore or the wall,
// is where the trail out of town ends (owner, 25 December 2026: "it shapes
// them"; travel.md).

var closedInPhraseIDs = []string{
	"closed-in-island", "closed-in-walled-city", "closed-in-valley", "closed-in-oasis",
	"closed-in-forest", "closed-in-lake", "closed-in-crater", "closed-in-end-of-the-line",
}

// pickClosedIn is the seed's reason, from those that fit the setting and the
// town's size; a walled city wants a big town.
func (b *Town) pickClosedIn(setup TownSetup, s catalog.Setting) {
	var fits []catalog.ClosedIn
	for _, r := range s.ClosedIn {
		if !r.Large || setup.bigTown() {
			fits = append(fits, r)
		}
	}
	if len(fits) == 0 {
		return
	}
	r := fits[seededSample(b.Seed, "setting/closed-in/"+s.ID, 0)%uint64(len(fits))]
	b.ClosedIn = &r
}

// closedInLine is how the town is closed in, as its overview says it.
func (b *Town) closedInLine() string {
	if b.ClosedIn == nil {
		return ""
	}
	return b.phrase("closed-in-"+b.ClosedIn.ID, "")
}

// townEdge is where the town's land stops: the shore, the wall.
func (b *Town) townEdge() string {
	if b.ClosedIn == nil {
		return ""
	}
	return b.ClosedIn.Edge
}
