// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Jobs that are hobbies (docs/plans/money.md, step 6): a music teacher, a
// dance teacher and a sports coach, each with a place of their own in a big
// town (teaching_places.sql), added like the allotments so no town loses
// another place to them. They teach there while they're on shift, by the
// same rules as any paid lesson (coaching.go), except that:
//   - the money goes in the till, and they're paid a wage from it;
//   - it isn't their own time, so being at work is no reason to refuse;
//   - a sport can be taught there without going to the pitch;
//   - somebody who has never done it can start, if they've room for another
//     hobby.
// Townsfolk out for an evening of music or dancing call in for a lesson
// first when they want one, and some go to the sports coach.

const (
	musicRoomKind    = "music-room"
	danceStudioKind  = "dance-studio"
	sportsClubKind   = "sports-club"
	coachingTripKind = "coaching" // In a townsperson's TripKind, beside the hobbies.
	mostHobbies      = 3
)

var teachingKinds = []string{musicRoomKind, danceStudioKind, sportsClubKind}

// Seeded: each draws its own (seeded_number.go).
var (
	teacherSkill = seededNumber{"teacher's skill", 8, 9} // How good someone who teaches for a living is at it.
	sportsKeen   = seededNumber{"sports keen", 5, 20}    // Out of a hundred: how likely someone with a free evening is to go to the sports coach.
)

// taughtAt is what's taught at a kind of place.
func taughtAt(kind string) []string {
	switch kind {
	case musicRoomKind:
		return []string{"music"}
	case danceStudioKind:
		return []string{"dancing"}
	case sportsClubKind:
		return []string{"football", "cricket"}
	}
	return nil
}

// addTeachers opens the three, each kept by the next grown-up still free.
func (b *Town) addTeachers(chosen int, kinds []BusinessKind, free []int) error {
	for i, kind := range teachingKinds {
		if err := b.addOwnPlot(kind, chosen, kinds, free[min(i, len(free)):]); err != nil {
			return err
		}
	}
	return nil
}

// seedTeachers makes those who teach for a living good at what they teach.
func (b *Town) seedTeachers() {
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		for _, key := range taughtAt(bz.Kind) {
			e, ok := b.Entities[bz.Worker]
			if !ok {
				continue
			}
			skill := b.numberOf(bz.Worker, teacherSkill)
			switch key {
			case "football":
				e.FootballSkill = skill
			case "cricket":
				e.CricketSkill = skill
			default:
				e.Hobbies = slices.Clone(e.Hobbies)
				at := slices.IndexFunc(e.Hobbies, func(h Hobby) bool { return h.Kind == key })
				if at < 0 && len(e.Hobbies) < mostHobbies {
					at, e.Hobbies = len(e.Hobbies), append(e.Hobbies, Hobby{})
				} else if at < 0 {
					at = len(e.Hobbies) - 1
				}
				e.Hobbies[at] = Hobby{Kind: key, Skill: skill}
			}
			b.Entities[bz.Worker] = e
		}
	}
}

// lessonPlace is where this is taught and open now, with its teacher in it,
// or nil.
func (b *Town) lessonPlace(key string) *Business {
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if slices.Contains(taughtAt(bz.Kind), key) && !bz.Shut && b.openAt(bz, b.now) && b.teachesHere(bz.Worker, key) != nil {
			return bz
		}
	}
	return nil
}

// teachesHere is the place someone is teaching this at for a living, now.
func (b *Town) teachesHere(id, key string) *Business {
	bz := b.businessAt(b.Entities[id].Placement.Cell)
	if bz == nil || bz.Worker != id || !slices.Contains(taughtAt(bz.Kind), key) || !b.onShiftHere(id) {
		return nil
	}
	return bz
}

// canStart reports whether someone could take this up with a teacher.
func (b *Town) canStart(id, key string) bool {
	return slices.Contains(hobbyKinds[:], key) && !b.hasHobby(id, key) && len(b.Entities[id].Hobbies) < mostHobbies
}

// takeUp gives someone their first go at a hobby.
func (b *Town) takeUp(id, key string) {
	e := b.Entities[id]
	e.Hobbies = append(slices.Clone(e.Hobbies), Hobby{Kind: key, Skill: 1})
	b.Entities[id] = e
}

// lessonCall is someone out for the evening on the way to a teacher's place
// for a lesson, and having it. It reports false when there's none to go to.
func (b *Town) lessonCall(id, key string, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	keys := []string{key}
	if key == coachingTripKind {
		keys = taughtAt(sportsClubKind)
	}
	for _, key := range keys {
		bz := b.lessonPlace(key)
		if bz == nil || bz.Worker == id || b.skillOf(id, key) >= b.skillOf(bz.Worker, key) || !b.wouldPay(id, bz.Worker, key) {
			continue
		}
		at := b.Entities[id].Placement.Cell
		if at.FloorID != bz.FloorID {
			if b.homeAt(at) != nil || b.businessAt(at) != nil {
				return act(Proposal{Action: ActionGoOut}), true
			}
			effect := act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: bz.FloorID}})
			return effect, effect.kind != ""
		}
		if !b.coaches(bz.Worker, id, key) {
			if inReach(at, b.Entities[bz.Worker].Placement.Cell) {
				return spatialEffect{}, false
			}
			effect := act(Proposal{Action: ActionApproach, Args: ActionArgs{Target: bz.Worker}})
			return effect, effect.kind != ""
		}
		if !b.coachFree(bz.Worker, key) {
			return spatialEffect{}, true // Somebody else's turn: they wait.
		}
		return act(Proposal{Action: ActionLesson, Args: ActionArgs{Target: bz.Worker, Body: key}}), true
	}
	return spatialEffect{}, false
}
