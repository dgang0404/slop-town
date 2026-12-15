// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestLandmarkPhrasesLoadFromCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() || b.Phrases["scene-landmark-on-street"] == "" {
		t.Fatal("missing landmark phrases", b.ContentVersion)
	}
	if b.landmarkPhrase(OnStreet) != "outside on the street" {
		t.Fatal("street landmark", b.landmarkPhrase(OnStreet))
	}
	if b.landmarkPhrase(InHostedBasement) != "in the basement" {
		t.Fatal("basement landmark", b.landmarkPhrase(InHostedBasement))
	}
}
