// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Depth item 3: a sized town should load the newest coordinator phrase slice.
func TestSizedTownLoadsLatestContentPhrases(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion != latestContentVersion {
		t.Fatal("content version", b.ContentVersion, latestContentVersion)
	}
	for _, id := range []string{
		"scene-on-street", "play-stage-hamlet-0-title", "spatial-home-enter-apartment",
		"grief-reply-open-0", "sympathy-heard", "reread-voices-nearby",
		"journal-plant-new-leaves", "visible-location-to", "check-in-repeat",
	} {
		if b.Phrases[id] == "" {
			t.Fatal("missing phrase", id)
		}
	}
}
