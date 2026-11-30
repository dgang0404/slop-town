// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

func unfoldedTicks(c *Coordinator, id string) []int64 {
	var ticks []int64
	for _, e := range c.History() {
		if e.Kind == "leaves_unfolded" && e.Payload.Target == id {
			ticks = append(ticks, e.Tick)
		}
	}
	return ticks
}

// On town time the mint takes four to six hours to unfold after watering and
// as long again to regrow after a harvest, as it did on the 24-turn day.
func TestMintGrowsOverHours(t *testing.T) {
	const player, mint = "bakery/player", "bakery/mint"
	c, err := (BakerySetup{Difficulty: Hard, Practice: true, MinuteClock: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if c.bakery.ClockRules != latestClockRules || c.bakery.growthHour() != 60 {
		t.Fatal(c.bakery.ClockRules)
	}
	runLong(t, c, player, ActionWater, ActionArgs{Target: mint})
	runLong(t, c, player, ActionWater, ActionArgs{Target: mint})
	watered := c.bakery.Entities[mint].Growth.WateredTick
	delay := c.bakery.leafDelay(mint)
	if watered != 1 || delay < 240 || delay > 360 || delay%60 != 0 {
		t.Fatal(watered, delay)
	}
	// An hour after watering there are no new leaves yet.
	waitUntilTick(t, c, watered+60)
	if c.bakery.Entities[mint].Growth.NewLeaves || len(unfoldedTicks(c, mint)) != 0 {
		t.Fatal("the mint unfolded within the hour")
	}
	waitUntilTick(t, c, watered+delay)
	if got := unfoldedTicks(c, mint); len(got) != 1 || got[0] != watered+delay || !c.bakery.Entities[mint].Growth.NewLeaves {
		t.Fatal(got, watered+delay)
	}
	// Each step of the wait is checked against the saved growth.
	data, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreBakery(data, "bakery", c.clock); err != nil {
		t.Fatal(err)
	}
	if r := c.Submit(player, spatialProposal(c, "harvest", ActionHarvest, ActionArgs{Target: mint})); r.Status != "accepted" {
		t.Fatal(r)
	}
	harvested := c.bakery.Entities[mint].Growth.HarvestTick
	regrow := c.bakery.regrowthDelay(mint)
	if regrow < 240 || regrow > 360 {
		t.Fatal(regrow)
	}
	waitUntilTick(t, c, harvested+regrow-1)
	if c.bakery.Entities[mint].Growth.NewLeaves {
		t.Fatal("regrew early")
	}
	waitUntilTick(t, c, harvested+regrow)
	if got := unfoldedTicks(c, mint); len(got) != 2 || got[1] != harvested+regrow {
		t.Fatal(got, harvested+regrow)
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

// The 24-turn day and earlier minute-clock saves keep four to six turns.
func TestMintKeepsTurnsInOlderTowns(t *testing.T) {
	const player, mint = "bakery/player", "bakery/mint"
	for _, rules := range []int{-1, longActionsOnTownTime} {
		c, err := (BakerySetup{Practice: true, MinuteClock: rules >= 0}).NewCoordinator(Scope{"bakery", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		if rules >= 0 {
			c.bakery.ClockRules = rules
		}
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("water-", rules), ActionWater, ActionArgs{Target: mint})); r.Status != "accepted" {
			t.Fatal(r)
		}
		delay := c.bakery.leafDelay(mint)
		if delay < 4 || delay > 6 {
			t.Fatal(rules, delay)
		}
		waitUntilTick(t, c, 1+delay)
		if got := unfoldedTicks(c, mint); len(got) != 1 || got[0] != 1+delay {
			t.Fatal(rules, got)
		}
	}
}
