// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Paid coaching (docs/plans/money.md, step 6; owner, 14 December 2026).
// Someone as good at a hobby or a sport as a performer is (hobby_show.go) can
// be paid to teach it, to anyone who's less good. A friend may still explain
// for nothing (teaching.go); a paid lesson is for anybody. It's one lesson a
// day, counts as a session's practice, and never takes a pupil past their
// teacher. A game wants its pitch or its table; a hobby can be taught
// anywhere. Townsfolk who meet of an evening over a hobby (hobby_trip.go) buy
// lessons from each other. The player buys one with `lesson in music from
// NAME`, and gives one with `coach NAME in music` to somebody who wants it.

const (
	ActionLesson ActionKind = "lesson"
	ActionCoach  ActionKind = "coach"
	coachedKind             = "coached"
)

// Seeded: each draws its own (seeded_number.go).
var (
	lessonFee   = seededNumber{"lesson fee", 2, 5}     // What someone charges for a lesson.
	wantsLesson = seededNumber{"wants lesson", 15, 50} // Out of a hundred, each day: how likely someone is to want one, before their nature.
)

var coachingIDs = []string{"lesson-bought", "lesson-given", "lesson-seen", "fail-lesson-subject", "fail-lesson-none", "fail-lesson-today", "fail-lesson-poor", "fail-coach-none", "lesson-first", "fail-lesson-full"}

// coachSubjects are what can be taught for money.
func coachSubjects() []string {
	return slices.Concat(hobbyKinds[:], []string{"football", "cricket"}, sportNames[:])
}

// coaches reports whether this teacher can give this pupil a lesson here and
// now, leaving out money and whether they've had one today.
func (b *Town) coaches(teacher, pupil, key string) bool {
	t, p := b.Entities[teacher], b.Entities[pupil]
	if teacher == pupil || t.Kind != Actor || p.Kind != Actor || !slices.Contains(coachSubjects(), key) || b.isChild(teacher) || b.isChild(pupil) ||
		!t.aware() || !p.aware() || t.HeldUntil > 0 || p.HeldUntil > 0 || t.Trust[pupil] < 0 || p.Trust[teacher] < 0 {
		return false
	}
	if b.skillOf(teacher, key) < showSkill || b.skillOf(pupil, key) >= b.skillOf(teacher, key) || !inReach(t.Placement.Cell, p.Placement.Cell) {
		return false
	}
	if slices.Contains(hobbyKinds[:], key) {
		return b.hasHobby(pupil, key) || b.canStart(pupil, key) && b.teachesHere(teacher, key) != nil
	}
	return b.teachesHere(teacher, key) != nil || b.canShow(teacher, key) && b.canShow(pupil, key)
}

// coachFree reports whether someone isn't at work or in the middle of something.
// Teaching for a living (teaching_places.go) is their work.
func (b *Town) coachFree(id, key string) bool {
	return !b.residentBusy(id, b.now) && (!b.onShift(id) || b.teachesHere(id, key) != nil)
}

func (b *Town) lessonCosts(teacher string) int64 {
	return b.coins(int64(b.numberOf(teacher, lessonFee)))
}

// wouldPay reports whether a townsperson wants a lesson from this teacher
// today, and can spare the money.
func (b *Town) wouldPay(pupil, teacher, key string) bool {
	e, day := b.Entities[pupil], townDay(b.now)
	return e.LessonDay != day && e.Money-b.lessonCosts(teacher) >= b.moneyKeptBack(pupil) &&
		b.chance("lesson/wants/"+pupil+"/"+key, uint64(day), 100, int64(b.numberOf(pupil, wantsLesson)+2*e.Curious))
}

// offerCoaching puts lessons on the menu, both ways round.
func (b *Town) offerCoaching(id, whom string, offer func(ActionKind, ActionArgs)) {
	me := b.Entities[id]
	for _, key := range coachSubjects() {
		if !b.coachFree(id, key) || !b.coachFree(whom, key) {
			continue
		}
		args := ActionArgs{Target: whom, Body: key}
		if b.coaches(whom, id, key) && me.LessonDay != townDay(b.now) && me.Money >= b.lessonCosts(whom) {
			offer(ActionLesson, args)
		}
		if b.coaches(id, whom, key) && b.wouldPay(whom, id, key) {
			offer(ActionCoach, args)
		}
	}
}

