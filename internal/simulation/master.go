// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"regexp"
	"slices"
)

// The martial-arts master (version 268, docs/plans/law-and-combat.md, step
// 6, first part). Fighting is a hidden stat from 1 to 10, the same for
// everyone. Most people have 1 or 2, an officer 5 or 6 from their training.
//   - In a fight, a third of it adds to the attack and to the defence, and a
//     quarter to the damage. At 1 or 2 it adds nothing, so fights go as
//     before until someone has trained.
//   - It doesn't grow by itself: no amount of fighting or practising alone
//     raises it (master design, section 28). It grows only by lessons.
//   - The master is one of the street's townsfolk, picked by the seed: anyone
//     but an officer or a child, with 9 or 10. A town without townsfolk has
//     none. Nobody points them out. Most mornings, a while after
//     breakfast, they step out and practise their forms in the street for
//     half an hour, and whoever is about sees it.
//   - Anyone can ask them for a lesson: “train with NAME”. They teach if they
//     know the asker, don't distrust them, and like and trust them enough
//     together for their nature: a warm master (7 and up) needs nothing
//     more, a middling one a step, a prickly one (3 and under) two. They don't teach at work, while busy, or more than
//     once a day to the same pupil, and never past what they know
//     themselves. A lesson is half an hour, practises strength as well, and
//     like every stat, a level takes as many lessons as the level itself.
const (
	masterVersion = 268
	maxFighting   = 10
	teachFrom     = 7  // The least fighting a teacher has.
	lessonMinutes = 30 // A lesson, or the master's forms.
	formsFrom     = 7*60 + 30
	formsWindow   = 90 // Minutes after formsFrom the forms may start.

	ActionTrain ActionKind = "train"
	SightForms  ActionKind = "practising_forms" // Seeing someone practise their forms.
)

func init() {
	longActionMinutes[ActionTrain] = lessonMinutes
	longActionVerb[ActionTrain] = "training" // “You keep training.”
}

// giveFighting sets everyone's fighting in a new town, and picks the master.
func (b *Town) giveFighting() {
	if b.ContentVersion < masterVersion {
		return
	}
	var law []string
	if bz := b.station(); bz != nil {
		law = staffOf(bz)
	}
	var candidates []string
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range b.Entities {
			if !yield(id) {
				return
			}
		}
	}) {
		e := b.Entities[id]
		if e.Kind != Actor {
			continue
		}
		switch {
		case id == b.playerID():
			e.Fighting = 1
			if LevelName(b.Difficulty) == Easy {
				e.Fighting = 2
			}
		case slices.Contains(law, id):
			e.Fighting = 5 + int(seededSample(b.Seed, "fighting/"+id, 0)%2) // Their training: 5 or 6.
		default:
			e.Fighting = 1 + int(seededSample(b.Seed, "fighting/"+id, 0)%2) // 1 or 2.
			if b.isTownsfolk(id) && b.homeOf(id) != nil && !b.isChild(id) {
				candidates = append(candidates, id)
			}
		}
		b.Entities[id] = e
	}
	if len(candidates) == 0 {
		return
	}
	b.Master = candidates[seededSample(b.Seed, "master", 0)%uint64(len(candidates))]
	m := b.Entities[b.Master]
	m.Fighting = 9 + int(seededSample(b.Seed, "master/level", 0)%2)
	b.Entities[b.Master] = m
}

// FightingOf is someone's fighting, for developer tools.
func (b *Town) FightingOf(id string) int { return b.Entities[id].Fighting }

// fightingEdge is what someone's fighting adds to a blow or its defence.
func (b *Town) fightingEdge(e SpatialEntity) int {
	if b.ContentVersion < masterVersion {
		return 0
	}
	return e.Fighting / 3
}

// fightingWeight is what someone's fighting adds to the harm of a blow.
func (b *Town) fightingWeight(e SpatialEntity) int {
	if b.ContentVersion < masterVersion {
		return 0
	}
	return e.Fighting / 4
}

