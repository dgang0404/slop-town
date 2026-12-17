package simulation

import (
	"strings"
	"testing"
)

// The seed draws how the main street runs: straight, bent, across a
// crossroads, or round a square or a green, each length within its range,
// as a lane or a roadway with pavements.
// Every shape comes up over a handful of towns, every front door can be
// walked to from the head of the street, homes face a square from outside
// and none opens onto it, someone standing on it is told so, and a shape
// outside the ranges is refused.
func TestStreetShapes(t *testing.T) {
	t.Parallel()
	kinds, widths := map[string]bool{}, map[int]bool{}
	for seed := range int64(16) {
		for _, size := range []string{TownVillage, TownTown} {
			b := townWith(t, seed, size, 0, -1, nil).town
			s := b.StreetShape
			if !s.valid() || s.Kind == "" {
				t.Fatal(seed, size, "no shape drawn:", s)
			}
			kinds[s.Kind], widths[s.Width] = true, true
			plan := b.streetPlan(b.streetStations())
			head := CellPosition{FloorID: b.FloorID, X: plan.head[0], Y: 0}
			for _, p := range plan.plots {
				if _, _, ok := b.routeStep(head, func(at CellPosition) bool { return at == p.front }); !ok && head != p.front {
					t.Fatal(seed, size, s, "no way from the head of the street to the door at", p.door)
				}
				for _, way := range []Direction{North, East, South, West} {
					if n, _ := p.door.neighbor(way); plan.patch[[2]int{n.X, n.Y}] {
						t.Fatal(seed, size, s, "a door opens onto the square at", p.door)
					}
				}
			}
			for k := range plan.patch {
				at := CellPosition{FloorID: b.FloorID, X: k[0], Y: k[1]}
				if !b.isFloorCell(at) {
					t.Fatal(seed, size, s, "the square is walled at", at)
				}
				c := townWith(t, seed, size, 0, -1, nil)
				moveTo(c.town, "town/player", Placement{Cell: at})
				scene, err := (State{Clock: c.clock, Town: c.town}).Scene(c.scope, "town/player")
				if want := map[string]string{greenStreet: "on the green", squareStreet: "in the square"}[s.Kind]; err != nil || !strings.Contains(scene.Text, "You are "+want+".") {
					t.Fatal(seed, size, s, "on the square, the scene says:", scene.Text, err)
				}
				break
			}
		}
	}
	for _, w := range streetWidths {
		if !widths[w] {
			t.Fatal("no town drew a street", w, "wide")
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
