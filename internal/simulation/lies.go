// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"unicode"
	"unicode/utf8"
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
	lieCost     = 2           // A lie found out costs more trust than a true account earns.
	rumoredAct  = " sit down" // Passed rumors and table retellings; matches catalog rumor-sit-down on new towns.
)

// Seeded: each draws its own (seeded_number.go).
var (
	rumorChance = seededNumber{"rumor chance", 10, 16} // A resident makes up a rumor at one table talk in this many, or two to someone they distrust.
)

func (e NotebookEntry) rumorNote() bool { return e.Witness != "" || e.Denied }

func rumorAbout(event Event) string {
	x := event.Payload.Dialogue
	switch {
	case x.RumorWitness == "":
		return ""
	case x.RumorAbout != "":
		return x.RumorAbout
	}
	return event.Payload.Target
}

// rumorFields are the witness, subject and claimed source of a rumor told in this event.
func rumorFields(event Event) (witness, about, from string) {
	x := event.Payload.Dialogue
	return x.RumorWitness, rumorAbout(event), x.RumorFrom
}

// ownTelling reports whether this is the owner's memory of telling the rumor themselves.
func ownTelling(owner string, e NotebookEntry) bool {
	return e.Joined && e.Target == owner && e.Subject != e.Target
}

// rumorAct is what a rumor says the witness saw its subject do. It's the
// same in every telling, so it's drawn for the two of them: something worth
// a word, and worth a dispute if it isn't so ("take money from the till"),
// where it used to be sitting down for every rumor (owner, 25 December
// 2026: "the disagrement is about somthing silly"). A town without the
// list keeps sitting down.
func (b *Town) rumorAct(about, witness string) string {
	if !b.hasWordList("rumor_act") {
		return rumoredAct
	}
	return " " + b.fillSlots("{~rumor_act}", "rumor/act/"+about+"/"+witness)
}

func (b *Town) rumorWords(witness, about string) string {
	name := b.calledName(witness)
	subject := b.pronounSubject(witness)
	act := b.rumorAct(about, witness)
	line := "The " + name + " told me " + subject + " saw you" + act
	return b.fillPhrase("rumor-made-up", line+".", map[string]string{"name": name, "subject": subject, "act": act})
}

// rumorLines are the made-up accounts a speaker can pass on to this listener,
// one for each other person they could claim as the witness.
func (b *Town) rumorLines(speaker, listener string) []DialogueChoice {
	if speaker == listener || b.Entities[listener].Kind != Actor || b.prickly(speaker) {
		return nil // A prickly person is honest: they never make up a rumor.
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
		lines = append(lines, DialogueChoice{Line: line, Words: "Make up: “" + b.rumorWords(w, listener) + "”"})
	}
	return lines
}

