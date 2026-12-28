// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/view"
)

// Bundles on the new-game screen: one name for packs that go well together
// (internal/content/bundle.go).
const bundleWord = "bundle"

// bundleOptions offers each bundle whose packs are all here. One with an adult
// pack in it says only that it's for adults, until somebody's said they are.
func bundleOptions() []view.StartOption {
	var out []view.StartOption
	offered := offeredPacks()
	for _, b := range content.Bundles() {
		adult, missing := false, false
		for _, id := range b.Packs {
			i := slices.IndexFunc(offered, func(m content.Manifest) bool { return m.ID == id })
			missing = missing || i < 0
			adult = adult || i >= 0 && offered[i].Adult
		}
		if missing {
			continue
		}
		label := b.Name + ", for adults"
		if !adult || adultRemembered() {
			label = b.Name + ": " + b.About + " (" + packList(b.Packs) + ")"
		}
		out = append(out, view.StartOption{Label: label, Value: bundleWord + " " + b.ID, Action: true})
	}
	return out
}

// tickBundle ticks a bundle's packs and unticks the rest.
func (p *newGamePicks) tickBundle(id string) string {
	b, _, ok := content.FindBundle(id)
	if !ok {
		return "There's no bundle called " + packName(id) + "."
	}
	lists, err := composePacks(b.Packs)
	if err != nil {
		return "That bundle can't be used: " + err.Error() + "."
	}
	if contentNeedsAdult(lists) && !adultRemembered() {
		p.asking = bundleWord + " " + id
		return adultQuestion
	}
	p.packs = slices.Clone(b.Packs)
	return b.Name + ": " + packList(b.Packs) + ". Untick any you don't want."
}

func printBundles(out io.Writer) {
	bundles := content.Bundles()
	if len(bundles) == 0 {
		return
	}
	fmt.Fprintln(out, "Bundles, chosen the same way:")
	for _, b := range bundles {
		fmt.Fprintf(out, "  %s: %s, %s\n", b.ID, b.Name, strings.Join(b.Packs, ", "))
	}
}

// runNewBundle starts a bundle in mods/ from a template.
func runNewBundle(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: sloptown newbundle ID")
		return 2
	}
	path, err := content.ScaffoldBundle(content.SearchDirs[0], args[0])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "Started %s: give it a name, a line about its town, and its packs. Check it with go run ./cmd/packcheck %s, and play it with -mod %s.\n", filepath.ToSlash(path), args[0], args[0])
	return 0
}
