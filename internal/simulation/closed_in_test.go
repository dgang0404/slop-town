// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Why nobody leaves: every town is closed in by a reason its setting has, a
// walled city only in a big town, said in the town's overview; and the seeds
// draw several reasons, not one (closed_in.go).
func TestWhyNobodyLeaves(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for seed := int64(1); seed <= 24; seed++ {
		town := TownLarge
		if seed%2 == 0 {
			town = TownVillage
		}
		c, err := fullTown(TownSetup{Town: town}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		if b.ClosedIn == nil {
			t.Fatal("seed", seed, "isn't closed in")
		}
		seen[b.ClosedIn.ID] = true
		if b.ClosedIn.Large && town == TownVillage {
			t.Fatal("a walled village, seed", seed)
		}
		line := b.closedInLine()
		if line == "" || !slices.Contains(c.Preview(), line) {
			t.Fatal("the overview doesn't say why nobody leaves, seed", seed, b.ClosedIn.ID, line)
		}
		if b.townEdge() == "" || strings.Contains(line, "{") {
			t.Fatal("no edge, or a slot left in:", line)
		}
		if seed <= 4 {
			t.Log(seed, b.Setting, b.ClosedIn.ID, "·", line)
		}
	}
	if len(seen) < 4 {
		t.Fatal("too few reasons drawn:", seen)
	}
}
