// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"strings"
	"testing"
)

// Lending a hand asks for the stats the task uses. Someone short in strength
// or coordination is turned down kindly, and nothing changes hands.
func TestLendingAHandNeedsTheStatsForTheTask(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, stockedSeed(t))
	b := c.town
	prefix := url.PathEscape(b.WorldID) + "/"
	baker := prefix + b.staffPosts()[0].LocalID()
	withTraits(b, baker, func(e *SpatialEntity) { e.Warm = traitMiddle })
	b.now = c.clock.Tick()
	if stats := b.handTaskStats(); len(stats) != 2 {
		t.Fatal("kneading should ask for the bake task's stats", stats)
	}
	for _, tc := range []struct {
		strength, coordination int
		words                  string
		given                  bool
	}{
		{handNeed - 1, 10, "heavy work", false},
		{10, handNeed - 1, "knack", false},
		{handNeed, handNeed, b.MakingWords(), true},
	} {
		withTraits(b, player, func(e *SpatialEntity) { e.Strength, e.Coordination = tc.strength, tc.coordination })
		words, given := b.workReply(player, baker)
		if given != tc.given || !strings.Contains(words, tc.words) {
			t.Fatal(tc, words, given)
		}
	}
	// The same bar for a resident.
	guest := prefix + "guest"
	withTraits(b, guest, func(e *SpatialEntity) { e.Strength, e.Coordination = 1, 10 })
	if _, given := b.workReply(guest, baker); given {
		t.Fatal("a resident short of strength was given the work")
	}

}
