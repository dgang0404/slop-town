// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestCheckInAccountPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < checkInAccountWordingVersion || b.Phrases["check-in-repeat"] == "" || b.Phrases["confront-reply-confessed"] == "" {
		t.Fatal("missing check-in account phrases", b.ContentVersion)
	}
	if b.repeatWords() != "Could you say that again? I missed what you said." {
		t.Fatal("repeat wording", b.repeatWords())
	}
	if b.checkInStatePhrase(doingFine) != "felt fine" {
		t.Fatal("check-in state wording")
	}
}

func TestShakenCheckInAgreesWithSpeaker(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < verbAgreementVersion || b.Phrases["check-in-state-shaken-singular"] == "" {
		t.Fatal("missing singular shaken phrase", b.ContentVersion)
	}
	for subject, want := range map[string]string{
		"she": "was having a hard time", "he": "was having a hard time", "I": "was having a hard time",
		"they": "were having a hard time", "you": "were having a hard time",
	} {
		if got := b.checkInStateOf(shaken, subject); got != want {
			t.Fatal(subject, got)
		}
	}
	if got := b.checkInStateOf(doingFine, "she"); got != "felt fine" {
		t.Fatal("fine", got)
	}
	var id string
	for eid, e := range b.Entities {
		if e.Kind == Actor && e.PronounSubject == "she" {
			id = eid
			break
		}
	}
	if id == "" {
		t.Skip("seed 42 has no one saved as she")
	}
	fact := NotebookEntry{Target: id, Condition: shaken}
	if got := b.saidOfThemselves(fact.Target, b.checkInStateOf(fact.Condition, b.pronounSubject(fact.Target))); got != "She said she was having a hard time" {
		t.Fatal(got)
	}
	b.ContentVersion = streetBusinessCatalogVersion
	if got := b.checkInStateOf(shaken, "she"); got != "were having a hard time" {
		t.Fatal("older town changed", got)
	}
}

func TestBookFramesAResidentAsANeighbour(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	twelfth := b.playList()[0]
	if twelfth.ID != "twelfth-night" {
		t.Fatal("first play", twelfth.ID)
	}
	b.Difficulty = Easy
	if !b.startsAsResident() || b.bookLead() != "A neighbour's days" || b.playStageTitle(twelfth, 0) != "A familiar town" {
		t.Fatal("resident framing", b.bookLead(), b.playStageTitle(twelfth, 0))
	}
	if b.Phrases["book-lead-resident"] == "" || b.Phrases["play-stage-twelfth-night-0-title-resident"] == "" {
		t.Fatal("resident framing phrases not loaded from the catalog")
	}
	b.Difficulty = Hard
	if b.startsAsResident() || b.bookLead() != "A stranger's days" || b.playStageTitle(twelfth, 0) != "A stranger in town" {
		t.Fatal("newcomer framing", b.bookLead(), b.playStageTitle(twelfth, 0))
	}
	b.Difficulty = Easy
	b.ContentVersion = verbAgreementVersion
	if b.bookLead() != "A stranger's days" || b.playStageTitle(twelfth, 0) != "A stranger in town" {
		t.Fatal("older town changed", b.bookLead())
	}
}
