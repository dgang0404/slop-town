// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// On town time relief after a tiring walk lasts about an hour, not three minutes.
func TestReliefLastsAboutAnHour(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := (TownSetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.ClockRules != latestClockRules || c.town.reliefLength() != 60 || c.town.weightLength() != 240 {
		t.Fatal(c.town.ClockRules)
	}
	walkBackAndForth(t, c, 0, 60)
	rest := c.Submit(player, spatialProposal(c, "rest", ActionRest, ActionArgs{}))
	started := c.clock.Tick()
	feeling := func() PerceptionKind {
		t.Helper()
		view, err := c.Scene(player)
		if err != nil {
			t.Fatal(err)
		}
		return view.Self.Feeling
	}
	if rest.Status != "accepted" || feeling() != FeelingRelieved {
		t.Fatal(rest, feeling())
	}
	waitUntilTick(t, c, started+30)
	if feeling() != LingeringRelief {
		t.Fatal("relief faded within half an hour", feeling())
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	waitUntilTick(t, c, started+59)
	if feeling() != LingeringRelief {
		t.Fatal("relief faded early", feeling())
	}
	waitUntilTick(t, c, started+60)
	if feeling() != "" {
		t.Fatal("relief lasted more than an hour", feeling())
	}

	// A minute-clock save from before this step keeps three turns of relief.
	older, err := (TownSetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.town.ClockRules = fatigueOnTownTime
	walkBackAndForth(t, older, 0, 60)
	older.Submit(player, spatialProposal(older, "rest", ActionRest, ActionArgs{}))
	if me := older.town.Entities[player]; me.ReliefTurns != reliefDuration {
		t.Fatal(me.ReliefTurns)
	}
}

// A heavy answer weighs on someone for about four hours on town time, and a
// save can hold that much but no more. Heavy answers come with the second table.
func TestAHeavyAnswerFadesOverHours(t *testing.T) {
	t.Parallel()
	const baker = "town/baker"
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, SecondTable: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	set := func(minutes int) {
		e := b.Entities[baker]
		e.Occupied, e.WeightTurns = minutes > 0, minutes
		b.Entities[baker] = e
	}
	restores := func() bool {
		data, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		_, err = RestoreTown(data, "town", c.clock)
		return err == nil
	}
	set(b.weightLength())
	if !restores() {
		t.Fatal("rejected four hours of weight")
	}
	for range 4*60 - 1 {
		b.advanceWeight()
	}
	if e := b.Entities[baker]; !e.Occupied || e.WeightTurns != 1 {
		t.Fatal(e.Occupied, e.WeightTurns)
	}
	b.advanceWeight()
	if e := b.Entities[baker]; e.Occupied {
		t.Fatal("still weighed down after four hours")
	}
	set(4*60 + 1)
	if restores() {
		t.Fatal("accepted more than four hours of weight")
	}
	b.ClockRules = fatigueOnTownTime
	set(weightDuration + 1)
	if restores() {
		t.Fatal("an older save accepted minutes of weight")
	}
}

// Readiness is outgoing level moved by feelings. At the second table a weighed-down
// person is one step less ready to speak. Older towns use outgoing level alone.
func TestFeelingsMoveReadinessAtTheTable(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	c := secondTableTown(t, true)
	b := c.town
	// Since workerOutgoingVersion the baker has a level too, and with no feelings it is their readiness.
	if b.ContentVersion != latestTableVersion || b.readiness(clerk) != 7 || b.readiness("town/baker") != b.Entities["town/baker"].Outgoing || b.Entities["town/baker"].Outgoing == 0 {
		t.Fatal(b.ContentVersion, b.readiness(clerk))
	}
	weigh := func(id string, outgoing int, occupied bool) {
		e := b.Entities[id]
		e.Outgoing, e.Occupied = outgoing, occupied
		b.Entities[id] = e
	}
	speaks := func(id string) (n int) {
		for tick := int64(1); tick <= 200; tick++ {
			b.now = tick
			if b.speaksUp(id, nil) {
				n++
			}
		}
		return n
	}
	// An outgoing 4 clerk sometimes answers for the table, but never while weighed down.
	weigh(clerk, 4, false)
	if speaks(clerk) == 0 {
		t.Fatal("an outgoing 4 clerk never spoke up")
	}
	weigh(clerk, 4, true)
	if b.readiness(clerk) != 3 || speaks(clerk) != 0 {
		t.Fatal(b.readiness(clerk), speaks(clerk))
	}
	// Readiness stays on the scale.
	weigh(clerk, 1, true)
	if b.readiness(clerk) != 1 {
		t.Fatal(b.readiness(clerk))
	}
	// The table's opener is weighed by readiness: an occupied guest opens less often.
	opens := func() (n int) {
		for tick := int64(1); tick <= 400; tick++ {
			if opensTable(b.Seed, tick, b.readiness(guest), b.readiness(clerk)) {
				n++
			}
		}
		return n
	}
	weigh(clerk, 5, false)
	weigh(guest, 5, false)
	even := opens()
	weigh(guest, 5, true)
	if heavy := opens(); heavy >= even {
		t.Fatal(heavy, even)
	}
	// Version 38 towns ignore feelings.
	b.ContentVersion = tableOpenerVersion
	weigh(clerk, 4, true)
	if b.readiness(clerk) != 4 || speaks(clerk) == 0 {
		t.Fatal(fmt.Sprint(b.readiness(clerk)), speaks(clerk))
	}
}
