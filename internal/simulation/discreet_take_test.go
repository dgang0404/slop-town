// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestDiscreetTakeNeedsAnAvailableItem(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	spoon, crate := c.town.startingUtensilID(), c.town.supplyHolderID()
	actor := c.town.Entities[player]
	box := c.town.Entities[crate]
	actor.Placement = box.Placement
	c.town.Entities[player] = actor
	option := ActionOption{Action: ActionDiscreetTake, Args: ActionArgs{Target: utensilName(c.town)}}
	check := func(available bool) {
		t.Helper()
		menu, err := c.AvailableActions(player)
		if err != nil || slices.Contains(menu, option) != available {
			t.Fatal(menu, err)
		}
	}
	check(false)
	p := spatialProposal(c, "try", ActionDiscreetTake, ActionArgs{Target: spoon})
	if r := submitUnchanged(t, c, player, p); r.Status != "rejected" {
		t.Fatal(r)
	}
	box.Open = true
	c.town.Entities[crate] = box
	check(true)
}
