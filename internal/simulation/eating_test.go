// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestAnyoneCanEatFoodTheyCarry(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	player, clerk, food := b.playerID(), "town/clerk", "town/stand-food"
	if !b.Entities[food].Food {
		t.Fatal("the stand's food isn't food")
	}
	// A second helping, in the clerk's hand at the table the player can see.
	b.Entities["town/clerk-food"] = SpatialEntity{Name: "apple", Kind: Item, Portable: true, Food: true, Placement: Placement{HolderID: clerk}}
	b.Entities[food] = SpatialEntity{Name: b.Entities[food].Name, Kind: Item, Portable: true, Food: true, Placement: Placement{HolderID: player}}
	if scene, err := c.Scene(player); err != nil || !scene.hasTarget(clerk) {
		t.Fatal("the player should see the clerk", err)
	}
	menu, err := c.AvailableActions(player)
	if err != nil || !slices.Contains(menu, ActionOption{ActionEat, ActionArgs{Target: b.Entities[food].Name}}) {
		t.Fatal("eating isn't offered", menu, err)
	}
	if r := c.Submit(player, spatialProposal(c, "eat", ActionEat, ActionArgs{Target: food})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if e := c.town.Entities[food]; !e.Gone || e.Placement != (Placement{}) || c.town.Entities[player].AteBy == 0 {
		t.Fatal("the food wasn't eaten", e)
	}
	// The same rule for the clerk, and the player sees it.
	if r := c.Submit(clerk, spatialProposal(c, "clerk-eats", ActionEat, ActionArgs{Target: "town/clerk-food"})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if !slices.ContainsFunc(c.town.Notebooks[player], func(e NotebookEntry) bool {
		return e.Action == ActionEat && e.Subject == clerk && e.Target == "town/clerk-food"
	}) {
		t.Fatal("the player didn't see the clerk eat")
	}
	// What isn't food, or isn't carried, can't be eaten.
	if r := submitUnchanged(t, c, player, spatialProposal(c, "eat-clerk", ActionEat, ActionArgs{Target: clerk})); r.Code != "action_unavailable" {
		t.Fatal("ate the clerk", r)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestOlderTownsDontEat(t *testing.T) {
	b := &Town{ContentVersion: eatingVersion - 1}
	if b.validFood("x", SpatialEntity{Kind: Item, Food: true}) == nil {
		t.Fatal("food in an older town")
	}
}
