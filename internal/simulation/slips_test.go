// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Charm and intellect make a lie slip less often; at twenty between them it
// never does.
func TestTellingALieWell(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	liar := b.TownsfolkID(1)
	count := func(charm, intellect int) int {
		withTraits(b, liar, func(e *SpatialEntity) { e.Charm, e.Intellect = charm, intellect })
		n := 0
		for seq := range uint64(200) {
			if b.slips(liar, seq) {
				n++
			}
		}
		return n
	}
	clumsy, middling, smooth, perfect := count(1, 1), count(5, 5), count(8, 8), count(10, 10)
	if clumsy < 160 || middling < 70 || middling > 130 || smooth > 60 || perfect != 0 {
		t.Fatal("slips out of 200:", clumsy, middling, smooth, perfect)
	}
}

// A slip is seen by someone sharp-eyed enough, and more easily by someone who
// knows or likes the liar.
func TestSpottingASlip(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, liar := unrelated(t, b)
	withTraits(b, a, func(e *SpatialEntity) { e.Perception, e.Affection, e.AffectionFade, e.KnownBefore = 5, nil, nil, nil })
	if b.recognizes(a, liar) {
		t.Skip("they know each other")
	}
	if b.spots(a, liar) {
		t.Fatal("a stranger's slip was read at perception 5")
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Perception = spotLevel })
	if !b.spots(a, liar) {
		t.Fatal("sharp eyes missed it")
	}
	withTraits(b, a, func(e *SpatialEntity) {
		e.Perception, e.Affection, e.AffectionFade = 5, map[string]int{liar: likedLevel}, map[string]int{liar: b.affectionStep()}
	})
	if !b.spots(a, liar) {
		t.Fatal("someone who likes the liar missed it at perception 5")
	}
}

// Asking the culprit about last night, a sharp-eyed player sees them glance
// away: it is told, kept in the notebook and journal, and costs them a step
// of the player's trust. A culprit who lies perfectly never slips.
func TestTheCulpritsFaceSlips(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		m := b.Mystery
		if !b.Entities[m.Culprit].aware() || b.alibiWitness(player) == "" {
			continue
		}
		withTraits(b, m.Culprit, func(e *SpatialEntity) { e.Charm, e.Intellect = 1, 1 })
		withTraits(b, player, func(e *SpatialEntity) { e.Perception = 10 })
		seen := false
		for i := range 10 {
			before := b.Entities[player].Trust[m.Culprit]
			r := ask(t, c, m.Culprit, fmt.Sprint("ask-", i), LastNightLine)
			b = c.town
			if r.Status != "accepted" {
				t.Fatal(seed, r)
			}
			if strings.Contains(r.Message, "their eyes flick away from yours") {
				if b.Entities[player].Trust[m.Culprit] != before-1 {
					t.Fatal(seed, "the slip cost no trust", before, b.Entities[player].Trust[m.Culprit])
				}
				seen = true
				break
			}
		}
		if !seen {
			t.Fatal(seed, "a clumsy liar never slipped in ten tellings")
		}
		notes := b.Notebooks[player]
		if last := notes[len(notes)-1]; last.Action != SightExpression || last.Expression != glancedAway || last.Subject != m.Culprit {
			t.Fatal(seed, "the notebook didn't keep it", last)
		}
		pages, _ := c.Journal(player)
		journal := fmt.Sprint(pages)
		if !strings.Contains(journal, "I saw "+b.theName(m.Culprit)+" glance away.") {
			t.Fatal(seed, "the journal didn't keep it")
		}
		if !restores(t, b, c) {
			t.Fatal(b.Validate())
		}

		withTraits(b, m.Culprit, func(e *SpatialEntity) { e.Charm, e.Intellect = 10, 10 })
		for i := range 5 {
			if r := ask(t, c, m.Culprit, fmt.Sprint("smooth-", i), LastNightLine); strings.Contains(r.Message, "flick away") {
				t.Fatal(seed, "a perfect liar slipped")
			}
		}
		return
	}
	t.Fatal("no culprit to ask in 12 towns")
}

// A glance away in an older town is rejected.
func TestOldTownsDontSlip(t *testing.T) {
	t.Parallel()
	old := feelingsTown(t, 42).town
	if old.Notebooks == nil {
		old.Notebooks = map[string][]NotebookEntry{}
	}
	old.Notebooks[player] = []NotebookEntry{{Tick: 1, SourceSequence: 1, Subject: guest, Action: SightExpression, Expression: glancedAway}}
	if old.validateNotebooks(1) == nil {
		t.Fatal("a slip in an older town was accepted")
	}
}
