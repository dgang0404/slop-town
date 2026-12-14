// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

func journalVisit(t *testing.T, input string, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	if code := runTown(append([]string{"-play", "-minute-clock=false"}, args...), strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatalf("bakery exited %d: %s", code, &diag)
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
	const want = "My journal\n\nChapter 1 — Inside the bakery\n\nI rested. I felt relieved.\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestJournalAcrossVisits(t *testing.T) {
	const empty = "I haven't recorded anything yet.\n"
	const route = "open door\ne\ne\nopen cupboard\ntake spatula\nput it in cupboard\nwait\n"
	path := filepath.Join(t.TempDir(), "bakery.sqlite")
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	args := []string{"-db", path, "-batch", "visit"}
	if got := journalVisit(t, "look\nactions all\nopen cupboard\njournal\nquit\n", args...); got != empty {
		t.Fatal(got)
	}
	if _, err := storage.SaveCheckpoint(path, scope); err != nil {
		t.Fatal(err)
	}
	want := journalVisit(t, route+"journal\n")
	if !strings.Contains(want, "I opened the cupboard. I saw the spatula in the cupboard.\nI took the spatula.\nI put the spatula in the cupboard.") ||
		strings.Contains(want, "town/") || strings.Contains(want, "@") {
		t.Fatal(want)
	}
	if got := journalVisit(t, route+"journal\n", append(args, "-narration", "story")...); got != want {
		t.Fatal(got)
	}
	head := func() storage.ReplayReport {
		t.Helper()
		r, err := storage.Replay(path, scope, 0)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	before := head()
	if before.Tick != 7 || before.Sequence != 14 {
		t.Fatal(before)
	}
	for _, input := range []string{"journal\n", route + "journal\n", "journal\njournal\n"} {
		got := journalVisit(t, input, args...)
		for _, reading := range strings.Split(got, "My journal\n") {
			if reading != want {
				t.Fatal(reading)
			}
		}
	}
	if got := journalVisit(t, "journal\n", append(args, "-timeline", "another")...); got != empty || head() != before {
		t.Fatal("journal crossed timeline or advanced the save", got)
	}

	// The receipt write fails after the rest of a turn has been staged.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TRIGGER fail_page BEFORE INSERT ON request_receipt
		BEGIN SELECT RAISE(FAIL,'interrupted save'); END`); err != nil {
		t.Fatal(err)
	}
	closeCrate := simulation.Proposal{Scope: scope, Version: 1, RequestID: "close", ByName: true, Action: simulation.ActionClose, Args: simulation.ActionArgs{Target: "cupboard"}}
	if _, _, err := storage.SubmitTown(path, scope, "town/player", closeCrate); err == nil || !strings.Contains(err.Error(), "interrupted save") {
		t.Fatal(err)
	}
	if got := journalVisit(t, "journal\n", args...); got != want || head() != before {
		t.Fatal("interrupted action left a journal entry", got)
	}
}

func TestJournalRemembersOnlyFirsthandEncounters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "town.sqlite")
	args := []string{"-practice", "-difficulty", "hard", "-db", path}
	upClose := journalVisit(t, strings.Repeat("wait\n", 12)+"journal\n", args...)
	for _, phrase := range []string{"The porter introduced themselves to me.", "The baker introduced themselves to me.", "I saw the baker sit down.", "I saw the porter sit down."} {
		if strings.Count(upClose, phrase) != 1 {
			t.Fatalf("wanted one %q in %s", phrase, upClose)
		}
	}
	away := journalVisit(t, "south\nsouth\n"+strings.Repeat("wait\n", 10)+"journal\n", append(args, "-timeline", "away")...)
	if strings.Contains(away, "introduced") || strings.Contains(away, "the baker sit down") || strings.Contains(upClose, "open the bakery door") {
		t.Fatalf("unwitnessed interaction in journal:\n%s\n%s", upClose, away)
	}
}

func TestJournalHearsAnotherActorsTurn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "town.sqlite")
	args := []string{"-practice", "-db", path}
	journalVisit(t, "south\njournal\n", args...)
	p := simulation.Proposal{Scope: simulation.Scope{WorldID: "town", TimelineID: "main"}, Version: 1,
		Action: simulation.ActionIntroduce, Args: simulation.ActionArgs{Target: "town/player"}}
	// Two addressed introductions are audible even though familiarity is only learned once.
	for _, id := range []string{"first", "again"} {
		p.RequestID = id
		r, _, err := storage.SubmitTown(path, p.Scope, "town/person-2", p)
		if err != nil || r.Status != "accepted" {
			t.Fatal(r, err)
		}
	}
	book := journalVisit(t, "journal\n", args...)
	if strings.Count(book, "The porter introduced themselves to me.") != 2 || strings.Contains(book, "I introduced myself") {
		t.Fatal(book)
	}
}

func TestJournalRecallsAWalk(t *testing.T) {
	book := journalVisit(t, "wait\neast\neast\neast\nsouth\nsouth\nwalk to cupboard\nopen it\njournal\n", "-practice")
	if strings.Count(book, "I walked toward the cupboard.") != 1 || strings.Count(book, "I reached the cupboard.") != 1 ||
		!strings.Contains(book, "My legs felt tired.") || !strings.Contains(book, "I opened the cupboard.") {
		t.Fatal(book)
	}
	lost := journalVisit(t, "wait\nwait\nwait\nwest\nnorth\nwalk to baker\njournal\n", "-practice")
	if !strings.Contains(lost, "I walked toward the baker. I lost sight of my destination.") {
		t.Fatal(lost)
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
