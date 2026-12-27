// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// The Creep Sheet tells what goes on inside people, never how they look or
// anything of their bodies (docs/plans/release-and-tools.md). A new heading
// goes in this list only if that still holds.
func TestTheCreepSheetTellsNoLooks(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	allowed := []string{"Now", "Age", "Home", "Work", "Family", "Identity", "Nature, out of 10", "Shadow sides, out of 10", "Abilities, out of 10",
		"Feelings", "Cares about, from -3 to +3", "Hopes for", "Interests, with skill", "Money", "Likes, out of 10", "Trusts, from -10 to 10",
		"Drawn to, out of 10", "Love", "Has told they're trans", "Trouble", "Friends", "Would get on with", "Would clash with", "Keeps in mind", "Notebook"}
	looked := 0
	for _, id := range b.Residents() {
		sheet := ""
		for _, f := range b.WholePerson(id, b.now) {
			if !slices.Contains(allowed, f.Label) {
				t.Errorf("a new heading on the Creep Sheet: %q", f.Label)
			}
			sheet += strings.Join(f.Items, "\n") + "\n"
		}
		for _, look := range b.looks(id) {
			if looked++; strings.Contains(sheet, look) {
				t.Fatal("their looks are on the Creep Sheet: ", look)
			}
		}
	}
	if looked == 0 {
		t.Fatal("nobody has looks to check")
	}
}
