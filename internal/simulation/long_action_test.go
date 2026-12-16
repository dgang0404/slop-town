// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// runLong submits an action the way the terminal does: the same request
// again each turn while the result says the action goes on.
func runLong(t *testing.T, c *Coordinator, actor string, action ActionKind, args ActionArgs) []Result {
	t.Helper()
	var results []Result
	for len(results) < 100 {
		r := c.Submit(actor, spatialProposal(c, fmt.Sprint(action, "-", c.clock.Tick()), action, args))
		if r.Status != "accepted" {
			t.Fatal(len(results), r)
		}
		results = append(results, r)
		if !r.ContinueWalk {
			return results
		}
	}
	t.Fatal("the action never ended")
	return nil
}

func TestRestingTakesAQuarterHour(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.ClockRules != latestClockRules {
		t.Fatal(c.town.ClockRules)
	}
	results := runLong(t, c, player, ActionRest, ActionArgs{})
	if len(results) != 15 || c.clock.Tick() != 15 {
		t.Fatal(len(results), c.clock.Tick())
	}
	if results[0].Message != "You sit down to rest." || results[0].Busy || results[1].Message != "You keep resting." || !results[1].Busy ||
		results[14].Message != "You finish resting." || !results[14].Busy {
		t.Fatal(results[0], results[1], results[14])
	}
	me := c.town.Entities[player]
	if !me.Seated || me.BusyWith != ActionRest || me.BusyUntil != 15 {
		t.Fatal(me)
	}
	// Once it is over, resting again starts a new quarter hour.
	if again := runLong(t, c, player, ActionRest, ActionArgs{}); len(again) != 15 || again[0].Message != "You sit down to rest." {
		t.Fatal(len(again), again[0])
	}
	// Any other action ends it.
	c.Submit(player, spatialProposal(c, "look-up", ActionWait, ActionArgs{}))
	if me := c.town.Entities[player]; me.BusyWith != "" || me.BusyUntil != 0 {
		t.Fatal(me)
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
}

func TestKneadingTakesFiveMinutes(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	me := c.town.Entities[player]
	me.Placement.Cell = c.town.PrepCell
	c.town.Entities[player] = me
	results := runLong(t, c, player, ActionKnead, ActionArgs{})
	if len(results) != 5 || results[0].Message != "You knead the dough into a dense loaf." || results[4].Message != "You finish kneading." {
		t.Fatal(len(results), results[0], results[len(results)-1])
	}
	// The knead counts once, on its first minute.
	if kneads := c.town.Entities[player].BakingKneads; kneads != 1 {
		t.Fatal(kneads)
	}
	// Watering the mint beside the start takes five minutes and waters it once.
	w, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	// On seed 42 someone introduces themselves before it's done (on the third
	// minute since the staff were hired, step 3, part 3), which stops it;
	// choosing it again carries on to the end.
	watered := runLong(t, w, player, ActionWater, ActionArgs{Target: "town/mint"})
	if len(watered) < 2 || len(watered) > 4 || !strings.HasSuffix(watered[len(watered)-1].Message, "You stop watering.") {
		t.Fatal(len(watered), watered[len(watered)-1].Message)
	}
	for try := 0; try < 4 && watered[len(watered)-1].Message != "You finish watering."; try++ { // Each newcomer stops it again.
		watered = append(watered, runLong(t, w, player, ActionWater, ActionArgs{Target: "town/mint"})...)
	}
	if len(watered) < 5 || watered[0].Message != "You water the mint planter using its spout." || watered[len(watered)-1].Message != "You finish watering." ||
		w.town.Entities["town/mint"].Growth.WateredTick != 1 {
		t.Fatal(len(watered), watered[len(watered)-1].Message)
	}
}

// Being spoken to, introduced to or called stops a long action, and so does a
// letter. Choosing the action again within its time carries on with it.
func TestBeingAddressedStopsALongAction(t *testing.T) {
	t.Parallel()
	const player, baker = "town/player", "town/someone" // Any other person.
	for _, tc := range []struct {
		e    Event
		want bool
	}{
		{Event{Kind: "actors_conversed", ActorID: baker, Payload: EventPayload{Target: player}}, true},
		{Event{Kind: "actor_introduced", ActorID: baker, Payload: EventPayload{Target: player}}, true},
		{Event{Kind: "call_missed", ActorID: baker, Payload: EventPayload{Target: player}}, true},
		{Event{Kind: "letter_delivered", ActorID: player}, true},
		{Event{Kind: "actors_conversed", ActorID: baker, Payload: EventPayload{Target: "town/porter"}}, false},
		{Event{Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: baker}}, false},
		{Event{Kind: "actor_moved", ActorID: baker}, false},
	} {
		if (&Town{}).addressed(player, []Event{tc.e}) != tc.want {
			t.Fatal(tc.e.Kind, tc.e.ActorID)
		}
	}
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if r := c.Submit(player, spatialProposal(c, "sit", ActionRest, ActionArgs{})); !r.ContinueWalk {
		t.Fatal(r)
	}
	before := *c.town
	before.Entities = map[string]SpatialEntity{}
	for id, e := range c.town.Entities {
		before.Entities[id] = e
	}
	busy, more, stop := c.town.trackLongAction(&before, player, ActionRest, 0, 2, true)
	if !busy || more || stop != "\nYou stop resting." {
		t.Fatal(busy, more, stop)
	}
	// Resting again carries on for the rest of the quarter hour.
	if more := runLong(t, c, player, ActionRest, ActionArgs{}); !more[0].Busy || c.clock.Tick() != 15 || more[len(more)-1].Message != "You finish resting." {
		t.Fatal(len(more), more[0], c.clock.Tick())
	}
}

// The workers rest for a quarter hour too. In a full town they rest after
// closing at 18:00, so the wait runs past that.
func TestResidentsRestForAQuarterHour(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	waitUntilTick(t, c, 720) // 19:00.
	rests := map[string][]int64{}
	for _, e := range c.History() {
		if e.Kind == "actor_rested" && e.ActorID != "town/player" {
			rests[e.ActorID] = append(rests[e.ActorID], e.Tick)
		}
	}
	if len(rests) == 0 {
		t.Fatal("nobody rested")
	}
	for id, ticks := range rests {
		for i := 1; i < len(ticks); i++ {
			if ticks[i]-ticks[i-1] < 15 {
				t.Fatal(id, ticks)
			}
		}
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

// Only a long action can keep someone busy: resting can, a move can't.
func TestOnlyLongActionsKeepSomeoneBusy(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	me := b.Entities[player]
	me.BusyWith, me.BusyUntil = ActionRest, 4
	b.Entities[player] = me
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	me.BusyWith = ActionMove
	b.Entities[player] = me
	if err := b.Validate(); err == nil {
		t.Fatal("accepted a move as a long action")
	}
}
