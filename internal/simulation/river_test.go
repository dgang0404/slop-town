package simulation

import (
	"strings"
	"testing"
)

// Some towns, by the seed, have a river right across the street's last
// stretch, crossed by a bridge as wide as the street. Nobody walks on the
// water and no door opens onto it, but it's seen across; the street goes on
// over the bridge, and someone on it, or in sight of the river, is told so.
func TestARiverCrossedByABridge(t *testing.T) {
	t.Parallel()
	rivers, without := 0, 0
	for seed := range int64(12) {
		c := townWith(t, seed, TownVillage, 0, -1, nil)
		b := c.town
		plan := b.streetPlan(b.streetStations())
		if b.StreetShape.River == 0 {
			without++
			continue
		}
		rivers++
		var bridge, beside CellPosition
		for y := plan.river[0]; y <= plan.river[1]; y++ {
			for x := range b.Cells[y] {
				at := CellPosition{FloorID: b.FloorID, X: x, Y: y}
				switch {
				case plan.onBridge(at):
					if !b.isFloorCell(at) || b.Cells[y][x].Water {
						t.Fatal(seed, "the bridge can't be walked at", at)
					}
					bridge = at
				case !b.Cells[y][x].Water || b.isFloorCell(at):
					t.Fatal(seed, "the river isn't water at", at)
				}
			}
		}
		if bridge == (CellPosition{}) {
			t.Fatal(seed, "no bridge")
		}
		beside = CellPosition{FloorID: b.FloorID, X: bridge.X, Y: plan.river[0] - 1}
		far := CellPosition{FloorID: b.FloorID, X: bridge.X, Y: plan.river[1] + 1}
		if !b.isFloorCell(beside) || !b.isFloorCell(far) {
			t.Fatal(seed, "the street doesn't go on over the bridge")
		}
		for _, p := range plan.plots {
			if plan.inRiver(p.door.Y) {
				t.Fatal(seed, "a door in the river at", p.door)
			}
		}
		for at, want := range map[CellPosition]string{bridge: "You are on the bridge over the river.", beside: "You see the river to the south"} {
			moveTo(c.town, "town/player", Placement{Cell: at})
			scene, err := (State{Clock: c.clock, Town: c.town}).Scene(c.scope, "town/player")
			if err != nil || !strings.Contains(scene.Text, want) {
				t.Fatal(seed, at, "the scene doesn't say", want, ":", scene.Text, err)
			}
		}
	}
	if rivers == 0 || without == 0 {
		t.Fatal("rivers in", rivers, "towns and none in", without)
	}
	b := townWith(t, 3, TownVillage, 0, -1, nil).town
	b.StreetShape.River, b.StreetShape.Wide = mostRiver+1, leastWide
	if b.Validate() == nil {
		t.Fatal("a river past the ranges passed")
	}
}
