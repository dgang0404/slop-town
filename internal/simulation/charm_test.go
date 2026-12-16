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
	t.Parallel()
	checkStatStarts(t, "charm", func(e SpatialEntity) int { return e.Charm }, [2]int{4, 8})
}

// From charm 6 an apology to someone visibly irritated eases it a step.
func TestAnApologySmoothsThingsOver(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c, _ := questTown(t, "wooden-spoon")
	b := c.town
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
	if r.Status != "accepted" || !strings.Contains(r.Message, "No harm done.") || c.town.Entities[guest].Irritated != 1 {
		t.Fatal(r.Message, c.town.Entities[guest].Irritated)
	}
}

// From charm 7 a first introduction makes a friend a step sooner; once known,
// introducing yourself again is refused, so it can't add more.
func TestCharmMakesAFirstImpression(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	for charm, want := range map[int]int{firstImpressionLvl - 1: 0, firstImpressionLvl: 1} {
		c, _ := questTown(t, "wooden-spoon")
		withTraits(c.town, player, func(e *SpatialEntity) { e.Charm = charm })
		withTraits(c.town, guest, func(e *SpatialEntity) {
			e.Warm = 5
			e.KnownBefore = slices.DeleteFunc(slices.Clone(e.KnownBefore), func(id string) bool { return id == player }) // Strangers, so the player can introduce themselves.
		})
		if r := c.Submit(player, spatialProposal(c, "intro", ActionIntroduce, ActionArgs{Target: guest})); r.Status != "accepted" {
			t.Fatal(r)
		}
		if r := c.Submit(player, spatialProposal(c, "again", ActionIntroduce, ActionArgs{Target: guest})); r.Status != "rejected" {
			t.Fatal(r)
		}
		if got := c.town.Entities[guest].Affection[player]; got != want {
			t.Fatal(charm, got)
		}
	}
}

// Friendly words are practice at charm, at most one session an hour; other
// lines aren't.
func TestFriendlyWordsTrainCharm(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c, _ := questTown(t, "wooden-spoon")
	withTraits(c.town, player, func(e *SpatialEntity) { e.Charm = 5 })
	say := func(request string, line SpeechLine) {
		if r := c.Submit(player, spatialProposal(c, request, ActionSpeak, ActionArgs{Target: guest, Speech: line})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	say("news", SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"})
	if c.town.Entities[player].CharmPractice != 0 {
		t.Fatal("asking for news trained charm")
	}
	for i := range c.town.sessionsFor(5) {
		say(fmt.Sprint("hello-", i), SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"})
		if i == 0 {
			say("help", HelpLine)
			if got := c.town.Entities[player].CharmPractice; got != 1 {
				t.Fatal("an hour's friendliness counted twice", got)
			}
		}
		for m := range strengthPracticeGap {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", i, "-", m), ActionWait, ActionArgs{}))
		}
	}
	if p := c.town.Entities[player]; p.Charm != 6 || p.CharmPractice != 0 {
		t.Fatal(p.Charm, p.CharmPractice)
	}
	if !restores(t, c.town, c) {
		t.Fatal("charm practice doesn't restore")
	}
}

// The keepsake shows charm after intellect, and a broken charm is rejected.
func TestBrokenCharmIsRejected(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	if err := b.Validate(); err != nil {
		t.Fatal("the unbroken town was refused:", err)
	}
	if reading := strings.Join(b.mirrorReading("town/player").Lines(), "\n"); !strings.Contains(reading, fmt.Sprintf("Charm: %d of 10.\n", b.Entities["town/player"].Charm)) {
		t.Fatal(reading)
	}
	for name, breakIt := range map[string]func(*Town){
		"too charming":   func(b *Town) { withTraits(b, "town/player", func(e *SpatialEntity) { e.Charm = 11 }) },
		"charming spoon": func(b *Town) { withTraits(b, "town/workplace-1/tool", func(e *SpatialEntity) { e.Charm = 3 }) },
		"practice full": func(b *Town) {
			withTraits(b, "town/player", func(e *SpatialEntity) { e.CharmPractice = b.sessionsFor(e.Charm) })
		},
		"negative tick": func(b *Town) { withTraits(b, "town/player", func(e *SpatialEntity) { e.CharmTick = -1 }) },
	} {
		b := fullFeelingsTown(t, 42).town
		breakIt(b)
		if err := b.Validate(); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// checkStatStarts checks a stat's starting values in full towns on every
// level. The player's comes from the seed, so it's the same on every level.
// Everyone else's is drawn: within want for someone whose job gives
// experience in it, 2 to 8 otherwise (a career's lean never passes 8).
func checkStatStarts(t *testing.T, stat string, get func(SpatialEntity) int, want [2]int) {
	t.Helper()
	player, seen := -1, map[int]bool{}
	for _, level := range []string{Easy, Medium, Hard, SuperHard, SuperDuperDuperDuperHard} {
		b := fullTableTown(t, level).town
		for id, e := range b.Entities {
			if e.Kind != Actor {
				continue
			}
			got := get(e)
			if id == b.playerID() {
				if player != -1 && got != player {
					t.Fatal(stat, "the player's changed with the level", level, got, player)
				}
				player = got
				continue
			}
			r := [2]int{2, 8}
			if b.experiencedAt(id, stat) {
				r = want
			}
			if got < r[0] || got > r[1] {
				t.Fatal(stat, level, id, got, r)
			}
			seen[got] = true
		}
	}
	if player < 1 || len(seen) < 2 {
		t.Fatal(stat, "nothing drawn:", player, seen)
	}
}
