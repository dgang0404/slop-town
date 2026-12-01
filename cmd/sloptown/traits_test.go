// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The developer profile shows a character's personality, the player's in
// the middle of every trait and a worker's without an outgoing level yet.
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
	if out := profile("bakery/player"); !strings.Contains(out, "Personality: outgoing 5, curious 5, steady 5, warm 5, nerves 5 (out of 10).\nEmotional endurance: 6 of 10, with ") {
		t.Fatal(out)
	}
	if out := profile("bakery/baker"); !strings.Contains(out, "Personality: curious ") || strings.Contains(out, "outgoing") {
		t.Fatal(out)
	}
	if out := profile("bakery/guest"); !strings.Contains(out, "Personality: outgoing ") {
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
	if got := remembered("You've had enough of people for now."); got != "I'd had enough of people for now." {
		t.Fatal(got)
	}
}
