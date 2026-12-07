// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// Two visits to the same seed-42 town keep different accounts of the second table.
func TestSecondTableJournalsAcrossSQLiteRestart(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	const checkIn = "I heard the baker check in on the porter. They said they felt fine."
	// Either person at the table may open its talk, so count both.
	const table, clerkTable = "I heard the guest speak from the other table.", "I heard the clerk speak from the other table."
	for _, tc := range []struct {
		name, start        string
		checkIns, tables   int
		bothInOneParagraph bool
	}{
		{"between the circles", "south\nwait\n", 2, 2, true},
		{"at the shopfront", "wait\nwait\n", 2, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := filepath.Join(t.TempDir(), "tables.sqlite")
			journalVisit(t, "journal\n", "-second-table", "-seed", "42", "-db", db)
			if _, err := storage.SaveCheckpoint(db, scope); err != nil {
				t.Fatal(err)
			}
			journalVisit(t, tc.start+strings.Repeat("wait\n", 6)+"journal\n", "-db", db)
			mid, err := storage.SaveCheckpoint(db, scope)
			if err != nil || mid.Tick != 8 {
				t.Fatal(mid, err)
			}
			finish := strings.Repeat("wait\n", 8) + "journal\n"
			book := journalVisit(t, finish, "-db", db, "-batch", "finish")
			if strings.Count(book, "I heard the baker check in on the porter.") != tc.checkIns || strings.Count(book, table)+strings.Count(book, clerkTable) != tc.tables ||
				(strings.Contains(book, checkIn+" "+table) || strings.Contains(book, checkIn+" "+clerkTable)) != tc.bothInOneParagraph {
				t.Fatal(book)
			}
			if journalVisit(t, "journal\n", "-db", db) != book || journalVisit(t, finish, "-db", db, "-batch", "finish") != book {
				t.Fatal("reopen or retry changed the journal")
			}
			head, err := storage.Replay(db, scope, 0)
			if err != nil || head.Tick != 16 {
				t.Fatal(head, err)
			}
			if again, err := storage.Replay(db, scope, mid.Sequence); err != nil || again != head {
				t.Fatal(again, err)
			}
		})
	}
}

func TestAskTheGuestAboutTheTableAcrossRestart(t *testing.T) {
	db := filepath.Join(t.TempDir(), "tables.sqlite")
	const ask = "talk to guest\n5\ncancel\n"
	const words = "I asked the guest, “Have you had a chance to talk with anyone lately?” The guest replied, “I asked the clerk whether we should come back after closing.”"
	journalVisit(t, "south\n"+strings.Repeat("wait\n", 4)+"south\nwest\njournal\n", "-second-table", "-seed", "42", "-db", db)
	book := journalVisit(t, ask+"journal\n", "-db", db)
	if strings.Count(book, words) != 1 {
		t.Fatal(book)
	}
	if journalVisit(t, "journal\n", "-db", db) != book {
		t.Fatal("reopening changed the journal")
	}
}

func TestAskTheTableAcrossRestart(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	db := filepath.Join(t.TempDir(), "tables.sqlite")
	const asked = "I asked the table, “Have you had a chance to talk with anyone lately?” The clerk replied, “The guest asked me whether we should come back after closing.”"
	journalVisit(t, "journal\n", "-second-table", "-seed", "42", "-db", db)
	if _, err := storage.SaveCheckpoint(db, scope); err != nil {
		t.Fatal(err)
	}
	journalVisit(t, "south\nsouth\n"+strings.Repeat("wait\n", 6)+"journal\n", "-db", db)
	before, err := storage.Replay(db, scope, 0)
	if err != nil {
		t.Fatal(err)
	}
	const ask = "talk to the table\n1\njournal\n"
	book := journalVisit(t, ask, "-db", db, "-batch", "table")
	if strings.Count(book, asked) != 1 {
		t.Fatal(book)
	}
	// Retrying the batch repeats the recorded choice instead of asking again.
	if again := journalVisit(t, ask, "-db", db, "-batch", "table"); again != book {
		t.Fatal(again)
	}
	after, err := storage.Replay(db, scope, 0)
	if err != nil || after.Tick != before.Tick+1 {
		t.Fatal(before, after, err)
	}
	if journalVisit(t, "journal\n", "-db", db) != book {
		t.Fatal("reopening changed the journal")
	}
}

