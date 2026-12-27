// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
)

// Grief and sympathy that differ by person (docs/plans/depth.md). The owner:
// “everyone shouldn't grieve the same and everyone should not have sympathy
// showing in the same way, it should be a seed dynamically.” In a
// sized town, by the same rules for the player and the townsfolk:
//   - Each bereaved person grieves in their own way, drawn once from their
//     nature with a seeded lean: open (warm or outgoing people, mostly),
//     quiet (introverts, mostly), brisk (careful people, mostly), or raw
//     (prickly people, mostly). Each way has its own answers to sympathy,
//     and the seed picks theirs, so one family doesn't answer in one voice.
//     None is thanks: sympathy given doesn't please the giver.
//   - Quiet grief keeps its news to itself, even in someone outgoing. Raw
//     grief isn't warmed by sympathy yet. The others warm a step to whoever
//     offered it.
//   - The words of sympathy come from the speaker's nature: warm, outgoing,
//     introverted, plain-spoken, or careful. The player starts in the middle
//     of each and is offered the warm words, until their nature moves.
//   - The day after the death, some townsfolk call on the bereaved, to offer
//     their sympathy in person. Who goes is drawn: someone who liked the dead
//     more often, someone warm sometimes, others rarely. Each picks a time,
//     knocks, says their word to one of the grieving, the dead's partner if
//     there is one, and goes on with their day. Some never go.
//   - Offering sympathy is a moment of the story for both. Anyone else who
//     sees them both and is within earshot hears it, as an aside, and a
//     wait stops for it: “You hear Saffron Fischer tell Oskar Santos, …”.
func (b *Town) hasGrief() bool { return true }

// The ways of grieving.
const (
	griefOpen  = "open"
	griefQuiet = "quiet"
	griefBrisk = "brisk"
	griefRaw   = "raw"
)

// griefWay is how this person grieves: drawn once, leaning on their nature.
func (b *Town) griefWay(id string) string {
	e := b.Entities[id]
	weights := []struct {
		way    string
		weight uint64
	}{
		{griefOpen, 1 + 2*boolWeight(b.warm(id)) + 2*boolWeight(e.Outgoing >= outgoingLevel)},
		{griefQuiet, 1 + 3*boolWeight(e.Outgoing > 0 && e.Outgoing <= introvertedLevel)},
		{griefBrisk, 1 + 3*boolWeight(b.careful(id))},
		{griefRaw, 1 + 3*boolWeight(b.prickly(id))},
	}
	var total uint64
	for _, w := range weights {
		total += w.weight
	}
	draw := seededSample(b.Seed, "grief/way/"+id, 0) % total
	for _, w := range weights {
		if draw < w.weight {
			return w.way
		}
		draw -= w.weight
	}
	return griefOpen
}

func boolWeight(ok bool) uint64 {
	if ok {
		return 1
	}
	return 0
}

// griefReply is this grieving person's answer to sympathy. Open grief may
// speak of who the dead was to them.
func (b *Town) griefReply(speaker, listener, dead string) string {
	way := b.griefWay(listener)
	// Their own seeded order through their answers, one per person who
	// offers sympathy, so they don't repeat themselves.
	condoled := b.Entities[listener].Condoled
	n := slices.Index(condoled, speaker)
	if n < 0 {
		n = len(condoled)
	}
	pick := seededSample(b.Seed, "grief/reply/"+listener, 0) + uint64(n)
	replies := b.griefReplyLines(way)
	if way == griefOpen {
		replies = append([]string{b.condoleRelationReply(listener, dead)}, replies...) // By who the dead was to them (manners.go).
	}
	return replies[pick%uint64(len(replies))]
}

// condoleWords are the speaker's words of sympathy, by their nature.
func (b *Town) condoleWords(speaker, name string) string {
	e := b.Entities[speaker]
	vars := map[string]string{"name": name}
	switch {
	case b.warm(speaker):
		return b.fillPhrase("condole-warm", "I'm so sorry about "+name+".", vars)
	case e.Outgoing >= outgoingLevel:
		return b.fillPhrase("condole-outgoing", "I was so sorry to hear about "+name+".", vars)
	case e.Outgoing > 0 && e.Outgoing <= introvertedLevel:
		return b.fillPhrase("condole-introverted", "I heard about "+name+". I'm sorry.", vars)
	case b.prickly(speaker):
		return b.fillPhrase("condole-prickly", "Hard news about "+name+".", vars)
	case b.careful(speaker):
		return b.fillPhrase("condole-careful", "I'm sorry for your loss.", vars)
	}
	return b.fillPhrase("condole-warm", "I'm so sorry about "+name+".", vars)
}

// shortName is how the bereaved are spoken to about their dead: a
// townsperson by their first name.
func (b *Town) shortName(dead string) string {
	name := b.theName(dead)
	if first, _, ok := strings.Cut(name, " "); ok && b.isTownsfolk(dead) {
		return first
	}
	return name
}

