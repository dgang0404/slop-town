// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// travelTo fast travels until the trip stops, returning the last result and the turns taken.
func travelTo(t *testing.T, c *Coordinator, place string) (Result, int64) {
	t.Helper()
	start := c.clock.Tick()
	for i := 0; i < 30; i++ {
		r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("travel-", place, c.clock.Tick(), "-", i), ActionTravel, ActionArgs{Target: place}))
		if !r.ContinueWalk {
			return r, c.clock.Tick() - start
		}
	}
	t.Fatal("the trip never ended")
	return Result{}, 0
}

// walkHome goes home and waits until the player is in.
func walkHome(t *testing.T, c *Coordinator) {
	t.Helper()
	for i := 0; i < 30 && !c.town.atHome(c.town.Entities["town/player"].Placement.Cell); i++ {
		goHome(t, c, ActionGoHome)
	}
}

// The player remembers each place they go into. From anywhere, even from
// home, they can fast travel to the front of one, as a walk that takes one
// command. On easy it covers two squares a turn, so it takes less time than
// on medium.
func TestFastTravelToPlacesYouveBeen(t *testing.T) {
	t.Parallel()
	turns := map[string]int64{}
	for _, level := range []string{Easy, Medium} {
		c, err := townCatalog(TownSetup{Workroom: true, Difficulty: level}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		if r, _ := travelTo(t, c, "town/bakery"); r.Status == "accepted" {
			t.Fatal("travelled somewhere the player hadn't been", r)
		}
		trip(t, c, level+"-in", "town/bakery")
		trip(t, c, level+"-work", "town/workroom")
		walkHome(t, c)
		b = c.town
		if got := b.Entities["town/player"].Places; !slices.Equal(got, []string{homePlace, b.InteriorID, "town/workroom"}) {
			t.Fatal(level, got)
		}
		r, n := travelTo(t, c, "town/workroom")
		if r.Status != "accepted" || r.Message != "You arrive outside the workroom." {
			t.Fatal(level, r)
		}
		turns[level] = n
		front, _, _ := c.town.placeFront("town/workroom")
		if c.town.Entities["town/player"].Placement.Cell != front {
			t.Fatal(level, "arrived somewhere else")
		}
		if r, _ := travelTo(t, c, homePlace); r.Status != "accepted" || r.Message != "You arrive outside your "+c.town.Home.Kind+"." {
			t.Fatal(level, r)
		}
		if err := c.town.Validate(); err != nil {
			t.Fatal(err)
		}
		if !restores(t, c.town, c) {
			t.Fatal("rejected the save")
		}
	}
	if turns[Easy] >= turns[Medium] {
		t.Fatal("easy wasn't faster", turns)
	}
}

// There is no fast travel from hard up, residents never fast travel, and
// older towns without a home keep no places.
func TestFastTravelOnlyForPlayersOnEasyAndMedium(t *testing.T) {
	t.Parallel()
	for _, level := range []string{Hard, SuperHard} {
		c := townOn(t, level, false)
		trip(t, c, "in", "town/bakery")
		if places := c.town.Entities["town/player"].Places; places != nil {
			t.Fatal(level, "kept places", places)
		}
		if r, _ := travelTo(t, c, "town/bakery"); r.Status == "accepted" || r.Message != "There is no fast travel on "+strings.ReplaceAll(level, "-", " ")+"." {
			t.Fatal(level, r)
		}
	}
	c := townOn(t, Medium, false)
	trip(t, c, "in", "town/bakery")
	view, _ := c.town.Observe(Scope{"town", "main"}, "town/porter")
	if _, failure := c.town.planSpatial(view, Proposal{Action: ActionTravel, Args: ActionArgs{Target: "town/bakery"}}); failure == nil {
		t.Fatal("the porter fast travelled")
	}
	// Places on a level without fast travel are rejected.
	b := townOn(t, Hard, false).town
	p := b.Entities["town/player"]
	p.Places = []string{"town/bakery"}
	b.Entities["town/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted places on hard")
	}
}
