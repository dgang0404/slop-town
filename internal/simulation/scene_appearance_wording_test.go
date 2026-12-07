// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestSceneAppearancePhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < sceneAppearanceWordingVersion || b.Phrases["play-line-quoted"] == "" || b.Phrases["visible-label-closed"] == "" {
		t.Fatal("missing scene appearance phrases", b.ContentVersion)
	}
	door := SpatialEntity{Kind: Door, Name: "pantry", Open: false}
	label, glyph, state := b.catalogEntityAppearance(door, false)
	if label != "closed pantry" || glyph != "+" || state != "closed" {
		t.Fatal("door appearance", label, glyph, state)
	}
	hamlet := plays[4].Stages[0].Lines[0]
	got := b.playStageLineQuoted(hamlet)
	if got == "" || !strings.HasPrefix(got, "“") {
		t.Fatal("play line quote", got)
	}
}
