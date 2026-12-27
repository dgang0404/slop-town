// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Talking differs by who you talk to (docs/plans/depth.md, step 5). The
// owner: introverted and outgoing, and both are good. In a sized town,
// the person spoken to shapes the conversation, by the same rules for the
// player and the townsfolk:
//   - Outgoing (outgoing 7 or more): greeted, they offer their news unasked,
//     the latest thing they saw in the last day that the greeter hasn't had
//     from them: “Hello. Have you heard? At 9:12, I saw …”. Grieving, they
//     say it gently: “Hello. I keep thinking about last night. At …”. It
//     counts as told. Someone who keeps things private still keeps them from people
//     they don't know (values.go).
//   - Introverted (outgoing 3 or less): a quiet word, talking with someone
//     they know with nobody else they can see within earshot, earns that
//     person a step more of their trust, once a day. Nothing announces it.
//   - Grieving: someone whose partner, parent or child is dead, and who
//     knows it, is offered “I'm so sorry about Arjun.” first (by first name), and isn't asked
//     about the workplace's bread or the workroom. Said once, it's met with an
//     answer that fits who the dead was to them (a partner: “That's kind of
//     you. I keep expecting them to walk in.”; a parent: “It doesn't feel
//     real yet. They were here at supper.”; a child: “No one should outlive
//     their child. But it's kind of you.”), and they warm a step to whoever
//     said it. After that it isn't offered again.

const condoleIntent = "condole"

// The replies to sympathy, by who the dead was to them. None is thanks:
// sympathy given doesn't please the giver (group_feelings.go).
const (
	condolePartner = "That's kind of you. I keep expecting them to walk in."
	condoleParent  = "It doesn't feel real yet. They were here at supper."      // Their parent died.
	condoleChild   = "No one should outlive their child. But it's kind of you." // Their child died.
)

// condoleReply is the grieving person's answer to sympathy.
func (b *Town) condoleReply(listener, dead string) string {
	return b.condoleRelationReply(listener, dead)
}

func (b *Town) hasManners() bool { return true }

// mourns is whose death this person grieves, the latest if there's more than
// one, or "".
func (b *Town) mourns(id string) string {
	for _, p := range b.passings() {
		if b.mournsFor(id, p.Victim) {
			return p.Victim
		}
	}
	return ""
}

// mournsFor reports whether someone grieves this death, and knows of it.
func (b *Town) mournsFor(id, victim string) bool {
	p, ok := b.deathOf(victim)
	if !b.hasManners() || !ok || id == victim {
		return false
	}
	return (b.related(id, victim) || b.Entities[id].Partner == victim || b.Entities[victim].Partner == id) &&
		(p.Found || p.FoundBy == id || slices.ContainsFunc(b.Notebooks[id], func(n NotebookEntry) bool { return n.Action == SightFall && n.Subject == victim }))
}

// condoleLine is the word of sympathy for a grieving listener, if not yet said.
func (b *Town) condoleLine(speaker, listener string) (SpeechLine, string) {
	dead := b.mourns(listener)
	if dead == "" || slices.Contains(b.Entities[listener].Condoled, speaker) {
		return SpeechLine{}, ""
	}
	line := SpeechLine{Topic: dead, Intent: condoleIntent, Tone: "warm"}
	if b.hasGrief() {
		return line, b.condoleWords(speaker, b.shortName(dead)) // By the speaker's nature (grief.go).
	}
	return line, "I'm so sorry about " + b.shortName(dead) + "."
}

// outgoingNews is what an outgoing listener tells a greeter unasked: the
// latest thing they saw in the last day that the greeter hasn't had from
// them and that isn't about the greeter. Someone in mourning comes back to
// the one they lost: the latest thing they saw of them, if anything.
func (b *Town) outgoingNews(speaker, listener string) (NotebookEntry, bool) {
	enough := outgoingLevel
	if b.atMarket(listener, b.now) {
		enough = marketNewsOutgoing // market.go
	}
	if !b.hasManners() || b.Entities[listener].Outgoing < enough || b.keepsToThemselves(listener, speaker) {
		return NotebookEntry{}, false
	}
	told := map[uint64]bool{}
	for _, e := range b.Notebooks[speaker] {
		if e.Subject == listener && e.Reported != 0 {
			told[e.Reported] = true
		}
	}
	notes := b.Notebooks[listener]
	var latest NotebookEntry
	found := false
	lost := b.mourns(listener)
	for i := len(notes) - 1; i >= 0; i-- {
		f := notes[i]
		if f.Tick < b.now-minutesPerDay {
			break
		}
		if f.Reported != 0 || told[f.SourceSequence] || !f.isObservation() || !b.worthTelling(f) || f.Subject == speaker || f.Target == speaker || b.chore(f) {
			continue
		}
		if lost == "" || f.Subject == lost {
			return f, true
		}
		if !found {
			latest, found = f, true
		}
	}
	return latest, found
}

