// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// On easy the player starts with a history in town: the people book lists
// everyone, and the porter is known on sight, across a restart. On hard
// nobody is.
func TestEasyStartsWithAHistory(t *testing.T) {
	dir := t.TempDir()
	easy := filepath.Join(dir, "easy.sqlite")
	// Up the street to the table, from the workplace's doorstep.
	out := playSave(t, easy, toTable(t, "-seed", "42", "-difficulty", "easy")+"journal people\n", "-seed", "42", "-difficulty", "easy")
	clerk, guest := tableNames(t, "-seed", "42", "-difficulty", "easy")
	names := castNames(t, "-seed", "42", "-difficulty", "easy")
	for _, want := range []string{
		"You notice the clerk to the northwest, a familiar face.", // Coming into sight at the table; the porter is at work indoors (workplace_floor.go).
		"People I’ve met\n\n" + clerk + "\nI’ve known them from around town for a while.",
		"\n\n" + guest + "\nI’ve known them from around town for a while.",
		"\n\nThe baker\nI’ve known them from around town for a while.", // Among the townsfolk, hired (staff.go).
		"\n\nThe porter\nI’ve known them from around town for a while.",
		"Caspian Osei\nI’ve known them from around town for a while.",
	} {
		if want = withCastNames(want, names); !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	if out := playSave(t, easy, "journal people\n"); !strings.Contains(out, names["porter"]+"\nI’ve known them from around town for a while.") {
		t.Fatal("the history was lost on reopening", out)
	}
	// On medium the workers know the player too.
	out = playSave(t, filepath.Join(dir, "medium.sqlite"), "journal people\n", "-seed", "42")
	if !strings.Contains(out, castNames(t, "-seed", "42")["baker"]+"\nI’ve known them from around town for a while.") {
		t.Fatal(out)
	}
	out = playSave(t, filepath.Join(dir, "hard.sqlite"), "journal people\n", "-seed", "42", "-difficulty", "hard")
	if strings.Contains(out, "around town") || strings.Contains(out, "familiar face") || !strings.Contains(out, "I haven’t exchanged introductions with anyone yet.") {
		t.Fatal(out)
	}
}
