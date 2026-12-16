// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

func TestHarvestAtThePlanter(t *testing.T) {
	t.Parallel()
	const planter, player = "town/mint", "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	baker, porter := workerID(t, c.town, 0), workerID(t, c.town, 1)
	besidePlanter(t, c.town, player)
	harvest := spatialProposal(c, "pick", ActionHarvest, ActionArgs{Target: planter})
	checkMenu := func(actor string, want bool) {
		t.Helper()
		menu, err := c.AvailableActions(actor)
		if err != nil || slices.Contains(menu, ActionOption{ActionHarvest, ActionArgs{Target: "mint planter"}}) != want {
			t.Fatalf("harvest option for %s, want %t: %v, %v", actor, want, menu, err)
		}
	}
	checkUnripe := func() {
		t.Helper()
		checkMenu(player, false)
		if r := submitUnchanged(t, c, player, harvest); r.Code != "action_unavailable" {
			t.Fatal(r)
		}
	}
	checkUnripe()
	if r := c.Submit(player, spatialProposal(c, "water", ActionWater, harvest.Args)); r.Status != "accepted" {
		t.Fatal(r)
	}
	for i := int64(0); i < c.town.leafDelay(planter); i++ {
		checkUnripe()
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint(i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	checkMenu(player, true)
	// The baker stands two squares along the street, in sight of the
	// planter but not beside it. Only someone beside it can take the cutting.
	worker := c.town.Entities[baker]
	at := c.town.Entities[planter].Placement.Cell
	for _, dir := range []Direction{North, East, South, West} {
		one, _ := at.neighbor(dir)
		two, _ := one.neighbor(dir)
		if c.town.isFloorCell(one) && c.town.isFloorCell(two) {
			worker.Placement = Placement{Cell: two}
			break
		}
	}
	c.town.Entities[baker] = worker
	scene, err := c.Scene(baker)
	if err != nil || !scene.hasTarget(planter) {
		t.Fatal("expected a visible planter from the doorway", scene, err)
	}
	checkMenu(baker, false)
	if r := submitUnchanged(t, c, baker, harvest); r.Code != "target_unavailable" {
		t.Fatal(r)
	}
	worker.Placement = c.town.Entities[player].Placement
	c.town.Entities[baker] = worker
	other := c.town.Entities[porter]
	other.Placement = Placement{Cell: c.town.Homes[0].Entry} // Indoors, behind a shut door.
	c.town.Entities[porter] = other
	scene, err = c.Scene(porter)
	if err != nil || scene.hasTarget(planter) {
		t.Fatal("expected planter to be out of sight", scene, err)
	}
	checkMenu(baker, true)
	start, tick := len(c.History()), c.clock.Tick()+1
	r := c.Submit(baker, harvest)
	yield := sprigID(planter, 1)
	if r.Status != "accepted" || r.SelectedTarget != yield || !r.Observation.hasTarget(yield) || r.Observation.Plants[planter] != clippedStems {
		t.Fatal(r)
	}
	event := c.History()[start+1]
	if event.Kind != "plant_harvested" || event.Tick != tick || event.Payload != (EventPayload{Target: planter, ItemID: yield, HolderID: baker}) {
		t.Fatal(event)
	}
	item := c.town.Entities[yield]
	if item.Kind != Item || !item.Portable || item.Placement != (Placement{HolderID: baker}) {
		t.Fatal(item)
	}
	if e, ok := c.town.entryAt(player, event.Sequence); !ok || e.Action != ActionHarvest || e.Subject != baker || e.Target != planter {
		t.Fatal("missing visible harvest", e)
	}
	if _, ok := c.town.entryAt(porter, event.Sequence); ok {
		t.Fatal("harvest reported through a wall")
	}
	scene, err = c.Scene(player)
	if err != nil || scene.hasTarget(yield) || scene.Plants[planter] != clippedStems {
		t.Fatal("observer saw inside the baker's inventory or missed the clipped stems", scene, err)
	}
	checkMenu(player, false)
	if r := submitUnchanged(t, c, player, harvest); r.Code != "already_in_state" {
		t.Fatal("second actor harvested the same cutting", r)
	}
	if r := submitUnchanged(t, c, baker, harvest); r.Status != "accepted" || r.SelectedTarget != yield {
		t.Fatal("retry lost its original cutting", r)
	}
	// A save cannot have the stems without their sprig, or clipped stems
	// with no harvest counted. (A planter that grew back is unharvested with
	// its earlier sprig still out, and that is fine.)
	delete(c.town.Entities, yield)
	if err := c.town.Validate(); err == nil {
		t.Fatal("accepted a missing sprig")
	}
	c.town.Entities[yield] = item
	plant := c.town.Entities[planter]
	plant.Growth.HarvestCount = 0
	c.town.Entities[planter] = plant
	if err := c.town.Validate(); err == nil {
		t.Fatal("accepted clipped stems with no harvest counted")
	}
}
