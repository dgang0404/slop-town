// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Everyone starts with a charm: the player's from the difficulty, the
// porter's from rounds spent with people, the others' from the seed.
func TestCharmStarts(t *testing.T) {
	t.Parallel()
	checkStatStarts(t, "charm", func(e SpatialEntity) int { return e.Charm }, [2]int{4, 8})
}

// The keepsake shows charm after intellect, and a broken charm is rejected.
func TestBrokenCharmIsRejected(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	if err := b.Validate(); err != nil {
		t.Fatal("the unbroken town was refused:", err)
	}
	if reading := strings.Join(b.mirrorReading("town/player").Lines(), "\n"); !strings.Contains(reading, fmt.Sprintf("Charm: %d of 10.\n", b.Entities["town/player"].Charm)) {
		t.Fatal(reading)
	}
	for name, breakIt := range map[string]func(*Town){
		"too charming":   func(b *Town) { withTraits(b, "town/player", func(e *SpatialEntity) { e.Charm = 11 }) },
		"charming spoon": func(b *Town) { withTraits(b, "town/workplace-1/tool", func(e *SpatialEntity) { e.Charm = 3 }) },
		"practice full": func(b *Town) {
			withTraits(b, "town/player", func(e *SpatialEntity) { e.CharmPractice = b.abilitySessions(e.Charm) })
		},
		"negative tick": func(b *Town) { withTraits(b, "town/player", func(e *SpatialEntity) { e.CharmTick = -1 }) },
	} {
		b := fullFeelingsTown(t, 42).town
		breakIt(b)
		if err := b.Validate(); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// checkStatStarts checks a stat's starting values in full towns on every
// level. The player's comes from the seed, so it's the same on every level.
// Everyone else's is drawn: within want for someone whose job gives
// experience in it, 2 to 8 otherwise (a career's lean never passes 8).
func checkStatStarts(t *testing.T, stat string, get func(SpatialEntity) int, want [2]int) {
	t.Helper()
	player, seen := -1, map[int]bool{}
	for _, level := range []string{Easy, Medium, Hard, SuperHard, SuperDuperDuperDuperHard} {
		b := fullTableTown(t, level).town
		for id, e := range b.Entities {
			if e.Kind != Actor {
				continue
			}
			got := get(e)
			if id == b.playerID() {
				if player != -1 && got != player {
					t.Fatal(stat, "the player's changed with the level", level, got, player)
				}
				player = got
				continue
			}
			r := [2]int{2, 8}
			if b.experiencedAt(id, stat) {
				r = want
			}
			if got < r[0] || got > r[1] {
				t.Fatal(stat, level, id, got, r)
			}
			seen[got] = true
		}
	}
	if player < 1 || len(seen) < 2 {
		t.Fatal(stat, "nothing drawn:", player, seen)
	}
}
