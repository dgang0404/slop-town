// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A weapon's build shows when it's examined, from depthVersion, so it can be
// matched to a wound. A weapon without a look, or an older town, shows none.
func TestAWeaponShowsItsBuild(t *testing.T) {
	b := mysteryTown(t, 42).town
	looked := 0
	for _, e := range b.Entities {
		if e.Weapon == "" {
			continue
		}
		w, _ := b.weaponKind(e)
		look := b.weaponLook(e)
		switch {
		case w.Look == "" && look != "":
			t.Fatal(w.ID, "showed a look it hasn't got:", look)
		case w.Look != "" && look != b.weaponLookLine(w):
			t.Fatal(w.ID, look)
		case w.Look != "":
			looked++
			older := *b
			older.ContentVersion = depthVersion - 1
			if older.weaponLook(e) != "" {
				t.Fatal("an older town showed a weapon's build")
			}
		}
	}
	if looked != 1 {
		t.Fatal("the rolling pin's build was shown", looked, "times")
	}
}
