// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// The clues (docs/plans/murder-mystery.md, step 5). The body and the weapons
// already carry what examining finds (crime.go). What people saw is the rest:
//   - Evening sightings. In a mystery town, from the evening the culprit sets
//     out until the body is found, anyone who can see someone go out, come
//     home or walk along the street remembers it. What anyone carries is out
//     of sight, as always. Out on the street the evening light reaches only
//     close by, and each person is remembered walking there once an evening,
//     not every step.
//   - “What did you see last night?” Once the body has been found, anyone can
//     ask anyone. They tell, honestly, the first thing they saw or heard that
//     night they haven't told the asker yet, with the time, and asked again,
//     go on to the next. Like any account, it can be passed on and checked.
//   - The culprit's lie. Asked, the culprit says they were at home all
//     evening, and names a grown-up townsperson who doesn't live with them as
//     having seen them there. It is kept like any made-up rumor. Asking that
//     witness finds it out, and the culprit loses the asker's trust and the
//     witness's, by the existing lie rules (lies.go, trust.go).
const (
	clueVersion    = 81
	lastNightTopic = "last_night"
	lastNightWords = "What did you see last night?"
	alibiAct       = " at home last evening"
)

// LastNightLine asks about the night of the crime.
var LastNightLine = SpeechLine{Topic: lastNightTopic, Intent: "ask", Tone: "careful"}

// inMysteryEvening reports whether sightings at this tick are the mystery's.
func (b *Bakery) inMysteryEvening(tick int64) bool {
	m := b.Mystery
	return b.ContentVersion >= clueVersion && m != nil && !m.Found && tick >= m.Evening
}

// eveningSighting records who saw someone go out, come home or walk along the
// street during the mystery's evening. Going out and walking are seen from
// where they start; coming home, from where they arrive.
func (b *Bakery) eveningSighting(event Event) {
	if !b.inMysteryEvening(event.Tick) || b.Entities[event.ActorID].Kind != Actor {
		return
	}
	var action ActionKind
	switch event.Kind {
	case "actor_went_out":
		action = ActionGoOut
	case "actor_went_home":
		action = ActionGoHome
	case "actor_moved":
		action = ActionMove
		if b.homeAt(b.Entities[event.ActorID].Placement.Cell) != nil {
			return // Moving about indoors isn't news.
		}
	default:
		return
	}
	mover := b.Entities[event.ActorID]
	at := mover.Placement.Cell
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range b.Entities {
			if !yield(id) {
				return
			}
		}
	}) {
		e := b.Entities[id]
		if id == event.ActorID || !e.aware() || e.Placement.Cell.FloorID != at.FloorID {
			continue
		}
		if at.FloorID == b.FloorID && manhattanDistance(e.Placement.Cell, at) > closeWatch {
			continue // The evening light.
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(event.ActorID) {
			continue
		}
		entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Action: action}
		if action == ActionMove && slices.ContainsFunc(b.Notebooks[id], func(n NotebookEntry) bool {
			return n.Action == ActionMove && n.Subject == entry.Subject && n.Tick >= b.Mystery.Evening
		}) {
			continue
		}
		b.appendSighting(id, entry)
	}
}

// eveningAct phrases an evening sighting: “Percy Buttonsworth go out”.
func eveningAct(fact NotebookEntry, who string) string {
	return who + map[ActionKind]string{ActionGoOut: " go out", ActionGoHome: " come home", ActionMove: " walk along the street"}[fact.Action]
}

func eveningAction(a ActionKind) bool {
	return a == ActionGoOut || a == ActionGoHome || a == ActionMove
}

// lastNightLine is the question, once the body has been found.
func (b *Bakery) lastNightLine() (SpeechLine, string) {
	if b.ContentVersion < clueVersion || b.Mystery == nil || !b.Mystery.Found {
		return SpeechLine{}, ""
	}
	return LastNightLine, lastNightWords
}

// nightStart is the evening of the crime, from 19:00.
func (b *Bakery) nightStart() int64 {
	m := b.Mystery
	return m.CrimeTick - int64(b.ClockMinute(m.CrimeTick)-crimeEarliest)
}

// answerLastNight is the listener's answer: the culprit's lie, or the next
// thing they saw or heard that night that they haven't told the asker.
func (b *Bakery) answerLastNight(x *Exchange, speaker, listener string) {
	m := b.Mystery
	if listener == m.Culprit {
		x.Statement = LastNightLine
		x.Reply = "I was at home all evening."
		if w := b.alibiWitness(speaker); w != "" {
			x.RumorWitness = w
			x.Reply += " Ask " + b.called(w) + ". They saw me there."
		}
		return
	}
	told := map[uint64]bool{}
	for _, e := range b.Notebooks[speaker] {
		if e.Subject == listener && e.Reported != 0 {
			told[e.Reported] = true
		}
	}
	saw := false
	for _, fact := range b.Notebooks[listener] {
		if fact.Tick < b.nightStart() || fact.Reported != 0 || !fact.isObservation() {
			continue
		}
		saw = true
		if told[fact.SourceSequence] {
			continue
		}
		minute := b.ClockMinute(fact.Tick)
		x.Reply = fmt.Sprintf("At %d:%02d, I %s.", minute/60, minute%60, b.perceivedAct(fact, "", speaker))
		x.ReplySource = fact.SourceSequence
		return
	}
	x.Reply = "I didn't see or hear anything out of the way last night."
	if saw {
		x.Reply = "That's all I noticed last night."
	}
}

// alibiWitness is who the culprit says saw them at home: the same grown-up
// townsperson every time, not the victim, nobody who lives with the culprit,
// and not the person asking.
func (b *Bakery) alibiWitness(asker string) string {
	m := b.Mystery
	var names []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if id != m.Victim && id != m.Culprit && !b.isChild(id) && !b.homeOf(m.Culprit).livesIn(id) {
			names = append(names, id)
		}
	}
	if len(names) == 0 {
		return ""
	}
	start := int(seededSample(b.Seed, "mystery/alibi", 0) % uint64(len(names)))
	for i := range names {
		if w := names[(start+i)%len(names)]; w != asker {
			return w
		}
	}
	return ""
}

// recordAlibi keeps the culprit's lie in the asker's notebook, as a rumor
// about the culprit that names its witness.
func (b *Bakery) recordAlibi(event Event) bool {
	x := event.Payload.Dialogue
	if b.ContentVersion < clueVersion || x.Statement.Topic != lastNightTopic || x.RumorWitness == "" {
		return false
	}
	b.appendSighting(event.ActorID, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.Payload.Target,
		Action: ActionSpeak, Witness: x.RumorWitness, About: event.Payload.Target, Alibi: true})
	return true
}

// claimedAct is what a rumor says its witness saw.
func claimedAct(e NotebookEntry) string {
	if e.Alibi {
		return alibiAct
	}
	return rumoredAct
}

func (b *Bakery) validClueNote(owner string, e NotebookEntry) error {
	switch {
	case e.Alibi && (b.ContentVersion < clueVersion || b.Mystery == nil || e.Subject != b.Mystery.Culprit || e.About != e.Subject || e.From != "" || e.Witness == ""):
		return fmt.Errorf("invalid alibi for %q at sequence %d", owner, e.SourceSequence)
	case eveningAction(e.Action) && (b.ContentVersion < clueVersion || b.Mystery == nil || b.Entities[e.Subject].Kind != Actor ||
		e.Target != "" || e.Reported != 0 || e.Witness != ""):
		return fmt.Errorf("invalid evening sighting for %q at sequence %d", owner, e.SourceSequence)
	}
	return nil
}
