// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/dgang0404/slop-town/internal/content"
)

// runMods lists the content packs the game can find: those installed in
// mods/ and those that come with the game in content/ (docs/content-packs.md).
func runMods(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: sloptown mods")
		return 2
	}
	packs := content.List()
	if len(packs) == 0 {
		fmt.Fprintln(stdout, "No content packs found in mods/ or content/.")
		return 0
	}
	fmt.Fprintln(stdout, "Content packs (start a new game with -mod ID; repeat -mod to stack them):")
	for _, p := range packs {
		m := p.Manifest
		if p.Problem != "" {
			fmt.Fprintf(stdout, "  %s: can't be used: %s\n", p.Dir, p.Problem)
			continue
		}
		line := fmt.Sprintf("  %s (version %d, %s)", m.ID, m.Version, filepath.ToSlash(p.Dir))
		if m.Adult {
			line += ", for adults"
		}
		if len(m.Dependencies) > 0 {
			line += ", needs " + strings.Join(m.Dependencies, ", ")
		}
		if len(p.Lists) > 0 {
			line += ": " + strings.Join(p.Lists, ", ")
		}
		fmt.Fprintln(stdout, line)
	}
	printBundles(stdout) // bundles.go
	return 0
}

// runNewMod starts a new content pack in mods/ID from a template.
func runNewMod(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: sloptown newmod ID")
		return 2
	}
	id := args[0]
	dir := filepath.Join(content.SearchDirs[0], id)
	if err := content.Scaffold(dir, id); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "Started %s: fill in lists.json (README.md there shows how), check it with go run ./cmd/packcheck %s, and play it with -mod %s.\n",
		filepath.ToSlash(dir), filepath.ToSlash(dir), id)
	return 0
}
