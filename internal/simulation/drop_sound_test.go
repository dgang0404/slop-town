// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestImpactBelongsToTheDroppedItem(t *testing.T) {
	t.Parallel()
	const player, spoon, other = "town/player", "town/workplace-1/tool", "town/other"
	c := fullTownCoordinator(t, 42) // town/workplace-1/tool is the workplace's spatula.
	item := c.town.Entities[spoon]
	if item.DropSound != Clatter {
		t.Fatal(item.Name, item.DropSound)
	}
	item.Placement = Placement{HolderID: player}
	c.town.Entities[spoon] = item
	item.DropSound = ""
	c.town.Entities[other] = item // Same visible name; only the original spoon clatters.
	for _, id := range []string{other, spoon} {
		r := c.Submit(player, spatialProposal(c, id, ActionDrop, ActionArgs{Target: id}))
		if r.Status != "accepted" || slices.Contains(r.Observation.Heard, Clatter) != (id == spoon) {
			t.Fatal(id, r)
		}
	}
}
