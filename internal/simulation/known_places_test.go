// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestAResidentHasNoFirstVisitToTheShops(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	b.Difficulty = Easy
	player := b.playerID()
	shop := StoryMoment{Beat: Beat{Kind: BeatPlace, Place: b.InteriorID}}
	if !b.startsAsResident() || !b.knownPlaceBeat(player, shop) {
		t.Fatal("a resident player was told a first visit to the workplace")
	}
	if !b.knownPlaceBeat(b.TownsfolkID(1), shop) {
		t.Fatal("a townsperson was told a first visit to the workplace")
	}
	if home := b.Homes[0].FloorID; home != "" && b.knownPlaceBeat(player, StoryMoment{Beat: Beat{Kind: BeatPlace, Place: home}}) {
		t.Fatal("a first time inside someone's home went untold")
	}
	b.Difficulty = Hard
	if b.startsAsResident() || b.knownPlaceBeat(player, shop) {
		t.Fatal("a newcomer's first visit went untold")
	}
	b.Difficulty = Easy
	b.ContentVersion = knownPlacesVersion - 1
	if b.knownPlaceBeat(player, shop) {
		t.Fatal("older town changed")
	}
}

func TestTheTempestFramesAResident(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	b.Difficulty = Easy
	var tempest Play
	for _, p := range b.playList() {
		if p.ID == "the-tempest" {
			tempest = p
		}
	}
	if got := b.playStageTitle(tempest, 0); got != "Home shores" {
		t.Fatal("resident title", got)
	}
	if b.Phrases["play-stage-the-tempest-0-title-resident"] == "" {
		t.Fatal("resident title not loaded from the catalog")
	}
	b.ContentVersion = knownPlacesVersion - 1
	if got := b.playStageTitle(tempest, 0); got != "A strange shore" {
		t.Fatal("older town changed", got)
	}
}
