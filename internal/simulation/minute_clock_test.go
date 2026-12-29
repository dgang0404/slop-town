// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// A day's worth of turns fits before midnight, and the save keeps the clock.
func TestAMinuteClockTownHoldsADay(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	for _, setup := range []TownSetup{fullTown(TownSetup{})} {
		c, err := setup.NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		if !c.town.MinuteClock {
			t.Fatal(setup)
		}
		scene, err := c.Scene(player)
		if err != nil || scene.Date != (TownDate{1, "April", "spring", 1, "Monday"}) || scene.TimeOfDay != "early morning" {
			t.Fatal(scene.Date, scene.TimeOfDay, err)
		}
		// The 24-turn day would be on day two by now.
		for c.clock.Tick() < 30 {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
		scene, err = c.Scene(player)
		if err != nil || scene.Date != (TownDate{1, "April", "spring", 1, "Monday"}) || scene.TimeOfDay != "early morning" {
			t.Fatal(scene.Date, scene.TimeOfDay, err)
		}
		pages, err := c.Journal(player)
		if err != nil {
			t.Fatal(err)
		}
		for _, page := range pages {
			if page.Date != (TownDate{1, "April", "spring", 1, "Monday"}) {
				t.Fatal(page.Date)
			}
		}
		data, err := c.town.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		restored, err := RestoreTown(data, "town", c.clock)
		if err != nil || !restored.MinuteClock {
			t.Fatal(err)
		}
	}
}
