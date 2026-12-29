// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

func (e NotebookEntry) isObservation() bool {
	if performKind(e.Action) != "" || sharedGame(e.Action) || crimeSight(e.Action) || outingSight(e.Action) || e.Action == SightFace || e.Action.Hobby() != "" {
		return true // Shows and games, which those who were there share (shared_events.go).
	}
	switch e.Action {
	case ActionRest, ActionOpen, ActionClose, ActionKnock, ActionHarvest, ActionTake, ActionPut, ActionDrop, ActionHide, SightHandMovement, ActionListen, ActionGoOut, ActionGoHome, ActionMove, SightFall, SightKindness, SightAttack, SightArrest, SightCarried, SightBurial, SightBody, SightBugCatch, SightCabinetBest:
		return true
	}
	return false
}

func (b *Town) observedAct(fact NotebookEntry, me, you string) string {
	return b.observedActBy(fact, me, you, "")
}

// observedActBy is observedAct told by teller, who speaks of their own close
// family by first name (family_names.go).
func (b *Town) observedActBy(fact NotebookEntry, me, you, teller string) string {
	if fact.Action == ActionListen {
		return b.soundPhrase(fact.Sound)
	}
	sight := b.witnessedAction(fact)
	if fact.Action == SightHandMovement {
		return b.handMovementPhrase(sight)
	}
	who := b.theName(fact.Subject) // Townsfolk go by their names, the player by theirs (report_names.go).
	if first := b.closeName(teller, fact.Subject); first != "" {
		who = first
	}
	switch fact.Subject {
	case me:
		who = "me"
	case you:
		who = "you"
	}
	if eveningAction(fact.Action) {
		return b.eveningActPhrase(fact, who)
	}
	if fact.Action == ActionRest {
		return b.fillPhrase("observed-rest", who+" sit down", map[string]string{"who": who})
	}
	if fact.Action == ActionStudy {
		return b.fillPhrase("observed-reading", who+" reading", map[string]string{"who": who}) // reading.go
	}
	if fact.Action == ActionWalkOut {
		other := b.personName(fact.Target)
		return b.fillPhrase("observed-walk-out", who+" and "+other+" walking out together", map[string]string{"who": who, "other": other})
	}
	if fact.Action == SightKindness {
		return b.helpPhrase(fact, me, you) // reputation.go
	}
	if crimeSight(fact.Action) {
		return b.crimePhrase(fact, who, me, you, teller) // crime_talk.go
	}
	if outingSight(fact.Action) {
		return b.outingPhrase(fact, who, me, you, teller)
	}
	if fact.Action == SightAttack {
		return b.attackPhrase(fact, me, you) // fight.go
	}
	if fact.Action == SightArrest {
		return b.arrestPhrase(fact, me, you) // arrest.go
	}
	if fact.Action == SightCarried {
		return b.carriedPhrase(fact, me, you) // laying_out.go
	}
	if fact.Action == SightBody {
		return b.foundPhrase(fact) // body_found.go
	}
	if fact.Action == SightBurial {
		return b.burialPhrase(fact) // funeral.go
	}
	if fact.Action == SightCabinetBest {
		return b.fillPhrase("observed-cabinet-best", who+" get the best score on the cabinet", map[string]string{"who": who}) // job_cabinet.go
	}
	if fact.Action == SightBugCatch {
		return b.fillPhrase("observed-bug-catch", who+" catch a bug", map[string]string{"who": who}) // bug_catches.go
	}
	if fact.Action == SightFall {
		// “Alma Delacroix fall, with Wei Vasquez beside them” (fear.go).
		if fact.Target == "" {
			return b.fillPhrase("observed-fall", who+" fall", map[string]string{"who": who})
		}
		by := b.theName(fact.Target)
		if first := b.closeName(teller, fact.Target); first != "" {
			by = first
		}
		switch fact.Target {
		case me:
			by = "me"
		case you:
			by = "you"
		}
		object := b.pronounObject(fact.Subject)
		fallback := who + " fall, with " + by + " beside " + object
		return b.fillPhrase("observed-fall-with", fallback, map[string]string{"who": who, "by": by, "object": object})
	}
	if fact.Action == SightExpression {
		return b.observedExpressionPhrase(who, fact.Expression)
	}
	if sharedGame(fact.Action) {
		return b.gameAct(fact, who, teller) // shared_events.go
	}
	if fact.Action == SightFace {
		return b.fillPhrase("observed-face", who+" out and about", map[string]string{"who": who}) // faces_met.go
	}
	if kind := performKind(fact.Action); kind != "" {
		doing := showDoing(kind)
		if fact.Target != "" {
			other := b.theName(fact.Target)
			return b.fillPhrase("observed-show-two", who+" and "+other+" "+doing, map[string]string{"who": who, "other": other, "doing": doing})
		}
		return b.fillPhrase("observed-show", who+" "+doing, map[string]string{"who": who, "doing": doing})
	}
	if kind := fact.Action.Hobby(); kind != "" {
		return b.fillPhrase("observed-hobby", who+" practise "+kind, map[string]string{"who": who, "hobby": kind})
	}
	if fact.Action == SightForms {
		// “Imani Kowalski practise her forms”, as the journal tells it (master.go).
		their := b.pronounPossessive(fact.Subject)
		if fact.Subject == me {
			their = "my"
		} else if fact.Subject == you {
			their = "your"
		}
		return b.fillPhrase("observed-forms", who+" practise "+their+" forms", map[string]string{"who": who, "their": their})
	}
	action, object := b.observedActionVerb(fact.Action), b.objectPhrase(sight)
	fallback := who + " " + action + " " + object
	return b.fillPhrase("observed-generic", fallback, map[string]string{"who": who, "action": action, "object": object})
}

