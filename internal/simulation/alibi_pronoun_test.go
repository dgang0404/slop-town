// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// An alibi's witness is spoken of with their own pronoun from version 229,
// and as “they” before it.
func TestAlibiWitnessPronoun(t *testing.T) {
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		w := b.alibiWitness("town/player")
		if w == "" || b.pronounSubject(w) == "they" {
			continue
		}
		x := &Exchange{}
		b.answerLastNight(x, "town/player", b.Mystery.Culprit)
		if want := " " + capitalize(b.pronounSubject(w)) + " saw me there."; !strings.HasSuffix(x.Reply, want) {
			t.Fatal(seed, x.Reply, want)
		}
		b.ContentVersion = alibiPronounVersion - 1
		x = &Exchange{}
		b.answerLastNight(x, "town/player", b.Mystery.Culprit)
		if !strings.HasSuffix(x.Reply, " They saw me there.") {
			t.Fatal(seed, "an older town changed:", x.Reply)
		}
		return
	}
	t.Fatal("no witness with she or he in 12 towns")
}