// formsTurn is the master's morning practice in the street. Anyone at their
// forms, or teaching, keeps at it until it's done.
func (b *Town) formsTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if b.ContentVersion >= masterVersion && e.BusyWith == ActionTrain && e.BusyUntil >= tick {
		return spatialEffect{}, true
	}
	if b.ContentVersion < masterVersion || id != b.Master || e.FormsDay >= townDay(tick) {
		return spatialEffect{}, false
	}
	day, minute := townDay(tick), b.ClockMinute(tick)
	start := formsFrom + int64(seededSample(b.Seed, "forms/"+id, uint64(day))%30)
	if minute < start || minute >= formsFrom+formsWindow || b.onShift(id) {
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	switch {
	case b.atHome(at):
		return act(Proposal{Action: ActionGoOut}), true
	case b.businessAt(at) != nil:
		return spatialEffect{}, false // Out and about already: not today.
	}
	return act(Proposal{Action: ActionTrain}), true
}

// planTrain is a lesson asked of someone, or, with nobody named, practising
// forms alone.
func (b *Town) planTrain(view Observation, p Proposal, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if b.ContentVersion < masterVersion {
		return spatialEffect{}, b.actionUnavailable("fail-train-unavailable", "There's nobody to learn from here.")
	}
	if p.Args != (ActionArgs{Target: p.Args.Target}) {
		return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
	}
	day := townDay(b.now)
	if p.Args.Target == "" {
		if b.atHome(actor.Placement.Cell) || b.businessAt(actor.Placement.Cell) != nil {
			return spatialEffect{}, b.actionUnavailable("fail-forms-room", "There isn't room here. Forms want the street.")
		}
		actor.FormsDay = day
		actor.BusyWith, actor.BusyUntil = ActionTrain, b.now+lessonMinutes-1
		message := b.phrase("forms-alone", "You go through what you can remember of a few moves. Without someone to show you, it's only exercise.")
		return spatialEffect{kind: "forms_practised", message: message, entityID: view.ObserverID, entity: actor}, nil
	}
	if !validID(p.Args.Target) {
		return spatialEffect{}, b.invalidRequest("fail-one-target", "Choose one target.")
	}
	target, failure := b.selectTarget(view, p.Args.Target, p.ByName, p.Observed.Target)
	if failure != nil {
		return spatialEffect{}, failure
	}
	them := b.Entities[target]
	if target == view.ObserverID || them.Kind != Actor {
		return spatialEffect{}, b.invalidRequest("fail-train-who", "You can only learn from a person.")
	}
	if !b.canTalk(view, target) {
		return spatialEffect{}, b.walkOverFirst(view, target)
	}
	if b.joinLawOn() && slices.Contains(b.Sworn, view.ObserverID) && slices.Contains(staffOf(b.station()), target) {
		return b.drill(view, actor, target) // join_law.go
	}
	name := capitalize(b.theName(target))
	vars := map[string]string{"Name": name}
	switch {
	case them.Fighting < teachFrom:
		return spatialEffect{}, b.namedActionFail("refused", "train-not-a-teacher", name+" laughs. “Me? I wouldn't know where to start.”", vars)
	case them.Trust[view.ObserverID] < 0 || slices.ContainsFunc(b.Record, func(o Offence) bool { return o.Offender == view.ObserverID }):
		return spatialEffect{}, b.namedActionFail("refused", "train-not-you", "“Not you,” says "+name+".", vars)
	case !b.recognizes(target, view.ObserverID) || them.Affection[view.ObserverID]+them.Trust[view.ObserverID] < b.likedEnoughFor(them):
		return spatialEffect{}, b.namedActionFail("refused", "train-stranger", name+" looks you over. “I don't know you well enough for that.”", vars)
	case b.onShift(target) || b.businessAt(them.Placement.Cell) != nil || them.BusyWith != "" && them.BusyUntil >= b.now:
		return spatialEffect{}, b.namedActionFail("refused", "train-busy", "“Not now,” says "+name+". “I'm busy.”", vars)
	case actor.LessonDay == day:
		return spatialEffect{}, b.namedActionFail("refused", "train-tomorrow", "“Once a day is plenty,” says "+name+". “Come back tomorrow.”", vars)
	case actor.Fighting >= them.Fighting:
		return spatialEffect{}, b.namedActionFail("refused", "train-nothing-more", "“There's nothing more I can show you,” says "+name+".", vars)
	}
	actor.LessonDay = day
	b.practice(&actor.Fighting, &actor.FightingPractice, &actor.FightingTick, them.Fighting, b.now)
	b.practiseStrength(&actor, b.now)
	message := b.fillPhrase("train-lesson", name+" shows you how to stand, and how to put your weight behind a blow. You go over the same few moves together, again and again.", vars)
	return spatialEffect{kind: "fighting_lesson", payload: EventPayload{Target: target}, message: message, entityID: view.ObserverID, entity: actor}, nil
}

