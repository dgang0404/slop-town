// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestAFairStart(t *testing.T) {
	t.Parallel()
	skills := func(strong, weak int) *Self {
		s := &Self{Nature: map[string]string{"warm": SelfHigh}} // A trait is never counted.
		for i, name := range SelfAbilities() {
			switch {
			case i < strong:
				s.Nature[name] = SelfHigh
			case i < strong+weak:
				s.Nature[name] = SelfLow
			}
		}
		return s
	}
	for _, tc := range []struct {
		self *Self
		fair map[string]bool
	}{
		{nil, map[string]bool{Easy: true, Hard: true}},
		{skills(0, 7), map[string]bool{Easy: true, Hard: true}},
		{skills(3, 3), map[string]bool{Easy: true, Hard: true}},
		{skills(1, 0), map[string]bool{Easy: false, "": false, Hard: false}},
		{skills(4, 3), map[string]bool{Easy: false, Hard: false}},
		{&Self{Purse: SelfHigh, Home: houseHome, Known: KnownByAll}, map[string]bool{Easy: true, "": true, Medium: true, Hard: false, kindaPrefix + Hard: false, SuperHard: false}},
		{&Self{Purse: SelfHigh, Home: apartmentHome, Known: KnownAtWork}, map[string]bool{Hard: true, SuperHard: true}},
		{&Self{Home: houseHome, Known: KnownByAll}, map[string]bool{Hard: false}},
	} {
		for level, fair := range tc.fair {
			if err := tc.self.Fair(level); (err == nil) != fair {
				t.Error(tc.self, level, err)
			}
		}
	}
}

// Below average, every ability is learned in half the practice, by anyone, and
// from there at the usual rate.
func TestALowAbilityIsLearnedFaster(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownVillage, 0, -1, nil)
	b := c.town
	for level := 1; level < maxStat; level++ {
		low, usual := b.abilitySessions(level), b.sessionsFor(level)
		if level < averageAbility && low >= usual || level >= averageAbility && low != usual || low < 1 {
			t.Error(level, low, usual)
		}
	}
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		withTraits(b, id, func(e *SpatialEntity) { e.Coordination, e.CoordinationPractice, e.CoordinationTick = 2, 0, 0 })
		tick, sessions := b.now, 0
		for b.Entities[id].Coordination < averageAbility {
			tick += strengthPracticeGap
			e := b.Entities[id]
			_ = b.practiseAbility(&e.Coordination, &e.CoordinationPractice, &e.CoordinationTick, maxCoordination, tick)
			b.Entities[id] = e
			if sessions++; b.validCoordination(id, e) != nil || sessions > 20 {
				t.Fatal(id, e.Coordination, e.CoordinationPractice, sessions)
			}
		}
		if t.Log(id, "from 2 to", averageAbility, "in", sessions); sessions != 5 {
			t.Error("took", sessions)
		}
	}
	for start, want := range map[int]int{2: 4, 4: 5, 5: 6} {
		e := SpatialEntity{EmotionalEndurance: start, SocialWear: 1, SocialWornOut: true}
		if e.restSocially(); e.EmotionalEndurance != want {
			t.Error("time with people", start, e.EmotionalEndurance)
		}
	}
}
