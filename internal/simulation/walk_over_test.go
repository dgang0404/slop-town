// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestOutOfReachSaysWalkOver(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	player, guest := b.playerID(), "town/guest"
	p := b.Entities[player]
	g := b.Entities[guest]
	p.Placement.Cell = g.Placement.Cell
	p.Placement.Cell.X += 4
	b.Entities[player] = p
	view := Observation{ObserverID: player, Targets: []ObservedTarget{{Ref: guest, Name: "guest"}}}
	if got := b.walkOverFirst(view, guest).message; got != "You'd need to walk over to the guest first." {
		t.Fatalf("out of reach: %q", got)
	}
	if b.Phrases["fail-walk-over-first"] == "" {
		t.Fatal("walk-over phrase not loaded from the catalog")
	}
	if got := b.walkOverFirst(Observation{ObserverID: player}, guest).message; got != "You can't reach that target." {
		t.Fatalf("out of sight changed: %q", got)
	}
	b.ContentVersion = walkOverVersion - 1
	if got := b.walkOverFirst(view, guest).message; got != "You can't reach that target." {
		t.Fatalf("older town changed: %q", got)
	}
}
