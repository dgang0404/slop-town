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

func workerTalkTicks(c *Coordinator) []int64 {
	var ticks []int64
	for _, e := range c.History() {
		if e.Kind == "actors_conversed" && (e.ActorID == "town/baker" || e.ActorID == "town/porter") {
			ticks = append(ticks, e.Tick)
		}
	}
	return ticks
}

// On town time the workers switch stations every fifteen minutes and check in
// with each other about every half hour, instead of every eight turns.
func TestTheWorkersRoutineRunsOnTownTime(t *testing.T) {
	t.Parallel()
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.ClockRules != latestClockRules || c.town.routineLeg() != 15 {
		t.Fatal(c.town.ClockRules)
	}
	// An hour's wait just after a check-in lasts until the next one, about
	// half an hour later, rather than a few minutes.
	waitUntilTick(t, c, 100)
	if r, turns := longWait(t, c, "town/player", ActionArgs{Minutes: 60}); turns < 20 {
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
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}

	// A minute-clock save from before this step keeps the four-turn legs.
	older, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.town.ClockRules = 0
	waitUntilTick(t, older, 240)
	if got := workerTalkTicks(older); len(got) < 20 {
		t.Fatal(got)
	}
	// So does a 24-turn town.
	hours, err := (TownSetup{PreviousPracticeStaff: true, Practice: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if hours.town.ClockRules != 0 || hours.town.routineLeg() != 4 {
		t.Fatal(hours.town.ClockRules)
	}
}

// The baker's workroom round fills the last quarter of each shift: turns 25
// to 32 on the 24-turn day, and the last half hour of two hours on town time.
func TestTheWorkroomShiftRunsOnTownTime(t *testing.T) {
	t.Parallel()
	hours := &Town{}
	minutes := &Town{MinuteClock: true, ClockRules: routineOnTownTime}
	for _, tc := range []struct {
		b     *Town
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
	minutes.Entities = map[string]SpatialEntity{"town/baker": baker}
	hours.Entities = minutes.Entities
	if !minutes.bakerUsedToolThisShift("town/baker", 110) || hours.bakerUsedToolThisShift("town/baker", 110) {
		t.Fatal("tool use shift")
	}
}

func TestTownTimeRulesAreChecked(t *testing.T) {
	t.Parallel()
	c, err := (TownSetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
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
