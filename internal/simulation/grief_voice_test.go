// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// Someone in grief answers small talk in the plain or brief words, with no
// gesture; before version 228 a mourner could be chatty or warm.
func TestGriefMutesBrightVoices(t *testing.T) {
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		for _, id := range slices.Sorted(func(yield func(string) bool) {
			for id := range b.Entities {
				if !yield(id) {
					return
				}
			}
		}) {
			if b.mourns(id) == "" || b.Entities[id].Outgoing < outgoingLevel || b.Entities[id].Irritated > 0 {
				continue
			}
			bright := func() bool {
				for tick := range int64(200) {
					if _, voice := b.voicedAs("help-no", b.phrase("help-no", "Not right now, thanks."), id, "town/player", tick); voice == "chatty" || voice == "warm" {
						return true
					}
					if b.replyGesture("help-no", "plain", id, tick) != "" {
						return true
					}
				}
				return false
			}
			if bright() {
				t.Fatal(seed, id, "a mourner answered brightly")
			}
			b.ContentVersion = griefVoiceVersion - 1
			if !bright() {
				t.Fatal(seed, id, "an older town changed")
			}
			return
		}
	}
	t.Fatal("no outgoing mourner in 12 towns")
}
