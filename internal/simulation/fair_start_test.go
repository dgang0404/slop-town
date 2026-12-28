// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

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

// Everybody grown up starts with the same total, however it's shared out.
func TestEveryoneStartsWithTheSameTotal(t *testing.T) {
	t.Parallel()
	setup := TownSetup{Town: TownCustom, Population: 60}
	for _, self := range []*Self{nil, {Nature: map[string]string{"strength": SelfHigh, "walking": SelfHigh, "charm": SelfLow, "endurance": SelfLow}}} {
		setup.Self = self
		c, err := fullTown(setup).NewCoordinator(Scope{"town", "main"}, 11)
		if err != nil {
			t.Fatal(err)
		}
		b, shares, grown := c.town, map[string]bool{}, 0
		for _, id := range b.Residents() {
			e := b.Entities[id]
			if b.isChild(id) {
				continue
			}
			if e.WeakEyes > 0 { // As they were before (spectacles.go).
				if e.squints() {
					e.Perception += e.WeakEyes
				} else {
					e.Intellect -= glassesBonus
				}
			}
			total := 0
			for _, l := range abilitiesOf(&e) {
				total += *l
			}
			if total != startTotal && e.WeakEyes == 0 || total < startTotal-1 || total > startTotal+2 {
				t.Error(id, "has", total)
			}
			grown++
			shares[fmt.Sprint(e.Strength, e.Walking, e.Intellect, e.Charm, e.Coordination, e.Perception, e.EmotionalEndurance)] = true
		}
		if len(shares) < grown*9/10 {
			t.Error("they're all alike:", len(shares), "of", grown)
		}
		if me := b.Entities[b.playerID()]; self != nil && (me.Strength < 7 || me.Walking < 7 || me.Charm > 3 || me.EmotionalEndurance > 3) {
			t.Error("the player asked for something else", me.Strength, me.Walking, me.Charm, me.EmotionalEndurance)
		}
	}
}

// Whatever the player picks by hand, the rest evens it out, or says it can't.
func TestSkillsEvenOut(t *testing.T) {
	names := SelfAbilities()
	s, hand := &Self{}, map[string]bool{}
	pick := func(name, level string) bool {
		if s.Nature == nil {
			s.Nature = map[string]string{}
		}
		s.Nature[name], hand[name] = level, true
		return s.EvenSkills(hand, name)
	}
	for i := range 3 {
		if !pick(names[i], SelfHigh) {
			t.Fatal(i, s.Nature)
		}
		if strong, weak := s.SkillsPicked(); strong != i+1 || weak != i+1 || len(s.Nature) != len(names) {
			t.Fatal(i, s.Nature)
		}
	}
	if pick(names[3], SelfHigh) {
		t.Fatal("four strong points", s.Nature)
	}
	s.Nature[names[3]] = SelfMiddle
	for _, name := range names[4:] { // Changing the filled-in ones, one by one, still evens out.
		pick(name, SelfMiddle)
		if strong, weak := s.SkillsPicked(); strong != 3 || s.Nature[name] != SelfMiddle || weak > 3 {
			t.Fatal(name, s.Nature)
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
