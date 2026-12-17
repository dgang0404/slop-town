// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// Fighting adds to blows only once it's above 2.
func TestFightingEdge(t *testing.T) {
	t.Parallel()
	b := &Town{ContentVersion: latestContentVersion}
	for level, want := range map[int][2]int{1: {0, 0}, 2: {0, 0}, 3: {1, 0}, 6: {2, 1}, 9: {3, 2}, 10: {3, 2}} {
		e := SpatialEntity{Fighting: level}
		if b.fightingEdge(e) != want[0] || b.fightingWeight(e) != want[1] {
			t.Fatal(level, b.fightingEdge(e), b.fightingWeight(e))
		}
	}
}

// How well a master must like or trust a pupil follows their nature.
func TestTeacherNature(t *testing.T) {
	t.Parallel()
	b := &Town{ContentVersion: latestContentVersion}
	for warm, want := range map[int]int{1: 2, 3: 2, 4: 1, 6: 1, 7: 0, 10: 0} {
		if got := b.likedEnoughFor(SpatialEntity{Warm: warm}); got != want {
			t.Fatal(warm, got)
		}
	}
}

// The journal tells a lesson in the player's own voice.
func TestLessonJournal(t *testing.T) {
	t.Parallel()
	b := &Town{ContentVersion: latestContentVersion}
	got := JournalRemembered(b, "Julia Murphy shows you how to stand, and how to put your weight behind a blow. You go over the same few moves together, again and again.")
	if got != "Julia Murphy showed me how to stand, and how to put my weight behind a blow. We went over the same few moves together, again and again." {
		t.Fatal(got)
	}
}
