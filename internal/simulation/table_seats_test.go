// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"testing"
)

// People at the second table show as sitting at the table; someone sitting
// elsewhere is just sitting.
func TestPeopleAtTheTableShowIt(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	prefix := url.PathEscape(b.WorldID) + "/"
	clerk, guest := b.Entities[prefix+"clerk"], b.Entities[prefix+"guest"]
	if !clerk.Seated || !b.atTheTable(clerk) || !b.atTheTable(guest) {
		t.Fatal("the table's people aren't at the table")
	}
	if label, _, state := b.catalogEntityAppearance(clerk, true); label != clerk.Name+" sitting at the table" || state != "sitting at the table" {
		t.Fatal(label, state)
	}
	elsewhere := clerk
	elsewhere.Placement.Cell.X++
	if b.atTheTable(elsewhere) {
		t.Fatal("sitting elsewhere counted as at the table")
	}
	if _, _, state := b.catalogEntityAppearance(elsewhere, true); state != "sitting" {
		t.Fatal(state)
	}
	standing := clerk
	standing.Seated = false
	if b.atTheTable(standing) {
		t.Fatal("standing at the table counted as sitting at it")
	}

}

// The two at the table keep it until a time of their own each afternoon, then
// go home, and are back the next morning (docs/plans/full-town-cleanup.md,
// step 3, part 2).
func TestTheTableEmptiesInTheAfternoon(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town // Read again after each wait: the coordinator keeps a new copy.
	prefix := url.PathEscape(b.WorldID) + "/"
	left := map[string]int64{}
	for _, role := range tableRoles {
		id := prefix + role
		for tick := int64(0); tick < minutesPerDay; tick++ {
			if b.tableDayOver(id, tick) {
				left[role] = b.ClockMinute(tick)
				break
			}
		}
		if left[role] < tableLeavesFrom || left[role] >= tableLeavesFrom+tableLeavesRange {
			t.Fatal(role, "leaves at", left[role])
		}
	}
	t.Log("they leave the table at minutes", left)
	waitUntilTick(t, c, 12*60) // Seven in the evening.
	b = c.town
	for _, role := range tableRoles {
		if e := b.Entities[prefix+role]; b.atTheTable(e) || b.homeAt(e.Placement.Cell) != b.homeOf(prefix+role) {
			t.Fatal(role, "isn't home by evening", e.Placement)
		}
	}
	waitUntilTick(t, c, minutesPerDay+4*60) // Eleven the next morning.
	b = c.town
	for _, role := range tableRoles {
		if e := b.Entities[prefix+role]; !b.atTheTable(e) {
			t.Fatal(role, "isn't back at the table", e.Placement)
		}
	}
}

// Whoever sits at the table talks there: with the guest gone home, a
// townsperson who sat down talks with the clerk (step 3, part 2).
func TestAnyoneAtTheTableTalks(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	prefix := url.PathEscape(b.WorldID) + "/"
	spot, ok := b.tableSpot()
	if !ok {
		t.Fatal("no table")
	}
	guest := b.Entities[prefix+"guest"]
	guest.Placement, guest.Seated = Placement{Cell: b.homeOf(prefix + "guest").Outside}, false
	b.Entities[prefix+"guest"] = guest
	neighbour := b.TownsfolkID(1)
	n := b.Entities[neighbour]
	n.Placement, n.Seated = spot, true
	b.Entities[neighbour] = n
	first, second, ok := b.tablePair(Event{ActorID: b.playerID(), Tick: 5})
	if !ok || first != prefix+"clerk" || second != neighbour || !b.atTheTable(b.Entities[neighbour]) || b.atTheTable(b.Entities[prefix+"guest"]) {
		t.Fatal(first, second, ok)
	}
	talk := b.tableTalk(Event{Scope: Scope{"town", "main"}, ActorID: b.playerID(), Tick: 5})
	if talk.kind != "actors_conversed" || (talk.entityID != first && talk.entityID != second) {
		t.Fatal(talk.kind, talk.entityID)
	}
	t.Log(talk.entityID, "spoke to", talk.payload.Target, ":", talk.message)
}

// Townsfolk go to sit at the table for company, the outgoing for the street
// air too: on seed 42's village, someone sits down with the pair in the first
// three days (step 3, part 2).
func TestTownsfolkSitAtTheTable(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	sat := map[string]bool{}
	for tick := int64(1); tick < 3*minutesPerDay && len(sat) == 0; tick++ {
		waitUntilTick(t, c, tick)
		for _, id := range c.town.tableCircle() {
			if c.town.isTownsfolk(id) {
				sat[c.town.Entities[id].Name] = true
			}
		}
	}
	if len(sat) == 0 {
		t.Fatal("nobody sat at the table in three days")
	}
	t.Log("sat at the table by tick", c.clock.Tick(), sat)
}