func (b *Town) eveningActPhrase(fact NotebookEntry, who string) string {
	id := map[ActionKind]string{
		ActionGoOut:  "observed-evening-go-out",
		ActionGoHome: "observed-evening-go-home",
		ActionMove:   "observed-evening-move",
	}[fact.Action]
	fallback := map[ActionKind]string{
		ActionGoOut:  who + " go out",
		ActionGoHome: who + " come home",
		ActionMove:   who + " walk along the street",
	}[fact.Action]
	return b.fillPhrase(id, fallback, map[string]string{"who": who})
}

// HandMovementPhrase names a discreet reach for live narration and journals.
func (b *Town) HandMovementPhrase(s WitnessedAction) string {
	return b.handMovementPhrase(s)
}

func (b *Town) handMovementPhrase(s WitnessedAction) string {
	if s.Container.Ref != "" {
		name := s.Container.Name
		return b.fillPhrase("observed-hand-near", "a hand move near the "+name, map[string]string{"container": name})
	}
	return b.phrase("observed-hand-move", "a hand move")
}

func (b *Town) observedExpressionPhrase(who, kind string) string {
	phrase := strings.TrimSuffix(b.expressionMemoryPhrase(kind), ".")
	if rest, possessive := strings.CutPrefix(phrase, "'s"); possessive {
		switch who {
		case "me":
			return b.fillPhrase("observed-expression-my", "my"+rest, map[string]string{"rest": rest})
		case "you":
			return b.fillPhrase("observed-expression-your", "your"+rest, map[string]string{"rest": rest})
		}
		return b.fillPhrase("observed-expression-possessive", who+"'s"+rest, map[string]string{"who": who, "rest": rest})
	}
	return b.fillPhrase("observed-expression-plain", who+phrase, map[string]string{"who": who, "phrase": phrase})
}

func (b *Town) perceivedAct(fact NotebookEntry, me, you string) string {
	if sharedGame(fact.Action) && fact.Joined {
		return b.observedAct(fact, me, you)
	}
	if fact.Action == ActionListen {
		return b.witnessedPerceivedClause("perceived-heard-prefix", "heard ", b.soundPhrase(fact.Sound))
	}
	return b.witnessedPerceivedClause("perceived-saw-prefix", "saw ", b.observedAct(fact, me, you))
}

