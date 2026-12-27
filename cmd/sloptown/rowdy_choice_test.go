// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// How rough the town is gets asked only with the brawler's pack ticked, and
// is rowdy until the player says otherwise.
func TestHowRoughTheTownIs(t *testing.T) {
	has := func(packs ...string) *newGameChoice {
		choices := newGameChoices(packs...)
		if i := slices.IndexFunc(choices, func(c newGameChoice) bool { return c.word == "rowdiness" }); i >= 0 {
			return &choices[i]
		}
		return nil
	}
	if has() != nil {
		t.Fatal("asked without the pack")
	}
	c := has("../../adult/brawler")
	if c == nil {
		t.Fatal("not asked with the pack")
	}
	p := &newGamePicks{}
	if c.now(p) != simulation.RowdyRowdy {
		t.Fatal("not rowdy to begin with", c.now(p))
	}
	if c.set(p, simulation.RowdyWild) != nil || c.now(p) != simulation.RowdyWild || c.set(p, "feral") == nil {
		t.Fatal("the choice", c.now(p))
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	out := playSave(t, filepath.Join(t.TempDir(), "w.sqlite"), "yes\nlook\n", "-seed", "42", "-town", "village", "-rowdiness", "wild", "-mod", "../../adult/brawler")
	if !strings.Contains(out, "You are in") {
		t.Fatal(out)
	}
}
