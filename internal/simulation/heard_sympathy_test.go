// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Sympathy someone overheard is a beat of their story from version 232.
func TestHeardSympathyIsABeat(t *testing.T) {
	t.Parallel()
	b := &Town{ContentVersion: latestContentVersion, Notebooks: map[string][]NotebookEntry{
		"town/player": {{SourceSequence: 9, Aside: true, Sympathy: "town/arjun"}},
	}}
	if !b.heardSympathy("town/player", 9) || b.heardSympathy("town/player", 8) || b.heardSympathy("town/ivan", 9) {
		t.Fatal("heard the wrong sympathy")
	}
	if w := beatWeights[BeatSympathyHeard] + firstWeight; w < matteredWeight {
		t.Fatal("the first overheard sympathy isn't told:", w)
	}
}
