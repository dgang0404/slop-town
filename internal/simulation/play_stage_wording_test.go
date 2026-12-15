// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestPlayStagePhrasesLoadFromCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() || b.Phrases["play-stage-hamlet-0-title"] == "" || b.Phrases["crime-place-home"] == "" {
		t.Fatal("missing play stage phrases", b.ContentVersion)
	}
	hamlet := plays[4] // hamlet in base list
	if b.playStageTitle(hamlet, 0) != "A death" {
		t.Fatal("play stage title", b.playStageTitle(hamlet, 0))
	}
}
