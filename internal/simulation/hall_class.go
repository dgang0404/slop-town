// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
)

// The weekly evening class at the village hall (docs/plans/pastimes.md,
// "Evening classes"). One evening a week, never bingo's or the dance's, the
// hall teaches one of the town's hobbies, a different one each week, and it's
// free. A class gets a beginner started, if they've room for another hobby,
// and brings on anyone who has it already faster than an evening alone would,
// up to where only a real teacher is any more use. Everyone's put in pairs,
// and an evening over the same bench warms two people to each other. The same
// rules for townsfolk, who come by their nature.

const (
	ActionClass   ActionKind = "class"
	classKind                = "class_taken"
	classFrom                = 19 * 60    // When it starts,
	classJoinTill            = 19*60 + 45 // the latest anyone's let in, and
	classTill                = 20*60 + 30 // when it finishes.
)

// classHabit is seeded, each person's own (seeded_number.go): out of a
// hundred, how likely they are to go in a week, before their nature.
var classHabit = seededNumber{"class habit", 2, 12}

var classIDs = []string{"words-class_start", "words-class_on", "words-class_full", "words-class_pair", "hall-notice-class", "fail-class", "fail-class-late", "fail-class-done"}

func init() {
	longActionMinutes[ActionClass], longActionVerb[ActionClass] = classTill-classFrom, "at the class"
}

// classWeekday is the evening of the week it's on: one that's neither
// bingo's nor the dance's.
func (b *Town) classWeekday() int64 {
	var free []int64
	for day := range int64(7) {
		if day != b.bingoWeekday() && day != b.danceWeekday() {
			free = append(free, day)
		}
	}
	return free[seededSample(b.Seed, "class/day", 0)%uint64(len(free))]
}

// classSubject is what's taught in the week a town day falls in.
func (b *Town) classSubject(day int64) string {
	order := slices.Clone(hobbyKinds[:])
	shuffle(b.Seed, "class/subjects", order)
	return order[(day-1)/7%int64(len(order))]
}

// classHall is the hall while the class is on, or nil.
func (b *Town) classHall(tick int64) *Business {
	if minute := b.ClockMinute(tick); !b.MinuteClock || (townDay(tick)-1)%7 != b.classWeekday() || minute < classFrom || minute >= classTill {
		return nil
	}
	return b.hallOn(tick)
}

// canTakeClass reports whether someone's there and could sit down to it.
func (b *Town) canTakeClass(id string) bool {
	hall := b.classHall(b.now)
	return hall != nil && b.ClockMinute(b.now) < classJoinTill && b.Entities[id].Placement.Cell.FloorID == hall.FloorID &&
		!b.isChild(id) && b.footballFree(id, b.now) && b.Entities[id].ClassDay != townDay(b.now)
}

// classPartner is whoever's there for the class already, by the seed.
func (b *Town) classPartner(id string) string {
	var there []string
	for _, other := range b.peopleOn(b.Entities[id].Placement.Cell.FloorID) {
		if e := b.Entities[other]; other != id && e.BusyWith == ActionClass && e.BusyUntil >= b.now {
			there = append(there, other)
		}
	}
	if len(there) == 0 {
		return ""
	}
	return there[seededSample(b.Seed, "class/pair/"+id, uint64(b.now))%uint64(len(there))]
}

func (b *Town) planClass(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	switch hall := b.classHall(b.now); {
	case hall == nil || actor.Placement.Cell.FloorID != hall.FloorID || b.isChild(id):
		return spatialEffect{}, b.actionUnavailable("fail-class", "There's no class on here just now.")
	case actor.ClassDay == townDay(b.now):
		return spatialEffect{}, b.actionUnavailable("fail-class-done", "You've been to this week's class.")
	case !b.canTakeClass(id):
		return spatialEffect{}, b.actionUnavailable("fail-class-late", "It's too late to join in tonight.")
	}
	subject := b.classSubject(townDay(b.now))
	line := "class_on"
	switch {
	case b.canStart(id, subject):
		line = "class_start"
	case !b.hasHobby(id, subject) || b.skillOf(id, subject) >= showSkill:
		line = "class_full" // Nothing there for them but the company.
	}
	key := id + "/" + strconv.FormatInt(b.now, 10)
	message := fillVars(b.pickWord(line, key), map[string]string{"subject": subject})
	partner := b.classPartner(id)
	if partner != "" {
		message += " " + fillVars(b.pickWord("class_pair", key), map[string]string{"name": b.theName(partner), "Name": capitalize(b.theName(partner))})
	}
	b.finishStudy(id, &actor, b.now) // Reading put down first (reading.go).
	actor.ClassDay = townDay(b.now)
	actor.BusyWith, actor.BusyUntil = ActionClass, b.now+classTill-b.ClockMinute(b.now)-1
	return spatialEffect{kind: classKind, message: message, entityID: id, entity: actor, payload: EventPayload{Target: partner, Body: subject, Verdict: line}}, nil
}

// classTaken is what an evening's class does for someone.
func (b *Town) classTaken(event Event) {
	if event.Kind != classKind {
		return
	}
	id, other, subject := event.ActorID, event.Payload.Target, event.Payload.Body
	switch event.Payload.Verdict {
	case "class_start":
		b.takeUp(id, subject)
	case "class_on":
		b.practiseSkill(id, subject, event.Tick, showSkill, true) // Shown how, so more than a session's worth.
	}
	e := b.Entities[id]
	b.gladden(id, &e)
	b.Entities[id] = e
	if other != "" {
		b.warmTo(id, other)
		b.warmTo(other, id)
	}
}

// classGoer reports whether a townsperson comes this week: by habit, and the
// curious more, as do those who have the hobby, until they're past it.
func (b *Town) classGoer(id string) bool {
	if !b.isTownsfolk(id) || b.isChild(id) {
		return false
	}
	day := townDay(b.now)
	subject := b.classSubject(day)
	likes := b.numberOf(id, classHabit) + b.Entities[id].Curious
	switch {
	case b.hasHobby(id, subject) && b.skillOf(id, subject) < showSkill:
		likes *= 3
	case !b.canStart(id, subject):
		return false
	}
	return b.chance("class/comes/"+id, uint64(day), 100, int64(likes))
}

// classTurn takes someone to the class, and sits them down to it.
func (b *Town) classTurn(scope Scope, id string, planned spatialEffect) spatialEffect {
	e := b.Entities[id]
	hall := b.classHall(b.now)
	if hall == nil || e.ClassDay == townDay(b.now) || b.ClockMinute(b.now) >= classJoinTill || !b.classGoer(id) || e.WalkWith != nil || !b.footballFree(id, b.now) {
		return planned
	}
	tries := []Proposal{{Action: ActionClass}}
	if here := e.Placement.Cell.FloorID; here != hall.FloorID {
		tries = []Proposal{{Action: ActionGoInto, Args: ActionArgs{Target: hall.FloorID}}}
		if here != b.FloorID {
			tries = slices.Insert(tries, 0, Proposal{Action: ActionGoOut})
		}
	}
	for _, p := range tries {
		p.Scope = scope
		if effect, failure := b.resolveSpatial(id, p); failure == nil && effect.kind != "" {
			return effect
		}
	}
	return planned
}

// nextClassDay is the town day of the next class anyone could still join.
func (b *Town) nextClassDay() int64 {
	day := townDay(b.now)
	days := (b.classWeekday() - (day-1)%7 + 7) % 7
	if days == 0 && b.ClockMinute(b.now) >= classJoinTill {
		days = 7
	}
	return day + days
}
