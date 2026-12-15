// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Checkpoint 3 timelines have one scheduled worker and a stationary porter.
func notebookCoordinator(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	c, err := NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	c.town, err = generateNotebookTown(TownSetup{Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings}, c.scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNotebookTownNeedsCatalog(t *testing.T) {
	t.Parallel()
	if _, err := generateNotebookTown(TownSetup{}, "town", NewTimeline(42)); err == nil {
		t.Fatal("notebook town used the v1 bakery without catalog")
	}
}

func TestBakerUsesSharedDoor(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	baker := workerID(t, c.town, 0)
	const player = "town/player"
	door := ActionArgs{Target: "town/door"}
	if r := c.Submit(player, spatialProposal(c, "open", ActionOpen, door)); r.Status != "accepted" {
		t.Fatal(r)
	}
	if c.town.Entities[baker].Placement != c.town.Entities[door.Target].Placement {
		t.Fatal("the baker should step through the door the player opened")
	}
	if r := submitUnchanged(t, c, player, spatialProposal(c, "close", ActionClose, door)); r.Code != "doorway_occupied" {
		t.Fatalf("player closed the door on the baker: %+v", r)
	}
	// The baker's own wait is their whole turn: one event of theirs, and no
	// routine step on top. The rest of the town acts as usual.
	before := len(c.events)
	r := c.Submit(baker, spatialProposal(c, "baker-wait", ActionWait, ActionArgs{}))
	own := 0
	for _, e := range c.events[before:] {
		if e.ActorID == baker && e.Kind != "tick_advanced" {
			own++
		}
	}
	if r.Status != "accepted" || own != 1 || c.town.Entities[baker].Placement != c.town.Entities[door.Target].Placement {
		t.Fatal("an explicitly acting resident should only take one turn", own, r)
	}
}

// Resting is each person's own: the player resting leaves the baker as they
// were, and the baker resting leaves them fresher.
func TestRestIsEachPersonsOwn(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	// Three copies of one town: in one the player rests, in one the baker
	// rests too, and in one nobody does.
	run := func(playerRests, bakerRests bool) SpatialEntity {
		t.Helper()
		c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		baker := workerID(t, c.town, 0)
		waitUntilTick(t, c, 390) // Six and a half hours of work: the baker is tiring.
		if playerRests {
			runLong(t, c, player, ActionRest, ActionArgs{})
			if r := submitUnchanged(t, c, player, spatialProposal(c, "bad-rest", ActionRest, ActionArgs{Target: baker})); r.Code != "invalid_request" {
				t.Fatal(r)
			}
		}
		if bakerRests {
			if r := c.Submit(baker, spatialProposal(c, "baker-rest", ActionRest, ActionArgs{})); r.Status != "accepted" || !c.town.Entities[baker].Seated {
				t.Fatal("the baker didn't sit down", r)
			}
		}
		waitUntilTick(t, c, 420)
		return c.town.Entities[baker]
	}
	nobody, playerOnly, both := run(false, false), run(true, false), run(true, true)
	if playerOnly.Fatigue != nobody.Fatigue || playerOnly.Placement != nobody.Placement {
		t.Fatal("the player's rest changed the baker", nobody.Fatigue, playerOnly.Fatigue)
	}
	if nobody.Fatigue == 0 {
		t.Fatal("the baker isn't tired by the afternoon; this check needs them tired")
	}
	if both.Fatigue >= nobody.Fatigue {
		t.Fatal("the baker's rest didn't refresh them", both.Fatigue, nobody.Fatigue)
	}
}
