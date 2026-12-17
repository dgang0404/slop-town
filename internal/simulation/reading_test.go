// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
	"unicode"
)

func TestReadingFollowsNature(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownTown, 0, -1, nil)
	b := c.town
	id := b.TownsfolkID(1)
	careful, easy, mid := 0, 0, 0
	carefulHi, easyHi := 0, 0
	for salt := uint64(1); salt <= 60; salt++ {
		withTraits(b, id, func(e *SpatialEntity) { e.Careful = 9 })
		got := b.studyCredit(id, 60, salt)
		careful += got
		if got > carefulHi {
			carefulHi = got
		}
		withTraits(b, id, func(e *SpatialEntity) { e.Careful = 2 })
		got = b.studyCredit(id, 60, salt)
		easy += got
		if got > easyHi {
			easyHi = got
		}
		withTraits(b, id, func(e *SpatialEntity) { e.Careful = 5 })
		mid += b.studyCredit(id, 60, salt)
	}
	if carefulHi > 60*60/100 || easyHi < 60*130/100 {
		t.Fatal("careful should stay modest and easygoing should burst", carefulHi, easyHi)
	}
	if careful == 0 || easy == 0 || mid == 0 {
		t.Fatal("every nature gains something", careful, easy, mid)
	}
	// A careful hour is a steady share. An easygoing hour, bursts included, is not that same narrow band.
	if carefulHi > 40 || easyHi < carefulHi+20 {
		t.Fatal("the burst should clear the careful ceiling", carefulHi, easyHi)
	}
	withTraits(b, id, func(e *SpatialEntity) { e.Curious, e.Goal, e.GoalMet = 9, "", 0 })
	curious := b.readingChance(id)
	withTraits(b, id, func(e *SpatialEntity) { e.Curious = 2 })
	settled := b.readingChance(id)
	withTraits(b, id, func(e *SpatialEntity) { e.Curious, e.Goal = 5, goalLearned })
	hopeful := b.readingChance(id)
	if curious < settled || settled < 1 || hopeful < curious*3 {
		t.Fatal("curiosity, habit and hope", curious, settled, hopeful)
	}
	// Across the street, a curious person still sits down more often than someone set in their ways.
	var curiousSum, settledSum int
	for n := 1; n <= b.townsfolkCount(); n++ {
		who := b.TownsfolkID(n)
		withTraits(b, who, func(e *SpatialEntity) { e.Curious, e.Goal, e.GoalMet = 9, "", 0 })
		curiousSum += b.readingChance(who)
		withTraits(b, who, func(e *SpatialEntity) { e.Curious = 2 })
		settledSum += b.readingChance(who)
	}
	if curiousSum <= settledSum {
		t.Fatal("curious readers across town", curiousSum, settledSum)
	}
	b.now = tickAt(1, 18*60)
	var shortN, longN int
	for salt := int64(1); salt <= 40; salt++ {
		b.now = tickAt(1, 18*60) + salt
		withTraits(b, id, func(e *SpatialEntity) { e.Curious = 9 })
		shortN += int(b.readingMinutes(id))
		withTraits(b, id, func(e *SpatialEntity) { e.Curious = 2 })
		longN += int(b.readingMinutes(id))
	}
	if shortN >= longN {
		t.Fatal("a curious reader flits, someone set in their ways stays", shortN, longN)
	}
	if studyNeed(8) <= studyNeed(3) || studyNeed(3) < 90 {
		t.Fatal("later steps take longer", studyNeed(3), studyNeed(8))
	}
}

func numberIn(s string) bool {
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

// Three weeks on seed 5 (seed 7 until the staff were hired, step 3, part 3). A hopeful whose goal is to become learned should
// reach it. Casual readers may gain a step. They should not all arrive with them.
func TestReadingThreeWeeks(t *testing.T) {
	t.Parallel()
	c := townWith(t, 5, TownTown, 0, -1, nil)
	b := c.town
	type start struct {
		id        string
		name      string
		intellect int
		hopeful   bool
	}
	var people []start
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if e.Kind != Actor || e.Dead || b.isChild(id) || e.Intellect == 0 {
			continue
		}
		people = append(people, start{id, e.Name, e.Intellect, e.Goal == goalLearned && e.GoalMet == 0})
	}
	hopefuls := 0
	for _, p := range people {
		if p.hopeful {
			hopefuls++
		}
	}
	if hopefuls == 0 {
		t.Fatal("seed 5 has no one hoping to become learned")
	}
	waitMinutes(t, c, 21*minutesPerDay, "weeks")
	b = c.town
	reached, moved, casualReached := 0, 0, 0
	for _, p := range people {
		e := b.Entities[p.id]
		if e.Intellect > p.intellect {
			moved++
		}
		if p.hopeful && e.Intellect >= learnedLevel {
			reached++
		}
		if !p.hopeful && p.intellect < learnedLevel && e.Intellect >= learnedLevel {
			casualReached++
		}
		if p.hopeful {
			t.Logf("hopeful %s %d -> %d goal %v", p.name, p.intellect, e.Intellect, e.GoalMet != 0)
		}
	}
	t.Logf("hopefuls reached %d of %d; intellect moved for %d of %d; casual readers newly learned %d", reached, hopefuls, moved, len(people), casualReached)
	if reached == 0 {
		t.Fatal("no hopeful became learned")
	}
	if reached < hopefuls/2+1 {
		t.Fatal("most hopefuls should arrive", reached, hopefuls)
	}
	if casualReached > hopefuls {
		t.Fatal("too many casual readers became learned", casualReached)
	}
}
