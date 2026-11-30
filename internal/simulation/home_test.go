// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

func goHome(t *testing.T, c *Coordinator, action ActionKind) Result {
	t.Helper()
	homeRequests++
	return c.Submit("bakery/player", spatialProposal(c, fmt.Sprint(action, homeRequests), action, ActionArgs{}))
}

var homeRequests int

// On medium the player has an apartment of their own. They go home from the
// street and out again. Inside, they see their own room and nothing outside,
// and nobody outside sees them.
func TestThePlayerGoesHomeToTheirApartment(t *testing.T) {
	const player, porter = "bakery/player", "bakery/porter"
	c := townOn(t, Medium, true)
	b := c.bakery
	if b.Home == nil || b.Home.Kind != apartmentHome || b.Home.Owner != player {
		t.Fatal(b.Home)
	}
	start := b.Entities[player].Placement.Cell
	if r := goHome(t, c, ActionGoHome); r.Status != "accepted" || r.Message != goHomeMessage {
		t.Fatal(r)
	}
	b = c.bakery
	scene, err := c.Scene(player)
	if err != nil || scene.Self.Place != InApartment || !strings.HasPrefix(scene.Text, "You are in your apartment.\nYou see the closed cupboard") ||
		strings.Contains(scene.Text, "porter") || strings.Contains(scene.Text, "baker") {
		t.Fatal(scene.Text, err)
	}
	outside, _ := b.Observe(Scope{"bakery", "main"}, porter)
	if outside.hasTarget(player) {
		t.Fatal("the porter can see into the apartment")
	}
	// Nothing said on the street carries indoors.
	if b.soundReaches(start, b.Home.Entry, 99) {
		t.Fatal("sound reached the apartment")
	}
	if r := goHome(t, c, ActionGoHome); r.Status == "accepted" {
		t.Fatal("went home twice", r)
	}
	if err := c.bakery.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != goOutMessage {
		t.Fatal(r)
	}
	if at := c.bakery.Entities[player].Placement.Cell; at != start {
		t.Fatal("came out somewhere else", at, start)
	}
	if r := goHome(t, c, ActionGoOut); r.Status == "accepted" {
		t.Fatal("went out from the street", r)
	}
}

// Home is reached from the street, and only its owner can go there.
func TestOnlyTheOwnerGoesHomeFromTheStreet(t *testing.T) {
	c := townOn(t, Medium, false)
	b := c.bakery
	view, _ := b.Observe(Scope{"bakery", "main"}, "bakery/porter")
	if _, failure := b.planSpatial(view, Proposal{Action: ActionGoHome}); failure == nil || failure.message != "You have no home to go to here." {
		t.Fatal("the porter went to the player's home", failure)
	}
	p := b.Entities["bakery/player"]
	p.Placement.Cell = b.Entities["bakery/baker"].Placement.Cell
	b.Entities["bakery/player"] = p
	view, _ = b.Observe(Scope{"bakery", "main"}, "bakery/player")
	if _, failure := b.planSpatial(view, Proposal{Action: ActionGoHome}); failure == nil || failure.message != "Go out to the street first." {
		t.Fatal("went home from inside the bakery", failure)
	}
}

// The apartment is medium's and the van is hard's. Easy and super hard have
// no home yet, and a home on the wrong level or in the wrong place is
// rejected.
func TestEachLevelHasItsOwnHome(t *testing.T) {
	for level, kind := range map[string]string{Medium: apartmentHome, Hard: vanHome} {
		b := townOn(t, level, true).bakery
		if b.Home == nil || b.Home.Kind != kind || b.Home.FloorID != "bakery/"+kind {
			t.Fatal(level, b.Home)
		}
	}
	for _, level := range []string{Easy, SuperHard, SuperHard30} {
		if b := townOn(t, level, true).bakery; b.Home != nil {
			t.Fatal(level, "has a home")
		}
	}
	b := townOn(t, Medium, true).bakery
	b.Difficulty = Hard
	if b.Validate() == nil {
		t.Fatal("accepted an apartment on hard")
	}
	b = townOn(t, Hard, true).bakery
	b.Difficulty = ""
	if b.Validate() == nil {
		t.Fatal("accepted a van on medium")
	}
	b = townOn(t, Medium, true).bakery
	b.Home.Entry.X = 0
	if b.Validate() == nil {
		t.Fatal("accepted an entry in the wall")
	}
}

// On hard the player lives in a van: two squares with a storage box at the
// back, as private as the apartment.
func TestThePlayerLivesInAVanOnHard(t *testing.T) {
	const player, porter = "bakery/player", "bakery/porter"
	c := townOn(t, Hard, true)
	start := c.bakery.Entities[player].Placement.Cell
	if r := goHome(t, c, ActionGoHome); r.Status != "accepted" || r.Message != "You climb into your van." {
		t.Fatal(r)
	}
	scene, err := c.Scene(player)
	if err != nil || scene.Self.Place != InVan || !strings.HasPrefix(scene.Text, "You are in your van.\nYou see the closed storage box to the east.") {
		t.Fatal(scene.Text, err)
	}
	if view, _ := c.bakery.Observe(Scope{"bakery", "main"}, porter); view.hasTarget(player) {
		t.Fatal("the porter can see into the van")
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	if r := goHome(t, c, ActionGoOut); r.Status != "accepted" || r.Message != "You climb out onto the street." || c.bakery.Entities[player].Placement.Cell != start {
		t.Fatal(r)
	}
}
