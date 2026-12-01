// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Everyone starts with a charm: the player's from the difficulty, the
// porter's from rounds spent with people, the others' from the seed.
func TestCharmStarts(t *testing.T) {
	for level, want := range map[string]int{Easy: 6, Medium: 5, Hard: 4, SuperHard: 3, SuperDuperDuperDuperHard: 3} {
		b := tableTown(t, level).bakery
		if got := b.Entities["bakery/player"].Charm; got != want {
			t.Fatal(level, got)
		}
		for id, r := range map[string][2]int{"bakery/porter": {4, 8}, "bakery/baker": {2, 8}, "bakery/guest": {2, 8}, "bakery/clerk": {2, 8}} {
			if got := b.Entities[id].Charm; got < r[0] || got > r[1] {
				t.Fatal(level, id, got)
			}
		}
	}
	if b := secondTableTown(t, false).bakery; b.Entities["bakery/player"].Charm != 0 {
		t.Fatal("a practice town has charm")
	}
}

// From charm 6 an apology to someone visibly irritated eases it a step.
func TestAnApologySmoothsThingsOver(t *testing.T) {
	const player, guest = "bakery/player", "bakery/guest"
	c, _ := questTown(t, "wooden-spoon")
	b := c.bakery
	offered := func() bool {
		choices, _ := b.DialogueChoices(c.scope, player, guest)
		return slices.ContainsFunc(choices, func(d DialogueChoice) bool { return d.Line == ApologyLine })
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Charm = smoothingLevel })
	if offered() {
		t.Fatal("an apology is offered to someone who isn't irritated")
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 2, 60 })
	withTraits(b, player, func(e *SpatialEntity) { e.Charm = smoothingLevel - 1 })
	if offered() {
		t.Fatal("an apology is offered below its level")
	}
	if r := c.Submit(player, spatialProposal(c, "too-soon", ActionSpeak, ActionArgs{Target: guest, Speech: ApologyLine})); r.Status == "accepted" {
		t.Fatal(r)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Charm = smoothingLevel })
	if !offered() {
		t.Fatal("no apology offered")
	}
	r := c.Submit(player, spatialProposal(c, "sorry", ActionSpeak, ActionArgs{Target: guest, Speech: ApologyLine}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "No harm done.") || c.bakery.Entities[guest].Irritated != 1 {
		t.Fatal(r.Message, c.bakery.Entities[guest].Irritated)
	}
}

// From charm 7 a first introduction makes a friend a step sooner; once known,
// introducing yourself again makes no difference.
func TestCharmMakesAFirstImpression(t *testing.T) {
	const player, guest = "bakery/player", "bakery/guest"
	for charm, want := range map[int]int{firstImpressionLvl - 1: 0, firstImpressionLvl: 1} {
		c, _ := questTown(t, "wooden-spoon")
		withTraits(c.bakery, player, func(e *SpatialEntity) { e.Charm = charm })
		withTraits(c.bakery, guest, func(e *SpatialEntity) { e.Warm = 5 })
		for i := range 2 {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("intro-", i), ActionIntroduce, ActionArgs{Target: guest})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
		if got := c.bakery.Entities[guest].Affection[player]; got != want {
			t.Fatal(charm, got)
		}
	}
}

// Friendly words are practice at charm, at most one session an hour; other
// lines aren't.
func TestFriendlyWordsTrainCharm(t *testing.T) {
	const player, guest = "bakery/player", "bakery/guest"
	c, _ := questTown(t, "wooden-spoon")
	withTraits(c.bakery, player, func(e *SpatialEntity) { e.Charm = 5 })
	say := func(request string, line SpeechLine) {
		if r := c.Submit(player, spatialProposal(c, request, ActionSpeak, ActionArgs{Target: guest, Speech: line})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	say("news", SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"})
	if c.bakery.Entities[player].CharmPractice != 0 {
		t.Fatal("asking for news trained charm")
	}
	for i := range c.bakery.sessionsFor(5) {
		say(fmt.Sprint("hello-", i), SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"})
		if i == 0 {
			say("help", HelpLine)
			if got := c.bakery.Entities[player].CharmPractice; got != 1 {
				t.Fatal("an hour's friendliness counted twice", got)
			}
		}
		for m := range strengthPracticeGap {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", i, "-", m), ActionWait, ActionArgs{}))
		}
	}
	if p := c.bakery.Entities[player]; p.Charm != 6 || p.CharmPractice != 0 {
		t.Fatal(p.Charm, p.CharmPractice)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("charm practice doesn't restore")
	}
}

// The keepsake shows charm after intellect, and a broken charm is rejected.
func TestBrokenCharmIsRejected(t *testing.T) {
	b := feelingsTown(t, 42).bakery
	if reading := strings.Join(b.mirrorReading("bakery/player").Lines(), "\n"); !strings.HasPrefix(reading, "Strength: 4 of 10.\nIntellect: 4 of 10.\nCharm: 4 of 10.\n") {
		t.Fatal(reading)
	}
	for name, breakIt := range map[string]func(*Bakery){
		"too charming":   func(b *Bakery) { withTraits(b, "bakery/player", func(e *SpatialEntity) { e.Charm = 11 }) },
		"charming spoon": func(b *Bakery) { withTraits(b, "bakery/spoon", func(e *SpatialEntity) { e.Charm = 3 }) },
		"practice full": func(b *Bakery) {
			withTraits(b, "bakery/player", func(e *SpatialEntity) { e.CharmPractice = b.sessionsFor(e.Charm) })
		},
		"negative tick": func(b *Bakery) { withTraits(b, "bakery/player", func(e *SpatialEntity) { e.CharmTick = -1 }) },
	} {
		b := feelingsTown(t, 42).bakery
		breakIt(b)
		if err := b.Validate(); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
