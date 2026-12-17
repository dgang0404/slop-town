// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func TestFamiliarGreetingsAreConversation(t *testing.T) {
	t.Parallel()
	c, err := townCatalog(TownSetup{Town: TownVillage, Difficulty: Easy}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	porter := c.town.firstWorker("porter")
	for _, request := range []string{"hello", "hello-again"} {
		moveTo(c.town, player, c.town.Entities[porter].Placement)
		r := c.Submit(player, spatialProposal(c, request, ActionGreet, ActionArgs{Target: porter}))
		if r.Status != "accepted" || !strings.Contains(r.Message, "You say, “Hello.”") || strings.Contains(r.Message, "introduce") {
			t.Fatal(r)
		}
	}
	for _, e := range c.History() {
		if e.ActorID == player && e.Kind == "actor_introduced" {
			t.Fatal("a familiar greeting introduced the player", e)
		}
	}
	pages, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		if page.IntroducedTo.Ref != "" {
			t.Fatal("a greeting added a meeting", page)
		}
	}
	moveTo(c.town, player, c.town.Entities[porter].Placement)
	options, err := c.AvailableActions(player)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(options, ActionOption{ActionGreet, ActionArgs{Target: c.town.Entities[porter].Name}}) {
		t.Fatal("quick greeting was not offered", options)
	}
	if slices.Contains(options, ActionOption{ActionIntroduce, ActionArgs{Target: c.town.Entities[porter].Name}}) {
		t.Fatal("offered an introduction to a familiar person")
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
}

func TestGreetingsDoNotForceReciprocalIntroductions(t *testing.T) {
	t.Parallel()
	const guest = "town/guest"
	c := townWith(t, 42, TownVillage, 0, 0, nil)
	for i, request := range []string{"first", "again"} {
		moveTo(c.town, player, c.town.Entities[guest].Placement)
		r := c.Submit(player, spatialProposal(c, request, ActionGreet, ActionArgs{Target: guest}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		if (i == 0) != strings.Contains(r.Message, "introduce yourself") {
			t.Fatal(request, r.Message)
		}
		if c.town.recognizes(player, guest) || !c.town.recognizes(guest, player) {
			t.Fatal("recognition became mutual")
		}
	}
	moveTo(c.town, guest, c.town.Entities[player].Placement)
	if r := c.Submit(guest, spatialProposal(c, "resident-hello", ActionGreet, ActionArgs{Target: player})); r.Status != "accepted" || !strings.Contains(r.Message, "You say, “Hello.”") {
		t.Fatal(r)
	}
	if c.town.recognizes(player, guest) {
		t.Fatal("the resident's hello introduced them")
	}
	// A separate, deliberate introduction is still how recognition returns.
	moveTo(c.town, guest, c.town.Entities[player].Placement)
	if r := c.Submit(guest, spatialProposal(c, "resident-introduction", ActionIntroduce, ActionArgs{Target: player})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if !c.town.recognizes(player, guest) {
		t.Fatal("the returned introduction was lost")
	}
}

func TestGreetingsValidateVisibleReachableActors(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, 0, nil)
	for _, args := range []ActionArgs{
		{}, {Target: "town/door"}, {Target: "absent"},
		{Target: c.town.firstWorker("porter"), Speech: greetingLine},
	} {
		if r := submitUnchanged(t, c, player, spatialProposal(c, "bad-greeting", ActionGreet, args)); r.Status != "rejected" {
			t.Fatal(r)
		}
	}
	const guest = "town/guest"
	far := Placement{Cell: c.town.streetEnd()} // Whichever end is out of reach of the workplace's doorstep.
	if at := c.town.Entities[player].Placement.Cell; manhattanDistance(at, far.Cell) < 4 {
		far = c.town.Entities[guest].Placement
	}
	moveTo(c.town, guest, far)
	if r := submitUnchanged(t, c, player, spatialProposal(c, "too-far", ActionGreet, ActionArgs{Target: guest})); r.Status != "rejected" {
		t.Fatal(r)
	}

}

func TestQuickGreetingDoesNotChooseSympathy(t *testing.T) {
	t.Parallel()
	c, found := untilFound(t, 28)
	if !found {
		t.Fatal("no bereaved household")
	}
	b := c.town
	b.Difficulty = Easy
	b.startKnown()
	for _, id := range b.sortedActors() {
		if b.mourns(id) == "" || !b.Entities[id].aware() {
			continue
		}
		moveTo(b, player, b.Entities[id].Placement)
		if r := c.Submit(player, spatialProposal(c, "plain-hello", ActionGreet, ActionArgs{Target: id})); r.Status != "accepted" || !strings.Contains(r.Message, "You say, “Hello.”") || strings.Contains(r.Message, "You say, “I'm so sorry") {
			t.Fatal(r)
		}
		return
	}
	t.Fatal("no mourner to greet")
}

func TestCompanionsGreetWithoutIntroducingThemselves(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, 0, nil)
	const guest, clerk = "town/guest", "town/clerk"
	if c.town.recognizes(guest, clerk) || !c.town.familiar(guest, clerk) {
		t.Fatal("expected starting companions")
	}
	moveTo(c.town, guest, c.town.Entities[clerk].Placement)
	if r := c.Submit(guest, spatialProposal(c, "companion-hello", ActionGreet, ActionArgs{Target: clerk})); r.Status != "accepted" || !strings.Contains(r.Message, "You say, “Hello.”") {
		t.Fatal(r)
	}
	for _, e := range c.History() {
		if e.ActorID == guest && e.Kind == "actor_introduced" {
			t.Fatal("introduced existing companions")
		}
	}
	moveTo(c.town, guest, c.town.Entities[clerk].Placement)
	if r := submitUnchanged(t, c, guest, spatialProposal(c, "redundant-introduction", ActionIntroduce, ActionArgs{Target: clerk})); r.Status != "rejected" {
		t.Fatal(r)
	}
}