// perceivedActTold is perceivedAct in the words of teller, who saw it.
func (b *Town) perceivedActTold(fact NotebookEntry, teller, you string) string {
	if sharedGame(fact.Action) && fact.Joined {
		return b.observedActBy(fact, "", you, teller) // "played cards with …", not "saw …".
	}
	if fact.Action == ActionListen {
		return b.perceivedAct(fact, "", you)
	}
	return b.witnessedPerceivedClause("perceived-saw-prefix", "saw ", b.observedActBy(fact, "", you, teller))
}

func (e NotebookEntry) speechLine(intent, tone string) SpeechLine {
	topic := e.Subject
	if e.Action == SightHandMovement {
		topic = string(SightHandMovement)
	}
	if e.Action == ActionListen {
		topic = string(e.Sound)
	}
	return SpeechLine{Topic: topic, Intent: intent, Tone: tone, Source: e.SourceSequence}
}

// A memory offers either the owner's account or a follow-up to the person
// who told it. A relay keeps its original observer even when the teller changes.
func (b *Town) memoryLine(e NotebookEntry, speaker, listener string) (SpeechLine, string) {
	if e.rumorNote() || e.Checked != 0 {
		return SpeechLine{}, "" // Rumors aren't passed on, and checking one isn't news.
	}
	if e.Action == SightForms {
		return SpeechLine{}, "" // Someone's morning forms aren't news (master.go).
	}
	if e.Reported == 0 {
		if e.Overheard || e.Open || e.Answered || e.Heard || e.Aside || e.Joined || e.Bridged || e.Fragment || e.Murmur {
			return SpeechLine{}, "" // Asked about conversations, not offered ahead of older memories.
		}
		if e.Condition != "" && e.Subject == listener {
			return SpeechLine{}, "" // A check-in between the two of them is no news to the other, whichever asked.
		}
		return e.speechLine("share", "plain"), b.plainly(speaker, b.sightingWordsBy(e, speaker, listener, false))
	}
	if e.Subject == listener {
		source, ok := b.entryAt(listener, e.Reported)
		if ok && source.Reported == 0 && !source.Open && !source.Heard {
			return source.speechLine("confirm", "careful"), b.sightingWords(source, speaker, true)
		}
		if sight, ok := b.reportedObservation(source); ok {
			return source.speechLine("confirm_source", "careful"), b.relayWords(source, sight, listener, speaker, true)
		}
		if fact, ok := b.overheardReport(source); ok {
			return source.speechLine("confirm_source", "careful"), b.overheardRelay(source, fact, speaker, listener, true)
		}
	} else if sight, ok := b.reportedObservation(e); ok {
		return e.speechLine("relay", "plain"), b.relayWords(e, sight, speaker, listener, false)
	} else if fact, ok := b.overheardReport(e); ok {
		return e.speechLine("relay", "plain"), b.overheardRelay(e, fact, speaker, listener, false)
	}
	return SpeechLine{}, ""
}

// Only a report heard directly from the person who perceived it can be passed
// on. Other people's memories of the same incident have their own sources.
func (b *Town) reportedObservation(report NotebookEntry) (NotebookEntry, bool) {
	if report.Action != ActionSpeak || report.Reported == 0 {
		return NotebookEntry{}, false
	}
	fact, found := b.firsthandAt(report.Subject, report.Reported)
	return fact, found && fact.isObservation()
}

func (b *Town) relayWords(report, fact NotebookEntry, teller, hearer string, confirm bool) string {
	witness := b.Entities[report.Subject].Name
	subject := b.pronounSubject(report.Subject)
	if confirm {
		act := b.perceivedAct(fact, hearer, teller)
		if report.Subject == hearer {
			return b.fillPhrase("relay-confirm-self", "Did I tell you I "+act+"?", map[string]string{"act": act})
		}
		return b.fillPhrase("relay-confirm-other", "Did the "+witness+" tell you "+subject+" "+act+"?",
			map[string]string{"witness": witness, "subject": subject, "act": act})
	}
	act := b.perceivedAct(fact, teller, hearer)
	if report.Subject == hearer {
		return b.fillPhrase("relay-report-self", "You told me you "+act+".", map[string]string{"act": act})
	}
	return b.fillPhrase("relay-report-other", "The "+witness+" told me "+subject+" "+act+".",
		map[string]string{"witness": witness, "subject": subject, "act": act})
}

