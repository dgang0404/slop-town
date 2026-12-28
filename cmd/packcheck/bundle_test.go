// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/content"
)

// Every bundle that ships with the game is sound, and holds nothing for adults.
func TestShippedBundles(t *testing.T) {
	was := content.SearchDirs
	content.SearchDirs = []string{"../../content"}
	t.Cleanup(func() { content.SearchDirs = was })
	bundles := content.Bundles()
	if len(bundles) < 2 {
		t.Fatal(bundles)
	}
	for _, b := range bundles {
		if err := checkBundle(b, true); err != nil {
			t.Error(b.ID, err)
		}
	}
}
