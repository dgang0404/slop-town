// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestGriefConfessionPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < griefConfessionWordingVersion || b.Phrases["sympathy-heard"] == "" {
		t.Fatal("missing grief confession phrases", b.ContentVersion)
	}
	line := b.confessionWordsLine("Alder")
	if line != "I have to tell someone. It was me. Alder. I never meant it to go so far." {
		t.Fatal("confession words", line)
	}
}
