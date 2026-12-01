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
	for level, want := range map[string]int{Easy: 6, Medium: 5, Hard: 4, SuperHard: 3, SuperDuperDuperDuperHard: 3} {
		b := tableTown(t, level).bakery
		if got := b.Entities["bakery/player"].Intellect; got != want {
			t.Fatal(level, got)
		}
		for id, r := range map[string][2]int{"bakery/baker": {4, 7}, "bakery/porter": {2, 8}, "bakery/guest": {2, 8}, "bakery/clerk": {2, 8}} {
			if got := b.Entities[id].Intellect; got < r[0] || got > r[1] {
				t.Fatal(level, id, got)
			}
		}
		if book := b.Entities["bakery/book"]; book.ReadingLevel != recipeBookLevel || book.Placement.HolderID != "bakery/crate" {
			t.Fatal(book)
		}
	}
	if b := secondTableTown(t, false).bakery; b.Entities["bakery/player"].Intellect != 0 || b.Entities["bakery/book"].Kind != "" {
		t.Fatal("a practice town has intellect")
	}
}

// Reading the book takes the intellect it was written for, and reading is
// study, at most one session an hour; four sessions raise intellect a level.
func TestReadingTrainsIntellect(t *testing.T) {
	const player = "bakery/player"
	c := crateTown(t, 5)
	if r := take(c, "bakery/book", "take-book"); r.Status != "accepted" {
		t.Fatal(r)
	}
	read := func(request string) Result {
		return c.Submit(player, spatialProposal(c, request, ActionRead, ActionArgs{Target: "bakery/book"}))
	}
	withTraits(c.bakery, player, func(e *SpatialEntity) { e.Intellect = recipeBookLevel - 1 })
	if r := read("too-hard"); r.Status != "accepted" || r.Message != "You try to read the recipe book, but the words won't come together." ||
		c.bakery.Entities[player].IntellectPractice != 0 {
		t.Fatal(r)
	}
	withTraits(c.bakery, player, func(e *SpatialEntity) { e.Intellect = 5 })
	for i := range c.bakery.sessionsFor(5) {
		if r := read(fmt.Sprint("read-", i)); r.Status != "accepted" || r.Message != "You read a few pages of the recipe book." {
			t.Fatal(r)
		}
		if i == 0 {
			read("read-again")
			if p := c.bakery.Entities[player]; p.IntellectPractice != 1 {
				t.Fatal("an hour's study counted twice", p.IntellectPractice)
			}
		}
		for m := range strengthPracticeGap {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", i, "-", m), ActionWait, ActionArgs{}))
		}
	}
	if p := c.bakery.Entities[player]; p.Intellect != 6 || p.IntellectPractice != 0 {
		t.Fatal(p.Intellect, p.IntellectPractice)
	}
	if r := c.Submit(player, spatialProposal(c, "read-spoon", ActionRead, ActionArgs{Target: "bakery/spoon"})); r.Status == "accepted" {
		t.Fatal("read a spoon in the crate")
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("study doesn't restore")
	}
}

// From intellect 6 the thoughtful question opens, and the answer is how the
// other person has been feeling.
func TestTheThoughtfulQuestion(t *testing.T) {
	const player, guest = "bakery/player", "bakery/guest"
	c, _ := questTown(t, "wooden-spoon")
	b := c.bakery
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
	for i, tc := range []struct {
		set   func(*SpatialEntity)
		reply string
	}{
		{func(e *SpatialEntity) {}, "Nothing much, really."},
		{func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 1, 60 }, "Honestly, something's been getting on my nerves."},
		{func(e *SpatialEntity) { e.Irritated, e.IrritatedFade, e.Mood, e.MoodFade = 0, 0, -2, 60 }, "I've been feeling low lately."},
	} {
		withTraits(c.bakery, guest, tc.set)
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("mind-", i), ActionSpeak, ActionArgs{Target: guest, Speech: MindLine}))
		if r.Status != "accepted" || !strings.Contains(r.Message, tc.reply) {
			t.Fatal(i, r.Message)
		}
	}
}

// A quick learner picks up kneading in one session instead of two.
func TestQuickLearnersLearnFaster(t *testing.T) {
	for intellect, want := range map[int]int{quickLearnerLevel - 1: 0, quickLearnerLevel: 1} {
		c := feelingsTown(t, 42)
		b := c.bakery
		moveTo(b, "bakery/player", Placement{Cell: b.PrepCell})
		moveTo(b, "bakery/baker", Placement{Cell: b.Entities["bakery/door"].Placement.Cell})
		withTraits(b, "bakery/player", func(e *SpatialEntity) { e.Intellect = intellect })
		if r := c.Submit("bakery/player", spatialProposal(c, "knead", ActionKnead, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		if got := c.bakery.Entities["bakery/player"].BakingBouts; got != want {
			t.Fatal(intellect, got)
		}
	}
}

// The keepsake shows intellect after strength, and a save with an impossible
// intellect or reading level is rejected.
func TestBrokenIntellectIsRejected(t *testing.T) {
	b := feelingsTown(t, 42).bakery
	if reading := strings.Join(b.mirrorReading("bakery/player").Lines(), "\n"); !strings.HasPrefix(reading, "Strength: 4 of 10.\nIntellect: 4 of 10.\n") {
		t.Fatal(reading)
	}
	for name, breakIt := range map[string]func(*Bakery){
		"too clever":       func(b *Bakery) { withTraits(b, "bakery/player", func(e *SpatialEntity) { e.Intellect = 11 }) },
		"reading a person": func(b *Bakery) { withTraits(b, "bakery/guest", func(e *SpatialEntity) { e.ReadingLevel = 3 }) },
		"clever spoon":     func(b *Bakery) { withTraits(b, "bakery/spoon", func(e *SpatialEntity) { e.Intellect = 3 }) },
		"study full": func(b *Bakery) {
			withTraits(b, "bakery/player", func(e *SpatialEntity) { e.IntellectPractice = b.sessionsFor(e.Intellect) })
		},
		"unreadable volume": func(b *Bakery) { withTraits(b, "bakery/book", func(e *SpatialEntity) { e.ReadingLevel = 11 }) },
	} {
		b := feelingsTown(t, 42).bakery
		breakIt(b)
		if err := b.Validate(); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
