// SPDX-License-Identifier: GPL-3.0-or-later
// Command packcheck validates a local pack without activating it: its
// manifest, and its lists if it has any.
package main

import (
	"fmt"
	"os"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func validate(data []byte) (content.Manifest, error) { return content.ParseManifest(data) }

// check reads a pack directory. A pack with no dependencies has its lists
// applied to the base game's, so every entry is checked; a pack that needs
// others has its entries checked when it is loaded with them.
func check(name string) (content.Manifest, error) {
	dir, err := content.Find(name) // A directory, or a pack's ID in mods/ or content/.
	if err != nil {
		return content.Manifest{}, err
	}
	m, p, err := content.ReadPack(dir)
	if err != nil || len(m.Dependencies) > 0 {
		return m, err
	}
	lists, err := simulation.ComposeContent([]simulation.Pack{p})
	if err == nil && len(p.Words) > 0 {
		err = simulation.CheckWordLists(lexicon.Pattern, lists)
	}
	return m, err
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: packcheck PACK_DIRECTORY_OR_ID")
		os.Exit(2)
	}
	m, err := check(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("valid manifest: %s version %d (content API %d)\n", m.ID, m.Version, m.ContentAPI)
}
