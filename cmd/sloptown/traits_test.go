// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The developer profile shows a character's personality, the player's and
// everyone's, with an outgoing level.
func TestProfileShowsPersonality(t *testing.T) {
	town := filepath.Join(t.TempDir(), "town.sqlite")
	playSave(t, town, "wait\n", "-seed", "42")
	profile := func(actor string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runActorInspection("profile", []string{"-db", town, "-actor", actor}, &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	// In a full town the player's character is drawn like anyone's.
	if out := profile("town/player"); !strings.Contains(out, "Strength: ") || !strings.Contains(out, "Personality: outgoing ") || !strings.Contains(out, "Emotional endurance: ") || !strings.Contains(out, "Mood: ") {
		t.Fatal(out)
	}
	db := openBakeDB(t, town)
	var save struct {
		Town simulation.Town `json:"town"`
	}
	loadBakeSave(t, db, &save)
	db.Close()
	if out := profile("town/" + save.Town.WorkplacePosts()[0].PersonID); !strings.Contains(out, "Personality: outgoing ") { // The workplace's first post.
		t.Fatal(out)
	}
	if out := profile("town/guest"); !strings.Contains(out, "Personality: outgoing ") {
		t.Fatal(out)
	}
}

// Being worn out by people is told when it starts and when it passes, and
// the journal keeps it in the first person.
func TestHavingEnoughOfPeopleIsTold(t *testing.T) {
	n := &turnNarrator{}
	if got := n.describeSelf(simulation.ObserverDetail{}, simulation.ObserverDetail{Social: simulation.HadEnoughOfPeople}); len(got) != 1 || got[0] != "You've had enough of people for now." {
		t.Fatal(got)
	}
	if got := n.describeSelf(simulation.ObserverDetail{Social: simulation.HadEnoughOfPeople}, simulation.ObserverDetail{}); len(got) != 1 || got[0] != "You feel ready for company again." {
		t.Fatal(got)
	}
	if got := simulation.JournalRemembered(nil, "You've had enough of people for now."); got != "I'd had enough of people for now." {
		t.Fatal(got)
	}
}

// The player's mood is told when it changes, and remembered.
func TestMoodIsTold(t *testing.T) {
	n := &turnNarrator{}
	for _, tc := range []struct {
		was, now simulation.PerceptionKind
		want     string
	}{
		{"", simulation.GoodSpirits, "You're in good spirits."},
		{"", simulation.FeelingLow, "You feel low."},
		{simulation.GoodSpirits, "", "Your good spirits settle."},
		{simulation.FeelingLow, "", "You don't feel so low any more."},
	} {
		got := n.describeSelf(simulation.ObserverDetail{Mood: tc.was}, simulation.ObserverDetail{Mood: tc.now})
		if len(got) != 1 || got[0] != tc.want {
			t.Fatal(tc, got)
		}
	}
	// A mood worded by where it comes from is told as worded, and told again
	// when its words change while the mood stays.
	low := simulation.ObserverDetail{Mood: simulation.FeelingLow, MoodWords: "You feel like a fool."}
	if got := n.describeSelf(simulation.ObserverDetail{}, low); len(got) != 1 || got[0] != low.MoodWords {
		t.Fatal(got)
	}
	if got := n.describeSelf(low, simulation.ObserverDetail{Mood: simulation.FeelingLow, MoodWords: "You feel flat."}); len(got) != 1 || got[0] != "You feel flat." {
		t.Fatal(got)
	}
	if simulation.JournalRemembered(nil, "You feel low.") != "I felt low." || simulation.JournalRemembered(nil, "You're in good spirits.") != "I was in good spirits." {
		t.Fatal("the journal didn't remember the mood")
	}
}
