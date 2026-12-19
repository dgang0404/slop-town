// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A death hits each person differently: a household no longer all falls to
// the bottom, the brisk often keep going, and grief shows in each person's
// own way, or not at all (owner request, 2 December 2026).
func TestADeathHitsEachPersonDifferently(t *testing.T) {
	t.Parallel()
	homeSteps := map[int]int{}
	mixedHome, faces, hidden, mourners := 0, map[string]bool{}, 0, 0
	// A different mix of posts changes which households are together.
	for seed := int64(0); seed < 12 || seed < 40 && mixedHome == 0; seed++ {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		victim := b.Mystery.Victim
		home := b.homeOf(victim)
		bottom := map[bool]bool{}
		for _, id := range b.sortedActors() {
			if id == victim || b.Entities[id].Dead {
				continue
			}
			atHome := home != nil && home.livesIn(id)
			steps := b.deathSteps(id, victim, atHome)
			if steps != b.deathSteps(id, victim, atHome) {
				t.Fatal(seed, id, "the fall isn't fixed for a person")
			}
			if steps < 0 || steps > 2*maxMood {
				t.Fatal(seed, id, steps)
			}
			if atHome {
				homeSteps[min(steps, maxMood+1)]++
				bottom[b.grieving(id)] = true
			}
			if b.mourns(id) == "" {
				continue
			}
			mourners++
			if b.Entities[id].Mood > -moodShown {
				continue
			}
			if face := b.griefFace(id); face == "" {
				hidden++
			} else {
				if !strings.HasPrefix(face, b.theWhoCap(b.Entities[id].Name)) {
					t.Fatal(seed, face)
				}
				faces[strings.TrimPrefix(face, b.theWhoCap(b.Entities[id].Name))] = true
			}
		}
		if len(bottom) == 2 {
			mixedHome++
		}
	}
	if len(homeSteps) < 3 {
		t.Fatal("a death still hits a household alike:", homeSteps)
	}
	if mixedHome == 0 {
		t.Fatal("no household has one person at the bottom and another not")
	}
	if mourners == 0 || len(faces) < 2 || hidden == 0 {
		t.Fatal("grief doesn't show in its own ways:", faces, hidden, mourners)
	}
}
