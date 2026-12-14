// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// Intellect (docs/plans/stats.md, the owner's decisions of 30 November 2026).
// The second stat, a hidden level from 1 to 10 for every character, the same
// for residents and the player. It opens actions and lines:
//   - Reading. Something written has a reading level; below it, the words
//     won't come together. Reading is study, which trains intellect.
//   - A thoughtful question. From intellect 6, “What's been on your mind
//     lately?” joins what someone can ask, and the answer says how the other
//     person has been feeling.
//   - Learning faster. From intellect 7, a person picks up kneading in one
//     session instead of two.
//
// It grows by study, as strength grows by work: a session of reading counts,
// at most one an hour on town time, and four sessions raise it a level.
// Its first book is a recipe book in the crate.
const (
	intellectVersion  = 66
	maxIntellect      = 10
	thoughtfulLevel   = 6 // From here, the thoughtful question is open.
	quickLearnerLevel = 7 // From here, skills come in half the practice.
	recipeBookLevel   = 4
	mindIntent        = "ask_mind"
)

// MindLine asks someone what's been on their mind.
var MindLine = SpeechLine{Topic: "mind", Intent: mindIntent, Tone: "curious"}

// startingIntellect is where the player starts on each level.
func startingIntellect(difficulty string) int {
	switch LevelName(difficulty) {
	case Easy:
		return 6
	case Hard:
		return 4
	case SuperHard, SuperDuperHard, SuperDuperDuperHard, SuperDuperDuperDuperHard:
		return 3
	}
	return 5
}

// giveIntellect sets everyone's starting intellect and puts a book in the
// crate, in a new town.
func (b *Town) giveIntellect() {
	if b.ContentVersion < intellectVersion {
		return
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		switch {
		case id == b.playerID() && !b.seedsPlayerStats():
			e.Intellect = startingIntellect(b.Difficulty)
		case b.experiencedAt(id, "intellect"):
			e.Intellect = 4 + int(seededSample(b.Seed, "intellect/"+id, 0)%4) // Baking takes some head for it: 4 to 7.
		default:
			e.Intellect = 2 + int(seededSample(b.Seed, "intellect/"+id, 0)%7) // 2 to 8.
		}
		e.Intellect = b.leanStat(id, "intellect", e.Intellect) // Other careers, from the seed (career_lean.go).
		b.Entities[id] = e
	}
	if b.Entities[b.supplyHolderID()].Kind == Container {
		b.Entities[prefix+"book"] = SpatialEntity{Name: "recipe book", Kind: Item, Portable: true, Weight: 2, ReadingLevel: recipeBookLevel,
			Placement: Placement{HolderID: b.supplyHolderID()}}
	}
}

func (b *Town) thoughtful(id string) bool {
	return b.ContentVersion >= intellectVersion && b.Entities[id].Intellect >= thoughtfulLevel
}

func (b *Town) quickLearner(e SpatialEntity) bool {
	return b.ContentVersion >= intellectVersion && e.Intellect >= quickLearnerLevel
}

// mindReply is how someone answers being asked what's on their mind: what
// they feel most just now, in their own words, or else their strongest kept
// memory, with that memory's event, or else what they hope for in life.
func (b *Town) mindReply(id string) (string, uint64, int64) {
	e := b.Entities[id]
	switch {
	case e.Embarrassed > 0:
		return b.phrase("reply-mind-embarrassed", "I made a fool of myself earlier, and I can't stop thinking about it."), 0, 0
	case e.Irritated > 0:
		return b.phrase("reply-mind-irritated", "Honestly, something's been getting on my nerves."), 0, 0
	case b.wornOut(e):
		return b.phrase("reply-mind-worn-out", "I've had about enough of people for today, to be honest."), 0, 0
	case e.Pleased > 0:
		return b.phrase("reply-mind-pleased", "Something nice happened earlier, and I'm still smiling about it."), 0, 0
	}
	if m, ok := b.strongestMemory(id); ok {
		return b.memoryReply(id, m), m.Sequence, m.Tick // Nothing pressing: what they keep with them (memories.go).
	}
	if g, ok := b.hoping(id); ok {
		return g.Hope, 0, 0 // Or what they hope for in life (goals.go).
	}
	switch {
	case b.feelsGood(e):
		return b.phrase("reply-mind-going-well", "Things have been going well lately."), 0, 0
	case b.feelsLow(e):
		return b.phrase("reply-mind-feeling-low", "I've been feeling low lately."), 0, 0
	}
	return b.phrase("reply-mind-empty", "Nothing much, really."), 0, 0
}

// read reads something the actor carries. Reading is study, at most one
// session an hour on town time.
func (b *Town) read(actorID string, actor SpatialEntity, itemID string) (spatialEffect, *actionFailure) {
	if b.ContentVersion < intellectVersion {
		return spatialEffect{}, b.actionUnavailable("fail-nothing-to-read", "There's nothing to read here.")
	}
	item := b.Entities[itemID]
	if item.Placement.HolderID != actorID {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-hold-to-read", "You need to be holding it to read it.")
	}
	if item.ReadingLevel == 0 {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-nothing-written", "There's nothing written on the "+item.Name+".", map[string]string{"name": item.Name})
	}
	if actor.Intellect != 0 && actor.Intellect < item.ReadingLevel {
		return spatialEffect{kind: "reading_lost", payload: EventPayload{Target: itemID}, entityID: actorID, entity: actor,
			message: b.readFailedMessage(item.Name)}, nil
	}
	b.practice(&actor.Intellect, &actor.IntellectPractice, &actor.IntellectTick, maxIntellect, b.now)
	message := b.readPagesMessage(item.Name)
	if itemID == b.rewindNoteID() {
		message = b.noteText() // rewind.go
	}
	return spatialEffect{kind: "item_read", payload: EventPayload{Target: itemID}, entityID: actorID, entity: actor, message: message}, nil
}

// IntellectOf is a character's intellect, for developer tools.
func (b *Town) IntellectOf(id string) int { return b.Entities[id].Intellect }

func (b *Town) validIntellect(id string, e SpatialEntity) error {
	if e.ReadingLevel != 0 && (e.Kind != Item || e.ReadingLevel < 1 || e.ReadingLevel > maxIntellect) {
		return fmt.Errorf("invalid reading level for %q", id)
	}
	if e.Intellect == 0 && e.IntellectPractice == 0 && e.IntellectTick == 0 {
		return nil
	}
	if e.Kind != Actor || e.Intellect < 1 || e.Intellect > maxIntellect || e.IntellectPractice < 0 || e.IntellectPractice >= b.sessionsFor(e.Intellect) ||
		e.IntellectTick < 0 || (e.IntellectTick != 0 && !b.MinuteClock) {
		return fmt.Errorf("invalid intellect for %q", id)
	}
	return nil
}