// greetWithNews adds an outgoing listener's news to their greeting.
func (b *Town) greetWithNews(x *Exchange, speaker, listener string) {
	fact, ok := b.outgoingNews(speaker, listener)
	if !ok || b.hasGrief() && b.mourns(listener) != "" && b.griefWay(listener) == griefQuiet {
		return
	}
	opening := " Have you heard?"
	if b.mourns(listener) != "" {
		x.Reply, opening = "Hello.", " I keep thinking about last night." // Gently, grieving.
	}
	x.Reply += opening + " " + b.whenAgo(fact.Tick) + ", I " + b.perceivedActTold(fact, listener, speaker) + "." // As said, not the clock (spoken_time.go).
	x.ReplySource = fact.SourceSequence
}

// quietWord reports whether the listener, an introvert, is talking with
// the speaker with nobody else they can see within earshot.
func (b *Town) quietWord(scope Scope, speaker, listener string) bool {
	if b.Entities[listener].Outgoing > introvertedLevel || !b.recognizes(listener, speaker) {
		return false
	}
	view, err := b.sightOf(scope, listener)
	if err != nil {
		return false
	}
	at := b.Entities[listener].Placement.Cell
	for id, e := range b.Entities {
		if id == speaker || id == listener || e.Kind != Actor || !e.aware() || !view.hasTarget(id) {
			continue
		}
		if b.withinEarshot(id, at, conversationReach) {
			return false
		}
	}
	return true
}

// noteManners applies what a conversation does by the listener's nature.
func (b *Town) noteManners(event Event) {
	if !b.hasManners() {
		return
	}
	speaker, listener := event.ActorID, event.Payload.Target
	if b.Entities[listener].Kind != Actor || b.Entities[speaker].Kind != Actor {
		return
	}
	if event.Payload.Dialogue.Statement.Intent == condoleIntent {
		e := b.Entities[listener]
		e.Condoled = append(slices.Clone(e.Condoled), speaker)
		b.Entities[listener] = e
		if !b.hasGrief() || b.griefWay(listener) != griefRaw {
			b.warmTo(listener, speaker) // Raw grief isn't warmed yet (grief.go).
		}
		b.overhearSympathy(event) // grief.go
	}
	if event.Payload.Dialogue.Statement.Intent == gravesideIntent {
		b.warmTo(listener, speaker) // graveside.go
	}
	day := int(townDay(event.Tick))
	if e := b.Entities[listener]; e.QuietWord[speaker] != day && b.quietWord(event.Scope, speaker, listener) {
		e.QuietWord = maps.Clone(e.QuietWord)
		if e.QuietWord == nil {
			e.QuietWord = map[string]int{}
		}
		e.QuietWord[speaker] = day
		b.Entities[listener] = e
		b.trustMore(listener, speaker)
	}
}

func (b *Town) validManners(id string, e SpatialEntity) error {
	if len(e.QuietWord) == 0 && len(e.Condoled) == 0 {
		return nil
	}
	if !b.hasManners() || e.Kind != Actor {
		return fmt.Errorf("invalid manners for %q", id)
	}
	for other, day := range e.QuietWord {
		if b.Entities[other].Kind != Actor || other == id || day < 0 {
			return fmt.Errorf("invalid quiet word for %q", id)
		}
	}
	for i, other := range e.Condoled {
		if b.Entities[other].Kind != Actor || other == id || slices.Contains(e.Condoled[:i], other) {
			return fmt.Errorf("invalid condolence for %q", id)
		}
	}
	return nil
}