func (b *Town) tellRumor(view Observation, listener string, line SpeechLine) (spatialEffect, *actionFailure) {
	w := line.Topic
	if b.Entities[w].Kind != Actor || w == listener || w == view.ObserverID {
		return spatialEffect{}, b.lineUnavailable()
	}
	words, name := b.rumorWords(w, listener), b.Entities[listener].Name
	reply := b.rumorReplyFor(w)
	x := Exchange{Words: words, Reply: reply, Statement: line, RumorWitness: w}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message:  b.tellReplyMessage(name, words, reply),
		entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

// residentRumor is the witness a resident names in a made-up rumor about the
// listener at this table talk, or none. They never lie to someone they trust,
// lie more readily to someone they distrust, and name someone who isn't at
// the table. Before playerWitnessVersion they never named the player; from
// it, the player is one of the people they might name.
func (b *Town) residentRumor(speaker, listener string, tick int64) string {
	if b.trusts(speaker, listener) || b.prickly(speaker) {
		return ""
	}
	odds := uint64(1)
	if b.distrusts(speaker, listener) {
		odds++
	}
	if !b.chance("rumor/"+speaker, uint64(tick), uint64(b.numberOf(speaker, rumorChance)), int64(odds)) {
		return ""
	}
	circle := b.circleOf(speaker)
	var names []string
	for id, e := range b.Entities {
		if e.Kind == Actor && id != speaker && id != listener && !slices.Contains(circle, id) {
			names = append(names, id)
		}
	}
	if len(names) == 0 {
		return ""
	}
	slices.Sort(names)
	return names[seededSample(b.Seed, "rumor-witness/"+speaker, uint64(tick))%uint64(len(names))]
}

// openRumors are the rumors this owner heard and hasn't checked yet. A rumor
// that names the owner as its witness or its source is already settled: they
// know what they saw and what they said.
func (b *Town) openRumors(owner string) []NotebookEntry {
	checked := map[uint64]bool{}
	for _, e := range b.Notebooks[owner] {
		if e.Checked != 0 {
			checked[e.Checked] = true
		}
	}
	var open []NotebookEntry
	for _, e := range b.Notebooks[owner] {
		if e.Witness != "" && !ownTelling(owner, e) && e.Witness != owner && e.From != owner && !checked[e.SourceSequence] {
			open = append(open, e)
		}
	}
	return open
}

func (b *Town) rumoredWho(about, owner string) string {
	if about == owner {
		return "me"
	}
	return b.theName(about)
}

// theName is how someone is named in what people say: a townsperson by their
// name, anyone else by their role, “the porter”.
func (b *Town) theName(id string) string {
	if name := b.Entities[id].IdentityName; name != "" {
		return name // The player, by their own name (report_names.go).
	}
	name := b.Entities[id].Name
	// We already know whose name this is. Only an ambiguous label
	// needs a search for a matching person.
	if r, _ := utf8.DecodeRuneInString(name); unicode.IsUpper(r) &&
		(b.Entities[id].Kind == Actor || b.isPersonName(name)) {
		return name
	}
	return "the " + name
}

// calledName is the name alone, for lines that put their own “the” before it:
// the player's own, never “player”.
func (b *Town) calledName(id string) string {
	if name := b.Entities[id].IdentityName; name != "" {
		return name
	}
	return b.Entities[id].Name
}

// theWho is a person as others speak of them: "the" and a role ("the
// baker", "the player"), or someone's own name alone ("Arjun Farah").
func (b *Town) theWho(name string) string {
	if r, _ := utf8.DecodeRuneInString(name); unicode.IsUpper(r) && b.isPersonName(name) {
		return name
	}
	return "the " + name
}

// theWhoCap is theWho at the start of a sentence.
func (b *Town) theWhoCap(name string) string {
	return capitalize(b.theWho(name))
}

// rumorQuestions ask the witness a rumor names whether it's true.
func (b *Town) rumorQuestions(speaker, listener string) []DialogueChoice {
	var choices []DialogueChoice
	seen := map[string]bool{}
	for _, e := range slices.Backward(b.openRumors(speaker)) {
		if e.Witness != listener {
			continue
		}
		who := b.rumoredWho(e.About, speaker)
		if e.About == e.Subject {
			who = b.pronounObject(e.About) // “Tansy Mossgrove said you saw her at home last evening.”
		}
		act := b.claimedAct(e)
		words := b.rumorWitnessAsk(capitalize(b.theName(e.Subject)), who, act)
		if e.From != "" {
			words = b.rumorWitnessAskFrom(b.calledName(e.Subject), b.calledName(e.From),
				b.pronounObject(e.Subject), b.rumoredWho(e.About, speaker), act)
		}
		if !seen[words] {
			choices = append(choices, DialogueChoice{Line: e.speechLine("ask_witness", "careful"), Words: words})
			seen[words] = true
		}
	}
	return choices
}

// sawRumored is the witness's own sighting of what a rumor claims they saw.
// Only sitting down is ever seen this way: a made-up rumor of anything worth
// a word (rumorAct) wasn't seen by anyone, so its witness never bears it out.
func (b *Town) sawRumored(witness, about string) (NotebookEntry, bool) {
	if b.rumorAct(about, witness) != rumoredAct {
		return NotebookEntry{}, false
	}
	for _, e := range b.Notebooks[witness] {
		if e.Reported == 0 && e.Action == ActionRest && e.Subject == about {
			return e, true
		}
	}
	return NotebookEntry{}, false
}

// answerRumor is the witness's honest answer about a rumor that names them.
func (b *Town) answerRumor(x *Exchange, rumor NotebookEntry, speaker, listener string) {
	x.Reply = b.witnessDeniedReply(listener)
	if rumor.Witness != listener || rumor.Alibi {
		return // Nobody saw the culprit at home: they weren't there.
	}
	if fact, ok := b.sawRumored(listener, rumor.About); ok {
		x.Reply = b.sightingWordsBy(fact, listener, speaker, false)
		x.ReplySource = fact.SourceSequence
	}
}

// followUpRumor is a resident asking the listener about a rumor that names them.
func (b *Town) followUpRumor(scope Scope, speaker, listener string) spatialEffect {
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
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}
}

