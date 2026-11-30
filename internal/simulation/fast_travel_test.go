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
		r := c.Submit("bakery/player", spatialProposal(c, fmt.Sprint("travel-", place, c.clock.Tick(), "-", i), ActionTravel, ActionArgs{Target: place}))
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
	for i := 0; i < 30 && !c.bakery.atHome(c.bakery.Entities["bakery/player"].Placement.Cell); i++ {
		goHome(t, c, ActionGoHome)
	}
}

// The player remembers each place they go into. From anywhere, even from
// home, they can fast travel to the front of one, as a walk that takes one
// command. On easy it covers two squares a turn, so it takes less time than
// on medium.
func TestFastTravelToPlacesYouveBeen(t *testing.T) {
	turns := map[string]int64{}
	for _, level := range []string{Easy, Medium} {
		c, err := (BakerySetup{Workroom: true, Difficulty: level}).NewCoordinator(Scope{"bakery", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		b := c.bakery
		if r, _ := travelTo(t, c, "bakery/bakery"); r.Status == "accepted" {
			t.Fatal("travelled somewhere the player hadn't been", r)
		}
		trip(t, c, level+"-in", "bakery/bakery")
		trip(t, c, level+"-work", "bakery/workroom")
		walkHome(t, c)
		b = c.bakery
		if got := b.Entities["bakery/player"].Places; !slices.Equal(got, []string{"bakery/bakery", "bakery/workroom", homePlace}) {
			t.Fatal(level, got)
		}
		r, n := travelTo(t, c, "bakery/workroom")
		if r.Status != "accepted" || r.Message != "You arrive outside the workroom." {
			t.Fatal(level, r)
		}
		turns[level] = n
		front, _, _ := c.bakery.placeFront("bakery/workroom")
		if c.bakery.Entities["bakery/player"].Placement.Cell != front {
			t.Fatal(level, "arrived somewhere else")
		}
		if r, _ := travelTo(t, c, homePlace); r.Status != "accepted" || r.Message != "You arrive outside your "+c.bakery.Home.Kind+"." {
			t.Fatal(level, r)
		}
		if err := c.bakery.Validate(); err != nil {
			t.Fatal(err)
		}
		if !restores(t, c.bakery, c) {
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
	for _, level := range []string{Hard, SuperHard} {
		c := townOn(t, level, false)
		trip(t, c, "in", "bakery/bakery")
		if places := c.bakery.Entities["bakery/player"].Places; places != nil {
			t.Fatal(level, "kept places", places)
		}
		if r, _ := travelTo(t, c, "bakery/bakery"); r.Status == "accepted" || r.Message != "There is no fast travel on "+strings.ReplaceAll(level, "-", " ")+"." {
			t.Fatal(level, r)
		}
	}
	c := townOn(t, Medium, false)
	trip(t, c, "in", "bakery/bakery")
	view, _ := c.bakery.Observe(Scope{"bakery", "main"}, "bakery/porter")
	if _, failure := c.bakery.planSpatial(view, Proposal{Action: ActionTravel, Args: ActionArgs{Target: "bakery/bakery"}}); failure == nil {
		t.Fatal("the porter fast travelled")
	}
	// Places on a level without fast travel are rejected.
	b := townOn(t, Hard, false).bakery
	p := b.Entities["bakery/player"]
	p.Places = []string{"bakery/bakery"}
	b.Entities["bakery/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted places on hard")
	}
}