func TestClerkAnswersFirstAcrossRestart(t *testing.T) {
	db := filepath.Join(t.TempDir(), "tables.sqlite")
	const first = "I asked the guest, “What have you heard from other people?” The clerk answered first, “You told me you saw the porter sit down.”"
	journalVisit(t, "south\nsouth\n"+strings.Repeat("wait\n", 18)+"talk to clerk\n5\ncancel\njournal\n", "-second-table", "-seed", "42", "-db", db)
	book := journalVisit(t, "talk to guest\n7\ncancel\njournal\n", "-db", db)
	if strings.Count(book, first) != 1 {
		t.Fatal(book)
	}
	if journalVisit(t, "journal\n", "-db", db) != book {
		t.Fatal("reopening changed the journal")
	}
}

// Outgoing is a chance from version 37, so asking the guest again over
// several turns sometimes lets the guest answer. Reopening keeps each outcome.
func TestClerkSometimesLetsTheGuestAnswer(t *testing.T) {
	db := filepath.Join(t.TempDir(), "tables.sqlite")
	journalVisit(t, "south\nsouth\n"+strings.Repeat("wait\n", 18)+"talk to clerk\n5\ncancel\njournal\n", "-second-table", "-seed", "42", "-db", db)
	book := journalVisit(t, strings.Repeat("talk to guest\n7\ncancel\n", 8)+"journal\n", "-db", db)
	asked := strings.Count(book, "“What have you heard from other people?”")
	first := strings.Count(book, "The clerk answered first")
	self := strings.Count(book, "The guest replied, “I haven't heard a firsthand account I can pass on.”")
	if asked != 8 || first == 0 || self == 0 || first+self != asked {
		t.Fatal(asked, first, self, book)
	}
	if journalVisit(t, "journal\n", "-db", db) != book {
		t.Fatal("reopening changed the journal")
	}
}

// From version 38 outgoing level weighs who opens the table's talk, so over a long
// wait the journal hears the clerk speak too. Reopening keeps each line.
func TestEitherPersonOpensTheTableAcrossRestart(t *testing.T) {
	db := filepath.Join(t.TempDir(), "tables.sqlite")
	journalVisit(t, "south\n"+strings.Repeat("wait\n", 60)+"journal\n", "-second-table", "-seed", "42", "-db", db)
	book := journalVisit(t, strings.Repeat("wait\n", 60)+"journal\n", "-db", db)
	if !strings.Contains(book, "I heard the guest speak from the other table.") || !strings.Contains(book, "I heard the clerk speak from the other table.") {
		t.Fatal(book)
	}
	if journalVisit(t, "journal\n", "-db", db) != book {
		t.Fatal("reopening changed the journal")
	}
}

// An introverted table that knows nothing stays quiet, which embarrasses the asker.
// Telling the clerk something earns thanks, which pleases them.
func TestTableFeelingsAcrossRestart(t *testing.T) {
	db := filepath.Join(t.TempDir(), "introverted.sqlite")
	asked := journalVisit(t, "south\nsouth\ntalk to the table\n4\njournal\n", "-second-table", "-minute-clock", "-seed", "18", "-db", db)
	const silence = "I asked the table, “What sounds have you heard lately?” Nobody answered. My face felt warm."
	if !strings.Contains(asked, silence) {
		t.Fatal(asked)
	}
	if book := journalVisit(t, "journal\n", "-db", db); strings.Count(book, silence) != 1 {
		t.Fatal(book)
	}
	told := journalVisit(t, "south\nsouth\n"+strings.Repeat("wait\n", 18)+"talk to clerk\n5\ncancel\njournal\n", "-second-table", "-seed", "42", "-db", filepath.Join(t.TempDir(), "thanks.sqlite"))
	if !strings.Contains(told, "The clerk replied, “Thanks for telling me.” I felt a small glow of pleasure.") {
		t.Fatal(told)
	}
}

