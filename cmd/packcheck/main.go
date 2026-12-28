// SPDX-License-Identifier: GPL-3.0-or-later
// Command packcheck validates a local pack without activating it: its
// manifest, and its lists if it has any.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func validate(data []byte) (content.Manifest, error) { return content.ParseManifest(data) }

// shipped reports whether a pack directory is one the game itself carries.
func shipped(dir string) bool {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	slash := filepath.ToSlash(abs)
	return strings.Contains(slash, "/content/")
}

// check reads a pack directory. A pack with no dependencies has its lists
// applied to the base game's, so every entry is checked; a pack that needs
// others is checked together with them, and refused if one is missing.
// release refuses an adult pack, as a shipped bundle must.
func check(name string, release bool) (content.Manifest, error) {
	dir, err := content.Find(name) // A directory, or a pack's ID in mods/ or content/.
	if err != nil {
		return content.Manifest{}, err
	}
	m, p, err := content.ReadPack(dir)
	if err != nil {
		return m, err
	}
	if m.Adult && (release || shipped(dir)) {
		return m, fmt.Errorf("an adult pack isn't part of a release")
	}
	if len(m.Dependencies) > 0 {
		dirs, err := content.Resolve([]string{dir})
		if err != nil {
			return m, err
		}
		lists, err := content.ComposeWithWords(dirs, lexicon.Pattern)
		if err == nil && len(p.Words) > 0 {
			err = simulation.CheckWordLists(lexicon.Pattern, lists)
		}
		return m, err
	}
	given, family := simulation.NamesFromWords(lexicon.Pattern)
	lists, err := simulation.ComposeContentWithNames([]simulation.Pack{p}, given, family)
	if err == nil && len(p.Words) > 0 {
		err = simulation.CheckWordLists(lexicon.Pattern, lists)
	}
	return m, err
}

func main() {
	release := false
	args := os.Args[1:]
	if len(args) == 2 && args[0] == "-release" {
		release = true
		args = args[1:]
	}
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: packcheck [-release] PACK_OR_BUNDLE")
		os.Exit(2)
	}
	if _, err := content.Find(args[0]); err != nil {
		if b, path, ok := content.FindBundle(args[0]); ok {
			if err := checkBundle(b, release || shipped(path)); err != nil { // bundle.go
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Printf("valid bundle: %s, %s\n", b.ID, strings.Join(b.Packs, ", "))
			return
		}
	}
	m, err := check(args[0], release)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("valid manifest: %s version %d (content API %d)\n", m.ID, m.Version, m.ContentAPI)
}
