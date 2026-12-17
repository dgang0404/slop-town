// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// The bakery closes at 18:00 on town time and opens at 7:00. The workers
// leave when it closes (they used to sit in the back all night, until step 3,
// part 3 of the clean-up gave them evenings), and nobody checks in overnight.
func TestTheTownKeepsOpeningHours(t *testing.T) {
	t.Parallel()
	const closing, opening = 660, minutesPerDay // 18:00 on day one, 7:00 on day two.
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	if b.ClockRules != latestClockRules || !b.workplaceOpen(closing-1) || b.workplaceOpen(closing) || b.workplaceOpen(opening-1) || !b.workplaceOpen(opening) {
		t.Fatal(b.ClockRules, b.ClockMinute(closing), b.ClockMinute(opening))
	}
	waitUntilTick(t, c, closing+30)
	for _, id := range []string{workerID(t, b, 0), workerID(t, b, 1)} {
		if w := c.town.Entities[id]; c.town.onDutyAt(id, c.clock.Tick()) != "" { // At the table, as anyone may be, but not working.
			t.Fatal(id, "is still at work after closing", w.Placement)
		}
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	waitUntilTick(t, c, opening+90)
	var night, morning int
	for _, tick := range workerTalkTicks(t, c) {
		switch {
		case tick > closing+30 && tick < opening:
			night++
		case tick >= opening:
			morning++
		}
	}
	// The workers talk again in the morning, if both are working: on seed 42
	// the baker has the second day off (days_off.go).
	bothIn := !c.town.offWork(workerID(t, c.town, 0), 2) && !c.town.offWork(workerID(t, c.town, 1), 2)
	if night != 0 || (morning == 0) == bothIn {
		t.Fatal(night, morning, bothIn, workerTalkTicks(t, c))
	}
	if w := c.town.Entities[workerID(t, c.town, 0)]; w.Seated {
		t.Fatal("the baker stayed seated after opening")
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

// On town time a knead counts as practice only once the dough from the last
// counted knead has had an hour to rise.
// A session teaches nothing until the task's rest has passed since the last
// one that did (the dough rising), and the town's rest comes from its range.
func TestMakingCountsOncePerRest(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	me := c.town.Entities[player]
	me.Placement.Cell = c.town.PrepCell
	c.town.Entities[player] = me
	knead := func() string {
		t.Helper()
		results := runLong(t, c, player, ActionMake, ActionArgs{})
		return results[0].Message
	}
	first := knead()
	m, rest := c.town.making(), c.town.makingRest()
	if rest < m.RestLeast || rest > m.RestMost {
		t.Fatal(rest, m)
	}
	if me := c.town.Entities[player]; me.MakingSessions != 1 || me.MakeTick != 1 || first != m.Rough {
		t.Fatal(me.MakingSessions, me.MakeTick, first)
	}
	// A second knead straight away is still dense, and teaches nothing.
	c.Submit(player, spatialProposal(c, "pause", ActionWait, ActionArgs{}))
	if again := knead(); again != first || c.town.Entities[player].MakingSessions != 1 {
		t.Fatal(again, c.town.Entities[player].MakingSessions)
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	// Once the rest has passed, the next session counts and it comes out well.
	waitUntilTick(t, c, 1+rest)
	c.Submit(player, spatialProposal(c, "pause-2", ActionWait, ActionArgs{}))
	knead()
	if me := c.town.Entities[player]; me.MakingSessions != trainedSessions || me.MakingBouts != 1 || me.MakeTick != 3+rest {
		t.Fatal(me.MakingSessions, me.MakingBouts, me.MakeTick)
	}
	c.Submit(player, spatialProposal(c, "light", ActionWait, ActionArgs{}))
	if light := knead(); light != m.Good {
		t.Fatal(light)
	}
	// A save that drops the knead time, or keeps one in an older town, is rejected.
	for _, damage := range []func(*Town){
		func(b *Town) { e := b.Entities[player]; e.MakeTick = 0; b.Entities[player] = e },
		func(b *Town) { b.ClockRules = openingHours },
	} {
		dup := *c.town
		dup.Entities = map[string]SpatialEntity{}
		for id, e := range c.town.Entities {
			dup.Entities[id] = e
		}
		damage(&dup)
		data, err := dup.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(data, "town", c.clock); err == nil {
			t.Fatal("restored an impossible knead time")
		}
	}

	// In an older minute-clock save, two kneads in a row are enough.
	older, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.town.ClockRules = openingHours
	me = older.town.Entities[player]
	me.Placement.Cell = older.town.PrepCell
	older.town.Entities[player] = me
	for i := range 2 {
		runLong(t, older, player, ActionMake, ActionArgs{})
		older.Submit(player, spatialProposal(older, fmt.Sprint("pause-", i), ActionWait, ActionArgs{}))
	}
	if me := older.town.Entities[player]; me.MakingBouts != 1 || me.MakeTick != 0 {
		t.Fatal(me.MakingBouts, me.MakeTick)
	}
}
