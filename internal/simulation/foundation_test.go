// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// Bringing someone what they asked for is a moment of both stories.
func TestAnErrandIsTold(t *testing.T) {
	t.Parallel()
	const guest = "town/guest"
	c, item := questTown(t, "wooden-spoon")
	askForHelp(t, c, player, guest, "ask-guest")
	if r := c.Submit(player, spatialProposal(c, "give", ActionGive, ActionArgs{Target: item, Container: guest})); r.Status != "accepted" {
		t.Fatal(r)
	}
	c.town.ContentVersion = latestContentVersion
	has := func(actor, kind, with string) bool {
		beats, err := c.StoryBeats(actor)
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(beats, func(b Beat) bool { return b.Kind == kind && b.With == with })
	}
	if !has(player, BeatHelped, guest) || !has(guest, BeatHelpedBy, player) {
		t.Fatal("the errand isn't a moment of both stories")
	}
}

// Even a passer the waiter is sure to notice need not end a wait.
func TestWaitsPassPeopleYouKnow(t *testing.T) {
	t.Parallel()
	for _, size := range []string{TownVillage, TownTown, TownLarge} {
		t.Run(size, func(t *testing.T) {
			c, err := fullTown(TownSetup{Town: size, Given: []GivenPerson{{Key: "passer"}}}).NewCoordinator(Scope{"town", "main"}, 42)
			if err != nil {
				t.Fatal(err)
			}
			b := c.town
			someone := b.GivenID("passer")
			at := b.streetEnd()
			moveTo(b, player, Placement{Cell: at})
			far, beside := at, at
			far.Y -= 6
			beside.Y--
			moveTo(b, someone, Placement{Cell: beside})
			before := *b
			before.Entities = maps.Clone(b.Entities)
			moveTo(&before, someone, Placement{Cell: far})
			for _, rel := range []string{"stranger", "acquaintance", "family", "liked"} {
				waiter := b.Entities[player]
				waiter.Perception = maxPerception
				waiter.KnownBefore = nil
				if rel != "stranger" {
					waiter.KnownBefore = []string{someone}
				}
				waiter.Partner = ""
				waiter.Affection = nil
				if rel == "family" {
					waiter.Partner = someone
				}
				if rel == "liked" {
					waiter.Affection = map[string]int{someone: likedLevel}
				}
				b.Entities[player], before.Entities[player] = waiter, waiter
				scene, err := (State{Clock: c.clock, Town: b}).Scene(c.scope, player)
				if err != nil {
					t.Fatal(err)
				}
				stop, why := b.waitNoticed(&before, c.scope, player, nil, scene, b.now)
				if rel == "stranger" || rel == "acquaintance" {
					if stop || why != "" {
						t.Fatalf("%s stopped wait: %q", rel, why)
					}
					for _, kind := range []string{"actors_conversed", CameToSee, "officer_came"} {
						events := []Event{{Kind: kind, ActorID: someone, Payload: EventPayload{Target: player}}}
						if ok, _ := b.waitNoticed(&before, c.scope, player, events, scene, b.now); !ok {
							t.Fatalf("%s did not stop wait for %s", kind, rel)
						}
					}
					continue
				}
				if !stop || why != " "+b.Entities[someone].Name+" passes close by." {
					t.Fatalf("%s passing beside you: %v %q", rel, stop, why)
				}
				_, line := b.continueWait(Proposal{Args: ActionArgs{Until: b.timeOfDay(b.now)}}, b.now, true, why)
				if !strings.HasPrefix(line, "\nIt is ") {
					t.Fatal("the hour waited for wasn't said", line)
				}
			}
		})
	}
}

// A day's meetings share one of the recap's places, so
// meeting many people doesn't crowd out an errand done the same day.
func TestMeetingsShareOnePlace(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	var story []StoryMoment
	for n := 1; n <= recapBeats+1; n++ {
		story = append(story, StoryMoment{Beat: Beat{Tick: int64(n), Kind: BeatMet, With: b.TownsfolkID(n)}, Weight: 6, Mattered: true})
	}
	story = append(story, StoryMoment{Beat: Beat{Tick: 50, Kind: BeatHelped, With: b.TownsfolkID(1)}, Weight: 6, Mattered: true})
	lines := b.dayRecap(player, story, townDay(1))
	helped := slices.ContainsFunc(lines, func(l RecapLine) bool { return l.Kind == BeatHelped })
	met := 0
	for _, l := range lines {
		if l.Kind == BeatMet {
			met++
		}
	}
	if !helped || met != recapBeats+1 {
		t.Fatal("meetings crowded out the errand", lines)
	}
}

// A town's bakery has a prep bench where the baker works,
// and kneading is offered and works beside it.
func TestThePrepBench(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	bench := b.Entities["town/workplace-1/bench"]
	if bench.Kind != Bench || bench.Placement.Cell != b.PrepCell || bench.Name != "prep bench" {
		t.Fatal("no prep bench", bench)
	}
	beside := b.PrepCell
	beside.Y++
	if !b.isFloorCell(beside) || b.Cells[beside.Y][beside.X].SpaceID != b.InteriorID {
		beside.Y -= 2
	}
	moveTo(b, player, Placement{Cell: beside})
	options, err := c.AvailableActions(player)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(options, func(o ActionOption) bool { return o.Action == ActionKnead }) {
		t.Fatal("kneading isn't offered beside the bench")
	}
	if r := c.Submit(player, spatialProposal(c, "knead", ActionKnead, ActionArgs{})); r.Status != "accepted" {
		t.Fatal(r)
	}
	b.Entities["town/workplace-1/bench"] = func(e SpatialEntity) SpatialEntity { e.Placement.Cell = beside; return e }(bench)
	if err := b.Validate(); err == nil {
		t.Fatal("a bench away from the prep bench's place was accepted")
	}
}

// In a sized town, someone you've introduced yourself to already knows
// you, and tasks remember what you brought people.
func TestGreetingAgainAndDoneErrands(t *testing.T) {
	t.Parallel()
	const guest = "town/guest"
	c, item := questTown(t, "wooden-spoon")
	c.town.ContentVersion = latestContentVersion
	hi := func(label string) Result {
		return c.Submit(player, spatialProposal(c, label, ActionIntroduce, ActionArgs{Target: guest}))
	}
	if r := hi("hi"); r.Status != "accepted" {
		t.Fatal(r)
	}
	if r := hi("hi-again"); r.Status == "accepted" || r.Message != named(c.town, "The guest already knows you.") {
		t.Fatal("a second introduction", r)
	}
	if done := c.town.DoneTasks(player); len(done) != 0 {
		t.Fatal(done)
	}
	askForHelp(t, c, player, guest, "ask-guest")
	if r := c.Submit(player, spatialProposal(c, "give", ActionGive, ActionArgs{Target: item, Container: guest})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if done := c.town.DoneTasks(player); len(done) != 1 || done[0] != c.town.formatDoneTask(c.town.Quests[0]) {
		t.Fatal(done)
	}
	if open := c.town.OpenTasks(player); len(open) != 0 {
		t.Fatal(open)
	}
}
