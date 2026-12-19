// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// TestPostRound: in a large town with a post office, a letter goes with the
// next round that goes, at least half an hour after it was posted; a round
// that doesn't go leaves its letters for the next, and the post office's
// people say so. Elsewhere letters take three hours, as before
// (post_round.go).
func TestPostRound(t *testing.T) {
	t.Parallel()
	small := townOf(t, 42, TownVillage, 0, nil).town
	if small.postOffice() != nil || small.letterArrives(letter{Tick: 100}) != 100+small.mailDelay() {
		t.Fatal("a village has post rounds")
	}
	var b *Town
	for seed := int64(1); seed < 40 && b == nil; seed++ {
		if town := townWith(t, seed, TownLarge, 0, -1, nil).town; town.postOffice() != nil {
			b = town
		}
	}
	if b == nil {
		t.Skip("no large town with a post office")
	}
	po := b.postOffice()
	missed := false
	for day := int64(1); day <= 60; day++ {
		rounds := b.postRoundsOn(po, day)
		for _, r := range rounds {
			if r.carrier != "" && !worksAt(po, r.carrier) {
				t.Fatalf("day %d: %s takes the round but doesn't work there", day, r.carrier)
			}
			posted := tickOf(day, r.minute) - int64(postCollect.most) - 5 // In good time for this round.
			at := b.letterArrives(letter{Tick: posted})
			if at < posted+b.minutes(postCollect) {
				t.Fatalf("day %d: a letter arrived before it could be collected", day)
			}
			if r.carrier != "" && at != tickOf(day, r.minute) {
				t.Fatalf("day %d: a letter missed the %s round that went", day, r.name)
			}
			if r.carrier == "" {
				missed = true
				if at <= tickOf(day, r.minute) {
					t.Fatalf("day %d: a letter went with the %s round that didn't", day, r.name)
				}
				b.now = tickOf(day, r.minute) + 1
				for _, who := range staffOf(po) {
					if words, ok := b.postRoundWords(who); !ok || !strings.Contains(words, "didn't go out") {
						t.Fatalf("day %d: the post office doesn't say the %s round didn't go: %q", day, r.name, words)
					}
				}
				t.Logf("day %d: the %s round didn't go; a letter for it arrived on day %d", day, r.name, townDay(at))
			}
		}
	}
	if !missed {
		t.Fatal("no round missed in 60 days")
	}
}
