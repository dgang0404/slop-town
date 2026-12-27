// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/content"
)

// Every pack in the repository can start a game with the game's own words: a
// pack that rewords a line the game no longer tells can't.
func TestEveryPackStartsAGame(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	was := content.SearchDirs
	content.SearchDirs = []string{"../../content", "../../adult"}
	t.Cleanup(func() { content.SearchDirs = was })
	for _, dir := range content.SearchDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			t.Run(e.Name(), func(t *testing.T) {
				save := filepath.Join(t.TempDir(), "pack.sqlite")
				args := []string{"-seed", "42", "-town", "village", "-mod", e.Name()}
				if n := e.Name(); n == "burlesque" || n == "clubs" || n == "kink" {
					args = append(args, "-mod", "grown-up")
				}
				if out := playSave(t, save, "yes\nlook\n", args...); !strings.Contains(out, "You are in") {
					t.Fatal(out)
				}
			})
		}
	}
}
