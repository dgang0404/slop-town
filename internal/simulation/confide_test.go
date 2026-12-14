// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Listening from cover: the player, hidden round a corner within earshot of
// a culprit telling their confidant, hears the words, and the wait stops.
// Someone seen close by keeps the culprit quiet.
func TestOverhearingAConfidence(t *testing.T) {
	t.Parallel()
	c, found := untilFound(t, 0)
	if !found {
		t.Skip()
	}
	b := c.town
	m := b.Mystery
	confidant := b.confidant()
	if confidant == "" {
		t.Skip("no confidant in seed 0")
	}
	x := Exchange{Words: confessionWords(b.Entities[m.Victim].Name), Reply: "…", Statement: SpeechLine{Topic: m.Victim, Intent: confideIntent, Tone: "low"}}
	if !strings.Contains(x.Words, "It was me. "+b.Entities[m.Victim].Name+".") {
		t.Fatal(x.Words)
	}
	heard := NotebookEntry{Tick: 1, SourceSequence: 1, Action: ActionSpeak, Fragment: true, Confessed: m.Victim}
	if !b.stopsWait(heard, player) || !strings.Contains(b.confessionHeard(heard), "I couldn't tell who said it.") {
		t.Fatal("a fragment of a confession")
	}
	seen := NotebookEntry{Tick: 1, SourceSequence: 1, Action: ActionSpeak, Aside: true, Subject: m.Culprit, Target: confidant, Confessed: m.Victim}
	if !b.stopsWait(seen, player) || !strings.HasPrefix(b.confessionHeard(seen), capitalize(b.theName(m.Culprit))+" told ") {
		t.Fatal("an overheard confession", b.confessionHeard(seen))
	}
	if b.validConfession(player, NotebookEntry{Action: ActionSpeak, Murmur: true, Confessed: m.Victim}) ||
		b.validConfession(m.Culprit, NotebookEntry{Action: ActionSpeak, Subject: m.Culprit, Confessed: m.Victim}) {
		t.Fatal("a murmur, or the culprit's own words, kept as a heard confession")
	}
}

// Listening at a door: just outside a home's front door, words said near it
// inside come through; elsewhere on the street, or deep inside, they don't.
// And a confidence heard counts in Hamlet's questions and conscience.
func TestListeningAtTheDoor(t *testing.T) {
	t.Parallel()
	c := mysteryTown(t, 0)
	b := c.town
	h := b.Homes[0]
	if !b.atDoorOf(h.Outside, h.Entry) {
		t.Fatal("nothing heard through the door")
	}
	away := h.Outside
	away.Y++
	if b.atDoorOf(away, h.Entry) || b.atDoorOf(h.Outside, h.Outside) {
		t.Fatal("heard through a door from elsewhere")
	}
	hamlet := plays[slices.IndexFunc(plays, func(p Play) bool { return p.ID == "hamlet" })]
	for i, kind := range []string{BeatSawFall, BeatCaught, BeatWeapon} {
		if !slices.Contains(hamlet.Stages[i].Beats, kind) {
			t.Fatal(kind, "doesn't reach", hamlet.Stages[i].Title)
		}
	}
}
