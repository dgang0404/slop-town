// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Someone who swears a lot swears back in any mood, and now and then swears
// into their own answers ("Shit. Not so good, to be honest."), so rough
// talk between two foul mouths reads as rough (owner, 25 December 2026:
// round 3's rough talk was "not even XX or adult").
func TestAFoulMouthSwearsBackAndIntoAnswers(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, roughPack()).town
	var a, z string
	for _, id := range b.closeGrown() {
		if a == "" {
			a = id
		} else if z == "" {
			z = id
		}
	}
	if z == "" {
		t.Fatal("no two grown-ups")
	}
	spot := b.Entities[a].Placement
	for id, e := range b.Entities {
		if e.Kind == Actor && id != a && id != z {
			e.Placement.Cell.X += 40 // No child within reach.
			e.Placement.Cell.Y += 40
			b.Entities[id] = e
		}
	}
	e := b.Entities[z]
	e.Placement, e.RoughHabit, e.Warm = spot, 9, 1
	b.Entities[z] = e
	woven := 0
	line := "Not so good, to be honest."
	for tick := int64(600); tick < 640; tick++ {
		b.now = tick
		reply := b.roughReply(a, z)
		if b.saidAs("rough-funny", reply) || b.saidAs("rough-cold", reply) || reply == "Ha. Fair enough." {
			t.Fatalf("at %d a foul mouth answered rough words with %q", tick, reply)
		}
		if got := b.roughened(z, a, line); got != line {
			if !strings.HasSuffix(got, " "+line) {
				t.Fatalf("an answer sworn into reads %q", got)
			}
			woven++
		}
	}
	if woven == 0 {
		t.Fatal("a foul mouth never swore into an answer")
	}
	quiet := b.Entities[a]
	quiet.RoughHabit = 1
	b.Entities[a] = quiet
	if b.roughHabit(a) < roughBackLevel {
		for tick := int64(600); tick < 640; tick++ {
			b.now = tick
			if got := b.roughened(a, z, line); got != line {
				t.Fatalf("someone who rarely swears swore into an answer: %q", got)
			}
		}
	}
}
