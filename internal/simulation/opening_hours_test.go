// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// The bakery closes at 18:00 on town time. The workers sit in the back until
// it opens at 7:00, and nobody checks in overnight.
func TestTheTownKeepsOpeningHours(t *testing.T) {
	t.Parallel()
	const closing, opening = 660, minutesPerDay // 18:00 on day one, 7:00 on day two.
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	if b.ClockRules != latestClockRules || !b.workplaceOpen(closing-1) || b.workplaceOpen(closing) || b.workplaceOpen(opening-1) || !b.workplaceOpen(opening) {
		t.Fatal(b.ClockRules, b.ClockMinute(closing), b.ClockMinute(opening))
	}
	waitUntilTick(t, c, closing+30)
	back := b.Entities["town/door"].Placement.Cell
	back.X += 2
	for _, id := range []string{"town/baker", "town/porter"} {
		if w := c.town.Entities[id]; !w.Seated || w.Placement.Cell != back {
			t.Fatal(id, "is not sitting in the back after closing", w.Placement, w.Seated)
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
	for _, tick := range workerTalkTicks(c) {
		switch {
		case tick > closing+30 && tick < opening:
			night++
		case tick >= opening:
			morning++
		}
	}
	if night != 0 || morning == 0 {
		t.Fatal(night, morning, workerTalkTicks(c))
	}
	if w := c.town.Entities["town/baker"]; w.Seated {
		t.Fatal("the baker stayed seated after opening")
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}

	// A minute-clock save from before this step keeps the routine all night.
	older, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.town.ClockRules = mailOnTownTime
	if !older.town.workplaceOpen(closing + 60) {
		t.Fatal("an older save closed")
	}
	waitUntilTick(t, older, closing+120)
	var late int
	for _, tick := range workerTalkTicks(older) {
		if tick > closing+30 {
			late++
		}
	}
	if late == 0 {
		t.Fatal(workerTalkTicks(older))
	}
	hours, err := (TownSetup{PreviousPracticeStaff: true, Practice: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if !hours.town.workplaceOpen(closing) {
		t.Fatal("the 24-turn day closed")
	}
}

// On town time a knead counts as practice only once the dough from the last
// counted knead has had an hour to rise.
func TestKneadsCountOnceAnHour(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := (TownSetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	me := c.town.Entities[player]
	me.Placement.Cell = c.town.PrepCell
	c.town.Entities[player] = me
	knead := func() string {
		t.Helper()
		results := runLong(t, c, player, ActionKnead, ActionArgs{})
		return results[0].Message
	}
	first := knead()
	if me := c.town.Entities[player]; me.BakingKneads != 1 || me.KneadTick != 1 || first != "You knead the dough into a dense loaf." {
		t.Fatal(me.BakingKneads, me.KneadTick, first)
	}
	// A second knead straight away is still dense, and teaches nothing.
	c.Submit(player, spatialProposal(c, "pause", ActionWait, ActionArgs{}))
	if again := knead(); again != first || c.town.Entities[player].BakingKneads != 1 {
		t.Fatal(again, c.town.Entities[player].BakingKneads)
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	// An hour after the first, the next knead counts and the dough comes out light.
	waitUntilTick(t, c, 61)
	c.Submit(player, spatialProposal(c, "pause-2", ActionWait, ActionArgs{}))
	knead()
	if me := c.town.Entities[player]; me.BakingKneads != trainedKneads || me.BakingBouts != 1 || me.KneadTick != 63 {
		t.Fatal(me.BakingKneads, me.BakingBouts, me.KneadTick)
	}
	c.Submit(player, spatialProposal(c, "light", ActionWait, ActionArgs{}))
	if light := knead(); light != "You knead the dough until it feels light and springy." {
		t.Fatal(light)
	}
	// A save that drops the knead time, or keeps one in an older town, is rejected.
	for _, damage := range []func(*Town){
		func(b *Town) { e := b.Entities[player]; e.KneadTick = 0; b.Entities[player] = e },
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
	older, err := (TownSetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.town.ClockRules = openingHours
	me = older.town.Entities[player]
	me.Placement.Cell = older.town.PrepCell
	older.town.Entities[player] = me
	for i := range 2 {
		runLong(t, older, player, ActionKnead, ActionArgs{})
		older.Submit(player, spatialProposal(older, fmt.Sprint("pause-", i), ActionWait, ActionArgs{}))
	}
	if me := older.town.Entities[player]; me.BakingBouts != 1 || me.KneadTick != 0 {
		t.Fatal(me.BakingBouts, me.KneadTick)
	}
}
