// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Moods move at each person's pace: the calm settle low spirits sooner than
// the nervous, warm people keep good spirits longer than prickly ones, some
// swing two steps a feeling (never the calm), and nobody's pace is the town's
// one twelve hours (owner request, 2 December 2026).
func TestMoodsMoveAtEachPersonsPace(t *testing.T) {
	t.Parallel()
	paces, swings := map[int]bool{}, map[int]int{}
	var calmLow, nervousLow, warmGood, pricklyGood []int
	for seed := range int64(6) {
		b := townWith(t, seed, TownTown, 0, -1, nil).town
		for _, id := range b.sortedActors() {
			e := b.Entities[id]
			low, good, swing := b.MoodPaceOf(id)
			if low < 1 || good < 1 || low > b.mostMoodStep() || good > b.mostMoodStep() {
				t.Fatal(seed, id, low, good)
			}
			paces[low], paces[good] = true, true
			swings[swing]++
			switch {
			case e.Nerves > 0 && e.Nerves <= calmLevel:
				calmLow = append(calmLow, low)
				if swing != 1 {
					t.Fatal(seed, id, "a calm mood swings")
				}
			case e.Nerves >= focusedLevel:
				nervousLow = append(nervousLow, low)
			}
			if b.warm(id) {
				warmGood = append(warmGood, good)
			} else if b.prickly(id) {
				pricklyGood = append(pricklyGood, good)
			}
		}
	}
	if len(paces) < 10 || swings[1] == 0 || swings[2] == 0 {
		t.Fatal("moods move alike:", len(paces), swings)
	}
	if mean(calmLow) >= mean(nervousLow) || mean(pricklyGood) >= mean(warmGood) {
		t.Fatal("pace doesn't follow nature", mean(calmLow), mean(nervousLow), mean(pricklyGood), mean(warmGood))
	}

	// A low mood fades at its owner's pace, and a swing moves it two steps.
	c := mysteryTown(t, 1)
	b := c.town
	a, _ := unrelated(t, b)
	withTraits(b, a, func(e *SpatialEntity) { e.Mood, e.MoodFade = -2, b.moodStepFor(a, -2) })
	before := cloneTown(b)
	b.driftMoods()
	b.advanceMood(before)
	if got := b.Entities[a].MoodFade; got != b.moodStepFor(a, -2)-1 {
		t.Fatal("the fade isn't the person's own", got)
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
}

func mean(xs []int) float64 {
	if len(xs) == 0 {
		return 0
	}
	total := 0
	for _, x := range xs {
		total += x
	}
	return float64(total) / float64(len(xs))
}
