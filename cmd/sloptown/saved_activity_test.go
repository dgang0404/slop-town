// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestPausedShiftAcrossSaves(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shift.sqlite")
	args := []string{"-seed", "2", "-town", "village", "-difficulty", "medium"}
	playSave(t, path, "shift\nquit\n", args...)
	out := playSave(t, path, "have a bath\nplan work\nsave as interrupted\nquit\n")
	if !strings.Contains(out, "pitch in") || !strings.Contains(out, "back to work") {
		t.Fatal(out)
	}
	out = playSave(t, path, "pitch in\ncarry on\nquit\n")
	if strings.Count(out, "pitch in") != 1 {
		t.Fatal("expected just the saved request", out)
	}
	for _, part := range []string{"to return to work", "thanks you", "pitch in", "work over for the day"} {
		if !strings.Contains(out, part) {
			t.Fatal(part, out)
		}
	}
	out = playSave(t, path, "load slot interrupted\nload original\ncarry on with the day\nquit\n")
	if strings.Count(out, "to return to work") != 1 || !strings.Contains(out, "no plan to carry on") {
		t.Fatal(out)
	}
}

func TestSavedWaitAndChoices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wait.sqlite")
	playSave(t, path, "shift\nquit\n", "-seed", "2", "-town", "large", "-difficulty", "medium")
	s := townSession{player: "town/player", scope: simulation.Scope{WorldID: "town", TimelineID: "main"}, savePath: path,
		day:   &dayPlan{gameBlock: 2, effort: simulation.ShiftEffort{"easy", "hard"}},
		waits: &waitLeft{ok: true, args: simulation.ActionArgs{Minutes: 13}, task: "practise painting"}}
	var last string
	if err := s.keepActivity(&last, townCommand{}); err != nil {
		t.Fatal(err)
	}
	s.day, s.waits = &dayPlan{}, &waitLeft{}
	if _, err := s.restoreActivity(io.Discard, &townCommand{}); err != nil {
		t.Fatal(err)
	}
	if s.day.playing() || s.day.gameBlock != 2 || s.day.effort[1] != "hard" {
		t.Fatal(s.day)
	}
	if got, _ := s.waits.carryOn(); got != "wait 13" {
		t.Fatal(got)
	}
	if got, _ := s.waits.carryOn(); got != "practise painting" {
		t.Fatal(got)
	}
}

func TestBarkeepBackFromBreak(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bar.sqlite")
	out := playSave(t, path, "see the town\njob 2\ngo to work\nwait until 08:48\nshift 1\nquit\n", "-town", "25", "-seed", "7", "-region", "midwest")
	if !strings.Contains(out, "In hand: 58") {
		t.Fatal(out)
	}
	out = playSave(t, path, "3\n3\n4\n4\n4\ngo to the toilet\nwash\ncarry on\nquit\n")
	for _, want := range []string{"In hand: 58", "In hand: 89", "You get to your place.", "pitch in"} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
}
