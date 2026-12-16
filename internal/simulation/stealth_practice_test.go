// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestRestoreRejectsStealthPracticeOnItems(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("the untouched town doesn't load")
	}
	item := c.town.startingUtensilID()
	entity := c.town.Entities[item]
	entity.StealthPractice.Floor = true
	c.town.Entities[item] = entity
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	_, err = RestoreTown(data, "town", c.clock)
	if err == nil {
		t.Fatalf("accepted stealth practice on %s", item)
	}
	t.Log(err)
}
