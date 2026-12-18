// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// A town too big for one street has side streets branching off it, each
// named, numbered and lived on; people walk between them, and nobody sees
// from one street into another. A town that fits on one street keeps it.
func TestSideStreets(t *testing.T) {
	t.Parallel()
	if v := townOf(t, 42, TownVillage, 0, nil).town; len(v.SideStreets) != 0 {
		t.Fatal("a village got side streets")
	}
	c := townWith(t, 42, TownCustom, 100, -1, nil)
	b := c.town
	if len(b.SideStreets) == 0 || b.streetRows() != mainStreetRows || len(b.Cells) != b.streetPlan(b.streetStations()).height {
		t.Fatal("a town of 100 has no side streets:", len(b.SideStreets), len(b.Cells))
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	onSide := map[string]int{}
	addresses := map[string]bool{}
	for _, h := range b.Homes {
		if s := b.sideStreetOn(h.Outside.FloorID); s != nil {
			onSide[s.FloorID]++
		}
		a := b.Address(h.Owner)
		if a == "" || addresses[a] {
			t.Fatal("a missing or shared address:", a)
		}
		addresses[a] = true
	}
	if len(onSide) != len(b.SideStreets) {
		t.Fatal("a side street nobody lives on:", onSide)
	}
	// Someone on a side street sees along it, but not the main street.
	s := &b.SideStreets[0]
	var home *Home
	for i := range b.Homes {
		if b.Homes[i].Outside.FloorID == s.FloorID {
			home = &b.Homes[i]
			break
		}
	}
	moveTo(b, player, Placement{Cell: home.Outside})
	view, err := b.Observe(c.scope, player)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(view.Text, b.Entities[home.Door].Name) || strings.Contains(view.Text, "workplace") {
		t.Fatalf("the view from a side street: %q", view.Text)
	}
	// From there the player can set off for a business.
	if _, fail := b.enterBusiness(player, b.Entities[player], &b.Businesses[0]); fail != nil && fail.code == "action_unavailable" {
		t.Fatal("can't set off for a business from a side street")
	}
	// From there the player can walk to the workplace's door, across the
	// junction, and go in (workplace_floor.go).
	route := 0
	doorstep := b.workplaceDoorstep()
	for ; route < 200 && b.Entities[player].Placement.Cell != doorstep; route++ {
		at := b.Entities[player].Placement.Cell
		_, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == doorstep })
		if !ok {
			t.Fatal("no way to the workplace from", at)
		}
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("walk-", route), ActionMove, ActionArgs{Direction: dir}))
		if r.Status != "accepted" {
			t.Fatal(r, at, dir, s.Corner, s.mouth(), len(s.Cells[1]))
		}
		b = c.town
	}
	if route == 200 {
		t.Fatal("the walk to the workplace never arrived")
	}
	if r := c.Submit(player, spatialProposal(c, "in", ActionGoInto, ActionArgs{Target: b.InteriorID})); r.Status != "accepted" || !c.town.inPlace(c.town.Entities[player].Placement.Cell, b.InteriorID) {
		t.Fatal("didn't go into the workplace", r)
	}
	b = c.town
	if !restores(t, b, c) {
		t.Fatal("doesn't restore", b.Validate())
	}
}

// The big sizes (version 260): a large town has 150 to 200 people and a
// city 250 to 420, each with side streets, shops staffed and an opening
// that names only a few of them.
func TestTheBigSizes(t *testing.T) {
	t.Parallel()
	for _, size := range []string{TownLarge, TownCity} {
		if got, _, err := ParseTown(size); got != size || err != nil {
			t.Fatal(size, got, err)
		}
		c := townWith(t, 42, size, 0, -1, nil)
		b := c.town
		least, most := populationRange(size)
		if b.Population < least || b.Population > most || len(b.SideStreets) < 3 || !b.bigTown() {
			t.Fatal(size, b.Population, len(b.SideStreets))
		}
		if err := b.Validate(); err != nil {
			t.Fatal(size, err)
		}
		for _, s := range b.SideStreets {
			if b.sideStreetName(s.Name) == "" || strings.HasPrefix(b.sideStreetName(s.Name), "Back ") {
				t.Fatal(size, "a side street named", s.Name)
			}
		}
		opening := strings.Join(c.Preview(), "\n")
		if !strings.Contains(opening, "other places of business, among them") || strings.Contains(opening, " a o") || strings.Count(opening, ", the ") > 6 {
			t.Fatal(opening)
		}
		if r := b.Balance(); r.Working < r.GrownUps*2/3-2 || r.Unstaffed != 0 || r.EmptyHomes != 0 {
			t.Fatalf("%s %+v", size, r)
		}
		if !restores(t, b, c) {
			t.Fatal(size, "doesn't restore")
		}
	}
	if _, _, err := ParseTown("421"); err == nil {
		t.Fatal("a town of 421")
	}
}
