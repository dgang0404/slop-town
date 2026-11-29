// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

func waitUntilTick(t *testing.T, c *Coordinator, tick int64) {
	t.Helper()
	for c.clock.Tick() < tick {
		if r := c.Submit("bakery/player", spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
}

func workerTalkTicks(c *Coordinator) []int64 {
	var ticks []int64
	for _, e := range c.History() {
		if e.Kind == "actors_conversed" && (e.ActorID == "bakery/baker" || e.ActorID == "bakery/porter") {
			ticks = append(ticks, e.Tick)
		}
	}
	return ticks
}

// On town time the workers switch stations every fifteen minutes and check in
// with each other about every half hour, instead of every eight turns.
func TestTheWorkersRoutineRunsOnTownTime(t *testing.T) {
	c, err := (BakerySetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if c.bakery.ClockRules != routineOnTownTime || c.bakery.routineLeg() != 15 {
		t.Fatal(c.bakery.ClockRules)
	}
	// An hour's wait just after a check-in lasts until the next one, about
	// half an hour later, rather than a few minutes.
	waitUntilTick(t, c, 100)
	if r, turns := longWait(t, c, "bakery/player", ActionArgs{Minutes: 60}); turns < 20 {
		t.Fatal(turns, workerTalkTicks(c), r)
	}
	waitUntilTick(t, c, 240)
	ticks := workerTalkTicks(c)
	if len(ticks) < 6 || len(ticks) > 9 {
		t.Fatal(ticks)
	}
	for i := 1; i < len(ticks); i++ {
		if ticks[i]-ticks[i-1] < 30 {
			t.Fatal("check-ins less than half an hour apart", ticks)
		}
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}

	// A minute-clock save from before this step keeps the four-turn legs.
	older, err := (BakerySetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.bakery.ClockRules = 0
	waitUntilTick(t, older, 240)
	if got := workerTalkTicks(older); len(got) < 20 {
		t.Fatal(got)
	}
	// So does a 24-turn town.
	hours, err := (BakerySetup{Practice: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if hours.bakery.ClockRules != 0 || hours.bakery.routineLeg() != 4 {
		t.Fatal(hours.bakery.ClockRules)
	}
}

// The baker's workroom round fills the last quarter of each shift: turns 25
// to 32 on the 24-turn day, and the last half hour of two hours on town time.
func TestTheWorkroomShiftRunsOnTownTime(t *testing.T) {
	hours := &Bakery{}
	minutes := &Bakery{MinuteClock: true, ClockRules: routineOnTownTime}
	for _, tc := range []struct {
		b     *Bakery
		tick  int64
		round bool
		shift int64
	}{
		{hours, 24, false, 0}, {hours, 25, true, 0}, {hours, 32, true, 0}, {hours, 33, false, 1},
		{minutes, 25, false, 0}, {minutes, 90, false, 0}, {minutes, 91, true, 0}, {minutes, 120, true, 0}, {minutes, 121, false, 1},
	} {
		if tc.b.inWorkroomRound(tc.tick) != tc.round || tc.b.workShiftIndex(tc.tick) != tc.shift {
			t.Fatal(tc.b.MinuteClock, tc.tick)
		}
	}
	// A tool used early in a two-hour shift still counts for that shift.
	baker := SpatialEntity{Kind: Actor, WorkroomToolUseTick: 40}
	minutes.Entities = map[string]SpatialEntity{"bakery/baker": baker}
	hours.Entities = minutes.Entities
	if !minutes.bakerUsedToolThisShift("bakery/baker", 110) || hours.bakerUsedToolThisShift("bakery/baker", 110) {
		t.Fatal("tool use shift")
	}
}

func TestTownTimeRulesAreChecked(t *testing.T) {
	c, err := (BakerySetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	data, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if restored, err := RestoreBakery(data, "bakery", c.clock); err != nil || restored.ClockRules != routineOnTownTime {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		minute bool
		rules  int
	}{{true, latestClockRules + 1}, {true, -1}, {false, routineOnTownTime}} {
		b := *c.bakery
		b.MinuteClock, b.ClockRules = tc.minute, tc.rules
		if err := b.Validate(); err == nil {
			t.Fatal(tc)
		}
	}
}
