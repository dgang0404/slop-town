// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestSceneLocationPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < sceneLocationWordingVersion || b.Phrases["visible-location-to"] == "" {
		t.Fatal("missing scene location phrases", b.ContentVersion)
	}
	if b.relativeLocationPhrase(CellPosition{}, CellPosition{}) != "here" {
		t.Fatal("here wording")
	}
	from := CellPosition{X: 1, Y: 1}
	to := CellPosition{X: 0, Y: 1}
	if b.relativeLocationPhrase(from, to) != "to the west" {
		t.Fatal("bearing wording", b.relativeLocationPhrase(from, to))
	}
	if b.sceneCarryLine("spoon") != "You carry the spoon." {
		t.Fatal("carry line", b.sceneCarryLine("spoon"))
	}
}
