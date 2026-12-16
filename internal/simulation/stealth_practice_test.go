// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestResidentLearnsFromDiscreetPickups(t *testing.T) {
	retiredWithTheCorner(t)
	t.Parallel()
	const player, door = "town/player", "town/door"
	container := stealthPractice{Container: true}
	both := stealthPractice{Floor: true, Container: true}
	for _, tc := range []struct {
		name         string
		prior, after stealthPractice
		witness      string
		action       ActionKind
		version      int
		credit       string
		memory       ActionKind
	}{
		{"identified while learning", container, both, "here", ActionDiscreetTake, stealthPracticeContentVersion, "floor", ActionTake},
		{"already practiced", both, both, "here", ActionDiscreetTake, stealthPracticeContentVersion, "", SightHandMovement},
		{"distant witness", container, container, "two steps away", ActionDiscreetTake, stealthPracticeContentVersion, "", SightHandMovement},
		{"nobody in sight", container, container, "outside", ActionDiscreetTake, stealthPracticeContentVersion, "", ""},
		{"ordinary pickup", container, container, "here", ActionTake, stealthPracticeContentVersion, "", ActionTake},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Seed 3: its perception rolls show every case in a full town (seed 4 until the staff were hired, step 3, part 3).
			c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 3)
			if err != nil {
				t.Fatal(err)
			}
			baker := workerID(t, c.town, 0)
			b := c.town
			spoon := b.startingUtensilID()
			actor, item, observer, entrance := b.Entities[baker], b.Entities[spoon], b.Entities[player], b.Entities[door]
			actor.StealthPractice = tc.prior
			item.Placement = actor.Placement
			if tc.witness != "outside" {
				entrance.Open = true
				observer.Placement = actor.Placement
				if tc.witness == "two steps away" {
					observer.Placement.Cell.X++
					observer.Placement.Cell.Y++
				}
			}
			b.Entities[baker], b.Entities[spoon], b.Entities[player], b.Entities[door] = actor, item, observer, entrance
			p := spatialProposal(c, "pickup", tc.action, ActionArgs{Target: spoon})
			r := c.Submit(baker, p)
			if r.Status != "accepted" || c.town.Entities[baker].StealthPractice != tc.after {
				t.Fatal(r, c.town.Entities[baker])
			}
			event := c.History()[1]
			if event.Payload.StealthPractice != tc.credit {
				t.Fatalf("pickup credited %q, want %q", event.Payload.StealthPractice, tc.credit)
			}
			entry, found := c.town.firsthandAt(player, event.Sequence)
			if found != (tc.memory != "") || entry.Action != tc.memory {
				t.Fatal("unexpected eyewitness account", entry)
			}
			submitUnchanged(t, c, baker, p)
		})
	}
}

func TestRestoreRejectsStealthPracticeOnItems(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("the untouched town doesn't load")
	}
	item := c.town.startingUtensilID()
	entity := c.town.Entities[item]
	entity.StealthPractice.Floor = true
	c.town.Entities[item] = entity
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	_, err = RestoreTown(data, "town", c.clock)
	if err == nil {
		t.Fatalf("accepted stealth practice on %s", item)
	}
	t.Log(err)
}
