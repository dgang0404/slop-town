// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestSceneAppearancePhrasesLoadFromCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() || b.Phrases["visible-label-closed"] == "" {
		t.Fatal("missing scene appearance phrases", b.ContentVersion)
	}
	door := SpatialEntity{Kind: Door, Name: "pantry", Open: false}
	label, glyph, state := b.catalogEntityAppearance("", door, false)
	if label != "closed pantry" || glyph != "+" || state != "closed" {
		t.Fatal("door appearance", label, glyph, state)
	}
}
