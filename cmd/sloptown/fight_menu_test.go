// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// With the brawler's pack, a fight's commands are there to type, each with
// its note, and the fight reads on either side of the blow.
func TestABrawlFromTheTerminal(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	save := filepath.Join(t.TempDir(), "brawl.sqlite")
	out := playSave(t, save, "yes\ngo out\nwait 240\ngo into the general store\nattack Bettina\nactions all\ndefend\nheavy attack Bettina\n",
		"-seed", "42", "-town", "village", "-difficulty", "medium", "-mod", "../../adult/brawler")
	for _, want := range []string{"18 or over", " of 20.", "heavy attack Bettina Cohen // harder to land", "defend // guard yourself"} {
		if !strings.Contains(out, want) {
			t.Fatalf("no %q in %s", want, out[max(0, len(out)-6000):])
		}
	}
	if strings.Contains(out, "don’t understand") {
		t.Fatal(out[max(0, len(out)-6000):])
	}
}
