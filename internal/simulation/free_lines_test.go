// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Free lines: a few a day, own words up to the cap, read by marker and a word
// scan; what can't be made out is met by the listener's nature.
func TestFreeLines(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var other, third string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) && b.knowsForTalk(player, id) {
			if other == "" {
				other = id
			} else {
				third = id
				break
			}
		}
	}
	if other == "" || third == "" {
		t.Skip("too few townsfolk the player knows")
	}
	if FreeWords(strings.Repeat("a", freeLineLen+1)) != "" || FreeWords("  hello there  ") != "hello there" || FreeWords("a\x00b") != "" {
		t.Fatal("free words not held to the cap")
	}
	street := b.Entities[player].Placement
	street.Cell = b.workplaceDoorstep()
	p := b.Entities[player]
	p.Placement, p.Mood, p.MoodFade, p.Pleased, p.PleasedFade = street, maxMood, 1, 1, 1
	b.Entities[player] = p
	l := b.Entities[other]
	l.WakeAt, l.Placement, l.Asleep, l.HeldUntil, l.PausedUntil, l.BusyUntil = 0, street, false, 0, 0, 0
	b.Entities[other] = l
	b.now = 20 * 60
	if left := b.FreeLinesLeft(player); left < 2 || left > freeMost {
		t.Fatalf("a strong mood and a stir gave %d free lines", left)
	}
	if b.freeLinesToday(other) != 0 {
		t.Fatal("townsfolk given free lines")
	}
	view, err := b.Observe(c.scope, player)
	if err != nil {
		t.Fatal(err)
	}
	// Known, with an address to write to, and still no friend: no typed words.
	if b.bonded(player, other) {
		t.Fatal("friends before the story began")
	}
	b.Contacts = append(b.Contacts, sharedContact{Owner: player, Person: other, Address: "1 High Street", Number: "20"})
	if _, fail := b.freeLine(view, other, SpeechLine{Intent: FreeIntent}, "Hello there."); fail == nil || b.FreeLinesFor(player, other) != 0 {
		t.Fatal("typed words for somebody who's no friend")
	}
	for range 3 { // Well past liking, so a cross word later doesn't end it.
		b.warmTo(player, other)
		b.warmTo(other, player)
	}
	befriend(b, player, other)
	befriend(b, other, player)
	if b.FreeLinesFor(player, other) == 0 {
		t.Fatal("no typed words for a friend")
	}
	say := func(act, tone, words string) Exchange {
		t.Helper()
		effect, fail := b.freeLine(view, other, SpeechLine{Intent: FreeIntent, Topic: act, Tone: tone}, words)
		if fail != nil {
			t.Fatalf("%q: %v", words, fail.message)
		}
		x := effect.payload.Dialogue
		if x.Words != words || x.Reply == "" || strings.Contains(x.Reply, "{") {
			t.Fatalf("%q: %+v", words, x)
		}
		return x
	}
	if x := say("", "", "Thanks ever so much for yesterday."); x.Delivery != "warm" {
		t.Fatalf("thanks not picked out: %+v", x)
	}
	if x := say("", "", "You absolute idiot."); x.Delivery != "cross" {
		t.Fatalf("a cross line not picked out: %+v", x)
	}
	name := b.Entities[third].Name
	first, _, _ := strings.Cut(name, " ")
	if b.knowsForTalk(other, third) {
		if x := say("tell", "", "Did you hear "+first+" took up the fiddle?"); x.Delivery != "heard" || !strings.Contains(x.Reply, first) {
			t.Fatalf("a name told not picked out: %+v", x)
		}
	}
	if x := say("", "", "Zorp blat quux."); x.Delivery != "lost" {
		t.Fatalf("words nobody could follow understood: %+v", x)
	}
	before := b.FreeLinesLeft(player)
	effect, _ := b.freeLine(view, other, SpeechLine{Intent: FreeIntent, Topic: "thank"}, "Ta.")
	b.noteFreeLine(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: effect.payload})
	if b.FreeLinesLeft(player) != before-1 {
		t.Fatal("a free line said wasn't counted")
	}
	for b.FreeLinesLeft(player) > 0 {
		b.noteFreeLine(Event{Kind: "actors_conversed", ActorID: player, Tick: b.now, Payload: effect.payload})
	}
	if _, fail := b.freeLine(view, other, SpeechLine{Intent: FreeIntent}, "One more?"); fail == nil {
		t.Fatal("a free line past the day's")
	}
	if _, fail := b.freeLine(view, other, SpeechLine{Intent: FreeIntent, Topic: "conquer"}, "Hm."); fail == nil {
		t.Fatal("an unknown marker taken")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}
