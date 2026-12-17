package simulation

import "testing"

// The seed draws how the main street runs: straight, bent or across a
// crossroads, each length within its range. Every shape comes up over a
// handful of towns, every front door can be walked to from the head of the
// street, and a shape outside the ranges is refused.
func TestStreetShapes(t *testing.T) {
	t.Parallel()
	kinds := map[string]bool{}
	for seed := range int64(8) {
		for _, size := range []string{TownVillage, TownTown} {
			b := townWith(t, seed, size, 0, -1, nil).town
			s := b.StreetShape
			if !s.valid() || s.Kind == "" {
				t.Fatal(seed, size, "no shape drawn:", s)
			}
			kinds[s.Kind] = true
			plan := b.streetPlan(b.streetStations())
			head := CellPosition{FloorID: b.FloorID, X: plan.head[0], Y: 0}
			for _, p := range plan.plots {
				if _, _, ok := b.routeStep(head, func(at CellPosition) bool { return at == p.front }); !ok && head != p.front {
					t.Fatal(seed, size, s, "no way from the head of the street to the door at", p.door)
				}
			}
		}
	}
	for _, k := range streetShapes {
		if !kinds[k] {
			t.Fatal("no town drew a street that is", k)
		}
	}
	b := townWith(t, 3, TownVillage, 0, -1, nil).town
	b.StreetShape = StreetShape{Kind: bentStreet, Turn: mostTurn + 1, Reach: leastReach}
	if b.Validate() == nil {
		t.Fatal("a bend past the ranges passed")
	}
}
