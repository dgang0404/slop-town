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
func (p *newGamePicks) bundleOptions() []view.StartOption {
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
		out = append(out, view.StartOption{Label: label, Value: bundleWord + " " + b.ID, Ticked: p.hasBundle(b.Packs)})
	}
	return out
}

// hasBundle reports whether every pack of a bundle is ticked.
func (p *newGamePicks) hasBundle(packs []string) bool {
	return len(packs) > 0 && !slices.ContainsFunc(packs, func(id string) bool { return !slices.Contains(p.packs, id) })
}

// tickBundle ticks a bundle's packs, along with any already picked, or unticks
// them if they all are.
func (p *newGamePicks) tickBundle(id string) string {
	b, _, ok := content.FindBundle(id)
	if !ok {
		return "There's no bundle called " + packName(id) + "."
	}
	if p.hasBundle(b.Packs) {
		for _, pack := range b.Packs {
			p.packs = slices.DeleteFunc(slices.Clone(p.packs), func(id string) bool { return id == pack })
			p.dropWithout(pack) // pack_fit.go
		}
		return b.Name + " isn't ticked."
	}
	packs := slices.Clone(p.packs)
	for _, pack := range b.Packs {
		if !slices.Contains(packs, pack) {
			packs = append(append(packs, packNeeds(pack, packs)...), pack)
		}
	}
	lists, err := composePacks(packs)
	if err != nil {
		return "That bundle can't be used: " + err.Error() + "."
	}
	if contentNeedsAdult(lists) && !adultRemembered() {
		p.asking = bundleWord + " " + id
		return adultQuestion
	}
	p.packs = packs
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
