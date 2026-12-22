// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Pausing a walk, losing your destination and heading home vary their words
// (word batch 13), and the memories still turn each wording into their own
// “I …” line.
func TestWalkLinesAreRememberedInAnyWords(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	for id, want := range map[string]string{
		"spatial-pause-walk":           "journal-outcome-pause-walk",
		"spatial-destination-moved":    "journal-outcome-destination-moved",
		"spatial-lose-destination":     "journal-outcome-lose-destination",
		"spatial-home-enter-apartment": "journal-outcome-head-apartment",
		"spatial-home-enter-house":     "journal-outcome-head-house",
	} {
		if !strings.Contains(b.Phrases[id], "{~") {
			t.Fatal(id, "isn't slotted:", b.Phrases[id])
		}
		mine := b.phrase(want, journalOutcomeFallback[want])
		body := b.Phrases[id]
		name := body[strings.Index(body, "{~")+2 : strings.Index(body, "}")]
		for _, word := range strings.Split(b.Phrases["words-"+name], "|") { // Every word the slot can draw.
			said := strings.Replace(body, "{~"+name+"}", word, 1)
			if got := JournalRemembered(b, said); got != mine {
				t.Errorf("%s %q remembered as %q, not %q", id, said, got, mine)
			}
		}
	}
}
