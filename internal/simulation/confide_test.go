// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Feared, the culprit goes to the one they trust most and tells them, once,
// with nobody else they can see within earshot. The confidant remembers it,
// and it's a moment of their story.
// Version-112 saves keep the universal willingness to confide.
func TestTheCulpritConfides(t *testing.T) {
	told := 0
	for seed := range int64(16) {
		c, found := untilFoundLegacy(t, seed)
		if !found || !c.bakery.Entities[c.bakery.Mystery.Culprit].aware() {
			continue
		}
		c.bakery.ContentVersion = fearWaysVersion - 1
		m := *c.bakery.Mystery
		confidant := c.bakery.confidant()
		if r := ask(t, c, m.Culprit, "ask-culprit", LastNightLine); r.Status != "accepted" {
			t.Fatal(seed, r)
		}
		awayFromIt(c)
		if !waitUntil(t, c, "day", func() bool { return c.bakery.Mystery.Confided != "" }) {
			if confidant != "" && c.bakery.Entities[confidant].aware() {
				t.Log(seed, "had someone to tell, and didn't")
			}
			continue
		}
		b := c.bakery
		if b.Mystery.Confided != confidant || confidant == "" {
			t.Fatal(seed, "told", b.Mystery.Confided, "not", confidant)
		}
		told++
		i := slices.IndexFunc(b.Notebooks[confidant], func(n NotebookEntry) bool { return n.Confessed == m.Victim })
		if i < 0 || b.Notebooks[confidant][i].Subject != m.Culprit {
			for _, n := range b.Notebooks[confidant] {
				if n.Tick >= c.clock.Tick()-600 {
					t.Logf("%+v", n)
				}
			}
			t.Fatal(seed, "the confidant doesn't remember it", m.Culprit)
		}
		beats, err := b.Beats(confidant, historyVisit(c))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(beats, func(bt Beat) bool { return bt.Kind == BeatConfided && bt.With == m.Culprit }) {
			t.Fatal(seed, "being told isn't a moment of the confidant's story")
		}
		for owner, notes := range b.Notebooks {
			for _, n := range notes {
				if n.Confessed != "" && owner != confidant && !n.Fragment && !n.Aside {
					t.Fatal(seed, owner, n)
				}
			}
		}
		if b.confiding(c.clock.Tick()) {
			t.Fatal(seed, "they go on to tell it again")
		}
		if data, err := b.Snapshot(); err != nil {
			t.Fatal(err)
		} else if _, err := RestoreBakery(data, "bakery", c.clock); err != nil {
			t.Fatal(seed, "doesn't restore:", err)
		}
	}
	if told < 6 {
		t.Fatal("the culprit confided in only", told, "towns")
	}
}

// Listening from cover: the player, hidden round a corner within earshot of
// a culprit telling their confidant, hears the words, and the wait stops.
// Someone seen close by keeps the culprit quiet.
func TestOverhearingAConfidence(t *testing.T) {
	c, found := untilFound(t, 0)
	if !found {
		t.Skip()
	}
	b := c.bakery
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
	c := mysteryTown(t, 0)
	b := c.bakery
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
