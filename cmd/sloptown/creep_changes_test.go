// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestCreepSheetSaysWhatChanged(t *testing.T) {
	facts := func(mood, where string, likes ...string) []simulation.PersonFact {
		f := []simulation.PersonFact{{Label: "Now", Items: []string{where}}, {Label: "Home", Items: []string{"house at 20 Back Lane"}},
			{Label: "Feelings", Items: []string{"mood " + mood + ", from -3 to +3", "tired 1 of 5"}}}
		if len(likes) > 0 {
			f = append(f, simulation.PersonFact{Label: "Likes, out of 10", Items: likes})
		}
		return append(f, simulation.PersonFact{Label: "Notebook", Items: []string{"Day 1, 9:00: met Bo."}})
	}
	text := func(p creepPerson) string {
		var out bytes.Buffer
		writeCreepText(&out, p, true)
		return out.String()
	}
	got := text(comparedCreep("Ada", facts("+2", "at the pub", "Bo 4", "Cy 1"), creepReading{60, facts("+0", "at home", "Bo 3", "Di 2")}))
	for _, want := range []string{"mood +2, from -3 to +3 (was +0)", "tired 1 of 5.", "at the pub (new), at home (no longer)", "Bo 4 (was 3)", "Cy 1 (was 0)", "Di 0 (was 2)", "20 Back Lane.", "met Bo.\n", "since day 1, "} {
		if !strings.Contains(got, want) {
			t.Fatalf("no %q in\n%s", want, got)
		}
	}
	if got := text(comparedCreep("Ada", facts("+2", "at home"), creepReading{60, facts("+2", "at home", "Bo 3")})); !strings.Contains(got, "Bo 0 (was 3)") {
		t.Fatal("a whole line gone isn't told:\n", got)
	}
	if got := text(comparedCreep("Ada", facts("+2", "at home"), creepReading{60, facts("+2", "at home")})); !strings.Contains(got, "Nothing has changed") || strings.Contains(got, "(") {
		t.Fatal(got)
	}
	long := []creepItem{{Text: "a"}, {Text: "b"}, {Text: "c"}, {Text: "d"}, {Text: "e"}, {Text: "f"}, {"g", "was 2"}, {Text: "h"}}
	if kept, left := shortCreep(long); len(kept) != 6 || kept[5].Text != "g" || left != 2 {
		t.Fatal(kept, left)
	}
}

// Each person is compared with when they were last read, however often the
// sheet is opened in one minute, and never with another town.
func TestCreepReadingsAreKept(t *testing.T) {
	c, err := measureSetup(30).NewCoordinator(simulation.Scope{WorldID: "town", TimelineID: "main"}, 30)
	if err != nil {
		t.Fatal(err)
	}
	town, path := c.Town(), creepSeenPath(filepath.Join(t.TempDir(), "town-1.sqlite"))
	if filepath.Base(path) != "town-1-creep-sheet-last.json" {
		t.Fatal(path)
	}
	id := town.Residents()[1]
	read := func(seed, tick int64, mood int) creepPerson {
		t.Helper()
		e := town.Entities[id]
		e.Mood = mood
		town.Entities[id] = e
		r := readCreepReadings(path, seed)
		p := r.read(town, id, tick)
		if err := r.save(path); err != nil {
			t.Fatal(err)
		}
		return p
	}
	if p := read(30, 100, 0); p.Since != "" || p.Changes != 0 {
		t.Fatal("compared with nothing", p)
	}
	for range 2 {
		var out bytes.Buffer
		writeCreepText(&out, read(30, 200, 2), true)
		if !strings.Contains(out.String(), "mood +2, from -3 to +3 (was +0)") {
			t.Fatal(out.String())
		}
	}
	if p := read(30, 300, 2); p.Since != creepClock(200) {
		t.Fatal("compared with", p.Since)
	}
	if p := read(30, 50, 1); p.Since != "" {
		t.Fatal("compared with a time still to come")
	}
	if p := read(31, 400, 1); p.Since != "" {
		t.Fatal("compared with another town")
	}
}
