// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func init() {
	workplaceCatalog = foodWorkplace
	bundled := simulation.ApplyBundledLexicon // A town made with the bundled catalog, too.
	simulation.ApplyBundledLexicon = func(setup *simulation.TownSetup) {
		if setup.Workplace == nil {
			setup.Workplace = foodWorkplace
		}
		bundled(setup)
	}
}

// foodWorkplace is the workplace these tests were written for: one of the
// five food places, by the seed's old draw, so each seed's town is the one
// the test expects. The game picks among every kind of place
// (full-town-cleanup.md, step 3, part 4, piece 6); step 7 moves the tests to
// full towns of every kind, and this goes.
func foodWorkplace(_ string, draw func(string) uint64) (catalog.Workplace, error) {
	kinds := []string{"bakery", "bakeshop", "confectionery", "cookhouse", "restaurant"}
	return lexicon.Workplace(kinds[draw("baking-workplace")%uint64(len(kinds))], draw)
}
