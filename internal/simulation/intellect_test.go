// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Everyone starts with an intellect: the player's from the difficulty, the
// baker's with some head for baking, the others' from the seed. The crate
// holds a recipe book.
func TestIntellectStarts(t *testing.T) {
	t.Parallel()
	checkStatStarts(t, "intellect", func(e SpatialEntity) int { return e.Intellect }, [2]int{4, 7})
	for _, level := range []string{Easy, SuperDuperDuperDuperHard} {
		if book := fullTableTown(t, level).town.Entities["town/book"]; book.ReadingLevel != recipeBookLevel || book.Placement.HolderID != "town/workplace-1/supplies" {
			t.Fatal(level, book)
		}
	}
}

// Reading the book takes the intellect it was written for, and reading is
// study, at most one session an hour; four sessions raise intellect a level.
func TestReadingTrainsIntellect(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := fullCrateTown(t, 5)
	if r := take(c, "town/book", "take-book"); r.Status != "accepted" {
		t.Fatal(r)
	}
	read := func(request string) Result {
		return c.Submit(player, spatialProposal(c, request, ActionRead, ActionArgs{Target: "town/book"}))
	}
	withTraits(c.town, player, func(e *SpatialEntity) { e.Intellect = recipeBookLevel - 1 })
	if r := read("too-hard"); r.Status != "accepted" || r.Message != "You try to read the recipe book, but the words won't come together." ||
		c.town.Entities[player].IntellectPractice != 0 {
		t.Fatal(r)
	}
	withTraits(c.town, player, func(e *SpatialEntity) { e.Intellect = 5 })
	for i := range c.town.sessionsFor(5) {
		if r := read(fmt.Sprint("read-", i)); r.Status != "accepted" || r.Message != "You read a few pages of the recipe book." {
			t.Fatal(r)
		}
		if i == 0 {
			read("read-again")
			if p := c.town.Entities[player]; p.IntellectPractice != 1 {
				t.Fatal("an hour's study counted twice", p.IntellectPractice)
			}
		}
		for m := range strengthPracticeGap {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", i, "-", m), ActionWait, ActionArgs{}))
		}
	}
	if p := c.town.Entities[player]; p.Intellect != 6 || p.IntellectPractice != 0 {
		t.Fatal(p.Intellect, p.IntellectPractice)
	}
	if r := c.Submit(player, spatialProposal(c, "read-spoon", ActionRead, ActionArgs{Target: "town/workplace-1/tool"})); r.Status == "accepted" {
		t.Fatal("read a spoon in the crate")
	}
	if !restores(t, c.town, c) {
		t.Fatal("study doesn't restore")
	}
}

// From intellect 6 the thoughtful question opens, and the answer is how the
// other person has been feeling.
func TestTheThoughtfulQuestion(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c, _ := questTown(t, "wooden-spoon")
	b := c.town
	has := func() bool {
		choices, _ := b.DialogueChoices(c.scope, player, guest)
		return slices.ContainsFunc(choices, func(d DialogueChoice) bool { return d.Line == MindLine })
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Intellect = thoughtfulLevel - 1 })
	if has() {
		t.Fatal("the thoughtful question is open below its level")
	}
	if r := c.Submit(player, spatialProposal(c, "not-yet", ActionSpeak, ActionArgs{Target: guest, Speech: MindLine})); r.Status == "accepted" {
		t.Fatal(r)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Intellect = thoughtfulLevel })
	if !has() {
		t.Fatal("the thoughtful question isn't open")
	}
	g, ok := b.hoping(guest)
	if _, remembers := b.strongestMemory(guest); !ok || remembers {
		t.Fatal("seed 42's guest has no hope, or a memory before it", ok)
	}
	hope := g.Hope
	t.Log(hope)
	for i, tc := range []struct {
		set   func(*SpatialEntity)
		reply string
	}{
		{func(e *SpatialEntity) {}, hope}, // Nothing pressing: what they hope for in life (goals.go).
		{func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 1, 60 }, "Honestly, something's been getting on my nerves."},
		{func(e *SpatialEntity) { e.Irritated, e.IrritatedFade, e.Embarrassed, e.EmbarrassedFade = 0, 0, 1, 60 }, "I made a fool of myself earlier"},
	} {
		withTraits(c.town, guest, tc.set)
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("mind-", i), ActionSpeak, ActionArgs{Target: guest, Speech: MindLine}))
		if r.Status != "accepted" || !strings.Contains(r.Message, tc.reply) {
			t.Fatal(i, r.Message)
		}
	}
}

// A quick learner picks up kneading in one session instead of two.
func TestQuickLearnersLearnFaster(t *testing.T) {
	t.Parallel()
	for intellect, want := range map[int]int{quickLearnerLevel - 1: 0, quickLearnerLevel: 1} {
		c := fullFeelingsTown(t, 42)
		b := c.town
		moveTo(b, "town/player", Placement{Cell: b.PrepCell})
		moveTo(b, workerID(t, b, 0), Placement{Cell: b.Entities[b.workplaceDoorID()].Placement.Cell})
		withTraits(b, "town/player", func(e *SpatialEntity) { e.Intellect = intellect })
		if r := c.Submit("town/player", spatialProposal(c, "knead", ActionKnead, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		if got := c.town.Entities["town/player"].BakingBouts; got != want {
			t.Fatal(intellect, got)
		}
	}
}

// The keepsake shows intellect after strength, and a save with an impossible
// intellect or reading level is rejected.
func TestBrokenIntellectIsRejected(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	if err := b.Validate(); err != nil {
		t.Fatal("the unbroken town was refused:", err)
	}
	if reading := strings.Join(b.mirrorReading("town/player").Lines(), "\n"); !strings.Contains(reading, fmt.Sprintf("Intellect: %d of 10.\n", b.Entities["town/player"].Intellect)) {
		t.Fatal(reading)
	}
	for name, breakIt := range map[string]func(*Town){
		"too clever":       func(b *Town) { withTraits(b, "town/player", func(e *SpatialEntity) { e.Intellect = 11 }) },
		"reading a person": func(b *Town) { withTraits(b, "town/guest", func(e *SpatialEntity) { e.ReadingLevel = 3 }) },
		"clever spoon":     func(b *Town) { withTraits(b, "town/workplace-1/tool", func(e *SpatialEntity) { e.Intellect = 3 }) },
		"study full": func(b *Town) {
			withTraits(b, "town/player", func(e *SpatialEntity) { e.IntellectPractice = b.sessionsFor(e.Intellect) })
		},
		"unreadable volume": func(b *Town) { withTraits(b, "town/book", func(e *SpatialEntity) { e.ReadingLevel = 11 }) },
	} {
		b := fullFeelingsTown(t, 42).town
		breakIt(b)
		if err := b.Validate(); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
