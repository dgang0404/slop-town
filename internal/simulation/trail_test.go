// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The trail out of town: every closed-in town has one off the street's far
// end, walked onto from the end and back, out of doors, running a seeded
// way to the town's edge, and told at its mouth, along it and at its end; a
// walk can be routed from it back into town (trail.go).
func TestTheTrailOutOfTown(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 12; seed++ {
		town := TownLarge
		if seed%3 == 0 {
			town = TownVillage
		}
		c, err := fullTown(TownSetup{Town: town}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		tr := b.Trail
		if tr == nil {
			t.Fatal("no trail, seed", seed)
		}
		if err := b.validTrail(); err != nil {
			t.Fatal(err)
		}
		if n := tr.along(); n < trailLong.least || n > trailLong.most {
			t.Fatal("the trail's length:", n)
		}
		if next, _ := b.stepFrom(tr.Corner, tr.Way); next != tr.mouth() {
			t.Fatal("the street's end doesn't lead onto the trail, seed", seed)
		}
		if back, _ := b.stepFrom(tr.mouth(), tr.back()); back != tr.Corner {
			t.Fatal("the trail doesn't lead back, seed", seed)
		}
		if !b.outdoors(tr.far()) || !b.isFloorCell(tr.far()) {
			t.Fatal("the trail's end isn't out of doors")
		}
		if _, _, ok := b.routeStep(tr.far(), func(at CellPosition) bool { return at == b.Homes[0].Outside }); !ok {
			t.Fatal("no way back into town from the trail's end, seed", seed)
		}
		_, at := b.trailLines(tr.Corner)
		first, end := b.trailLines(tr.far())
		if len(at) != 1 || !strings.Contains(at[0], b.townEdge()) || first == "" || len(end) == 0 || !strings.Contains(end[0], b.townEdge()) {
			t.Fatal("the trail isn't told:", at, first, end)
		}
		along := map[string]bool{}
		for k := 1; k < tr.along()-1; k++ {
			_, more := b.trailLines(tr.square(k))
			if len(more) == 0 || strings.Contains(more[0], "{") { // What's beside it, then the weather (hiking.go).
				t.Fatal("nothing along the path:", k, more)
			}
			along[more[0]] = true
		}
		saved := b.now
		_, first1 := b.trailLines(tr.square(1))
		b.now += 300
		_, first2 := b.trailLines(tr.square(1))
		b.now = saved
		if len(along) < 2 || first1[0] != first2[0] {
			t.Fatal("the path's lines don't change along it, or change on the same stretch:", along)
		}
		if b.trailName() != b.trailName() {
			t.Fatal("the trail's name changes")
		}
		if seed <= 3 {
			t.Log(seed, b.ClosedIn.ID, tr.Way, tr.along(), "·", at[0], "·", first, "·", end[0])
		}
	}
}
