// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestCoordinatorPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < coordinatorWordingVersion || b.Phrases["confront-prompt"] == "" || b.Phrases["plant-label-dry"] == "" {
		t.Fatal("missing coordinator phrases", b.ContentVersion)
	}
	label, _, state := b.plantConditionAppearance(soilDry, "mint")
	if label != "dry mint" || state != "dry" {
		t.Fatal("plant observation wording", label, state)
	}
}