func (b *Town) overheardReport(report NotebookEntry) (NotebookEntry, bool) {
	if report.Action != ActionSpeak || report.Reported == 0 {
		return NotebookEntry{}, false
	}
	fact, found := b.firsthandAt(report.Subject, report.Reported)
	return fact, found && fact.Overheard && !fact.Open && fact.Condition != ""
}

func (b *Town) passedOverheard(report NotebookEntry) (source, fact NotebookEntry, ok bool) {
	if report.Action != ActionSpeak || report.Reported == 0 {
		return NotebookEntry{}, NotebookEntry{}, false
	}
	source, found := b.entryAt(report.Subject, report.Reported)
	if !found {
		return NotebookEntry{}, NotebookEntry{}, false
	}
	fact, ok = b.overheardReport(source)
	return source, fact, ok
}

func (b *Town) passedOverheardWords(report, source, fact NotebookEntry, teller, hearer string) string {
	lead := b.theWho(b.Entities[report.Subject].Name) + " told me "
	if report.Subject == hearer {
		lead = "You told me "
	}
	heard := b.theWho(b.Entities[source.Subject].Name) + " heard "
	switch source.Subject {
	case teller:
		heard = "I heard "
	case hearer:
		heard = "you heard "
	}
	whoAsked, whoAnswered := b.namedParty(fact.Subject, teller, hearer), b.namedParty(fact.Target, teller, hearer)
	said := b.saidOfThemselves(fact.Target, b.checkInStateOf(fact.Condition, b.pronounSubject(fact.Target))) + "."
	fallback := lead + heard + whoAsked + " check in on " + whoAnswered + ". " + said
	return b.fillPhrase("overheard-passed", fallback, map[string]string{
		"lead": lead, "heard": heard, "asked": whoAsked, "answered": whoAnswered, "said": said,
	})
}

func (b *Town) overheardRelay(report, fact NotebookEntry, teller, hearer string, confirm bool) string {
	witness := b.Entities[report.Subject].Name
	subject := b.pronounSubject(report.Subject)
	whoAsked, whoAnswered := b.namedParty(fact.Subject, teller, hearer), b.namedParty(fact.Target, teller, hearer)
	if confirm {
		if report.Subject == hearer {
			return b.fillPhrase("overheard-relay-confirm-self",
				"Did I tell you I heard "+whoAsked+" check in on "+whoAnswered+"?",
				map[string]string{"asked": whoAsked, "answered": whoAnswered})
		}
		return b.fillPhrase("overheard-relay-confirm-other",
			"Did the "+witness+" tell you "+subject+" heard "+whoAsked+" check in on "+whoAnswered+"?",
			map[string]string{"witness": witness, "subject": subject, "asked": whoAsked, "answered": whoAnswered})
	}
	said := b.saidOfThemselves(fact.Target, b.checkInStateOf(fact.Condition, b.pronounSubject(fact.Target))) + "."
	if report.Subject == hearer {
		return b.fillPhrase("overheard-relay-report-self",
			"You told me you heard "+whoAsked+" check in on "+whoAnswered+". "+said,
			map[string]string{"asked": whoAsked, "answered": whoAnswered, "said": said})
	}
	return b.fillPhrase("overheard-relay-report-other",
		"The "+witness+" told me "+subject+" heard "+whoAsked+" check in on "+whoAnswered+". "+said,
		map[string]string{"witness": witness, "subject": subject, "asked": whoAsked, "answered": whoAnswered, "said": said})
}

func (b *Town) namedParty(id, teller, hearer string) string {
	switch id {
	case teller:
		return "me"
	case hearer:
		return "you"
	default:
		return b.theWho(b.Entities[id].Name)
	}
}

