// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func TestDiscreetTakeWitnesses(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	for _, who := range []string{"player", "baker"} {
		t.Run(who, func(t *testing.T) {
			// Two given people stand a step from the crate, and one far down the street.
			c, err := fullTown(TownSetup{Given: []GivenPerson{{Key: "near"}, {Key: "nearer"}, {Key: "far"}}}).NewCoordinator(Scope{"town", "main"}, 42)
			if err != nil {
				t.Fatal(err)
			}
			baker, porter, crate, spoon := workerID(t, c.town, 0), workerID(t, c.town, 1), c.town.supplyHolderID(), c.town.startingUtensilID()
			taker := player
			if who == "baker" {
				taker = baker
			}
			b := c.town
			door := b.Entities["town/door"]
			door.Open = true
			b.Entities["town/door"] = door
			box := b.Entities[crate]
			box.Open = true
			b.Entities[crate] = box
			at := box.Placement
			near := at
			near.Cell.X++
			for _, id := range []string{player, baker, porter} {
				moveTo(b, id, at)
			}
			moveTo(b, b.GivenID("near"), near)
			moveTo(b, b.GivenID("nearer"), near)
			far := at
			far.Cell.X, far.Cell.Y = 0, len(b.Cells)-1
			moveTo(b, b.GivenID("far"), far)
			if taker == baker {
				item := b.Entities[spoon]
				item.Placement = at
				b.Entities[spoon] = item
			}
			p := spatialProposal(c, "pickup", ActionDiscreetTake, ActionArgs{Target: spoon})
			start := len(c.History())
			r := c.Submit(taker, p)
			if r.Status != "accepted" || c.town.Entities[spoon].Placement != (Placement{HolderID: taker}) {
				t.Fatal(r)
			}
			var reach Event
			for _, e := range c.History()[start:] {
				if e.ActorID == taker && e.RequestID == p.RequestID {
					reach = e
				}
			}
			// Everyone in sight rolls once and keeps the whole reach or only a
			// hand's movement that names nobody; the taker, and anyone out of
			// sight, keep nothing.
			var saw []string
			for _, id := range []string{b.GivenID("near"), b.GivenID("nearer"), b.GivenID("far"), porter, baker, player} {
				e, found := c.town.firsthandAt(id, reach.Sequence)
				draws := c.clock.draws["perception/"+id]
				switch {
				case id == taker || id == b.GivenID("far"):
					if found || draws != 0 {
						t.Errorf("%s kept %+v with %d draws", id, e, draws)
					}
				case draws != 1:
					t.Errorf("%s rolled %d times", id, draws)
				case !found:
				case e.Action == ActionTake && e.Subject == taker && e.Target == spoon:
					saw = append(saw, id)
				case e.Action == SightHandMovement && e.Subject == "" && e.Target == "":
					saw = append(saw, id)
				default:
					t.Errorf("%s kept %+v", id, e)
				}
			}
			if len(saw) == 0 {
				t.Fatal("nobody beside the crate noticed anything")
			}
			e, _ := c.town.firsthandAt(saw[0], reach.Sequence)
			journal, err := c.Journal(saw[0])
			if err != nil || !slices.ContainsFunc(journal, func(page JournalEntry) bool { return slices.Contains(page.Witnessed, c.town.witnessedAction(e)) }) {
				t.Fatal(journal, err)
			}
			submitUnchanged(t, c, taker, p)
			// Even a saved partial account cannot carry a hidden identity.
			partial := NotebookEntry{Tick: reach.Tick, SourceSequence: reach.Sequence, Action: SightHandMovement}
			witness := b.GivenID("near")
			notes := slices.DeleteFunc(slices.Clone(c.town.Notebooks[witness]), func(e NotebookEntry) bool { return e.SourceSequence == reach.Sequence })
			c.town.Notebooks[witness] = append(notes, partial)
			if err := c.town.validateNotebooks(reach.Tick); err != nil {
				t.Fatal("rejected a plain partial sighting:", err)
			}
			entry := &c.town.Notebooks[witness][len(c.town.Notebooks[witness])-1]
			for _, bad := range []NotebookEntry{{Subject: taker}, {Target: spoon}, {Container: taker}} {
				*entry = partial
				entry.Subject, entry.Target, entry.Container = bad.Subject, bad.Target, bad.Container
				if err := c.town.validateNotebooks(reach.Tick); err == nil {
					t.Fatal("accepted invalid partial sighting", *entry)
				}
			}
		})
	}
}
func TestDiscreetTakeAtTheDoorway(t *testing.T) {
	t.Parallel()
	const witness = "town/cobbler"
	for _, actorAtDoor := range []bool{true, false} {
		c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		baker, crate, spoon := workerID(t, c.town, 0), c.town.supplyHolderID(), c.town.startingUtensilID()
		b := c.town
		door := b.Entities["town/door"]
		door.Open = true
		b.Entities["town/door"] = door
		actor, box := b.Entities[baker], b.Entities[crate]
		box.Open = true
		actor.Placement, box.Placement = door.Placement, door.Placement
		if actorAtDoor {
			box.Placement.Cell.X++
		} else {
			actor.Placement.Cell.X++
		}
		b.Entities[baker], b.Entities[crate] = actor, box
		b.Entities[witness] = SpatialEntity{Name: "cobbler", Kind: Actor, Placement: Placement{Cell: CellPosition{FloorID: b.FloorID, X: 0, Y: 3}}}
		view, err := c.Observe(witness)
		if err != nil || view.hasTarget(baker) != actorAtDoor || view.hasTarget(spoon) == actorAtDoor {
			t.Fatal(view, err)
		}
		r := c.Submit(baker, spatialProposal(c, "reach", ActionDiscreetTake, ActionArgs{Target: spoon}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		e, found := c.town.firsthandAt(witness, 2)
		if actorAtDoor {
			// Seeing the actor without the item never names who took what.
			if found && e != (NotebookEntry{Tick: 1, SourceSequence: 2, Action: SightHandMovement}) {
				t.Fatal(e)
			}
		} else if found || c.clock.draws["perception/"+witness] != 0 {
			t.Fatal("seeing the item disappear identified an unseen actor", e)
		}
	}
}

func TestResidentPickupUsesLightAtTheTimeOfTheReach(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	const doorID = "town/door"
	for _, tc := range []struct {
		name       string
		open       bool
		action     ActionKind
		wantDim    bool
		wantMemory ActionKind
	}{
		{"daylight", true, ActionDiscreetTake, false, SightHandMovement},
		{"closed until the porter opens it", false, ActionDiscreetTake, true, ""},
		{"ordinary pickup in dim light", false, ActionTake, true, ActionTake},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Seed 2: its perception roll notices the reach in daylight.
			c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 2)
			if err != nil {
				t.Fatal(err)
			}
			baker, porter, spoon := workerID(t, c.town, 0), workerID(t, c.town, 1), c.town.startingUtensilID()
			b := c.town
			door := b.Entities[doorID]
			door.Open = tc.open
			b.Entities[doorID] = door
			// From the street the original player cannot sense indoor light.
			if outside, err := c.Scene(player); err != nil || outside.Self.Light != "" || (!tc.open && outside.hasTarget(baker)) {
				t.Fatal(outside, err)
			}
			prep := door.Placement
			prep.Cell.X++
			for _, id := range []string{baker, player, porter, spoon} {
				entity := b.Entities[id]
				entity.Placement = prep
				b.Entities[id] = entity
			}
			view, err := c.Scene(player)
			if err != nil || (view.Self.Light == DimLight) != tc.wantDim || !view.hasTarget(baker) || !view.hasTarget(spoon) {
				t.Fatal(view, err)
			}
			p := spatialProposal(c, "reach", tc.action, ActionArgs{Target: spoon})
			start := len(c.History())
			r := c.Submit(baker, p)
			if r.Status != "accepted" || !c.town.Entities[doorID].Open || strings.Contains(r.Observation.Text, DimLight.Description()) {
				t.Fatal(r)
			}
			var reach uint64
			for _, e := range c.History()[start:] {
				if e.ActorID == baker && e.RequestID == p.RequestID {
					reach = e.Sequence
				}
			}
			memory, found := c.town.firsthandAt(player, reach)
			if found != (tc.wantMemory != "") || memory.Action != tc.wantMemory {
				t.Fatalf("player remembered %+v, want %q", memory, tc.wantMemory)
			}
			if tc.action == ActionDiscreetTake && c.clock.draws["perception/"+player] != 1 {
				t.Fatal("the pickup should use one perception draw in either light")
			}
			submitUnchanged(t, c, baker, p)
		})
	}
}

func TestDiscreetTakeNeedsAnAvailableItemAndNewPracticeTimeline(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	spoon, crate := c.town.startingUtensilID(), c.town.supplyHolderID()
	actor := c.town.Entities[player]
	box := c.town.Entities[crate]
	actor.Placement = box.Placement
	c.town.Entities[player] = actor
	option := ActionOption{Action: ActionDiscreetTake, Args: ActionArgs{Target: utensilName(c.town)}}
	check := func(available bool) {
		t.Helper()
		menu, err := c.AvailableActions(player)
		if err != nil || slices.Contains(menu, option) != available {
			t.Fatal(menu, err)
		}
	}
	check(false)
	p := spatialProposal(c, "try", ActionDiscreetTake, ActionArgs{Target: spoon})
	if r := submitUnchanged(t, c, player, p); r.Status != "rejected" {
		t.Fatal(r)
	}
	box.Open = true
	c.town.Entities[crate] = box
	check(true)
	c.town.ContentVersion = itemWitnessContentVersion
	check(false)
	if r := submitUnchanged(t, c, player, p); r.Code != "action_unavailable" {
		t.Fatal(r)
	}
}
