// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// A save opens again after the player passes on someone's account of a
// check-in they overheard: the seed-42 base game up to telling Lina Rossi what
// the clerk heard. Saves like this couldn't be reopened before this fix (8 December 2026).
func TestSaveReopensAfterPassingOnAnOverheardCheckIn(t *testing.T) {
	data, err := os.ReadFile("../../docs/printouts/scripts/town-42-base-game.txt")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	i := 0
	for ; i < len(lines) && lines[i] != "talk to lina rossi"; i++ {
	}
	if i+1 >= len(lines) {
		t.Fatal("the script no longer talks to Lina Rossi")
	}
	path := filepath.Join(t.TempDir(), "town.sqlite")
	out := playSave(t, path, strings.Join(lines[:i+2], "\n")+"\n", "-difficulty", "easy", "-second-table", "-town", "village", "-seed", "42")
	if !strings.Contains(out, "The clerk told me he heard the baker check in on the porter.") {
		t.Fatal("the script no longer passes on the clerk's account\n", out)
	}
	if _, err := storage.ReadTown(path, simulation.Scope{WorldID: "town", TimelineID: "main"}); err != nil {
		t.Fatal("the save didn't open again:", err)
	}
}
