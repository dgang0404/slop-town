// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

func tableTalkOvers(c *Coordinator) []Event {
	var over []Event
	for _, e := range c.History() {
		if e.Kind == "actors_conversed" && e.Payload.Dialogue.Statement.Intent == "aside" && e.Payload.Dialogue.CutIn != "" {
			over = append(over, e)
		}
	}
	return over
}

// Residents at the table talk over each other only while irritated.
func TestOnlyTheIrritatedTalkOverAtTheTable(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 42)
	b := c.town
	count := func() (n int) {
		for tick := int64(1); tick <= 600; tick++ {
			if b.talksOverAtTable(guest, clerk, tick) {
				n++
			}
		}
		return n
	}
	// The clerk is at 8 with the guest, but calm, so never.
	if b.readinessIn(clerk, b.tableCircle()) != talkOverLevel || count() != 0 {
		t.Fatal(b.readinessIn(clerk, b.tableCircle()), count())
	}
	g := b.Entities[guest]
	g.Irritated, g.IrritatedFade = 1, 6*60
	b.Entities[guest] = g
	if n := count(); n == 0 || n > 300 {
		t.Fatal(n)
	}
	b.ContentVersion = talkOverVersion
	if count() != 0 {
		t.Fatal("a version 46 town let residents talk over each other")
	}
}

// irritatedDay runs seed 42 from 7:00 to closing with the guest irritated at
// the start, and records both people's irritation after each minute.
func irritatedDay(t *testing.T, version int, seed int64) (*Coordinator, map[int64][2]int) {
	t.Helper()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := feelingsTown(t, seed)
	c.town.ContentVersion = version
	g := c.town.Entities[guest]
	g.Irritated, g.IrritatedFade = 1, 6*60
	c.town.Entities[guest] = g
	irritated := map[int64][2]int{}
	for c.clock.Tick() < 660 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		irritated[c.clock.Tick()] = [2]int{c.town.Entities[guest].Irritated, c.town.Entities[clerk].Irritated}
	}
	return c, irritated
}

// In a version 47 town on seed 42, the two at the table pass the irritation
// back and forth until closing. Each time, the one who talks over lets off
// steam and the other is irritated in turn.
func TestIrritationPassesAroundTheTable(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	c, irritated := irritatedDay(t, tableTalkOverVersion, 42)
	over := tableTalkOvers(c)
	if len(over) < 2 {
		t.Fatal(over)
	}
	for i, e := range over {
		interrupter, yielded := e.ActorID, e.Payload.Dialogue.CutIn
		if i > 0 && interrupter == over[i-1].ActorID {
			t.Fatal("the same person talked over twice in a row", i)
		}
		if (interrupter != guest || yielded != clerk) && (interrupter != clerk || yielded != guest) {
			t.Fatal(e)
		}
		// Afterwards the one who yielded is irritated, and the interrupter has calmed.
		after := irritated[e.Tick]
		mine, theirs := after[0], after[1]
		if interrupter == clerk {
			mine, theirs = theirs, mine
		}
		if mine != 0 || theirs == 0 {
			t.Fatal(e.Tick, interrupter, after)
		}
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
}

// On seed 1 the clerk is introverted, so being talked over embarrasses them
// instead, and the irritation goes no further.
func TestAnIntrovertTalkedOverIsEmbarrassed(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 1)
	g := c.town.Entities[guest]
	g.Irritated, g.IrritatedFade = 1, 6*60
	c.town.Entities[guest] = g
	for c.clock.Tick() < 60 && len(tableTalkOvers(c)) == 0 {
		c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{}))
	}
	if k := c.town.Entities[clerk]; k.Embarrassed != 1 || k.Irritated != 0 {
		t.Fatal(k.Embarrassed, k.Irritated)
	}
	waitUntilTick(t, c, 60)
	over := tableTalkOvers(c)
	if len(over) != 1 || over[0].ActorID != guest || over[0].Payload.Dialogue.CutIn != clerk {
		t.Fatal(over)
	}
	if k, g := c.town.Entities[clerk], c.town.Entities[guest]; k.Irritated != 0 || g.Irritated != 0 {
		t.Fatal(k.Irritated, g.Irritated)
	}
}

// From version 48, being talked over by someone you know takes 8 to irritate.
// On seed 42 the guest (7) isn't irritated when the clerk talks over them at
// 13:35, so the table settles instead of bickering until closing.
func TestTheTableSettles(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	c, irritated := irritatedDay(t, calmerTalkOverVersion, 42)
	over := tableTalkOvers(c)
	if len(over) != 2 || over[0].Tick != 335 || over[0].ActorID != guest || over[1].Tick != 395 || over[1].ActorID != clerk {
		t.Fatal(over)
	}
	for tick := int64(395); tick < 660; tick++ {
		if irritated[tick] != [2]int{} {
			t.Fatal("still irritated at", tick, irritated[tick])
		}
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
	b := c.town
	if b.irritatedFrom(guest, clerk) != talkOverLevel || b.irritatedFrom(guest, "town/player") != 6 {
		t.Fatal(b.irritatedFrom(guest, clerk), b.irritatedFrom(guest, "town/player"))
	}
	// Letting off steam halves the time left on what remains.
	g := b.Entities[guest]
	g.Irritated, g.IrritatedFade = 2, 300
	b.Entities[guest] = g
	b.letOffSteam(guest)
	if g := b.Entities[guest]; g.Irritated != 1 || g.IrritatedFade != 150 {
		t.Fatal(g.Irritated, g.IrritatedFade)
	}
	b.ContentVersion = tableTalkOverVersion
	if b.irritatedFrom(guest, clerk) != 6 {
		t.Fatal("a version 47 town went easier on companions")
	}
}
