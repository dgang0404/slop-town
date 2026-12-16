// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func TestRestoreChecksCover(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	crate, spoon := b.supplyHolderID(), b.startingUtensilID()
	actor := b.Entities[player]
	actor.Placement = b.Entities[crate].Placement
	actor.Placement.Cell.X++
	actor.HiddenBehind = crate
	b.Entities[player] = actor
	restore := func() error {
		t.Helper()
		raw, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		_, err = RestoreTown(raw, "town", c.clock)
		return err
	}
	if err := restore(); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*SpatialEntity){
		func(e *SpatialEntity) { e.Seated = true },
		func(e *SpatialEntity) { e.HiddenBehind = spoon },
		func(e *SpatialEntity) { e.Placement.Cell.Y += 2 },
	} {
		e := actor
		change(&e)
		b.Entities[player] = e
		if err := restore(); err == nil {
			t.Fatal("restored invalid hiding place", e)
		}
	}
}
