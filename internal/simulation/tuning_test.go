// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// From the tuning pass, a level takes as many sessions as the level itself:
// rising from 5 to 10 takes 35 sessions where it took 20. Older towns keep
// four sessions a level, so their saves replay the same.
func TestHigherLevelsTakeLonger(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	total := 0
	for level := 5; level < maxStat; level++ {
		if b.sessionsFor(level) != level {
			t.Fatal(level, b.sessionsFor(level))
		}
		total += b.sessionsFor(level)
	}
	if total != 35 || b.sessionsFor(1) != 2 {
		t.Fatal(total, b.sessionsFor(1))
	}
	b.ContentVersion = workOutcomesVersion
	if b.sessionsFor(9) != strengthSessions {
		t.Fatal("an older town's pace changed")
	}
	// A level 9 stat with eight sessions is valid, one with nine isn't.
	b = fullFeelingsTown(t, 42).town
	withTraits(b, "town/player", func(e *SpatialEntity) { e.Strength, e.StrengthPractice = 9, 8 })
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	withTraits(b, "town/player", func(e *SpatialEntity) { e.StrengthPractice = 9 })
	if b.Validate() == nil {
		t.Fatal("a full count at level 9 was accepted")
	}
}
