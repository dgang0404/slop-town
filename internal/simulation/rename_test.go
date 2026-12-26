// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A new name at the town hall, for a small fee that goes to the council;
// not elsewhere, not a name someone has, not a name that isn't one, and not
// without the fee (rename.go; owner, 26 December 2026).
func TestANewNameAtTheCouncil(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	hall := b.hall()
	if hall == nil {
		t.Skip("no town hall")
	}
	at := tickAt(2, 11*60)
	c.clock.tick, b.now = at, at
	me := b.playerID()
	fee := b.NameFee()
	withTraits(b, me, func(e *SpatialEntity) { e.Money, e.Asleep, e.WakeAt = fee+10, false, 0 })
	n := 0
	try := func(name string) Result {
		n++
		return c.Submit(me, spatialProposal(c, "rename-"+string(rune('a'+n)), ActionRename, ActionArgs{Body: name}))
	}
	moveTo(b, me, Placement{Cell: b.Entities[me].Placement.Cell}) // Wherever they woke.
	if b.AtNameDesk(me) || try("Rowan Ashby").Status == "accepted" {
		t.Fatal("a new name away from the hall")
	}
	moveTo(b, me, Placement{Cell: hall.Entry})
	if !b.AtNameDesk(me) {
		t.Fatal("not at the desk in the open hall")
	}
	var other string
	for _, id := range b.sortedActors() {
		if id != me {
			other = b.ownName(id)
			break
		}
	}
	for _, bad := range []string{"R2-D2", "-Rowan", "Rowan 7", "", other, b.ownName(me)} {
		if r := try(bad); r.Status == "accepted" {
			t.Fatal("took the name", bad)
		}
	}
	total := b.moneyTotal()
	if r := try("Rowan   O’Brien-Ashby"); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.town // Each turn makes the town anew.
	e := b.Entities[me]
	if e.IdentityName != "Rowan O’Brien-Ashby" || e.Money != 10 || b.moneyTotal() != total { // The fee goes to the council, none lost.
		t.Fatal(e.IdentityName, e.Money, b.moneyTotal(), total)
	}
	if !restores(t, b, c) {
		t.Fatal("not saved")
	}
	withTraits(b, me, func(e *SpatialEntity) { e.Money = fee - 1 })
	if fee > 0 && try("Rowan Ashby").Status == "accepted" {
		t.Fatal("a new name without the fee")
	}
}
