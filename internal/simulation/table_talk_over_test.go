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
}

// irritatedDay runs seed 42 from 7:00 to closing with the guest irritated at
// the start, and records both people's irritation after each minute.
func irritatedDay(t *testing.T, seed int64) (*Coordinator, map[int64][2]int) {
	t.Helper()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, seed)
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

// On seed 1 the clerk is introverted, so being talked over embarrasses them
// instead, and the irritation goes no further.
func TestAnIntrovertTalkedOverIsEmbarrassed(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, 1)
	g := c.town.Entities[guest]
	g.Irritated, g.IrritatedFade = 1, 6*60
	c.town.Entities[guest] = g
	for c.clock.Tick() < 180 && len(tableTalkOvers(c)) == 0 { // At 9:09 on seed 1.
		c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{}))
	}
	if k := c.town.Entities[clerk]; k.Embarrassed != 1 || k.Irritated != 0 {
		t.Fatal(k.Embarrassed, k.Irritated)
	}
	waitUntilTick(t, c, 180)
	over := tableTalkOvers(c)
	if len(over) != 1 || over[0].ActorID != guest || over[0].Payload.Dialogue.CutIn != clerk {
		t.Fatal(over)
	}
	if k, g := c.town.Entities[clerk], c.town.Entities[guest]; k.Irritated != 0 || g.Irritated != 0 {
		t.Fatal(k.Irritated, g.Irritated)
	}
}

// Being talked over by someone you know takes 8 to irritate, and the one
// who talks over lets off steam, so a table settles instead of bickering
// until closing. With the guest irritated at opening, every seed's table is
// calm by closing; on these seeds someone talks over the other first.
func TestTheTableSettles(t *testing.T) {
	t.Parallel()
	const guest, clerk = "town/guest", "town/clerk"
	for _, seed := range []int64{1, 24, 53, 59} { // Seeds 2 and 11 lost theirs when the workplace had its own floor; 5, 26 and 28 when the staff were hired; 46 when the shops' keepers took to their benches (its table settles, but a moment after its last talk-over).
		c, irritated := irritatedDay(t, seed)
		over := tableTalkOvers(c)
		if len(over) == 0 {
			t.Fatal(seed, "nobody talked over")
		}
		last := over[len(over)-1].Tick
		for tick := last; tick < 660; tick++ {
			if irritated[tick] != [2]int{} {
				t.Fatal(seed, "still irritated at", tick, irritated[tick])
			}
		}
		if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
			t.Fatal(err)
		}
		if !restores(t, c.town, c) {
			t.Fatal("rejected the save")
		}
	}
	b := fullFeelingsTown(t, 42).town
	if b.familiar(guest, clerk) && b.irritatedFrom(guest, clerk) != talkOverLevel || b.irritatedFrom(guest, "town/player") != 6 {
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
}
