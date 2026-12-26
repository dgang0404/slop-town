// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The quick commands, n, s, e, w and l, work on every level (owner,
// 26 December 2026: easy to do things even on hard). A kinda level is still
// named as one.
func TestQuickCommandsOnEveryLevel(t *testing.T) {
	for _, level := range []string{"easy", "medium", "hard", "kinda-hard", "super-duper-hard", "kinda-super-duper-hard"} {
		out := playSave(t, filepath.Join(t.TempDir(), level+".sqlite"), "s\nl\ndifficulty\n", "-seed", "1", "-difficulty", level)
		if strings.Contains(out, "type commands in full") || strings.Contains(out, "That isn’t something you can do, so you wait.") || strings.Contains(out, "Type every command in full") {
			t.Fatal(level, out)
		}
		if strings.HasPrefix(level, "kinda-") && !strings.Contains(out, "Difficulty: kinda "+strings.ReplaceAll(strings.TrimPrefix(level, "kinda-"), "-", " ")+".") {
			t.Fatal(level, out)
		}
	}
}

// Kinda goes only on hard and up, and is saved with the level.
func TestKindaLevels(t *testing.T) {
	for _, level := range []string{"kinda-easy", "kinda-medium", "kinda-kinda-hard", "kinda-"} {
		if _, err := (simulation.TownSetup{Town: simulation.TownVillage, Difficulty: level}).NewCoordinator(simulation.Scope{WorldID: "town", TimelineID: "main"}, 1); err == nil {
			t.Fatal(level, "was accepted")
		}
	}
	if simulation.LevelName("kinda-super-hard-50") != simulation.SuperDuperHard || !simulation.NoTakeBacks("kinda-hard") || simulation.ResponseSeconds("kinda-super-hard") != 60 {
		t.Fatal("a kinda level doesn't play as its plain level")
	}
}
