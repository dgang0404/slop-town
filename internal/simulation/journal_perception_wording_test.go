// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestJournalPerceptionPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < journalPerceptionWordingVersion || b.Phrases["reread-voices-nearby"] == "" {
		t.Fatal("missing journal perception phrases", b.ContentVersion)
	}
	got := b.personalObservation("You are on the street.")
	if got.Kind != OnStreet || got.Text != "You are on the street." {
		t.Fatal("personal observation", got)
	}
}
