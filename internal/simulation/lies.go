// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
)

// Lies (group-talk-feelings.md, owner decisions 13 and 14). A rumor is an
// account passed on as “The porter told me they saw you sit down.” It may be
// made up, and the only way to know is to ask the witness it names. If the
// witness saw it, the teller is trusted a step more, as with any account that
// checks out. If not, the rumor was a lie, and the teller is trusted two steps
// less, down into distrust.
//
// The same rules apply to everyone. The player can make up a rumor when
// talking to anyone. A resident at the table sometimes makes one up about the
// person they are talking to, but never to someone they trust. Residents check
// a rumor when they next talk with its witness; the player can ask the witness
// when they meet.
const (
	rumorIntent = "rumor"
	rumorReply  = "Oh? Did they?"
	deniedReply = "I don't remember seeing that."
	lieCost     = 2  // A lie found out costs more trust than a true account earns.
	rumorChance = 12 // A resident makes up a rumor at one table talk in 12, or two in 12 to someone they distrust. A placeholder to tune.
	rumoredAct  = " sit down"
)

func (e NotebookEntry) rumorNote() bool { return e.Witness != "" || e.Denied }

func rumorAbout(event Event) string {
	if event.Payload.Dialogue.RumorWitness == "" {
		return ""
	}
	return event.Payload.Target
}

// ownTelling reports whether this is the owner's memory of telling the rumor themselves.
func ownTelling(owner string, e NotebookEntry) bool {
	return e.Joined && e.Target == owner && e.Subject != e.Target
}

func (b *Bakery) rumorWords(witness string) string {
	return "The " + b.Entities[witness].Name + " told me they saw you" + rumoredAct + "."
}

// rumorLines are the made-up accounts a speaker can pass on to this listener,
// one for each other person they could claim as the witness.
func (b *Bakery) rumorLines(speaker, listener string) []DialogueChoice {
	if b.ContentVersion < lieVersion || speaker == listener || b.Entities[listener].Kind != Actor {
		return nil
	}
	var lines []DialogueChoice
	for _, w := range slices.Sorted(func(yield func(string) bool) {
		for id, e := range b.Entities {
			if e.Kind == Actor && id != speaker && id != listener && !yield(id) {
				return
			}
		}
	}) {
		line := SpeechLine{Topic: w, Intent: rumorIntent, Tone: "plain"}
		lines = append(lines, DialogueChoice{Line: line, Words: "Make up: “" + b.rumorWords(w) + "”"})
	}
	return lines
}

func (b *Bakery) tellRumor(view Observation, listener string, line SpeechLine) (spatialEffect, *actionFailure) {
	w := line.Topic
	if b.Entities[w].Kind != Actor || w == listener || w == view.ObserverID {
		return spatialEffect{}, &actionFailure{"line_unavailable", "That line is no longer available."}
	}
	words, name := b.rumorWords(w), b.Entities[listener].Name
	x := Exchange{Words: words, Reply: rumorReply, Statement: line, RumorWitness: w}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message:  "You tell the " + name + ", “" + words + "”\nThe " + name + " replies, “" + rumorReply + "”",
		entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

// residentRumor is the witness a resident names in a made-up rumor about the
// listener at this table talk, or none. They never lie to someone they trust,
// lie more readily to someone they distrust, and name someone who isn't at
// the table, never the player.
func (b *Bakery) residentRumor(speaker, listener string, tick int64) string {
	if b.ContentVersion < lieVersion || b.trusts(speaker, listener) {
		return ""
	}
	odds := uint64(1)
	if b.distrusts(speaker, listener) {
		odds++
	}
	if seededSample(b.Seed, "rumor/"+speaker, uint64(tick))%rumorChance >= odds {
		return ""
	}
	circle := b.tableCircle()
	player := url.PathEscape(b.WorldID) + "/player"
	var names []string
	for id, e := range b.Entities {
		if e.Kind == Actor && id != speaker && id != listener && id != player && !slices.Contains(circle, id) {
			names = append(names, id)
		}
	}
	if len(names) == 0 {
		return ""
	}
	slices.Sort(names)
	return names[seededSample(b.Seed, "rumor-witness/"+speaker, uint64(tick))%uint64(len(names))]
}

// openRumors are the rumors this owner heard and hasn't checked yet.
func (b *Bakery) openRumors(owner string) []NotebookEntry {
	checked := map[uint64]bool{}
	for _, e := range b.Notebooks[owner] {
		if e.Checked != 0 {
			checked[e.Checked] = true
		}
	}
	var open []NotebookEntry
	for _, e := range b.Notebooks[owner] {
		if e.Witness != "" && !ownTelling(owner, e) && e.Witness != owner && !checked[e.SourceSequence] {
			open = append(open, e)
		}
	}
	return open
}

func (b *Bakery) rumoredWho(about, owner string) string {
	if about == owner {
		return "me"
	}
	return "the " + b.Entities[about].Name
}

// rumorQuestions ask the witness a rumor names whether it's true.
func (b *Bakery) rumorQuestions(speaker, listener string) []DialogueChoice {
	if b.ContentVersion < lieVersion {
		return nil
	}
	var choices []DialogueChoice
	seen := map[string]bool{}
	for _, e := range slices.Backward(b.openRumors(speaker)) {
		if e.Witness != listener {
			continue
		}
		words := "The " + b.Entities[e.Subject].Name + " said you saw " + b.rumoredWho(e.About, speaker) + rumoredAct + ". Is that right?"
		if !seen[words] {
			choices = append(choices, DialogueChoice{Line: e.speechLine("ask_witness", "careful"), Words: words})
			seen[words] = true
		}
	}
	return choices
}

func (b *Bakery) sawSitDown(witness, about string) (NotebookEntry, bool) {
	for _, e := range b.Notebooks[witness] {
		if e.Reported == 0 && e.Action == ActionRest && e.Subject == about {
			return e, true
		}
	}
	return NotebookEntry{}, false
}

// answerRumor is the witness's honest answer about a rumor that names them.
func (b *Bakery) answerRumor(x *Exchange, rumor NotebookEntry, speaker, listener string) {
	x.Reply = deniedReply
	if rumor.Witness != listener {
		return
	}
	if fact, ok := b.sawSitDown(listener, rumor.About); ok {
		x.Reply = b.sightingWords(fact, speaker, false)
		x.ReplySource = fact.SourceSequence
	}
}

// followUpRumor is a resident asking the listener about a rumor that names them.
func (b *Bakery) followUpRumor(scope Scope, speaker, listener string) spatialEffect {
	questions := b.rumorQuestions(speaker, listener)
	if len(questions) == 0 {
		return spatialEffect{}
	}
	view, err := b.Observe(scope, listener)
	if err != nil {
		return spatialEffect{}
	}
	x := b.answer(speaker, view, questions[0])
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: x.message(b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}
}

// namedWitnessHears lets someone who hears a rumor that names them check it
// against their own memory. If they didn't see it, they know it was made up.
func (b *Bakery) namedWitnessHears(event Event) {
	x := event.Payload.Dialogue
	w := x.RumorWitness
	if w == "" || x.Statement.Intent != "aside" {
		return
	}
	if heard, ok := b.entryAt(w, event.Sequence); !ok || heard.Witness != w {
		return
	}
	if _, saw := b.sawSitDown(w, event.Payload.Target); !saw {
		b.trustLess(w, event.ActorID, lieCost)
	}
}

// recordRumor keeps a rumor told in conversation, and the answer to checking
// one, in the notebook of the person who heard it.
func (b *Bakery) recordRumor(event Event) bool {
	if b.ContentVersion < lieVersion {
		return false
	}
	x := event.Payload.Dialogue
	switch x.Statement.Intent {
	case rumorIntent:
		b.appendSighting(event.Payload.Target, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID,
			Action: ActionSpeak, Witness: x.RumorWitness, About: event.Payload.Target})
		return true
	case "ask_witness":
		rumor, ok := b.entryAt(event.ActorID, x.Statement.Source)
		if !ok || rumor.Witness == "" {
			return false
		}
		b.appendSighting(event.ActorID, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.Payload.Target,
			Action: ActionSpeak, Checked: rumor.SourceSequence, Reported: x.ReplySource, Denied: x.ReplySource == 0})
		return true
	}
	return false
}

