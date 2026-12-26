// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Unasked, you can tell someone how you truly feel. A warm friend comforts
// a low day, which you can thank them for, and later asks after you; told
// once a day. A gift and a hand at work can be thanked for the same way.
func TestTellingHowYouFeelAndThanksForAKindness(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	player := b.playerID()
	friend := workerID(t, b, 0)
	b.now = tickAt(1, 600)
	for _, pair := range [][2]string{{player, friend}, {friend, player}} {
		e := b.Entities[pair[0]]
		e.Affection = setTo(e.Affection, pair[1], 9)
		b.Entities[pair[0]] = e
	}
	f := b.Entities[friend]
	f.Warm = 9
	b.Entities[friend] = f

	p := b.Entities[player]
	p.Mood, p.MoodFade = -3, b.moodStepFor(player, -3)
	b.Entities[player] = p
	var low DialogueChoice
	for _, c := range b.feelTellChoices(player, friend) {
		if c.Line.Topic == feelTellTopic+"low" {
			low = c
		}
	}
	if low.Words == "" {
		t.Fatalf("low, nothing to say so: %+v", b.feelTellChoices(player, friend))
	}
	if act := b.actOf(low.Line); act.key != "tell" {
		t.Fatalf("how you feel sits under %q", act.label)
	}
	effect := b.feelTell(player, friend, low)
	x := effect.payload.Dialogue
	if x.Reply == "" || x.Delivery != "warm" {
		t.Fatalf("a warm friend told of a low day answered %q (%q)", x.Reply, x.Delivery)
	}
	b.noteFeelTell(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: friend, Dialogue: x}})
	for _, c := range b.feelTellChoices(player, friend) {
		if c.Line == low.Line {
			t.Fatal("told twice in a day")
		}
	}
	b.now += feelBackAfter + 1
	if _, ok := b.feelBackChoice(friend, player); !ok {
		t.Fatal("told of a low day, the friend never asks after them")
	}

	if now, ok := b.thankKindChoice(player, friend); !ok || !strings.Contains(now.Words, b.phrase("kind-earlier", "earlier")) {
		t.Fatalf("comforted an hour ago, not thanked for earlier: %q", now.Words)
	}
	thanks, ok := b.thankKindChoice(player, friend)
	if !ok || thanks.Line.Topic != thankKindTopic+kindComfort || b.actOf(thanks.Line).key != "thank" {
		t.Fatalf("comforted, no thanks for it: %+v", thanks)
	}
	before := b.Entities[friend].Pleased
	tx := b.thankKind(player, friend, thanks).payload.Dialogue
	if tx.Reply == "" {
		t.Fatal("thanked for comfort, no answer")
	}
	b.noteThankKind(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: EventPayload{Target: friend, Dialogue: tx}})
	if b.Entities[friend].Pleased <= before {
		t.Fatal("being thanked didn't please them")
	}
	if _, ok := b.thankKindChoice(player, friend); ok {
		t.Fatal("thanked once, still offered")
	}

	b.kindnessDone(player, friend, kindGift, b.now)
	b.now = tickAt(2, 600)
	if c, ok := b.thankKindChoice(player, friend); !ok || c.Line.Topic != thankKindTopic+kindGift {
		t.Fatal("yesterday's gift can't be thanked for")
	}
	b.now = tickAt(3, 600)
	if _, ok := b.thankKindChoice(player, friend); ok {
		t.Fatal("a gift two days gone is still to thank for")
	}

	// Townsfolk tell only the feeling uppermost, never that they're all right.
	for _, c := range b.socialChoices(friend, player) {
		if c.Line.Topic == feelTellTopic+"fine" {
			t.Fatal("a townsperson offers to say they're all right")
		}
	}
}