// likedEnoughFor is how well a teacher must like or trust a pupil, by their
// nature: a warm one teaches anyone they know, a prickly one only a friend.
func (b *Town) likedEnoughFor(teacher SpatialEntity) int {
	switch {
	case teacher.Warm >= 7:
		return 0
	case teacher.Warm <= 3:
		return 2
	}
	return 1
}

// taught keeps the teacher busy for the lesson, and lets those about see the
// forms.
func (b *Town) taught(event Event) {
	if b.ContentVersion < masterVersion {
		return
	}
	switch event.Kind {
	case "fighting_lesson":
		t := b.Entities[event.Payload.Target]
		t.BusyWith, t.BusyUntil = ActionTrain, event.Tick+lessonMinutes-1
		b.Entities[event.Payload.Target] = t
	case "forms_practised":
		who := event.ActorID
		at := b.Entities[who].Placement.Cell
		entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: who, Action: SightForms}
		for _, id := range slices.Sorted(func(yield func(string) bool) {
			for id := range b.Entities {
				if !yield(id) {
					return
				}
			}
		}) {
			e := b.Entities[id]
			if id == who || !e.aware() || e.Placement.Cell.FloorID != at.FloorID {
				continue
			}
			if view, err := b.sightOf(event.Scope, id); err == nil && view.hasTarget(who) {
				b.appendSighting(id, entry)
			}
		}
	}
}

// formsSeenMessage is what an onlooker sees of the forms.
func (b *Town) formsSeenMessage(e Event) string {
	name := b.personName(e.ActorID)
	return b.fillPhrase("forms-seen", capitalize(name)+" moves slowly through a set of practised forms, striking at the air, turning, and striking again.",
		map[string]string{"Name": capitalize(name)})
}

func (b *Town) validMaster() error {
	if b.ContentVersion < masterVersion {
		if b.Master != "" {
			return fmt.Errorf("a master before version %d", masterVersion)
		}
		for _, e := range b.Entities {
			if e.Fighting != 0 || e.LessonDay != 0 || e.FormsDay != 0 {
				return fmt.Errorf("fighting before version %d", masterVersion)
			}
		}
		return nil
	}
	if b.Master != "" && (b.Entities[b.Master].Kind != Actor || b.Entities[b.Master].Fighting < teachFrom) {
		return fmt.Errorf("invalid master %q", b.Master)
	}
	for id, e := range b.Entities {
		if e.Fighting < 0 || e.Fighting > maxFighting || e.Kind != Actor && e.Fighting != 0 {
			return fmt.Errorf("invalid fighting for %q", id)
		}
	}
	return nil
}

var lessonTold = regexp.MustCompile(`^(.+) shows you how to stand, and how to put your weight behind a blow\. You go over the same few moves together, again and again\.$`)

// journalLessonLine tells a lesson, or forms practised alone, in the
// journal's own voice.
func journalLessonLine(b *Town, sentence string) (string, bool) {
	if m := lessonTold.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-lesson", m[1]+" showed me how to stand, and how to put my weight behind a blow. We went over the same few moves together, again and again.", map[string]string{"Name": m[1]}), true
	}
	if sentence == "You go through what you can remember of a few moves. Without someone to show you, it's only exercise." {
		return b.phrase("journal-forms-alone", "I went through what I could remember of a few moves. Without someone to show me, it was only exercise."), true
	}
	return "", false
}
