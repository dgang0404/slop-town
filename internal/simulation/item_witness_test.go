// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

func TestWitnessRemembersWhereAnItemWasPut(t *testing.T) {
	t.Parallel()
	const player, other = "town/player", "town/other-spoon"
	// A given person stands out on the street, out of sight.
	c, err := fullTown(TownSetup{Given: []GivenPerson{{Key: "outside"}}}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	baker, crate, spoon := workerID(t, c.town, 0), c.town.supplyHolderID(), c.town.startingUtensilID()
	outside := c.town.GivenID("outside")
	b := c.town
	at := b.Entities[crate].Placement
	for _, id := range []string{player, baker} {
		actor := b.Entities[id]
		actor.Placement = at
		b.Entities[id] = actor
	}
	moveTo(b, outside, Placement{Cell: CellPosition{FloorID: b.FloorID, X: 0, Y: len(b.Cells) - 1}})
	b.Entities[other] = SpatialEntity{Name: b.Entities[spoon].Name, Kind: Item, Portable: true, Placement: Placement{HolderID: baker}}
	for i, action := range []ActionKind{ActionOpen, ActionTake, ActionPut, ActionTake, ActionDrop} {
		args := ActionArgs{Target: spoon}
		if action == ActionOpen {
			args.Target = crate
		}
		if action == ActionPut {
			args.Container = crate
		}
		r := c.Submit(baker, spatialProposal(c, fmt.Sprint(i), action, args))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		view, err := c.Observe(player)
		if err != nil || view.hasTarget(other) || view.hasTarget(spoon) == (action == ActionTake) {
			t.Fatal("unexpected view of the baker's inventory", view, err)
		}
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	for _, page := range pages {
		for _, act := range page.Witnessed {
			if act.Actor.Ref == baker && act.Target.Ref == spoon {
				seen = append(seen, string(act.Action)+" "+act.ObjectPhrase())
				if act.Action == ActionPut && act.Container.Ref != crate {
					t.Fatal(act)
				}
			}
		}
	}
	tool, box := utensilName(c.town), holderName(c.town)
	want := []string{"take the " + tool, "put the " + tool + " in the " + box, "take the " + tool, "drop the " + tool}
	if !slices.Equal(seen, want) {
		t.Fatal(seen)
	}
	for _, sight := range c.town.Notebooks[outside] {
		if sight.Target == spoon {
			t.Fatal("a witness behind the wall saw the spoon", sight)
		}
	}

	// Restore validates the remembered destination even after the item moved.
	b = c.town
	raw, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(raw, c.scope.WorldID, c.clock); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(b.Notebooks[player], func(e NotebookEntry) bool { return e.Action == ActionPut })
	b.Notebooks[player][i].Container = baker
	if err := b.validateNotebooks(c.clock.Tick()); err == nil {
		t.Fatal("accepted an actor as the destination container")
	}
}
