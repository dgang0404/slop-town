// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func journalVisit(t *testing.T, input string, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	if code := runTown(append([]string{"-play"}, args...), strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatalf("workplace exited %d: %s", code, &diag)
	}
	_, book, found := strings.Cut(out.String(), "My journal\n")
	if !found {
		t.Fatal(out.String())
	}
	return book
}

func TestJournalRecognizesPlaceAndPostureAcrossWordings(t *testing.T) {
	entries := []simulation.JournalEntry{
		{
			Action: simulation.ActionMove,
			Place:  simulation.JournalObservation{Kind: simulation.InWorkplace, Text: "You step into the shop."},
		},
		{
			Action: simulation.ActionRest, Outcome: "You rest for a turn.",
			Place: simulation.JournalObservation{Kind: simulation.InWorkplace, Text: "You are inside the shop."},
			Observations: []simulation.JournalObservation{
				{Kind: simulation.SittingDown, Text: "You take a seat."},
				{Kind: simulation.FeelingRelieved, Text: "A weight lifts."},
			},
		},
	}
	var out bytes.Buffer
	if err := writeJournal(&out, entries, nil); err != nil {
		t.Fatal(err)
	}
	const want = "My journal\n\nChapter 1 — Inside the workplace\n\nI rested. I felt relieved.\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestJournalLeadsDateTheFirstTelling(t *testing.T) {
	dayOne := simulation.TownDate{Day: 1, Season: "spring", Year: 1}
	dayTwo := simulation.TownDate{Day: 2, Season: "spring", Year: 1}
	heardBaker := simulation.AccountTelling{Teller: "baker", Date: dayOne}
	heardMiller := simulation.AccountTelling{Teller: "miller", Date: dayTwo}
	accounts := []simulation.HeardAccount{
		{Witness: "porter", Act: "me sit down", Tellings: []simulation.AccountTelling{heardBaker, heardMiller}},
		{Witness: "miller", Act: "the porter close the crate", Tellings: []simulation.AccountTelling{heardBaker}},
		{Witness: "baker", Act: "me open the crate", Tellings: []simulation.AccountTelling{heardMiller}},
	}
	var out bytes.Buffer
	if err := writeLeads(&out, accounts, nil); err != nil {
		t.Fatal(err)
	}
	const want = "Open leads\n\nDay 1 of spring, year 1\n" +
		"Did the porter see me sit down, as the baker said?\n" +
		"Did the miller see the porter close the crate, as the baker said?\n" +
		"\nDay 2 of spring, year 1\nDid the baker see me open the crate, as the miller said?\n"
	if out.String() != want {
		t.Fatal(out.String())
	}
}

func TestBusyJournalKeepsEncountersAndIndexes(t *testing.T) {
	town := &simulation.Town{ContentVersion: 261, SideStreets: []simulation.SideStreet{{}}, Entities: map[string]simulation.SpatialEntity{}}
	entries := make([]simulation.JournalEntry, 4)
	for i, id := range []string{"a", "b", "c", "d", "e", "f"} {
		town.Entities[id] = simulation.SpatialEntity{Kind: simulation.Actor}
		d := simulation.Discovery{Target: simulation.ObservedTarget{Ref: id, Name: id}, Label: id, Location: simulation.LocationHere}
		entries[i/2].FirstSeen = append(entries[i/2].FirstSeen, d)
	}
	entries[1].Conversation.WithRef = "a"
	entries[1].Witnessed = []simulation.WitnessedAction{{Actor: simulation.ObservedTarget{Ref: "b"}, Action: simulation.ActionOpen}}
	entries[1].Action = simulation.ActionGoHome
	folded, counts := passingFaces(entries, town)
	if len(folded) != 4 || folded["a"] || folded["b"] || counts[1] != 2 || counts[2] != 2 || len(entries[1].FirstSeen) != 2 {
		t.Fatal(folded, counts)
	}
	for in, want := range map[string]string{"You make your way there.": "I made my way there.", "You give the book to the porter.": "I gave the book to the porter."} {
		if got := simulation.JournalRemembered(town, in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}
