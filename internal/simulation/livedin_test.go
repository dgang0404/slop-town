// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// In a sized town, the workers keep each station an hour; a death wipes
// smiles, even from someone it leaves unmoved; and someone at the bottom of
// their spirits stays in.
func TestATownThatHangsTogether(t *testing.T) {
	t.Parallel()
	if b := townWith(t, 1, TownTown, 0, -1, nil).town; b.routineLeg() != livedInLeg {
		t.Fatal("a new town's leg:", b.routineLeg())
	}
	if b := feelingsTown(t, 42).town; b.MinuteClock && b.routineLeg() == livedInLeg {
		t.Fatal("an older town's routine changed")
	}

	c := mysteryTown(t, 1)
	b := c.town
	a, o := unrelated(t, b)
	natures(b, a, 5, 5, 5, 2) // Calm: unmoved by the death of a stranger.
	withTraits(b, a, func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 2, b.pleasedStep() })
	b.advanceGroupFeelings([]Event{{Sequence: 100, Tick: 600, Kind: "body_found", ActorID: o}})
	if e := b.Entities[a]; e.Pleased != 0 {
		t.Fatal("still smiling at the news:", e.Pleased)
	}

	town := townWith(t, 1, TownTown, 0, -1, nil).town
	someone := town.TownsfolkID(1)
	withTraits(town, someone, func(e *SpatialEntity) { e.Mood, e.MoodFade = -maxMood, town.moodStep() })
	if got := town.chooseOuting(someone, 3*60); got != outingHome {
		t.Fatal("someone grieving went out to", got)
	}
	withTraits(town, someone, func(e *SpatialEntity) { e.Mood = -maxMood + 1 })
	if town.grieving(someone) {
		t.Fatal("low but not at the bottom counted as grieving")
	}
}