// rumorTableWords retells a rumor told at the table in the first person.
func (b *Bakery) rumorTableWords(fact NotebookEntry, owner, asker string) string {
	n := func(id string) string {
		if id == asker {
			return "you"
		}
		return "the " + b.Entities[id].Name
	}
	them := "them"
	if fact.About == asker {
		them = "you"
	}
	switch {
	case ownTelling(owner, fact):
		return "I told " + n(fact.About) + " that " + n(fact.Witness) + " saw " + them + rumoredAct + "."
	case fact.Subject == fact.Target:
		return capitalized(n(fact.Subject)) + " told me that " + n(fact.Witness) + " saw me" + rumoredAct + "."
	}
	return "At the table, " + n(fact.Subject) + " told " + n(fact.About) + " that " + n(fact.Witness) + " saw " + them + rumoredAct + "."
}

// rumorAccounts lists the rumors this owner hasn't checked yet as accounts
// awaiting their witness.
func (b *Bakery) rumorAccounts(owner string) []HeardAccount {
	var accounts []HeardAccount
	index := map[[2]string]int{}
	for _, e := range b.openRumors(owner) {
		key := [2]string{e.Witness, e.About}
		i, ok := index[key]
		if !ok {
			i = len(accounts)
			index[key] = i
			accounts = append(accounts, HeardAccount{Witness: b.Entities[e.Witness].Name, Act: b.rumoredWho(e.About, owner) + rumoredAct})
		}
		teller := b.Entities[e.Subject].Name
		if !slices.ContainsFunc(accounts[i].Tellings, func(t AccountTelling) bool { return t.Teller == teller }) {
			accounts[i].Tellings = append(accounts[i].Tellings, AccountTelling{Teller: teller, Date: b.dateAt(e.Tick)})
		}
	}
	return accounts
}

func rumorTeller(e NotebookEntry) string { return e.Subject }

func (b *Bakery) validRumorNote(owner string, e NotebookEntry) error {
	if e.Witness != "" || e.About != "" {
		if b.ContentVersion < lieVersion || e.Action != ActionSpeak || e.Witness == e.About ||
			b.Entities[e.Witness].Kind != Actor || b.Entities[e.About].Kind != Actor || e.Reported != 0 || e.Condition != "" || e.Checked != 0 || e.Denied {
			return fmt.Errorf("invalid rumor for %q at sequence %d", owner, e.SourceSequence)
		}
	}
	if e.Checked != 0 || e.Denied {
		rumor, ok := b.entryAt(owner, e.Checked)
		if b.ContentVersion < lieVersion || e.Action != ActionSpeak || e.Checked == 0 || e.Checked >= e.SourceSequence ||
			!ok || rumor.Witness != e.Subject || e.Denied != (e.Reported == 0) || e.Witness != "" {
			return fmt.Errorf("invalid rumor check for %q at sequence %d", owner, e.SourceSequence)
		}
	}
	return nil
}