// Both a chosen line and an autonomous exchange must cite a memory belonging
// to the speaker. Background events retain the reference without a transcript.
func (b *Town) transferReport(view Observation, listener string, line SpeechLine) (spatialEffect, *actionFailure) {
	if !b.canTalk(view, listener) {
		return spatialEffect{}, b.walkOverFirst(view, listener)
	}
	e, found := b.entryAt(view.ObserverID, line.Source)
	intent := "share"
	if e.Reported != 0 {
		intent = "relay"
		_, found = b.reportedObservation(e)
		if !found {
			_, found = b.overheardReport(e)
		}
	}
	if !found || line != e.speechLine(intent, "plain") {
		return spatialEffect{}, b.lineUnavailable()
	}
	x := Exchange{SpeakerSource: line.Source}

	x.Statement = line

	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

func (b *Town) exchangeLines(e Event) (string, string, error) {
	x := e.Payload.Dialogue
	if x.Statement.Intent == "share" && x.Words == "" {
		fact, ok := b.firsthandAt(e.ActorID, x.SpeakerSource)
		if !ok || !fact.isObservation() || x.Statement != fact.speechLine("share", "plain") {
			return "", "", fmt.Errorf("missing firsthand account at sequence %d", e.Sequence)
		}
		return b.plainly(e.ActorID, b.sightingWordsBy(fact, e.ActorID, e.Payload.Target, false)), b.reportReply(e.ActorID, e.Payload.Target, x), nil
	}
	words, reply := b.spokenLines(x)
	return words, reply, nil
}

// The worker offers their latest firsthand sight or sound they have not
// already described to this coworker.
func (b *Town) residentReport(scope Scope, speaker, listener string) spatialEffect {
	told := make(map[uint64]bool)
	for _, e := range b.Notebooks[listener] {
		if e.Subject == speaker && e.Reported != 0 {
			told[e.Reported] = true
		}
	}
	entries := b.Notebooks[speaker]
	for i := len(entries) - 1; i >= 0; i-- {
		fact := entries[i]
		if !fact.isObservation() || !b.worthTelling(fact) || buildingNews(fact.Action) && b.Entities[listener].NoBuildTalk || fact.Subject == listener || told[fact.SourceSequence] {
			continue
		}
		view, err := b.Observe(scope, speaker)
		if err != nil {
			return spatialEffect{}
		}
		effect, _ := b.transferReport(view, listener, fact.speechLine("share", "plain"))
		return effect
	}
	return spatialEffect{}
}

// Follow the particular account the asker heard through its teller to the
// named witness. Another observer of the same event cannot answer for them.
func (b *Town) originalWitness(account NotebookEntry, witness string) (NotebookEntry, bool) {
	if account.Reported == 0 || account.Subject == witness {
		return NotebookEntry{}, false
	}
	telling, ok := b.entryAt(account.Subject, account.Reported)
	if !ok || telling.Subject != witness {
		return NotebookEntry{}, false
	}
	return b.reportedObservation(telling)
}

func (b *Town) witnessQuestions(speaker, listener string, limit int) []DialogueChoice {
	var choices []DialogueChoice
	seen := make(map[string]bool)
	entries := b.Notebooks[speaker]
	lastDirect := make(map[uint64]uint64)
	for _, e := range entries {
		if e.Subject == listener && e.Reported != 0 {
			lastDirect[e.Reported] = e.SourceSequence
		}
	}
	for _, choice := range b.rumorQuestions(speaker, listener) {
		if len(choices) < limit {
			choices = append(choices, choice)
		}
	}
	for i := len(entries) - 1; i >= 0 && len(choices) < limit; i-- {
		e := entries[i]
		fact, ok := b.originalWitness(e, listener)
		if !ok {
			continue
		}
		// A later retelling cannot reopen a sighting we heard from its witness.
		// Version 10 retired only retellings that preceded the direct account.
		if direct := lastDirect[fact.SourceSequence]; direct != 0 {
			continue
		}
		witness := b.Entities[e.Subject].Name
		act := b.perceivedAct(fact, speaker, listener)
		words := b.fillPhrase("witness-said-you", "The "+witness+" said you "+act+". Is that right?",
			map[string]string{"witness": witness, "act": act})
		if !seen[words] {
			choices = append(choices, DialogueChoice{Line: e.speechLine("ask_witness", "careful"), Words: words})
			seen[words] = true
		}
	}
	return choices
}