func (b *Town) planCoaching(id string, actor SpatialEntity, action ActionKind, whom, key string) (spatialEffect, *actionFailure) {
	teacher, pupil := whom, id
	if action == ActionCoach {
		teacher, pupil = id, whom
	}
	fee := b.lessonCosts(teacher)
	vars := map[string]string{"name": b.theName(whom), "Name": capitalize(b.theName(whom)), "subject": key, "amount": b.amount(fee)}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	switch {
	case !slices.Contains(coachSubjects(), key):
		return no("fail-lesson-subject", "Say what in: lesson in music from a name, or coach a name in music.")
	case action == ActionLesson && b.teachesHere(teacher, key) != nil && slices.Contains(hobbyKinds[:], key) && !b.hasHobby(pupil, key) && !b.canStart(pupil, key):
		return no("fail-lesson-full", "You've three hobbies already, and no time for {subject} as well.")
	case action == ActionLesson && (!b.coaches(teacher, pupil, key) || !b.coachFree(id, key) || !b.coachFree(whom, key)):
		return no("fail-lesson-none", "{Name} can't give you a lesson in {subject} here and now.")
	case action == ActionLesson && actor.LessonDay == townDay(b.now):
		return no("fail-lesson-today", "You've had a lesson today. Let it settle.")
	case action == ActionLesson && actor.Money < fee:
		return no("fail-lesson-poor", "A lesson is {amount}, and you haven't that much on you.")
	case action == ActionCoach && (!b.coaches(teacher, pupil, key) || !b.coachFree(id, key) || !b.coachFree(whom, key) || !b.wouldPay(pupil, teacher, key)):
		return no("fail-coach-none", "{Name} isn't after a lesson in {subject} from you just now.")
	}
	line := b.fillPhrase("lesson-bought", "You pay {name} {amount} for a lesson in {subject}. They have you go over the same small part until it comes right.", vars)
	if action == ActionLesson && b.skillOf(pupil, key) == 0 {
		line = b.fillPhrase("lesson-first", "You pay {name} {amount} and say you've never done it before. “Good,” they say. “Nothing to unlearn.” By the end you've made a start on {subject}.", vars)
	}
	if action == ActionCoach {
		line = b.fillPhrase("lesson-given", "{Name} pays you {amount} for a lesson in {subject}, less the tax. You find the one thing that's holding them back, and go over it together.", vars)
	}
	b.finishStudy(id, &actor, b.now)
	actor.BusyWith, actor.BusyUntil = ActionTrain, b.now+b.minutes(lessonMinutes)-1
	return spatialEffect{kind: coachedKind, payload: EventPayload{Target: whom, Body: key, Verdict: string(action), Value: uint64(fee)}, entityID: id, entity: actor, message: line}, nil
}

// coached is the lesson: the money, the practice, and the time it takes.
func (b *Town) coached(event Event) {
	if event.Kind != coachedKind {
		return
	}
	teacher, pupil, key := event.Payload.Target, event.ActorID, event.Payload.Body
	if event.Payload.Verdict == string(ActionCoach) {
		teacher, pupil = pupil, teacher
	}
	p := b.Entities[pupil]
	fee := min(int64(event.Payload.Value), max(0, p.Money))
	p.Money -= fee
	p.LessonDay = townDay(event.Tick)
	b.Entities[pupil] = p
	if bz := b.teachesHere(teacher, key); bz != nil {
		b.takeSale(bz, fee) // Their wage comes out of it.
	} else {
		b.pay(teacher, &fee, fee)
	}
	if b.canStart(pupil, key) {
		b.takeUp(pupil, key)
	} else {
		b.practiseSkill(pupil, key, event.Tick, b.skillOf(teacher, key), false)
	}
	other := b.Entities[event.Payload.Target]
	b.finishStudy(event.Payload.Target, &other, event.Tick)
	other.BusyWith, other.BusyUntil = ActionTrain, b.Entities[event.ActorID].BusyUntil
	b.Entities[event.Payload.Target] = other
	b.warmTo(pupil, teacher)
}

// lessonTurn is someone out for their hobby buying a lesson from somebody
// good who's there too. Nobody buys one from the player unasked.
func (b *Town) lessonTurn(id, key string) (ActionArgs, bool) {
	if !b.coachFree(id, key) {
		return ActionArgs{}, false
	}
	for _, teacher := range b.peopleOn(b.Entities[id].Placement.Cell.FloorID) {
		if teacher != b.playerID() && b.coaches(teacher, id, key) && b.coachFree(teacher, key) && b.wouldPay(id, teacher, key) {
			return ActionArgs{Target: teacher, Body: key}, true
		}
	}
	return ActionArgs{}, false
}

// lessonSeen is a lesson going on, to somebody near enough to see it.
func (b *Town) lessonSeen(viewer string, e Event) string {
	if e.Kind != coachedKind || viewer == e.ActorID || viewer == e.Payload.Target {
		return ""
	}
	view, err := b.sightOf(e.Scope, viewer)
	if err != nil || !view.hasTarget(e.ActorID) || !view.hasTarget(e.Payload.Target) {
		return ""
	}
	return b.fillPhrase("lesson-seen", "{Pupil} is having a lesson in {subject} from {teacher}.",
		map[string]string{"Pupil": capitalize(b.theName(e.ActorID)), "teacher": b.theName(e.Payload.Target), "subject": strings.ToLower(e.Payload.Body)})
}
