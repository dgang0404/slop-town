// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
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
	if !strings.HasPrefix(results[0].Message, "You sit down ") || results[0].Busy || !c.town.slotMatcher(c.town.Phrases["long-keep-resting"]).MatchString(results[1].Message) || !results[1].Busy ||
		!c.town.slotMatcher(c.town.Phrases["long-finish-resting"]).MatchString(results[14].Message) || !results[14].Busy {
		t.Fatal(results[0], results[1], results[14])
	}
	me := c.town.Entities[player]
	if !me.Seated || me.BusyWith != ActionRest || me.BusyUntil != 15 {
		t.Fatal(me)
	}
	// Once it is over, resting again starts a new quarter hour.
	if again := runLong(t, c, player, ActionRest, ActionArgs{}); len(again) != 15 || !strings.HasPrefix(again[0].Message, "You sit down ") {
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

// A session at the bench takes the town's own minutes, from its task's range.
func TestMakingTakesTheTasksMinutes(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, stockedSeed(t))
	if err != nil {
		t.Fatal(err)
	}
	me := c.town.Entities[player]
	me.Placement.Cell = c.town.PrepCell
	c.town.Entities[player] = me
	results := runLong(t, c, player, ActionWork, ActionArgs{})
	m := c.town.making()
	if n := c.town.makingMinutes(); n < m.MinutesLeast || n > m.MinutesMost || int64(len(results)) != n ||
		results[0].Message != m.Rough || results[len(results)-1].Message != "You finish "+m.Doing+"." {
		t.Fatal(len(results), results[0], results[len(results)-1])
	}
	// The session counts once, on its first minute.
	if kneads := c.town.Entities[player].MakingSessions; kneads != 1 {
		t.Fatal(kneads)
	}
	// Watering the mint takes five minutes and waters it once.
	w, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, stockedSeed(t))
	if err != nil {
		t.Fatal(err)
	}
	besidePlanter(t, w.town, player)
	// Someone introducing themselves would stop it; choosing it again
	// carries on to the end.
	watered := runLong(t, w, player, ActionWater, ActionArgs{Target: "town/mint"})
	for try := 0; try < 4 && !c.town.slotMatcher(c.town.Phrases["long-finish-watering"]).MatchString(watered[len(watered)-1].Message); try++ { // Each newcomer stops it again.
		watered = append(watered, runLong(t, w, player, ActionWater, ActionArgs{Target: "town/mint"})...)
	}
	if len(watered) < 5 || watered[0].Message != "You water the mint planter using its spout." || !c.town.slotMatcher(c.town.Phrases["long-finish-watering"]).MatchString(watered[len(watered)-1].Message) ||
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
		{Event{Kind: "actors_conversed", ActorID: baker, Payload: EventPayload{Target: "town/someone-else"}}, false},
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
	if !busy || more || !strings.HasPrefix(stop, "\n") || !c.town.slotMatcher(c.town.Phrases["long-stop-resting"]).MatchString(stop[1:]) {
		t.Fatal(busy, more, stop)
	}
	// Resting again carries on for the rest of the quarter hour.
	if more := runLong(t, c, player, ActionRest, ActionArgs{}); !more[0].Busy || c.clock.Tick() != 15 || !c.town.slotMatcher(c.town.Phrases["long-finish-resting"]).MatchString(more[len(more)-1].Message) {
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

// Each kind of workplace has its own making task, in its own words, and
// words for every other task its jobs do: a town
// whose workplace isn't a workplace doesn't knead (full-town-cleanup.md, step 3,
// part 6).
func TestEachWorkplaceMakesItsOwnThing(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for seed := int64(1); seed <= 60 && len(seen) < 3; seed++ {
		c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b, m := c.town, c.town.making()
		if err := b.validateTasks(); err != nil { // Every duty its jobs do has its words (piece 3).
			t.Fatal(seed, err)
		}
		for role, j := range b.WorkJobs {
			for _, d := range []catalog.Duty{j.Prep, j.Front} {
				if dutyEquipment[d.Kind] != d.Equipment || b.Tasks[d.Action].Verb == "" {
					t.Fatal(seed, role, d)
				}
			}
		}
		if seen[m.Verb] {
			continue
		}
		seen[m.Verb] = true
		if b.InteriorKind == "confectionery" && m.Verb == "knead" || b.MakingWords() != m.Verb+" "+m.Thing {
			t.Fatal(seed, b.InteriorKind, m)
		}
		if got := b.makeNeedBench(); !strings.Contains(got, m.Verb+" "+m.Thing) || !strings.Contains(got, b.prepBenchName()) {
			t.Fatal(seed, got)
		}
	}
	if len(seen) < 2 {
		t.Fatal("every seed tried kneads:", seen)
	}
}

// Work does the task whose station is in reach, in its own words and for its
// own minutes: by the supplies, fetching them in (work.go, full-town-cleanup.md,
// step 3, part 4, piece 3).
func TestWorkDoesTheTaskInReach(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, stockedSeed(t))
	if err != nil {
		t.Fatal(err)
	}
	me := c.town.Entities[player]
	me.Placement.Cell = c.town.dutySpot("supplies")
	c.town.Entities[player] = me
	var near []string
	for _, d := range c.town.tasksInReach(player) {
		near = append(near, d.Action)
	}
	if !slices.Contains(near, "restock") {
		t.Fatal(near)
	}
	m := c.town.Tasks["restock"]
	results := runLong(t, c, player, ActionWork, ActionArgs{Task: "restock"})
	if n := c.town.taskMinutes("restock"); n < m.MinutesLeast || n > m.MinutesMost || int64(len(results)) != n ||
		(!strings.HasPrefix(results[0].Message, m.Rough) && !strings.HasPrefix(results[0].Message, m.Good)) || results[len(results)-1].Message != "You finish "+m.Doing+"." {
		t.Fatal(len(results), results[0].Message, results[len(results)-1].Message)
	}
	if got := c.town.Entities[player]; got.WorkTask != "restock" || got.MakingSessions != 0 {
		t.Fatal(got.WorkTask, got.MakingSessions)
	}
	// Its own words pick it too: "fetch the flour", or "fetch flour".
	for _, typed := range []string{m.Verb + " " + m.Thing, m.Verb + " " + strings.TrimPrefix(m.Thing, "the "), m.Verb} {
		if d, ok := c.town.typedTask(typed); !ok || d.Action != "restock" {
			t.Fatal(typed, d)
		}
	}
	if _, ok := c.town.typedTask("juggle the plates"); ok {
		t.Fatal("no such work")
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
}
