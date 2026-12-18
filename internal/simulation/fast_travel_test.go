// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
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
func walkHome(t *testing.T, c *Coordinator) Result {
	t.Helper()
	var r Result
	for i := 0; i < 60 && !c.town.atHome(c.town.Entities["town/player"].Placement.Cell); i++ {
		r = goHome(t, c, ActionGoHome)
	}
	return r // The last step: going in.
}

// There is no fast travel from hard up, residents never fast travel, and
// older towns without a home keep no places.
func TestFastTravelOnlyForPlayersOnEasyAndMedium(t *testing.T) {
	t.Parallel()
	for _, level := range []string{Hard, SuperHard} {
		c := fullTownOn(t, level, false)
		trip(t, c, "in", "town/workplace")
		if places := c.town.Entities["town/player"].Places; places != nil {
			t.Fatal(level, "kept places", places)
		}
		if r, _ := travelTo(t, c, "town/workplace"); r.Status == "accepted" || r.Message != "There is no fast travel on "+strings.ReplaceAll(level, "-", " ")+"." {
			t.Fatal(level, r)
		}
	}
	c := fullTownOn(t, Medium, false)
	trip(t, c, "in", "town/workplace")
	view, err := c.town.Observe(Scope{"town", "main"}, workerID(t, c.town, 1))
	if err != nil {
		t.Fatal(err)
	}
	if _, failure := c.town.planSpatial(view, Proposal{Action: ActionTravel, Args: ActionArgs{Target: "town/workplace"}}); failure == nil {
		t.Fatal("the porter fast travelled")
	}
	// Places on a level without fast travel are rejected.
	b := fullTownOn(t, Hard, false).town
	p := b.Entities["town/player"]
	p.Places = []string{"town/workplace"}
	b.Entities["town/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted places on hard")
	}
}
