// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestSpatialPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < spatialWordingVersion || b.Phrases["spatial-knock-on"] == "" || b.Phrases["spatial-pause-walk"] == "" {
		t.Fatal("missing spatial wording phrases", b.ContentVersion)
	}
	if b.knockOnMessage("door") != "You knock on the door." || b.walkPausedMessage() != "You pause your walk." {
		t.Fatal("spatial wording")
	}
	if b.takeItemMessage("spoon", false) != "You take the spoon." || b.goIntoPlaceMessage("bakery") != "You go into bakery." {
		t.Fatal("spatial transfer and travel wording")
	}
	if b.readPagesMessage("book") != "You read a few pages of the book." || b.harvestMintSprigMessage("mint") != "You harvest a mint sprig from the mint." {
		t.Fatal("spatial read and harvest wording")
	}
}
