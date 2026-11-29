// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// The bakery closes at 18:00 on town time. The workers sit in the back until
// it opens at 7:00, and nobody checks in overnight.
func TestTheBakeryKeepsOpeningHours(t *testing.T) {
	const closing, opening = 660, minutesPerDay // 18:00 on day one, 7:00 on day two.
	c, err := (BakerySetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.bakery
	if b.ClockRules != latestClockRules || !b.bakeryOpen(closing-1) || b.bakeryOpen(closing) || b.bakeryOpen(opening-1) || !b.bakeryOpen(opening) {
		t.Fatal(b.ClockRules, b.ClockMinute(closing), b.ClockMinute(opening))
	}
	waitUntilTick(t, c, closing+30)
	back := b.Entities["bakery/door"].Placement.Cell
	back.X += 2
	for _, id := range []string{"bakery/baker", "bakery/porter"} {
		if w := c.bakery.Entities[id]; !w.Seated || w.Placement.Cell != back {
			t.Fatal(id, "is not sitting in the back after closing", w.Placement, w.Seated)
		}
	}
	data, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreBakery(data, "bakery", c.clock); err != nil {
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
	if w := c.bakery.Entities["bakery/baker"]; w.Seated {
		t.Fatal("the baker stayed seated after opening")
	}
	if err := c.bakery.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}

	// A minute-clock save from before this step keeps the routine all night.
	older, err := (BakerySetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.bakery.ClockRules = mailOnTownTime
	if !older.bakery.bakeryOpen(closing + 60) {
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
	hours, err := (BakerySetup{Practice: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if !hours.bakery.bakeryOpen(closing) {
		t.Fatal("the 24-turn day closed")
	}
}

// On town time a knead counts as practice only once the dough from the last
// counted knead has had an hour to rise.
func TestKneadsCountOnceAnHour(t *testing.T) {
	const player = "bakery/player"
	c, err := (BakerySetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	me := c.bakery.Entities[player]
	me.Placement.Cell = c.bakery.PrepCell
	c.bakery.Entities[player] = me
	knead := func() string {
		t.Helper()
		results := runLong(t, c, player, ActionKnead, ActionArgs{})
		return results[0].Message
	}
	first := knead()
	if me := c.bakery.Entities[player]; me.BakingKneads != 1 || me.KneadTick != 1 || first != "You knead the dough into a dense loaf." {
		t.Fatal(me.BakingKneads, me.KneadTick, first)
	}
	// A second knead straight away is still dense, and teaches nothing.
	c.Submit(player, spatialProposal(c, "pause", ActionWait, ActionArgs{}))
	if again := knead(); again != first || c.bakery.Entities[player].BakingKneads != 1 {
		t.Fatal(again, c.bakery.Entities[player].BakingKneads)
	}
	data, err := c.bakery.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreBakery(data, "bakery", c.clock); err != nil {
		t.Fatal(err)
	}
	// An hour after the first, the next knead counts and the dough comes out light.
	waitUntilTick(t, c, 61)
	c.Submit(player, spatialProposal(c, "pause-2", ActionWait, ActionArgs{}))
	knead()
	if me := c.bakery.Entities[player]; me.BakingKneads != trainedKneads || me.BakingBouts != 1 || me.KneadTick != 63 {
		t.Fatal(me.BakingKneads, me.BakingBouts, me.KneadTick)
	}
	c.Submit(player, spatialProposal(c, "light", ActionWait, ActionArgs{}))
	if light := knead(); light != "You knead the dough until it feels light and springy." {
		t.Fatal(light)
	}
	// A save that drops the knead time, or keeps one in an older town, is rejected.
	for _, damage := range []func(*Bakery){
		func(b *Bakery) { e := b.Entities[player]; e.KneadTick = 0; b.Entities[player] = e },
		func(b *Bakery) { b.ClockRules = openingHours },
	} {
		dup := *c.bakery
		dup.Entities = map[string]SpatialEntity{}
		for id, e := range c.bakery.Entities {
			dup.Entities[id] = e
		}
		damage(&dup)
		data, err := dup.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreBakery(data, "bakery", c.clock); err == nil {
			t.Fatal("restored an impossible knead time")
		}
	}

	// In an older minute-clock save, two kneads in a row are enough.
	older, err := (BakerySetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.bakery.ClockRules = openingHours
	me = older.bakery.Entities[player]
	me.Placement.Cell = older.bakery.PrepCell
	older.bakery.Entities[player] = me
	for i := range 2 {
		runLong(t, older, player, ActionKnead, ActionArgs{})
		older.Submit(player, spatialProposal(older, fmt.Sprint("pause-", i), ActionWait, ActionArgs{}))
	}
	if me := older.bakery.Entities[player]; me.BakingBouts != 1 || me.KneadTick != 0 {
		t.Fatal(me.BakingBouts, me.KneadTick)
	}
}
