// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// TestSeveralStories: a big town keeps a story for each part of town, a
// village keeps one; everyone belongs to a part by the street they live on;
// a moment counts in the story of everyone in it; each part has its own
// play; and the save restores (town_story.go).
func TestSeveralStories(t *testing.T) {
	t.Parallel()
	if b := townOf(t, 42, TownVillage, 0, nil).town; b.storyCount() != 1 {
		t.Fatalf("a village keeps %d stories", b.storyCount())
	}
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	parts := b.storyCount()
	if parts < 2 || parts > 1+len(b.SideStreets) {
		t.Fatalf("a large town of %d streets keeps %d stories", 1+len(b.SideStreets), parts)
	}
	people := make([]int, parts)
	for id := range b.Entities {
		if b.isTownsfolk(id) {
			people[b.storyPartOf(id, parts)]++
		}
	}
	t.Logf("%d stories; people in each: %v", parts, people)
	for part, n := range people {
		if n == 0 {
			t.Fatalf("nobody lives in part %d", part+1)
		}
	}
	// A meeting between people of two parts counts in both stories.
	var x, y string
	for id := range b.Entities {
		if !b.isTownsfolk(id) {
			continue
		}
		switch {
		case x == "":
			x = id
		case y == "" && b.storyPartOf(id, parts) != b.storyPartOf(x, parts):
			y = id
		}
	}
	place := b.Businesses[0].FloorID
	follow := func(e Event) {
		before := *b
		b.followTownStory(&before, []Event{e})
	}
	follow(Event{Sequence: 999997, Tick: b.now, Kind: "actor_went_in", ActorID: x, Payload: EventPayload{Target: place}})
	follow(Event{Sequence: 999998, Tick: b.now, Kind: "actor_went_in", ActorID: y, Payload: EventPayload{Target: place}})
	reached := func(id string) int {
		most := 0
		for _, p := range b.playsOf(id) {
			most = max(most, len(p.Reached))
		}
		return most
	}
	if reached(x) != 1 || reached(y) != 1 {
		t.Fatalf("going in didn't start each one's story: %d, %d", reached(x), reached(y))
	}
	for part := range parts {
		if part != b.storyPartOf(x, parts) && part != b.storyPartOf(y, parts) && len(b.TownStory.Parts[part]) != 0 {
			t.Fatalf("a moment counted in part %d, where neither lives", part+1)
		}
	}
	follow(Event{Sequence: 999999, Tick: b.now + 1, Kind: "actor_introduced", ActorID: x, Payload: EventPayload{Target: y}})
	if reached(x) != 2 || reached(y) != 2 {
		t.Fatalf("the meeting didn't count in both stories: %d, %d", reached(x), reached(y))
	}
	if len(b.TownStory.Parts) != parts || len(b.TownStory.Plays) != 0 {
		t.Fatalf("stories %+v", b.TownStory)
	}
	// Played on: the parts go their own ways.
	for minute := range 6 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("p-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
	}
	b = c.town
	lines := b.TownStoryLines()
	t.Log("\n" + strings.Join(lines, "\n"))
	if !strings.HasPrefix(lines[0], "Story 1 of") {
		t.Fatal("the developer lines don't show each story")
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore:", b.Validate())
	}
}
