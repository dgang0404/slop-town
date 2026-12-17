// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// In a town of several streets a look names the street, every front door's
// name is its own, and from inside a shop “go home” steps out first.
func TestBusyStreetWalks(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	if !b.WalksBriefly() {
		t.Fatal("no side streets in a large town")
	}
	obs, err := b.Observe(c.scope, "town/player")
	street := b.StreetName() // The player starts on their workplace's street, the main one or one off it.
	if s := b.sideStreetOn(b.Entities["town/player"].Placement.Cell.FloorID); s != nil {
		street = b.sideStreetName(s.Name)
	}
	if err != nil || !strings.HasPrefix(obs.Text, "You are on "+street+".") {
		t.Fatal(err, obs.Text)
	}
	names := map[string]bool{}
	for i := range b.Homes {
		name := b.Entities[b.Homes[i].Door].Name
		if names[name] {
			t.Fatalf("two doors called %q", name)
		}
		names[name] = true
	}
	var shop *Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.FloorID != b.FloorID && b.sideStreetOn(bz.Outside.FloorID) != nil {
			shop = bz
			break
		}
	}
	if shop == nil {
		t.Fatal("no shop on a side street")
	}
	player := b.Entities["town/player"]
	player.Placement.Cell = shop.Entry
	b.Entities["town/player"] = player
	r := c.Submit("town/player", spatialProposal(c, "home", ActionGoHome, ActionArgs{}))
	if r.Status != "accepted" || c.town.Entities["town/player"].Placement.Cell != shop.Outside {
		t.Fatal(r.Status, r.Message)
	}
}
