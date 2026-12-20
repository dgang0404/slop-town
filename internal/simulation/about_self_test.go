// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"regexp"
	"strings"
	"testing"
)

// Everyone can say who they are, in words, and nobody tells their levels.
func TestAboutSelfTellsNoNumbers(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	level := regexp.MustCompile(`\d`)
	seen := map[string]bool{}
	for _, id := range b.Residents() {
		said := strings.Join(b.AboutSelf(id), "\n")
		seen[said] = true
		if !strings.Contains(said, b.theName(id)) || strings.ContainsAny(said, "{}") || strings.Contains(said, "  ") {
			t.Fatal(id, said)
		}
		if rest := strings.ReplaceAll(said, b.Address(id), ""); level.MatchString(rest) {
			t.Fatal("a number: ", rest)
		}
		for _, side := range shadowPlain {
			if strings.Contains(said, side) {
				t.Fatal("a shadow side: ", said)
			}
		}
	}
	if len(seen) != len(b.Residents()) {
		t.Fatal("two people are the same")
	}
	me := strings.Join(b.AboutSelf(b.playerID()), "\n")
	for _, want := range []string{"You live in a", "To look at: ", "You enjoy ", "What you'd like most: "} {
		if !strings.Contains(me, want) {
			t.Errorf("no %q in\n%s", want, me)
		}
	}
	t.Log("\n" + me)
}
