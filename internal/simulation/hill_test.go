package simulation

import (
	"strings"
	"testing"
)

// Some towns, by the seed, have a hill on the street's last stretch: the
// street climbs a level a row, as a steep lane, with steps on its pavements
// where it has them. Climbing tires anyone more than flat ground, the steps
// are worded as steps and the lane as a lane, and someone on the climb is
// told where they are.
func TestHillsWithSteepLanesAndSteps(t *testing.T) {
	t.Parallel()
	hills, without, steps, lanes := 0, 0, 0, 0
	for seed := range int64(16) {
		c := townWith(t, seed, TownVillage, 0, -1, nil)
		b := c.town
		plan := b.streetPlan(b.streetStations())
		if b.StreetShape.Hill == 0 {
			without++
			continue
		}
		hills++
		last := plan.walk[len(plan.walk)-1] // The last stretch runs south, down this column.
		foot := CellPosition{FloorID: b.FloorID, X: last.X, Y: plan.climb[0] - 1}
		for i, at := range plan.walk[1:] {
			if plan.isWalk(at) && b.cellAt(at).Level < b.cellAt(plan.walk[i]).Level {
				t.Fatal(seed, "the street goes down before the top at", at)
			}
		}
		if foot.Y != plan.climb[0]-1 || !b.isFloorCell(foot) {
			t.Fatal(seed, "no foot of the hill on the street")
		}
		up, _ := foot.neighbor(South)
		if b.cellAt(up).Level != 1 || !b.isFloorCell(up) {
			t.Fatal(seed, "the street doesn't climb from", foot)
		}
		for _, side := range []Direction{East, West} {
			if s, _ := up.neighbor(side); plan.isWalk(s) {
				if !b.cellAt(s).Steps {
					t.Fatal(seed, "a pavement on the climb isn't steps at", s)
				}
				steps++
			}
		}
		lanes++
		walker := b.Entities["town/player"]
		walker.Placement.Cell, walker.Fatigue, walker.Strides, walker.Seated, walker.WalkedCells = foot, 0, 0, false, 0
		effect, failure := b.move("town/player", walker, South)
		if failure != nil || !b.saidAs("spatial-climb-lane", effect.message) {
			t.Fatal(seed, "up the hill:", effect.message, failure)
		}
		climbed := effect.entity.Fatigue*b.stridesOf(effect.entity) + effect.entity.Strides
		walker.Placement.Cell = up
		effect, failure = b.move("town/player", walker, North)
		if failure != nil || !b.saidAs("spatial-descend-lane", effect.message) {
			t.Fatal(seed, "down the hill:", effect.message, failure)
		}
		if flat := effect.entity.Fatigue*b.stridesOf(effect.entity) + effect.entity.Strides; climbed <= flat {
			t.Fatal(seed, "climbing tired no more than going down:", climbed, flat)
		}
		moveTo(c.town, "town/player", Placement{Cell: up})
		scene, err := (State{Clock: c.clock, Town: c.town}).Scene(c.scope, "town/player")
		if err != nil || !strings.Contains(scene.Text, "You are on a steep lane up the hill.") {
			t.Fatal(seed, "on the climb, the scene says:", scene.Text, err)
		}
	}
	if hills == 0 || without == 0 || steps == 0 || lanes == 0 {
		t.Fatal("hills in", hills, "towns, none in", without, "; steps", steps)
	}
	b := townWith(t, 3, TownVillage, 0, -1, nil).town
	b.StreetShape.Hill, b.StreetShape.Rise = leastHill, mostRise+1
	if b.Validate() == nil {
		t.Fatal("a hill past the ranges passed")
	}
}
