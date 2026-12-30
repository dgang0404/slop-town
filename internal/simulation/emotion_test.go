// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Each worker, worn out in the afternoon, feels relieved when they rest, and
// a little of it lingers; someone who can see the baker notices, someone away
// doesn't. (They used to be worn out by closing and rest in the back; since
// step 3, part 3 of the clean-up they go home when the shift ends.)
func TestReliefDuringResidentsBreaks(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	for _, leave := range []bool{false, true} {
		c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, stockedSeed(t))
		if err != nil {
			t.Fatal(err)
		}
		porter, baker := workerID(t, c.town, 1), workerID(t, c.town, 0)
		const wornAt = 480 // 13:00 on day one.
		waitUntilTick(t, c, wornAt)
		staff := slices.DeleteFunc([]string{baker, porter}, func(id string) bool { // Whoever is at work for two hours more.
			return !shiftIncludes(c.town.WorkJobs[c.town.role(id)], c.town.ClockMinute(wornAt)) || !shiftIncludes(c.town.WorkJobs[c.town.role(id)], c.town.ClockMinute(wornAt)+120)
		})
		if len(staff) == 0 {
			t.Fatal("nobody is at work")
		}
		// The player stands inside the workplace, or far down the street.
		at := Placement{Cell: c.town.frontCell()}
		if leave {
			at = Placement{Cell: c.town.streetPlan(c.town.streetStations()).end()} // The far end of the street (street_plan.go).
		}
		moveTo(c.town, player, at)
		// Relief comes from resting when worn out, so the day has worn both out.
		for _, worker := range staff {
			withTraits(c.town, worker, func(e *SpatialEntity) { e.Fatigue, e.Strides = fatigueLimit, 0 })
		}
		rested := map[string]int64{}
		sawRelaxed := false
		length := c.town.reliefLength() // An hour on town time.
		for c.clock.Tick() < int64(wornAt+length+30) {
			r := c.Submit(player, spatialProposal(c, fmt.Sprint(c.clock.Tick()), ActionWait, ActionArgs{}))
			if r.Status != "accepted" {
				t.Fatal(r)
			}
			tick := c.clock.Tick()
			for _, e := range c.History() {
				if e.Payload.ReliefStarted && e.Tick == tick && slices.Contains(staff, e.ActorID) {
					rested[e.ActorID] = tick
				}
			}
			for _, worker := range staff {
				want := 0
				if at, ok := rested[worker]; ok {
					want = max(0, length-int(tick-at))
				}
				if got := c.town.Entities[worker].ReliefTurns; got != want {
					t.Fatalf("tick %d: %s has %d turns of relief, want %d", tick, worker, got, want)
				}
				obs, err := c.Observe(worker)
				if err != nil || feelsIt(c.town, obs.Text, FeelingRelieved) != (want == length) || feelsIt(c.town, obs.Text, LingeringRelief) != (want > 0 && want < length) {
					t.Fatalf("tick %d: %s: %v, %s", tick, worker, err, obs.Text)
				}
			}
			for _, worker := range staff {
				name := c.town.Entities[worker].Name
				relaxed := name + "'s shoulders look relaxed."
				text := r.Observation.Text
				if rested[worker] == tick && strings.Contains(text, name) && (strings.Contains(text, relaxed) || strings.Contains(text, c.town.AfterName(worker, relaxed))) {
					sawRelaxed = true
				}
			}
			if c.town.Entities[player].ReliefTurns != 0 {
				t.Fatal("witness acquired another actor's emotion")
			}
		}
		if len(rested) == 0 || sawRelaxed == leave {
			t.Fatalf("rests %v; saw one relax %t, away %t", rested, sawRelaxed, leave)
		}
	}
}
func TestReliefFromPlayersOwnRest(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	const player = "town/player"
	withTraits(c.town, player, func(e *SpatialEntity) { e.Fatigue, e.Strides = fatigueLimit, 0 }) // Worn out.
	start := c.clock.Tick()
	rest := runLong(t, c, player, ActionRest, ActionArgs{})
	if !feelsIt(c.town, rest[0].Observation.Text, FeelingRelieved) {
		t.Fatal(rest[0])
	}
	length := c.town.reliefLength()
	if got := c.town.Entities[player].ReliefTurns; got != length-int(c.clock.Tick()-start-1) {
		t.Fatal("relief", got, "after", c.clock.Tick()-start, "minutes")
	}
	bad := spatialProposal(c, "bad", ActionWait, ActionArgs{Target: "town/door"})
	if r := submitUnchanged(t, c, player, bad); r.Status != "rejected" {
		t.Fatal(r)
	}
	// Resting again, no longer worn out, doesn't renew it.
	before := c.town.Entities[player].ReliefTurns
	runLong(t, c, player, ActionRest, ActionArgs{})
	if got := c.town.Entities[player].ReliefTurns; got >= before {
		t.Fatal("resting again renewed relief", before, got)
	}
}

func TestRestoreInvalidRelief(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	// Relief on a thing, below nothing, or past its length.
	for _, tc := range []struct {
		id    string
		turns int
	}{
		{c.town.supplyHolderID(), 1}, {"town/player", -1}, {workerID(t, c.town, 0), c.town.reliefLength() + 1},
	} {
		b := c.town
		e := b.Entities[tc.id]
		original := e
		e.ReliefTurns = tc.turns
		b.Entities[tc.id] = e
		raw, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(raw, b.WorldID, c.clock); err == nil {
			t.Fatalf("accepted invalid relief %+v", tc)
		}
		b.Entities[tc.id] = original
	}
}
