// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The developer profile shows a character's personality: the player's in the
// middle of every trait, and everyone's with an outgoing level.
func TestProfileShowsPersonality(t *testing.T) {
	town := filepath.Join(t.TempDir(), "town.sqlite")
	playSave(t, town, "wait\n", "-second-table", "-seed", "42")
	profile := func(actor string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runActorInspection("profile", []string{"-db", town, "-actor", actor}, &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	if out := profile("town/player"); !strings.Contains(out, "Strength: 5 of 10.\nIntellect: 5 of 10.\nCharm: 5 of 10.\nCoordination: 5 of 10.\nPerception: 5 of 10.\nPersonality: outgoing 5, curious 5, careful 5, warm 5, nerves 5 (out of 10).\nEmotional endurance: 6 of 10, with ") || !strings.Contains(out, "Mood: +0 (from -3 to +3).") {
		t.Fatal(out)
	}
	if out := profile("town/person-1"); !strings.Contains(out, "Personality: outgoing ") {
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
	if simulation.JournalRemembered(nil, "You feel low.") != "I felt low." || simulation.JournalRemembered(nil, "You're in good spirits.") != "I was in good spirits." {
		t.Fatal("the journal didn't remember the mood")
	}
}
