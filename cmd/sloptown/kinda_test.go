// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// From hard up every command is typed in full; a kinda level keeps the quick
// commands and otherwise plays as its plain level. Easy and medium keep them.
func TestKindaKeepsTheQuickCommands(t *testing.T) {
	for level, quick := range map[string]bool{
		"easy": true, "medium": true, "hard": false, "kinda-hard": true,
		"super-duper-hard": false, "kinda-super-duper-hard": true,
	} {
		out := playSave(t, filepath.Join(t.TempDir(), level+".sqlite"), "s\nl\ndifficulty\n", "-practice", "-seed", "1", "-difficulty", level)
		// On a timed level a refused shortcut is spent as a wait.
		blocked := strings.Contains(out, typeInFullMessage) || strings.Contains(out, "That isn't something you can do, so you wait.")
		if blocked == quick {
			t.Fatal(level, out)
		}
		if strings.Contains(out, "Type every command in full") == quick {
			t.Fatal(level, out)
		}
		if strings.HasPrefix(level, "kinda-") && !strings.Contains(out, "Difficulty: kinda "+strings.ReplaceAll(strings.TrimPrefix(level, "kinda-"), "-", " ")+".") {
			t.Fatal(level, out)
		}
	}
	// Full words always work.
	out := playSave(t, filepath.Join(t.TempDir(), "words.sqlite"), "south\nlook\n", "-practice", "-seed", "1", "-difficulty", "hard")
	if strings.Contains(out, typeInFullMessage) {
		t.Fatal(out)
	}
	for line, want := range map[string]bool{"n": true, "go w": true, "l": true, "north": false, "look": false, "take spoon": false, "walk to s": false} {
		if shortcut(line) != want {
			t.Fatal(line)
		}
	}
}

// Kinda goes only on hard and up, and is saved with the level.
func TestKindaLevels(t *testing.T) {
	for _, level := range []string{"kinda-easy", "kinda-medium", "kinda-kinda-hard", "kinda-"} {
		if _, err := (simulation.BakerySetup{Practice: true, Difficulty: level}).NewCoordinator(simulation.Scope{WorldID: "bakery", TimelineID: "main"}, 1); err == nil {
			t.Fatal(level, "was accepted")
		}
	}
	if simulation.LevelName("kinda-super-hard-50") != simulation.SuperDuperHard || !simulation.NoTakeBacks("kinda-hard") || simulation.ResponseSeconds("kinda-super-hard") != 60 {
		t.Fatal("a kinda level doesn't play as its plain level")
	}
}
