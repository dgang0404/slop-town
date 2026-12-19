// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

func waitUntilTick(t *testing.T, c *Coordinator, tick int64) {
	t.Helper()
	for c.clock.Tick() < tick {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
}

func workerTalkTicks(t *testing.T, c *Coordinator) []int64 {
	t.Helper()
	baker, porter := castID(t, c.town, "baker"), castID(t, c.town, "porter")
	var ticks []int64
	for _, e := range c.History() {
		// Their chat at work, not table talk on their evening (table_seats.go).
		if e.Kind == "actors_conversed" && (e.ActorID == baker || e.ActorID == porter) && e.Payload.Dialogue.Statement.Topic != "table" {
			ticks = append(ticks, e.Tick)
		}
	}
	return ticks
}

// A shift is eight legs of an hour each.
func TestTheShiftRunsOnTownTime(t *testing.T) {
	t.Parallel()
	b := fullTownCoordinator(t, 42).town
	leg := b.routineLeg()
	if leg < int64(livedInLeg.least) || leg > int64(livedInLeg.most) {
		t.Fatal("a full town's leg", leg)
	}
	shift := 8 * leg
	for _, tc := range []struct{ tick, shift int64 }{{1, 0}, {6 * leg, 0}, {shift, 0}, {shift + 1, 1}} {
		if b.workShiftIndex(tc.tick) != tc.shift {
			t.Fatal(tc.tick, b.workShiftIndex(tc.tick))
		}
	}
	t.Log("leg", leg, "shift", shift)
}

func TestTownTimeRulesAreChecked(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if restored, err := RestoreTown(data, "town", c.clock); err != nil || restored.ClockRules != latestClockRules {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		minute bool
		rules  int
	}{{true, latestClockRules + 1}, {true, -1}, {false, routineOnTownTime}} {
		b := *c.town
		b.MinuteClock, b.ClockRules = tc.minute, tc.rules
		if err := b.Validate(); err == nil {
			t.Fatal(tc)
		}
	}
}