// namedWitnessHears lets someone who hears a rumor that names them check it
// against their own memory. If they didn't see it, they know it was made up.
func (b *Town) namedWitnessHears(event Event) {
	x := event.Payload.Dialogue
	w := x.RumorWitness
	if w == "" || x.Statement.Intent != "aside" {
		return
	}
	if heard, ok := b.entryAt(w, event.Sequence); !ok || heard.Witness != w {
		return
	}
	if _, saw := b.sawRumored(w, rumorAbout(event)); !saw {
		b.trustLess(w, event.ActorID, b.lieCost(w, x.RumorFrom))
		b.coolTo(w, event.ActorID)
	}
}

// recordRumor keeps a rumor told in conversation, and the answer to checking
// one, in the notebook of the person who heard it.
func (b *Town) recordRumor(event Event) bool {
	x := event.Payload.Dialogue
	switch x.Statement.Intent {
	case rumorIntent, passRumorIntent, "ask":
		if x.Statement.Intent == "ask" {
			return b.recordAlibi(event)
		}
		w, about, from := rumorFields(event)
		if x.Statement.Intent == rumorIntent && b.sleepQualityOn() {
			liar := b.Entities[event.ActorID]
			liar.WrongAt = event.Tick // A made-up rumour weighs on their night (sleep_quality.go).
			b.Entities[event.ActorID] = liar
		}
		b.appendSighting(event.Payload.Target, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID,
			Action: ActionSpeak, Witness: w, About: about, From: from})
		return true
	case correctIntent:
		b.recordCorrection(event)
		return true
	case confrontIntent:
		b.recordConfront(event)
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

func (b *Town) rumorParty(id, asker string) string {
	if id == asker {
		return "you"
	}
	return b.theName(id)
}

func (b *Town) rumorAboutPass(about, speaker, listener string) string {
	switch about {
	case listener:
		return "you"
	case speaker:
		return "me"
	default:
		return b.theName(about)
	}
}

func (b *Town) rumorWitnessAsk(subject, about, act string) string {
	fallback := subject + " said you saw " + about + act + ". Is that right?"
	return b.fillPhrase("rumor-retell-witness-ask", fallback, map[string]string{"subject": subject, "about": about, "act": act})
}

func (b *Town) rumorWitnessAskFrom(subject, from, object, about, act string) string {
	fallback := "The " + subject + " said the " + from + " told " + object + " you saw " + about + act + ". Is that right?"
	return b.fillPhrase("rumor-retell-witness-ask-from", fallback,
		map[string]string{"subject": subject, "from": from, "object": object, "about": about, "act": act})
}

// rumorTableWords retells a rumor told at the table in the first person.
func (b *Town) rumorTableWords(fact NotebookEntry, owner, asker string) string {
	them := "them"
	if fact.About != "" && fact.About != asker {
		them = b.pronounObject(fact.About)
	}
	if fact.About == asker {
		them = "you"
	}
	act := b.rumorAct(fact.About, fact.Witness)
	if fact.From != "" {
		return b.passedTableWords(fact, owner, asker)
	}
	about := b.rumorParty(fact.About, asker)
	witness := b.rumorParty(fact.Witness, asker)
	switch {
	case ownTelling(owner, fact):
		fallback := "I told " + about + " that " + witness + " saw " + them + act + "."
		return b.fillPhrase("rumor-retell-table-own", fallback,
			map[string]string{"about": about, "witness": witness, "them": them, "act": act})
	case fact.Subject == fact.Target:
		subject := capitalized(b.rumorParty(fact.Subject, asker))
		fallback := subject + " told me that " + witness + " saw me" + act + "."
		return b.fillPhrase("rumor-retell-table-to-me", fallback,
			map[string]string{"subject": subject, "witness": witness, "act": act})
	}
	subject := b.rumorParty(fact.Subject, asker)
	fallback := "At the table, " + subject + " told " + about + " that " + witness + " saw " + them + act + "."
	return b.fillPhrase("rumor-retell-table-at", fallback,
		map[string]string{"subject": subject, "about": about, "witness": witness, "them": them, "act": act})
}

// rumorAccounts lists the rumors this owner hasn't checked yet as accounts
// awaiting their witness.
func (b *Town) rumorAccounts(owner string) []HeardAccount {
	var accounts []HeardAccount
	index := map[[2]string]int{}
	for _, e := range b.openRumors(owner) {
		key := [2]string{e.Witness, e.About}
		i, ok := index[key]
		if !ok {
			i = len(accounts)
			index[key] = i
			accounts = append(accounts, HeardAccount{Witness: b.calledName(e.Witness), Act: b.rumoredWho(e.About, owner) + b.claimedAct(e)})
		}
		teller := b.calledName(e.Subject)
		if !slices.ContainsFunc(accounts[i].Tellings, func(t AccountTelling) bool { return t.Teller == teller }) {
			accounts[i].Tellings = append(accounts[i].Tellings, AccountTelling{Teller: teller, Date: b.dateAt(e.Tick)})
		}
	}
	return accounts
}

func rumorTeller(e NotebookEntry) string { return e.Subject }

func (b *Town) validRumorNote(owner string, e NotebookEntry) error {
	if e.From != "" && (e.Witness == "" || e.From == e.Witness || e.From == e.Subject || b.Entities[e.From].Kind != Actor) {
		return fmt.Errorf("invalid passed rumor for %q at sequence %d", owner, e.SourceSequence)
	}
	if e.Witness != "" || e.About != "" {
		if e.Action != ActionSpeak || e.Witness == e.About ||
			b.Entities[e.Witness].Kind != Actor || b.Entities[e.About].Kind != Actor || e.Reported != 0 || e.Condition != "" || e.Checked != 0 || e.Denied {
			return fmt.Errorf("invalid rumor for %q at sequence %d", owner, e.SourceSequence)
		}
	}
	if e.Corrected {
		rumor, ok := b.entryAt(owner, e.Checked)
		if e.Action != ActionSpeak || e.Checked == 0 || e.Checked >= e.SourceSequence ||
			!ok || rumor.Witness != owner || rumor.Target != e.Subject || !e.Denied || e.Reported != 0 || e.Witness != "" {
			return fmt.Errorf("invalid correction for %q at sequence %d", owner, e.SourceSequence)
		}
		return nil
	}
	if e.Checked != 0 || e.Denied {
		rumor, ok := b.entryAt(owner, e.Checked)
		if e.Action != ActionSpeak || e.Checked == 0 || e.Checked >= e.SourceSequence ||
			!ok || rumor.Witness != e.Subject || e.Denied != (e.Reported == 0) || e.Witness != "" {
			return fmt.Errorf("invalid rumor check for %q at sequence %d", owner, e.SourceSequence)
		}
	}
	return nil
}

// Passing rumors on (owner request, 29 November 2026). Someone who heard a
// rumor and hasn't checked it may pass it on: “The guest told me the baker saw
// the clerk sit down.” Checking works the same way, with the named witness.
// If it was untrue, whoever passed it on is trusted a step less: they repeated
// it rather than making it up, so it costs half as much as a lie told firsthand.
const (
	passRumorIntent = "pass_rumor"
	passCost        = 1
)

// Seeded: each draws its own (seeded_number.go).
var (
	passChance = seededNumber{"pass chance", 1, 3} // A resident passes on a rumor at one talk in this many.
)

func (b *Town) rumorCost(from string) int {
	if from != "" {
		return passCost
	}
	return lieCost
}

// passedClaim is what a passed-on rumor says, from the hearer's side: “the
// guest said the baker saw the clerk sit down.”
func (b *Town) passedClaim(fact NotebookEntry, hearer string) string {
	source := fact.Subject
	if fact.From != "" {
		source = fact.From
	}
	who := b.theName(fact.About)
	if fact.About == hearer {
		who = "you"
	}
	witness := b.calledName(fact.Witness)
	sourceName := b.calledName(source)
	act := b.rumorAct(fact.About, fact.Witness)
	fallback := "the " + sourceName + " said the " + witness + " saw " + who + act + "."
	return b.fillPhrase("rumor-retell-passed-claim", fallback,
		map[string]string{"source": sourceName, "witness": witness, "about": who, "act": act})
}

// passWords is how the speaker passes on a rumor they heard to this listener.
func (b *Town) passWords(rumor NotebookEntry, speaker, listener string) string {
	about := b.rumorAboutPass(rumor.About, speaker, listener)
	teller := b.calledName(rumor.Subject)
	witness := b.calledName(rumor.Witness)
	act := b.rumorAct(rumor.About, rumor.Witness)
	fallback := "The " + teller + " told me the " + witness + " saw " + about + act + "."
	return b.fillPhrase("rumor-retell-pass-on", fallback,
		map[string]string{"teller": teller, "witness": witness, "about": about, "act": act})
}

// passable are the open rumors this speaker could pass on to this listener:
// not to the witness, who would be asked instead, not back to whoever told
// them, and not one they already told this listener.
func (b *Town) passable(speaker, listener string) []NotebookEntry {
	if b.setInWays(speaker) {
		return nil // Someone set in their ways isn't taken in by a new story.
	}
	told := map[[2]string]bool{}
	for _, e := range b.Notebooks[listener] {
		if e.Witness != "" && e.Subject == speaker {
			told[[2]string{e.Witness, e.About}] = true
		}
	}
	var out []NotebookEntry
	for _, e := range slices.Backward(b.openRumors(speaker)) {
		key := [2]string{e.Witness, e.About}
		if e.Witness == listener || e.Subject == listener || told[key] || e.Alibi {
			continue
		}
		told[key] = true
		out = append(out, e)
	}
	return out
}

func (b *Town) passRumorLines(speaker, listener string) []DialogueChoice {
	var lines []DialogueChoice
	for _, e := range b.passable(speaker, listener) {
		line := SpeechLine{Topic: e.Witness, Intent: passRumorIntent, Tone: "plain", Source: e.SourceSequence}
		lines = append(lines, DialogueChoice{Line: line, Words: "Pass on: “" + b.passWords(e, speaker, listener) + "”"})
	}
	return lines
}

// fillPassedRumor sets the words and rumor fields for passing this one on.
func (b *Town) fillPassedRumor(x *Exchange, rumor NotebookEntry, speaker, listener string) {
	x.Words, x.Reply = b.passWords(rumor, speaker, listener), b.rumorReplyFor(rumor.Witness)
	x.RumorWitness, x.RumorFrom = rumor.Witness, rumor.Subject
	if rumor.About != listener {
		x.RumorAbout = rumor.About
	}
}

func (b *Town) passRumor(view Observation, listener string, line SpeechLine) (spatialEffect, *actionFailure) {
	i := slices.IndexFunc(b.passable(view.ObserverID, listener), func(e NotebookEntry) bool { return e.SourceSequence == line.Source })
	if i < 0 {
		return spatialEffect{}, b.lineUnavailable()
	}
	rumor := b.passable(view.ObserverID, listener)[i]
	x := Exchange{Statement: line}
	b.fillPassedRumor(&x, rumor, view.ObserverID, listener)
	name := b.Entities[listener].Name
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message:  b.tellReplyMessage(name, x.Words, x.Reply),
		entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

// residentPassRumor is the rumor a resident passes on at this talk, if any.
// They don't pass on one about someone they like.
func (b *Town) residentPassRumor(speaker, listener string, tick int64) (NotebookEntry, bool) {
	if seededSample(b.Seed, "pass-rumor/"+speaker, uint64(tick))%uint64(b.numberOf(speaker, passChance)) != 0 {
		return NotebookEntry{}, false
	}
	for _, e := range b.passable(speaker, listener) {
		if !b.likes(speaker, e.About) {
			return e, true
		}
	}
	return NotebookEntry{}, false
}

// passedTableWords retells a passed-on rumor told at the table.
func (b *Town) passedTableWords(fact NotebookEntry, owner, asker string) string {
	claim := b.passedClaim(fact, asker)
	switch {
	case ownTelling(owner, fact):
		target := b.rumorParty(fact.Subject, asker)
		fallback := "I told " + target + " that " + claim
		return b.fillPhrase("rumor-retell-table-pass-own", fallback, map[string]string{"target": target, "claim": claim})
	case fact.Subject == fact.Target:
		subject := capitalized(b.rumorParty(fact.Subject, asker))
		fallback := subject + " told me that " + b.passedClaim(fact, owner)
		return b.fillPhrase("rumor-retell-table-pass-to-me", fallback, map[string]string{"subject": subject, "claim": b.passedClaim(fact, owner)})
	}
	subject := b.rumorParty(fact.Subject, asker)
	target := b.rumorParty(fact.Target, asker)
	fallback := "At the table, " + subject + " told " + target + " that " + claim
	return b.fillPhrase("rumor-retell-table-pass-at", fallback, map[string]string{"subject": subject, "target": target, "claim": claim})
}
