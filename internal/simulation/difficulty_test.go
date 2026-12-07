// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// The save records the difficulty it was started on. Medium is saved the way
// every older save is, with nothing.
func TestTheSaveKeepsItsDifficulty(t *testing.T) {
	for _, tc := range []struct{ level, saved, shown string }{
		{"", "", Medium}, {Medium, "", Medium}, {Easy, Easy, Easy}, {Hard, Hard, Hard}, {SuperHard, SuperHard, SuperHard},
	} {
		c, err := (TownSetup{Practice: true, LegacyRoom: true, Difficulty: tc.level}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(tc.level, err)
		}
		if c.town.Difficulty != tc.saved {
			t.Fatal(tc.level, c.town.Difficulty)
		}
		scene, err := c.Scene("town/player")
		if err != nil || scene.Difficulty != tc.shown {
			t.Fatal(tc.level, scene.Difficulty, err)
		}
		if !restores(t, c.town, c) {
			t.Fatal("rejected", tc.level)
		}
		if NoTakeBacks(tc.shown) != (tc.shown == Hard || tc.shown == SuperHard) {
			t.Fatal(tc.shown)
		}
	}
	if _, err := (TownSetup{Practice: true, LegacyRoom: true, Difficulty: "nightmare"}).NewCoordinator(Scope{"town", "main"}, 42); err == nil {
		t.Fatal("accepted an unknown difficulty")
	}
	c, err := (TownSetup{Practice: true, LegacyRoom: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{Medium, "nightmare"} {
		c.town.Difficulty = bad
		if restores(t, c.town, c) {
			t.Fatal("restored difficulty", bad)
		}
	}
}

// The timed levels were renamed with “duper”. A save made under a former name
// still opens as the renamed level, and creating a town with a former name
// saves the new one.
func TestFormerLevelNamesStillWork(t *testing.T) {
	for old, current := range map[string]string{"super-hard-50": SuperDuperHard, "super-hard-40": SuperDuperDuperHard, "super-hard-30": SuperDuperDuperDuperHard} {
		c, err := (TownSetup{Practice: true, LegacyRoom: true, Difficulty: old}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil || c.town.Difficulty != current {
			t.Fatal(old, c, err)
		}
		c.town.Difficulty = old // As an older save recorded it.
		if err := c.town.Validate(); err != nil || c.town.difficulty() != current || c.town.Home == nil {
			t.Fatal(old, err)
		}
		if !restores(t, c.town, c) {
			t.Fatal("rejected a save under", old)
		}
	}
}
