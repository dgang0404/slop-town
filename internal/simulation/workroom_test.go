// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strconv"
	"testing"
)

func TestWorkroomRoundTripAcrossSeeds(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	for seed := int64(0); seed < 100; seed++ {
		c, err := townCatalog(TownSetup{Workroom: true}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		i := 0
		act := func(kind ActionKind, args ActionArgs) {
			t.Helper()
			i++
			r := c.Submit(player, spatialProposal(c, strconv.Itoa(i), kind, args))
			if r.Status != "accepted" {
				t.Fatalf("seed %d, %s: %v", seed, kind, r)
			}
		}
		walk := func(dir Direction) { act(ActionMove, ActionArgs{Direction: dir}) }
		toward, back := South, North
		if c.town.Entities["town/door"].Placement.Cell.Y == 2 {
			toward, back = North, South
		}
		act(ActionOpen, ActionArgs{Target: "town/door"})
		for range 3 {
			walk(East)
		}
		view, err := c.Scene(player)
		if err != nil || view.hasTarget("town/workbench") {
			t.Fatalf("seed %d: closed room leaked", seed)
		}
		act(ActionOpen, ActionArgs{Target: "town/workroom-door"})
		walk(toward)
		walk(toward)
		view, err = c.Scene(player)
		if err != nil || view.Self.Place != InWorkroom || !view.hasTarget("town/workbench") {
			t.Fatal(seed, view, err)
		}
		act(ActionClose, ActionArgs{Target: "town/workroom-door"})
		act(ActionOpen, ActionArgs{Target: "town/workbench"})
		act(ActionRest, ActionArgs{})
		act(ActionOpen, ActionArgs{Target: "town/workroom-door"})
		walk(back)
		walk(back)
		for range 3 {
			walk(West)
		}
		view, err = c.Scene(player)
		if err != nil || view.Self.Place != OnStreet {
			t.Fatal(seed, err)
		}
	}
}

func TestWorkroomRoundLeavesOtherItemsInPlace(t *testing.T) {
	t.Parallel()
	scope := Scope{"town", "main"}
	c, err := townCatalog(TownSetup{Workroom: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	baker := b.Entities["town/baker"]
	baker.Placement = b.Entities["town/workroom-door"].Placement
	b.Entities["town/baker"] = baker
	drawer := b.Entities["town/workbench"]
	drawer.Open = true
	b.Entities["town/workbench"] = drawer
	spoon := b.Entities["town/object-2"]
	spoon.Placement = Placement{HolderID: "town/workbench"}
	b.Entities["town/object-2"] = spoon
	if action := b.workroomRound(scope, "town/baker", "town/door", c.clock); action.kind != "" {
		t.Fatal(action)
	}
}

func TestBakerUsesSupplyToolAfterCollection(t *testing.T) {
	t.Parallel()
	scope := Scope{"town", "main"}
	c, err := townCatalog(TownSetup{PreviousPracticeStaff: true, Workroom: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.clock.Advance(25); err != nil {
		t.Fatal(err)
	}
	b := c.town
	const baker, drawer = "town/baker", "town/workbench"
	toolID := b.Entities["town/order"].RequestedItem
	tool := b.Entities[toolID]
	tool.Placement = Placement{HolderID: baker}
	b.Entities[toolID] = tool
	bakerEnt := b.Entities[baker]
	bakerEnt.Placement = Placement{Cell: b.workbenchStation("town/")}
	b.Entities[baker] = bakerEnt
	b.Entities[drawer] = func() SpatialEntity {
		d := b.Entities[drawer]
		d.Open = true
		return d
	}()
	effect := b.workroomRound(scope, baker, "town/door", c.clock)
	if effect.kind != "workroom_tool_used" {
		t.Fatal(effect)
	}
	bakerEnt.WorkroomToolUseTick = c.clock.Tick()
	b.Entities[baker] = bakerEnt
	effect = b.workroomRound(scope, baker, "town/door", c.clock)
	if effect.kind != "item_put" || effect.entity.Placement.HolderID != drawer {
		t.Fatal(effect)
	}
}

func TestBakerAnswersFromOwnKnowledge(t *testing.T) {
	t.Parallel()
	scope := Scope{"town", "main"}
	c, err := townCatalog(TownSetup{PreviousPracticeStaff: true, Workroom: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	const baker, player, drawer = "town/baker", "town/player", "town/workbench"
	actor := b.Entities[player]
	actor.Placement = b.Entities[baker].Placement
	b.Entities[player] = actor
	view, err := b.Observe(scope, player)
	if err != nil {
		t.Fatal(err)
	}
	line := SpeechLine{Topic: "workroom", Intent: "ask_supplies", Tone: "curious"}
	ask := func() string {
		t.Helper()
		effect, fail := b.speak(view, baker, line)
		if fail != nil {
			t.Fatal(fail)
		}
		return effect.payload.Dialogue.Reply
	}
	toolID := b.Entities["town/order"].RequestedItem
	tool := b.Entities[toolID]
	before := ask()
	tool.Placement = Placement{HolderID: drawer}
	b.Entities[toolID] = tool
	if got := ask(); got != before {
		t.Fatal("unseen delivery changed the answer", got)
	}
	tool.Placement = Placement{HolderID: baker}
	b.Entities[toolID] = tool
	collected := ask()
	if collected != "I have the dough scraper I need for the workroom." {
		t.Fatal(collected)
	}
	b.Notebooks = map[string][]NotebookEntry{baker: {{Subject: "town/porter", Action: ActionPut, Target: toolID, Container: drawer}}}
	if got := ask(); got != collected {
		t.Fatal("credited wrong speaker", got)
	}
	b.Notebooks[baker][0].Subject = player
	if got := ask(); got != collected+" I saw you put it in the drawer. Thank you." {
		t.Fatal(got)
	}
	b.ContentVersion = workroomRoundsVersion
	if _, fail := b.speak(view, baker, line); fail == nil {
		t.Fatal("old timeline accepted new line")
	}
}

func TestHelperGreetingRequiresRecognitionAndWitnessedDelivery(t *testing.T) {
	t.Parallel()
	scope := Scope{"town", "main"}
	c, err := townCatalog(TownSetup{PreviousPracticeStaff: true, Workroom: true}).NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	const baker, helper = "town/baker", "town/porter"
	toolID := b.Entities["town/order"].RequestedItem
	tool := b.Entities[toolID]
	intro := NotebookEntry{Action: ActionIntroduce, Subject: helper, Target: baker}
	sight := NotebookEntry{Action: ActionPut, Subject: helper, Target: toolID, Container: "town/workbench"}
	view, err := b.Observe(scope, baker)
	if err != nil {
		t.Fatal(err)
	}
	greet := func(want bool) {
		t.Helper()
		reply := b.answer(helper, view, DialogueChoice{Line: SpeechLine{Intent: "greet"}, Words: "Hello."})
		if (reply.Number != "") != want {
			t.Fatal(reply)
		}
	}
	b.Notebooks = map[string][]NotebookEntry{baker: {intro, sight}}
	greet(false)
	tool.Placement = Placement{HolderID: baker}
	b.Entities[toolID] = tool
	b.Notebooks[baker] = []NotebookEntry{sight}
	greet(false)
	b.Notebooks[baker] = []NotebookEntry{intro}
	greet(false)
	b.Notebooks[baker] = append(b.Notebooks[baker], sight)
	greet(true)
	b.ContentVersion = supplyQuestionVersion
	greet(false)
	b.ContentVersion = helperGreetingVersion
	b.Contacts = []sharedContact{{Owner: helper, Person: baker, Number: "201"}}
	greet(false)
}
