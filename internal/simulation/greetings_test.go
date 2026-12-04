// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"slices"
	"strings"
	"testing"
)

func TestFamiliarGreetingsAreConversation(t *testing.T) {
	c, err := (BakerySetup{Practice: true, SecondTable: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, Town: TownVillage, Difficulty: Easy}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	porter := c.bakery.firstWorker("porter")
	for _, request := range []string{"hello", "hello-again"} {
		moveTo(c.bakery, player, c.bakery.Entities[porter].Placement)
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
	moveTo(c.bakery, player, c.bakery.Entities[porter].Placement)
	options, err := c.AvailableActions(player)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(options, ActionOption{ActionGreet, ActionArgs{Target: "porter"}}) {
		t.Fatal("quick greeting was not offered", options)
	}
	if slices.Contains(options, ActionOption{ActionIntroduce, ActionArgs{Target: "porter"}}) {
		t.Fatal("offered an introduction to a familiar person")
	}
	if !restores(t, c.bakery, c) {
		t.Fatal(c.bakery.Validate())
	}
}

func TestGreetingsDoNotForceReciprocalIntroductions(t *testing.T) {
	const guest = "bakery/guest"
	c := townWith(t, 42, TownVillage, 0, 0, nil)
	for i, request := range []string{"first", "again"} {
		moveTo(c.bakery, player, c.bakery.Entities[guest].Placement)
		r := c.Submit(player, spatialProposal(c, request, ActionGreet, ActionArgs{Target: guest}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		if (i == 0) != strings.Contains(r.Message, "introduce yourself") {
			t.Fatal(request, r.Message)
		}
		if c.bakery.recognizes(player, guest) || !c.bakery.recognizes(guest, player) {
			t.Fatal("recognition became mutual")
		}
	}
	moveTo(c.bakery, guest, c.bakery.Entities[player].Placement)
	if r := c.Submit(guest, spatialProposal(c, "resident-hello", ActionGreet, ActionArgs{Target: player})); r.Status != "accepted" || !strings.Contains(r.Message, "You say, “Hello.”") {
		t.Fatal(r)
	}
	if c.bakery.recognizes(player, guest) {
		t.Fatal("the resident's hello introduced them")
	}
	// A separate, deliberate introduction is still how recognition returns.
	moveTo(c.bakery, guest, c.bakery.Entities[player].Placement)
	if r := c.Submit(guest, spatialProposal(c, "resident-introduction", ActionIntroduce, ActionArgs{Target: player})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if !c.bakery.recognizes(player, guest) {
		t.Fatal("the returned introduction was lost")
	}
}

func TestGreetingsValidateVisibleReachableActors(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, 0, nil)
	for _, args := range []ActionArgs{
		{}, {Target: "bakery/door"}, {Target: "absent"},
		{Target: c.bakery.firstWorker("porter"), Speech: greetingLine},
	} {
		if r := submitUnchanged(t, c, player, spatialProposal(c, "bad-greeting", ActionGreet, args)); r.Status != "rejected" {
			t.Fatal(r)
		}
	}
	const guest = "bakery/guest"
	moveTo(c.bakery, guest, Placement{Cell: c.bakery.streetEnd()})
	if r := submitUnchanged(t, c, player, spatialProposal(c, "too-far", ActionGreet, ActionArgs{Target: guest})); r.Status != "rejected" {
		t.Fatal(r)
	}
	c.bakery.ContentVersion = greetingsVersion - 1
	if r := submitUnchanged(t, c, player, spatialProposal(c, "old-greeting", ActionGreet, ActionArgs{Target: c.bakery.firstWorker("porter")})); r.Status != "rejected" || r.Code != "action_unavailable" {
		t.Fatal(r)
	}
}

func TestQuickGreetingDoesNotChooseSympathy(t *testing.T) {
	c, found := untilFound(t, 28)
	if !found {
		t.Fatal("no bereaved household")
	}
	b := c.bakery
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
	c := townWith(t, 42, TownVillage, 0, 0, nil)
	const guest, clerk = "bakery/guest", "bakery/clerk"
	if c.bakery.recognizes(guest, clerk) || !c.bakery.familiar(guest, clerk) {
		t.Fatal("expected starting companions")
	}
	moveTo(c.bakery, guest, c.bakery.Entities[clerk].Placement)
	if r := c.Submit(guest, spatialProposal(c, "companion-hello", ActionGreet, ActionArgs{Target: clerk})); r.Status != "accepted" || !strings.Contains(r.Message, "You say, “Hello.”") {
		t.Fatal(r)
	}
	for _, e := range c.History() {
		if e.ActorID == guest && e.Kind == "actor_introduced" {
			t.Fatal("introduced existing companions")
		}
	}
	moveTo(c.bakery, guest, c.bakery.Entities[clerk].Placement)
	if r := submitUnchanged(t, c, guest, spatialProposal(c, "redundant-introduction", ActionIntroduce, ActionArgs{Target: clerk})); r.Status != "rejected" {
		t.Fatal(r)
	}
}