// On seed 145 the table is introverted. It goes quiet for a stranger, but after the
// player introduces themselves to both, the clerk answers.
func TestIntroductionsDrawOutAShyTableAcrossRestart(t *testing.T) {
	db := filepath.Join(t.TempDir(), "company.sqlite")
	journalVisit(t, "north\nnorth\ntalk to the table\n4\nintroduce yourself to guest\nintroduce yourself to clerk\njournal\n", "-second-table", "-minute-clock", "-seed", "145", "-db", db)
	book := journalVisit(t, "wait 30\nwait 30\ntalk to the table\n4\njournal\n", "-db", db)
	for _, want := range []string{
		"I asked the table, “What sounds have you heard lately?” Nobody answered. My face felt warm.",
		"I introduced myself to the clerk.",
		"I asked the table, “What sounds have you heard lately?” The clerk replied, “Nothing comes to mind.”",
	} {
		if !strings.Contains(book, want) {
			t.Fatal(want, book)
		}
	}
}

// Embarrassed by a silent table of strangers, the player is introverted for
// the moment: the table offers quiet questions to one person instead.
func TestQuietQuestionAcrossRestart(t *testing.T) {
	db := filepath.Join(t.TempDir(), "quiet.sqlite")
	journalVisit(t, "south\nsouth\ntalk to the table\n4\njournal\n", "-second-table", "-minute-clock", "-seed", "18", "-db", db)
	book := journalVisit(t, "talk to the table\n8\njournal\n", "-db", db)
	if !strings.Contains(book, "I quietly asked the clerk, “What sounds have you heard lately?” The clerk answered quietly, “Nothing comes to mind.”") {
		t.Fatal(book)
	}
}

// Just after the table speaks, the player can cut in. On seed 42 at 7:05 it lands.
func TestCuttingInAcrossRestart(t *testing.T) {
	db := filepath.Join(t.TempDir(), "cut.sqlite")
	journalVisit(t, "south\nsouth\nwait\nwait\njournal\n", "-second-table", "-minute-clock", "-seed", "42", "-db", db)
	book := journalVisit(t, "talk to the table\n5\njournal\n", "-db", db)
	if !strings.Contains(book, "I cut in on the guest, “Have you had a chance to talk with anyone lately?” The clerk replied, “The guest asked me whether we should come back after closing.”") {
		t.Fatal(book)
	}
	// The guest was talked over, and the player saw it in their face (version 45).
	if !strings.Contains(book, "I saw the guest's jaw tighten.") {
		t.Fatal(book)
	}
}

// On seed 70 the introverted table speaks up after a few minutes to say nothing comes to mind.
func TestBreakingASilenceAcrossRestart(t *testing.T) {
	db := filepath.Join(t.TempDir(), "silence.sqlite")
	journalVisit(t, "south\nsouth\nwait\nwait\nwait\njournal\n", "-second-table", "-minute-clock", "-seed", "70", "-db", db)
	book := journalVisit(t, "talk to the table\n4\njournal\n", "-db", db)
	if !strings.Contains(book, "I asked the table, “What sounds have you heard lately?”") || !strings.Contains(book, "replied, “Nothing comes to mind.”") ||
		strings.Contains(book, "My face felt warm.") {
		t.Fatal(book)
	}
}

// After the player cuts in at 7:05, the irritated guest talks over one of the
// player's later questions to the table. Since version 59 a long run of
// questions wears the table out, so it takes more of them to happen.
func TestTheGuestTalksOverThePlayerAcrossRestart(t *testing.T) {
	db := filepath.Join(t.TempDir(), "over.sqlite")
	journalVisit(t, "south\nsouth\nwait\nwait\ntalk to the table\n5\njournal\n", "-second-table", "-minute-clock", "-seed", "42", "-db", db)
	book := journalVisit(t, strings.Repeat("talk to the table\n2\n", 40)+"journal\n", "-db", db)
	if !strings.Contains(book, "I asked the table, “What have you seen around here?” The guest talked over me.") {
		t.Fatal(book)
	}
}
