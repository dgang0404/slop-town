// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// On town time a knead counts as practice only once the dough from the last
// counted knead has had an hour to rise.
// A session teaches nothing until the task's rest has passed since the last
// one that did (the dough rising), and the town's rest comes from its range.
func TestMakingCountsOncePerRest(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, stockedSeed(t))
	if err != nil {
		t.Fatal(err)
	}
	me := c.town.Entities[player]
	me.Placement.Cell = c.town.PrepCell
	c.town.Entities[player] = me
	knead := func() string {
		t.Helper()
		results := runLong(t, c, player, ActionWork, ActionArgs{})
		return results[0].Message
	}
	first := knead()
	m, rest := c.town.making(), c.town.makingRest()
	if rest < m.RestLeast || rest > m.RestMost {
		t.Fatal(rest, m)
	}
	if me := c.town.Entities[player]; me.MakingSessions != 1 || me.MakeTick != 1 || !matchesGrade(c.town, player, m, first) {
		t.Fatal(me.MakingSessions, me.MakeTick, first)
	}
	// A second knead straight away has a fresh roll but teaches nothing.
	c.Submit(player, spatialProposal(c, "pause", ActionWait, ActionArgs{}))
	if again := knead(); !matchesGrade(c.town, player, m, again) || c.town.Entities[player].MakingSessions != 1 {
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
	if light := knead(); !matchesGrade(c.town, player, m, light) {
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
	older, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, stockedSeed(t))
	if err != nil {
		t.Fatal(err)
	}
	older.town.ClockRules = openingHours
	me = older.town.Entities[player]
	me.Placement.Cell = older.town.PrepCell
	older.town.Entities[player] = me
	for i := range 2 {
		runLong(t, older, player, ActionWork, ActionArgs{})
		older.Submit(player, spatialProposal(older, fmt.Sprint("pause-", i), ActionWait, ActionArgs{}))
	}
	if me := older.town.Entities[player]; me.MakingBouts != 1 || me.MakeTick != 0 {
		t.Fatal(me.MakingBouts, me.MakeTick)
	}
}
