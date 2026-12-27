// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// The two who keep the street's table don't ask each other the same stock
// question minute after minute.
func TestTheTableDoesntRepeatItself(t *testing.T) {
	t.Parallel()
	b := townWith(t, 2, TownTown, 0, -1, nil).town
	spot, ok := b.tableSpot()
	if !ok {
		t.Skip("no table in the street")
	}
	for _, role := range tableRoles {
		id := b.worldPrefix() + role
		e := b.Entities[id]
		e.Placement, e.Seated, e.Asleep, e.WakeAt, e.BusyWith, e.BusyUntil = spot, true, false, 0, "", 0
		b.Entities[id] = e
	}
	asked := 0
	const minutes = 6 * 60
	for m := range int64(minutes) {
		b.now = tickAt(2, 9*60) + m
		e := b.tableTalk(Event{Tick: b.now}, b.tables()[0])
		if e.payload.Dialogue.Statement.Topic == tableTopic && e.payload.Dialogue.Words == b.tableTalkQuestion() {
			asked++
		}
	}
	t.Log("asked", asked, "times in six hours")
	if asked == 0 || asked > minutes/20 {
		t.Error("asked", asked, "times")
	}
}
