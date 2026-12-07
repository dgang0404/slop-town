// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestPlantJournalPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < plantJournalWordingVersion || b.Phrases["journal-plant-new-leaves"] == "" {
		t.Fatal("missing plant journal phrases", b.ContentVersion)
	}
	if b.journalPlantNewLeaves("mint planter") != "You see new leaves on the mint planter." {
		t.Fatal("new leaves journal line")
	}
	if b.sceneLocationAtLandmark("in the crate", "inside the bakery") != "in the crate inside the bakery" {
		t.Fatal("landmark location join", b.sceneLocationAtLandmark("in the crate", "inside the bakery"))
	}
}
