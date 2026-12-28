// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Everyone starts with the same to go round (owner, 28 December 2026: "users and
// town folk should get all their points"): the seven abilities of anybody grown up
// come to one total in a new town, the player's as well as the townsfolk's. What
// they're good at still comes from the seed, their work and what the player asked
// for. Weak eyes and practice come after.

const (
	startTotal  = 35 // Seven that are each about average.
	startsLeast = 2  // As the seed's own draws.
	startsMost  = 8
)

// abilitiesOf are somebody's seven, in SelfAbilities' order.
func abilitiesOf(e *SpatialEntity) []*int {
	return []*int{&e.Strength, &e.Walking, &e.Intellect, &e.Charm, &e.Coordination, &e.Perception, &e.EmotionalEndurance}
}

// evenStarts brings everybody's abilities to the total, a level at a time, each a
// seeded one of those that can still move.
func (b *Town) evenStarts() {
	if b.Town == "" {
		return
	}
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		levels := abilitiesOf(&e)
		if b.isChild(id) || e.Dead || slices.ContainsFunc(levels, func(l *int) bool { return *l == 0 }) {
			continue
		}
		b.evenOut(id, levels)
		b.Entities[id] = e
	}
}

func (b *Town) evenOut(id string, levels []*int) {
	names, leans := SelfAbilities(), careerLeans[b.careerJob(id)]
	ends := func(i int) (least, most int) {
		if id == b.playerID() {
			if asked := selfAbilities[b.asked().Nature[names[i]]]; asked != [2]int{} {
				return asked[0], asked[1]
			}
		}
		return startsLeast, startsMost
	}
	for step := 0; ; step++ {
		total := 0
		for _, l := range levels {
			total += *l
		}
		if total == startTotal {
			return
		}
		by := 1
		if total > startTotal {
			by = -1
		}
		var can, atWork []int
		for i, l := range levels {
			least, most := ends(i)
			if next := *l + by; next < least || next > most {
				continue
			}
			if by < 0 && (slices.Contains(leans, names[i]) || b.experiencedAt(id, names[i])) {
				atWork = append(atWork, i) // What their work keeps up goes last.
				continue
			}
			can = append(can, i)
		}
		if len(can) == 0 {
			can = atWork
		}
		if len(can) == 0 {
			return // The player asked for something that can't come to it.
		}
		*levels[can[seededSample(b.Seed, fmt.Sprintf("even/%s/%d", id, step), 0)%uint64(len(can))]] += by
	}
}

// EvenSkills fills in the abilities the player hasn't picked by hand, so that they
// have all they can: a strong point for each that isn't one, and the rest about
// average. A hand-picked average gives way when there's nothing else left to, but
// never the one picked last. It reports whether it could.
func (s *Self) EvenSkills(byHand map[string]bool, last string) bool {
	picks := map[string]string{}
	strong, weak := 0, 0
	for _, name := range SelfAbilities() {
		if !byHand[name] {
			continue
		}
		switch picks[name] = s.Nature[name]; picks[name] {
		case SelfHigh:
			strong++
		case SelfLow:
			weak++
		}
	}
	var free []string
	for _, wanted := range []func(string) bool{
		func(name string) bool { return !byHand[name] && s.Nature[name] != SelfMiddle && s.Nature[name] != "" }, // What was filled in stays, if it can.
		func(name string) bool { return !byHand[name] },
		func(name string) bool { return picks[name] == SelfMiddle && name != last },
	} {
		for _, name := range slices.Backward(SelfAbilities()) {
			if wanted(name) && !slices.Contains(free, name) {
				free = append(free, name)
			}
		}
	}
	other, need := SelfLow, strong-weak
	if need < 0 {
		other, need = SelfHigh, -need
	}
	if need > len(free) {
		return false
	}
	for _, name := range free {
		if !byHand[name] {
			picks[name] = SelfMiddle
		}
	}
	for _, name := range free[:need] {
		picks[name] = other
	}
	if s.Nature == nil {
		s.Nature = map[string]string{}
	}
	for name, pick := range picks {
		s.Nature[name] = pick
	}
	return true
}