// callingDay is the town day the bereaved are called on: the day after the death.
func (b *Town) callingDay(p Passing) int64 {
	return townDay(p.CrimeTick) + 1
}

// callingStart is the minute this townsperson means to call on the
// bereaved, or -1 if they won't.
func (b *Town) callingStart(id string, m Passing) int64 {
	if !b.hasGrief() || !m.Done || !b.isTownsfolk(id) || id == m.Victim || !b.ofMystery(m) && id == m.By || b.mournsFor(id, m.Victim) || b.Entities[id].Dead {
		return -1
	}
	chance := uint64(10) // In a hundred.
	switch {
	case b.likes(id, m.Victim):
		chance = 70
	case b.warm(id):
		chance = 40
	}
	chance += uint64(8 * b.Entities[id].Loss.level(softened))
	if !b.chance(b.passingKey(m, "grief/call/"+id), 0, uint64(100), int64(chance)) {
		return -1
	}
	return 10*60 + int64(seededSample(b.Seed, b.passingKey(m, "grief/call-time/"+id), 0)%(6*60)) // Between 10:00 and 16:00.
}

// callOn is the grieving person this townsperson would offer sympathy to
// now, or "": the dead's partner first, wherever they are (the owner's
// decision of 11 December 2026: callers find the bereaved at work, in a park
// or wherever they are, step 12 of food-and-sleep.md), not yet offered it by
// them, nobody in the family has had it from them, and they haven't given up
// looking today.
func (b *Town) callOn(id string, tick int64) string {
	for _, p := range b.passings() {
		if to := b.callOnFor(p, id, tick); to != "" {
			return to
		}
	}
	return ""
}

func (b *Town) callOnFor(m Passing, id string, tick int64) string {
	start := b.callingStart(id, m)
	if townDay(tick) != b.callingDay(m) && b.nextCaller(m, townDay(tick)) == id { // Their day to look in (funeral_chain.go).
		start = 10*60 + int64(seededSample(b.Seed, "grief/next-time/"+id, uint64(townDay(tick)))%(6*60))
	} else if townDay(tick) != b.callingDay(m) {
		return ""
	}
	if start < 0 || b.ClockMinute(tick) < start || b.ClockMinute(tick) >= 18*60 {
		return ""
	}
	if b.Entities[id].SoughtDay == townDay(tick) {
		return "" // Looked, and didn't find them (seek.go).
	}
	home := b.homeOf(m.Victim)
	if home == nil {
		return ""
	}
	var choice string
	for _, other := range home.household() {
		e := b.Entities[other]
		if slices.Contains(e.Condoled, id) {
			return "" // Said.
		}
		if !b.mournsFor(other, m.Victim) || e.Dead {
			continue
		}
		if choice == "" || other == b.Entities[m.Victim].Partner {
			choice = other
		}
	}
	return choice
}

// callingTurn is a townsperson's move while calling on the bereaved: to
// find them where they're likely to be (seek.go), then their word of sympathy.
func (b *Town) callingTurn(scope Scope, id string, tick int64) (spatialEffect, bool) {
	to := b.callOn(id, tick)
	if to == "" {
		return spatialEffect{}, false
	}
	act := func(p Proposal) spatialEffect {
		p.Scope = scope
		e, failure := b.resolveSpatial(id, p)
		if failure != nil {
			return spatialEffect{}
		}
		return e
	}
	effect, state := b.seekStep(scope, id, to, tick, act)
	switch {
	case state == seekFound && b.Entities[to].aware():
		line, words := b.condoleLine(id, to)
		if words == "" {
			return spatialEffect{}, false
		}
		if !b.recognizes(id, to) && !b.introducedTo(to, id) {
			return act(Proposal{Action: ActionIntroduce, Args: ActionArgs{Target: to}}), true
		}
		e := b.Entities[id]
		x := Exchange{Words: words, Statement: line, Reply: b.griefReply(id, to, line.Topic)}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: to, Dialogue: x},
			message: b.dialogueMessage(x, b.Entities[to].Name), entityID: id, entity: e}, true
	case state == seekFound, state == seekMissed:
		b.gaveUp(id, &effect, tick)
		return effect, effect.kind != ""
	}
	return effect, true
}

// overhearSympathy records sympathy offered for whoever else sees both and
// is within earshot.
func (b *Town) overhearSympathy(event Event) {
	if !b.hasGrief() {
		return
	}
	speaker, listener := event.ActorID, event.Payload.Target
	at := b.Entities[speaker].Placement.Cell
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[id]
		if e.Kind != Actor || !e.aware() || id == speaker || id == listener {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(speaker) || !view.hasTarget(listener) || !b.withinEarshot(id, at, conversationReach) {
			continue
		}
		b.appendSighting(id, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Action: ActionSpeak,
			Subject: speaker, Target: listener, Aside: true, Sympathy: event.Payload.Dialogue.Statement.Topic})
	}
}

// sympathyHeard tells overheard sympathy: the words and the answer.
func (b *Town) sympathyHeard(e NotebookEntry) string {
	return b.sympathyHeardLine(e)
}
