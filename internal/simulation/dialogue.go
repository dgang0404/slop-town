// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
	"strings"
)

// SpeechLine is the stable identity behind a displayed utterance. A memory
// source identifies one event, even if two events concern the same person.
type SpeechLine struct {
	Topic  string `json:"topic"`
	Intent string `json:"intent"`
	Tone   string `json:"tone"`
	Source uint64 `json:"source,omitempty"`
	To     string `json:"to,omitempty"` // The one person at a table this line is for.
	// The words chosen for a way of asking, when the speaker chose them
	// carefully (careful_words.go); empty for the day's own words.
	Words string `json:"words,omitempty"`
}

type DialogueChoice struct {
	Line  SpeechLine
	Words string
	Group string `json:",omitempty"` // A submenu the line sits under, such as “Tell them about…”; empty for the menu itself. A path, its parts joined by GroupStep, nests one inside another.
	Label string `json:",omitempty"`
	// About is who the line is about, for asking or telling by name (talk_topics.go).
	About string `json:",omitempty"` // What the menu shows, when it isn't the words themselves: “Whatever seems worth saying”.
}

// GroupStep joins the parts of a submenu's path: “Tell them about… › Kai Tanaka…”.
const GroupStep = " › "

// Exchange keeps player-facing lines or the intent of a background conversation.
// Each report source points into the notebook of the person who spoke.
type Exchange struct {
	Delivery      string                     `json:",omitempty"`
	Reception     string                     `json:",omitempty"`
	Words         string                     `json:",omitempty"`
	Reply         string                     `json:",omitempty"`
	Gesture       string                     `json:",omitempty"` // What the one replying does as they answer, such as “shrugs” (reply_gestures.go).
	Emoji         string                     `json:",omitempty"` // How the line landed with the listener, beside the words (emoji.go).
	Face          string                     `json:",omitempty"` // The same, as a text face, for a screen set to show those (emoji.go).
	SpeakerSource uint64                     `json:",omitempty"`
	ReplySource   uint64                     `json:",omitempty"`
	ContactGiver  string                     `json:"AddressGiver,omitempty"`
	Number        string                     `json:",omitempty"`
	Address       string                     `json:",omitempty"`
	Question      SpeechLine                 `json:",omitzero"`
	Statement     SpeechLine                 `json:",omitzero"`
	Condition     workCondition              `json:",omitempty"`
	Open          bool                       `json:",omitempty"` // The question was heard. The person asked has not answered.
	ThreadOn      string                     `json:",omitempty"` // A thread talked through: the line leading on after the reply (threads.go).
	ThreadLast    string                     `json:",omitempty"` // And the last word.
	Loop          [2 * (loopMost + 1)]string `json:",omitzero"`  // A loop talked through: each turn's line and answer, after the opening (loops.go).
	Fragment      bool                       `json:",omitempty"` // The reply passes on words without naming a speaker.
	AskedFor      string                     `json:",omitempty"` // The person asked, when someone else at their table answered first.
	CutIn         string                     `json:",omitempty"` // The person at the table whose talk the speaker cut in on.
	Lost          bool                       `json:",omitempty"` // The cut-in was talked over and nobody heard it.
	TalkedOverBy  string                     `json:",omitempty"` // The person at the table who talked over the speaker.
	SpokeUp       int                        `json:",omitempty"` // Experience the person who replied earned by speaking up while introverted.
	Complaint     bool                       `json:",omitempty"` // The speaker complained about being talked over.
	RumorWitness  string                     `json:",omitempty"` // The speaker passed on a rumor: this person saw RumorAbout, or else the listener, sit down.
	RumorAbout    string                     `json:",omitempty"` // Who the rumor is about, when it isn't the listener.
	RumorFrom     string                     `json:",omitempty"` // Who the speaker says told them, when passing on a rumor they heard.
	Request       string                     `json:",omitempty"` // The quest the listener told the speaker about.
	WorkGiven     bool                       `json:",omitempty"` // The worker gave the speaker something to do (lend_a_hand.go).
	Smoothed      bool                       `json:",omitempty"` // The speaker's apology eased the listener's irritation.
	Consoled      bool                       `json:",omitempty"` // The speaker consoled the listener (ways.go).
	Response      string                     `json:",omitempty"` // What someone confronted with a lie did (confront.go).
	Recalled      uint64                     `json:",omitempty"` // The listener told the kept memory of this event (memories.go).
	FedWith       string                     `json:",omitempty"` // The food the listener handed the speaker, who asked for something to eat (famished.go).
	TurnedAway    bool                       `json:",omitempty"` // The listener turned away someone asking for food (famished.go).
	RecalledAt    int64                      `json:",omitempty"` // And its time: before the story, it has no event (history.go).
}

func (c *Coordinator) DialogueChoices(actor, listener string) ([]DialogueChoice, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.DialogueChoicesAt(c.scope, actor, listener, c.clock.Tick())
}

// DialogueChoicesAt uses the pending action's clock, just like submission.
// The temporary rule clock on a saved town isn't the committed timeline.
func (b *Town) DialogueChoicesAt(scope Scope, actor, listener string, tick int64) ([]DialogueChoice, error) {
	next := *b
	next.now = tick + 1
	return next.DialogueChoices(scope, actor, listener)
}

func (b *Town) DialogueChoices(scope Scope, actor, listener string) ([]DialogueChoice, error) {
	view, err := b.Observe(scope, actor)
	if err != nil {
		return nil, err
	}
	return b.dialogueChoices(view, listener, true), nil
}

func (b *Town) canTalk(view Observation, listener string) bool {
	return view.hasTarget(listener) &&
		b.Entities[listener].aware() && inReach(b.Entities[view.ObserverID].Placement.Cell, b.Entities[listener].Placement.Cell)
}

func (b *Town) dialogueChoices(view Observation, listener string, includeWitnessQuestions bool) []DialogueChoice {
	return talking(b, view.ObserverID, func() []DialogueChoice { // Their words, their way (speech_mods.go).
		return b.dialogueChoicesNow(view, listener, includeWitnessQuestions)
	})
}

func (b *Town) dialogueChoicesNow(view Observation, listener string, includeWitnessQuestions bool) []DialogueChoice {
	if !b.canTalk(view, listener) {
		return nil
	}
	if b.famished(view.ObserverID) {
		return []DialogueChoice{b.askFoodChoice(view.ObserverID)} // Talk narrows to asking for food (famished.go).
	}
	if b.closeCompany() && (b.inClose(view.ObserverID, listener) || len(b.closeAnswerLines(view.ObserverID, listener)) > 0 || len(b.roomAnswerLines(view.ObserverID, listener)) > 0 || len(b.playLines(view.ObserverID, listener)) > 0 && b.Entities[view.ObserverID].Bonds[listener].Offer == "play-ask") {
		return b.closeMenu(view.ObserverID, listener, nil) // A private evening, or an answer still owed (close_company.go).
	}
	const limit = 11
	var choices []DialogueChoice
	seen := make(map[string]bool)
	add := func(line SpeechLine, words string) {
		if words != "" && len(choices) < limit && !seen[words] {
			choices = append(choices, DialogueChoice{Line: line, Words: words})
			seen[words] = true
		}
	}
	add(b.roughChoice(view.ObserverID, listener))   // A rough line, when a pack allows it (rough_talk.go).
	add(b.condoleLine(view.ObserverID, listener))   // A word of sympathy first (manners.go).
	add(b.gravesideLine(view.ObserverID, listener)) // graveside.go
	add(SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"}, b.lossGreeting(view.ObserverID, listener, b.greetWords()))
	add(checkInQuestion, b.checkInWords())
	add(b.answerFirstLine(view, listener))
	add(b.pickUpLine(view.ObserverID, listener))
	add(b.respondLine(view.ObserverID, listener))
	if includeWitnessQuestions {
		// Checking what someone said this person saw comes before small talk,
		// so a full menu can't crowd it out (readable.go).
		for _, choice := range b.witnessQuestions(view.ObserverID, listener, limitedWitness) {
			add(choice.Line, choice.Words)
		}
	}
	for _, choice := range b.confrontLines(view.ObserverID, listener) {
		add(choice.Line, choice.Words) // Telling someone their story didn't hold up (confront.go).
	}
	add(SpeechLine{Topic: "news", Intent: "ask", Tone: "curious"}, b.newsQuestionWords())
	add(b.lastNightLine())
	for _, choice := range b.wayLines(view.ObserverID, listener) {
		add(choice.Line, choice.Words) // Ways of talking that come from the speaker's nature (ways.go).
	}

	add(HelpLine, b.helpIntentWords())

	if b.thoughtful(view.ObserverID) {
		add(MindLine, b.mindWords())
	}
	if b.canApologize(view, listener) {
		add(ApologyLine, b.apologyWords())
	}
	grieving := b.mourns(listener) != "" // No small talk about the workplace with the grieving (manners.go).
	if b.makesGoods(listener) && !grieving {
		add(GoodsLine, b.goodsWords())
	}

	for _, choice := range b.correctionLines(view.ObserverID, listener) {
		add(choice.Line, choice.Words)
	}

	// Most recent memories first. Only a report addressed to this speaker
	// can unlock a question about what the listener told them.
	entries := b.Notebooks[view.ObserverID]
	contactLines := b.contactChoices(view.ObserverID, listener)
	memoryLimit := limit - min(2, len(contactLines)) // Preserve room for recent testimony as more contact methods become available.

	memoryLimit -= 2 // Keep the questions about conversations and secondhand news available.

	memoryLimit-- // Leave room to ask about firsthand sounds.

	if includeWitnessQuestions {
		for _, choice := range b.witnessQuestions(view.ObserverID, listener, memoryLimit-len(choices)) {
			add(choice.Line, choice.Words)
		}
	}

	for i := len(entries) - 1; i >= 0 && len(choices) < memoryLimit; i-- {
		if !b.worthTelling(entries[i]) {
			continue // Only news is offered unasked (worth_telling.go).
		}
		n := len(choices)
		add(b.memoryLine(entries[i], view.ObserverID, listener))
		if len(choices) > n {
			choices[n].About = b.noteAbout(entries[i]) // So “tell Ana about Kai” finds it (talk_topics.go).
		}
	}

	add(SpeechLine{Topic: "conversation", Intent: "ask", Tone: "curious"}, "Have you had a chance to talk with anyone lately?")

	add(SpeechLine{Topic: "hearsay", Intent: "ask", Tone: "curious"}, "What have you heard from other people?")

	add(SpeechLine{Topic: "sounds", Intent: "ask", Tone: "curious"}, "What sounds have you heard lately?")

	if len(contactLines) > limit-len(choices) {
		// A crowded exchange still offers one line for each contact method.
		for _, topic := range []string{"mail", "phone"} {
			for _, choice := range contactLines {
				if choice.Line.Topic == topic {
					add(choice.Line, choice.Words)
					break
				}
			}
		}
	}
	for _, choice := range contactLines {
		add(choice.Line, choice.Words)
	}
	for _, choice := range b.passRumorLines(view.ObserverID, listener) {
		add(choice.Line, choice.Words)
	}
	for _, choice := range b.rumorLines(view.ObserverID, listener) {
		add(choice.Line, choice.Words)
	}
	for _, obj := range view.Targets {
		if obj.Ref == listener {
			continue
		}
		if b.Entities[obj.Ref].Kind == Actor {
			add(SpeechLine{Topic: obj.Ref, Intent: "ask", Tone: "curious"}, "Have you met the "+obj.Name+"?")
		} else {
			add(SpeechLine{Topic: obj.Ref, Intent: "notice", Tone: "curious"}, "Can you see the "+obj.Name+" from there?")
		}
	}
	if line, words := b.followUpLine(view.ObserverID, listener); words != "" {
		// Following the thread of what they just said comes last too (follow_up.go).
		choices = append(choices, DialogueChoice{Line: line, Words: words})
	}
	choices = append(choices, b.viewLines(view.ObserverID, listener)...) // Agreeing with their view, or not (views.go).
	if line, words := b.thingLine(view.ObserverID, listener); words != "" {
		choices = append(choices, DialogueChoice{Line: line, Words: words}) // follow_up_thing.go
	}
	if b.canOfferHand(view.ObserverID, listener) {
		// Offering to help comes last, past the usual limit, so it never
		// crowds out or renumbers the other lines (lend_a_hand.go).
		choices = append(choices, DialogueChoice{Line: WorkLine, Words: b.phrase("work-offer", "Could I lend a hand with the work?")})
	}
	if b.eggTalk() && b.mourns(listener) == "" && b.knowsEggs(view.ObserverID) {
		// Remarking on the eggs comes very last, so it never renumbers a line (egg_talk.go).
		choices = append(choices, DialogueChoice{Line: EggLine, Words: b.eggWords(view.ObserverID)})
	}
	choices = append(choices, b.promiseLines(view.ObserverID, listener)...)  // promises.go
	choices = append(choices, b.thankLines(view.ObserverID, listener)...)    // thanks.go
	choices = append(choices, b.breakageLines(view.ObserverID, listener)...) // broke_sorry.go
	choices = append(choices, b.missedLines(view.ObserverID, listener)...)
	choices = append(choices, b.wrongLines(view.ObserverID, listener)...)      // wrong.go     // follow_ups.go
	choices = append(choices, b.warnLines(view.ObserverID, listener)...)       // warnings.go
	choices = append(choices, b.confideLines(view.ObserverID, listener)...)    // confidences.go
	choices = append(choices, b.tellSecretLines(view.ObserverID, listener)...) // confidences.go
	for _, choice := range b.hobbyLines(view.ObserverID, listener) {
		// Asking about a hobby, or answering an invitation, comes last too (hobby_share.go).
		choices = append(choices, choice)
	}
	for _, choice := range b.showLines(view.ObserverID, listener) {
		choices = append(choices, choice) // Answering a contest comes after that (hobby_show.go).
	}
	for _, choice := range b.readingLines(view.ObserverID, listener) {
		choices = append(choices, choice) // A book, from a good reader (reading.go).
	}
	for _, choice := range b.walkOutLines(view.ObserverID, listener) {
		choices = append(choices, choice) // courtship.go
	}
	choices = append(choices, b.closeLines(view.ObserverID, listener)...)   // close_company.go
	choices = append(choices, b.playLines(view.ObserverID, listener)...)    // agreed_play.go
	choices = append(choices, b.openLines(view.ObserverID, listener)...)    // open_company.go
	choices = append(choices, b.oldDaysLines(view.ObserverID, listener)...) // purposes.go

	// Every other memory, newest first, under “Tell them about…”: the
	// menu holds only a few, and news must not be crowded off it. They
	// come very last, so they never renumber a line.
	choices = append(choices, b.tellTopics(entries, view.ObserverID, listener, seen)...)
	choices = append(choices, b.askAboutLines(entries, view.ObserverID, listener)...) // talk_topics.go
	choices = append(choices, b.lieLines(entries, view.ObserverID, listener)...)      // lies_told.go

	choices = b.toneChoices(view.ObserverID, listener, choices)
	choices = append(choices, b.socialChoices(view.ObserverID, listener)...)
	if b.greetedNow(view.ObserverID, listener) {
		choices = slices.DeleteFunc(choices, func(c DialogueChoice) bool { // Hello said and answered, and not apart since (talk_acts.go).
			return b.actOf(c.Line).key == "greet"
		})
	}
	if c := b.asideFor(view.ObserverID, listener); c.Words != "" {
		choices = append(choices, c.DialogueChoice)
	}
	return choices
}

// A confirmation gives the same event back to its source in the hearer's voice.
func (b *Town) sightingWords(fact NotebookEntry, hearer string, confirm bool) string {
	return b.sightingWordsBy(fact, "", hearer, confirm)
}

// sightingWordsBy is sightingWords told by teller, the one who saw it.
func (b *Town) sightingWordsBy(fact NotebookEntry, teller, hearer string, confirm bool) string {
	if fact.Overheard {
		return b.overheardAccount(fact, fact.Subject == hearer, fact.Target == hearer, confirm)
	}
	if fact.Condition != "" {
		return b.checkInAccount(fact, hearer, confirm)
	}
	if fact.Action == ActionIntroduce {
		if fact.Subject == hearer {
			if confirm {
				return b.phrase("sighting-intro-self-confirm", "So I introduced myself to you?")
			}
			return b.phrase("sighting-intro-self", "You introduced yourself to me.")
		}
		return b.introducedWords(fact.Subject, b.pronounReflexive(fact.Subject), confirm, false) // report_names.go
	}
	if confirm {
		act := b.perceivedAct(fact, hearer, "")
		return b.fillPhrase("sighting-confirm", "You "+act+"?", map[string]string{"act": act})
	}
	act := b.perceivedActTold(fact, teller, hearer)
	return b.fillPhrase("sighting-report", "I "+act+".", map[string]string{"act": act})
}

func (b *Town) answerFirstLine(view Observation, listener string) (SpeechLine, string) {
	entries := b.Notebooks[view.ObserverID]
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if !e.Overheard || !e.Open || e.Subject != listener {
			continue
		}
		if b.answeredCheckIn(view.ObserverID, e.Target, e.SourceSequence) {
			continue
		}
		return SpeechLine{Topic: e.Target, Intent: "answer_first", Tone: "plain", Source: e.SourceSequence},
			b.checkInBreatherOffer(b.Entities[e.Target].Name)
	}
	return SpeechLine{}, ""
}

func (b *Town) answeredCheckIn(owner, about string, question uint64) bool {
	for _, e := range b.Notebooks[owner] {
		if e.Answered && e.Subject == about && e.SourceSequence > question {
			return true
		}
	}
	return false
}

func (b *Town) pickUpLine(speaker, listener string) (SpeechLine, string) {
	entries := b.Notebooks[speaker]
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if !e.Open || e.Overheard || e.Asked || e.Subject != listener || !b.earlyAnswerAbout(speaker, e.SourceSequence) || b.pickedUpCheckIn(speaker, listener, e.SourceSequence) {
			continue
		}
		return SpeechLine{Topic: "condition", Intent: "pick_up", Tone: "plain", Source: e.SourceSequence}, b.checkInBreatherYes()
	}
	return SpeechLine{}, ""
}

func (b *Town) earlyAnswerAbout(about string, question uint64) bool {
	for id, notes := range b.Notebooks {
		if id == about {
			continue
		}
		for _, e := range notes {
			if e.Answered && e.Subject == about && e.Condition == resting && e.SourceSequence > question {
				return true
			}
		}
	}
	return false
}

func (b *Town) pickedUpCheckIn(speaker, asker string, question uint64) bool {
	for _, e := range b.Notebooks[speaker] {
		if e.Condition != "" && !e.Asked && !e.Overheard && !e.Answered && e.Subject == asker && e.SourceSequence > question {
			return true
		}
	}
	return false
}

func (b *Town) heardAnswer(owner string, question uint64) bool {
	for _, e := range b.Notebooks[owner] {
		if e.Heard && e.SourceSequence > question {
			return true
		}
	}
	return false
}

func (b *Town) respondLine(speaker, listener string) (SpeechLine, string) {
	for i := len(b.Notebooks[speaker]) - 1; i >= 0; i-- {
		e := b.Notebooks[speaker][i]
		if !e.Open || e.Overheard || e.Asked || e.Subject != listener || b.heardAnswer(speaker, e.SourceSequence) || b.pickedUpCheckIn(speaker, listener, e.SourceSequence) {
			continue
		}
		return SpeechLine{Topic: "condition", Intent: "respond", Tone: "plain", Source: e.SourceSequence}, b.checkInReply(b.conditionOf(speaker))
	}
	return SpeechLine{}, ""
}

func (b *Town) respondCheckIn(view Observation, listener string, choice DialogueChoice) (spatialEffect, *actionFailure) {
	reject := b.lineUnavailable()
	speaker := view.ObserverID
	entry, ok := b.entryAt(speaker, choice.Line.Source)
	cond := b.conditionOf(speaker)
	if !b.canTalk(view, listener) || !ok || !entry.Open || entry.Overheard || entry.Asked || entry.Subject != listener ||
		b.heardAnswer(speaker, entry.SourceSequence) || b.pickedUpCheckIn(speaker, listener, entry.SourceSequence) || choice.Words != b.checkInReply(cond) {
		return spatialEffect{}, reject
	}
	x := Exchange{Words: choice.Words, Reply: b.allRightReply(), Condition: cond, Statement: SpeechLine{Intent: "respond", Source: choice.Line.Source}}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}, nil
}

func (b *Town) pickUpCheckIn(view Observation, listener string, choice DialogueChoice) (spatialEffect, *actionFailure) {
	reject := b.lineUnavailable()
	speaker := view.ObserverID
	entry, ok := b.entryAt(speaker, choice.Line.Source)
	if !b.canTalk(view, listener) || !ok || !entry.Open || entry.Overheard || entry.Asked || entry.Subject != listener ||
		!b.earlyAnswerAbout(speaker, entry.SourceSequence) || b.pickedUpCheckIn(speaker, listener, entry.SourceSequence) {
		return spatialEffect{}, reject
	}
	x := Exchange{Words: choice.Words, Reply: b.allRightReply(), Condition: resting, Statement: SpeechLine{Intent: "pick_up", Source: choice.Line.Source}}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}, nil
}

func (b *Town) answerCheckIn(view Observation, listener string, choice DialogueChoice) (spatialEffect, *actionFailure) {
	line := choice.Line
	unavailable := spatialEffect{}
	reject := b.lineUnavailable()
	if !b.canTalk(view, listener) {
		return unavailable, reject
	}
	entry, ok := b.entryAt(view.ObserverID, line.Source)
	if !ok || !entry.Overheard || !entry.Open || entry.Subject != listener || entry.Target != line.Topic || b.answeredCheckIn(view.ObserverID, line.Topic, line.Source) {
		return unavailable, reject
	}
	x := Exchange{Words: choice.Words, Reply: b.allRightReply(), Statement: SpeechLine{Topic: line.Topic, Intent: "answer_first", Source: line.Source}}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

// heldNote is what's seen of a check-in held back: no answer yet
// (foundation.go), however the question was put.
func (b *Town) heldNote(x Exchange, listener string) string {
	if !x.Open || x.Reply != "" {
		return ""
	}
	return "\n" + b.theWhoCap(b.Entities[listener].Name) + " doesn't answer straight away."
}

func (b *Town) speakPlain(view Observation, listener string, line SpeechLine) (spatialEffect, *actionFailure) {
	if line == checkInQuestion {
		effect, failure := b.checkIn(view, listener)
		if failure == nil {
			x := &effect.payload.Dialogue
			x.Words, x.Reply = b.spokenLines(*x)
			b.voiceReply(x, line, view.ObserverID, listener) // everyday_voice.go
			effect.message = b.dialogueMessage(*x, b.Entities[listener].Name)
			if retold := b.retoldMessage(*x, line, view.ObserverID, listener); retold != "" {
				effect.message = retold // retold_questions.go
			}
			effect.message += b.heldNote(*x, listener)
		}
		return effect, failure
	}
	// Check older proposals against the choices available before witness
	// questions existed. A new menu slot must not invalidate a saved turn.
	var choices []DialogueChoice
	if line == AskPhoneNumber || line == OfferPhoneNumber {
		// An explicit contact request can select a line omitted from a crowded general menu.
		if !b.canTalk(view, listener) {
			return spatialEffect{}, b.walkOverFirst(view, listener)
		}
		choices = b.contactChoices(view.ObserverID, listener)
	} else {
		choices = b.dialogueChoices(view, listener, line.Intent == "ask_witness")
	}
	if named, ok := b.byName(choices, line); ok {
		line = named // “ask Ana about Kai”, “tell Ana about Kai” (talk_topics.go).
	} else if line.Intent == AskAboutIntent || line.Intent == TellAboutIntent {
		if _, typed := strings.CutPrefix(line.Topic, ByName); typed {
			return spatialEffect{}, b.invalidRequest("fail-about", b.phrase("fail-about", "You don't know anything about them to go on."))
		}
	}
	if len(choices) == 0 {
		return spatialEffect{}, b.walkOverFirst(view, listener)
	}
	for _, choice := range choices {
		if choice.Line != line {
			continue
		}
		if line.Intent == "answer_first" {
			return b.answerCheckIn(view, listener, choice)
		}
		if line.Intent == tellPartIntent {
			if i, _, ok := b.purposeOf(line.Topic); ok {
				return b.tellOther(i, view.ObserverID, listener), nil // purposes.go
			}
		}
		if line.Intent == askFoodIntent {
			return b.askForFood(view.ObserverID, listener, choice), nil
		}
		if line.Intent == rumorIntent {
			return b.tellRumor(view, listener, line)
		}
		if line.Intent == passRumorIntent {
			return b.passRumor(view, listener, line)
		}
		if line.Intent == correctIntent {
			return b.correctRumor(view, listener, line)
		}
		if line.Intent == confrontIntent {
			return b.confront(view, listener, line)
		}
		if line.Intent == walkOutIntent {
			p := Proposal{Scope: view.Scope, Action: ActionWalkOut, Args: ActionArgs{Target: listener, Said: choice.Words}}
			return b.planWalkOut(view, b.Entities[view.ObserverID], p)
		}
		if line.Intent == "pick_up" {
			return b.pickUpCheckIn(view, listener, choice)
		}
		if line.Intent == "respond" {
			return b.respondCheckIn(view, listener, choice)
		}
		if line.Intent == closeIntent {
			if playTopic(line.Topic) {
				return b.playSpeak(view.ObserverID, listener, choice), nil
			}
			if roomTopic(choice.Line.Topic) {
				return b.roomSpeak(view.ObserverID, listener, choice), nil // night_rooms.go
			}
			return b.closeSpeak(view.ObserverID, listener, choice), nil
		}
		if line.Intent == openIntent {
			return b.openSpeak(view.ObserverID, listener, choice), nil
		}
		if line.Intent == "share" || line.Intent == "relay" {
			effect, failure := b.transferReport(view, listener, line)
			if failure == nil {
				x := &effect.payload.Dialogue
				x.Words = choice.Words
				x.Reply = talking(b, listener, func() string { return b.reportReply(view.ObserverID, listener, *x) }) // hard_news.go
				effect.message = b.dialogueMessage(*x, b.Entities[listener].Name)
			}
			return effect, failure
		}
		listening, err := b.Observe(view.Scope, listener)
		if err != nil {
			return spatialEffect{}, b.targetUnavailable()
		}
		exchange := b.answer(view.ObserverID, listening, choice)
		if effect, ok := b.chimeIn(view, listener, choice, exchange); ok {
			return effect, nil
		}
		speaker := b.Entities[view.ObserverID]
		b.practiseCharm(&speaker, line)
		if line.Intent == AskAboutIntent {
			b.keepFollowUp(&speaker, view.ObserverID, listener, line.Topic, exchange) // follow_ups.go
		}
		b.voiceReply(&exchange, line, view.ObserverID, listener) // In the listener's voice (everyday_voice.go).
		message := b.dialogueMessage(exchange, b.Entities[listener].Name)
		if retold := b.retoldMessage(exchange, line, view.ObserverID, listener); retold != "" {
			message = retold // Already talking: the question told briefly (retold_questions.go).
		}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: exchange},
			message: message, entityID: view.ObserverID, entity: speaker}, nil
	}
	return spatialEffect{}, b.lineUnavailable()
}

func (b *Town) answer(speaker string, view Observation, choice DialogueChoice) Exchange {
	return talking(b, view.ObserverID, func() Exchange { return b.answerNow(speaker, view, choice) }) // speech_mods.go
}

func (b *Town) answerNow(speaker string, view Observation, choice DialogueChoice) Exchange {
	listener := view.ObserverID
	line := choice.Line
	x := Exchange{Words: choice.Words}
	if b.quietWith(speaker, listener, line) {
		x.Reply = b.quietTalkReply(listener)
		if line == LastNightLine {
			x.Statement = LastNightLine
		}
		return x
	}
	if b.keepsToThemselves(listener, speaker) && (line == LastNightLine || line.Intent == "ask" && slices.Contains([]string{"news", moreNewsTopic, "sounds", "hearsay"}, line.Topic)) {
		x.Reply = b.privateReply() // A private person tells only people they know (values.go).
		return x
	}
	if line == LastNightLine && b.Mystery != nil {
		b.answerLastNight(&x, speaker, listener) // A mystery's clues (clues.go).
		return x
	}
	switch line.Intent {
	case roughTalkIntent:
		x.Reply, x.Statement = b.roughReply(speaker, listener), line
	case hobbyAskIntent:
		x.Reply, x.Statement = b.hobbyAskReply(), line // hobby_share.go
	case hobbyInviteIntent:
		x.Statement = line
		if b.acceptsHobby(listener, speaker, line.Topic) {
			x.Reply = b.hobbyYesReply(speaker, listener)
		} else {
			x.Reply = b.hobbyNoReply()
		}
	case WarnIntent:
		taken := b.takesWarning(listener, speaker) // warnings.go
		x.Statement, x.Reply, x.Delivery = line, b.warnReply(listener, taken), "shrugged"
		if taken {
			x.Delivery = "taken"
		}
	case missedIntent:
		x.Statement, x.Reply = line, b.missedReply(listener) // follow_ups.go
	case askWrongIntent:
		x.Statement, x.Reply = line, b.wrongReply(listener, speaker) // wrong.go
	case SecretIntent:
		x.Statement, x.Reply = line, b.secretKeptReply(listener) // confidences.go
	case TellSecretIntent:
		x.Statement, x.Reply = line, b.secretHeardReply(listener)
	case LieIntent:
		caught := b.seesThrough(listener, speaker, line.Topic) // lies_told.go
		x.Statement, x.Reply, x.Delivery = line, b.lieReply(listener, caught), "believed"
		if caught {
			x.Delivery = "caught"
		}
	case PromiseIntent:
		if line.Topic == promiseBring || line.Topic == promiseRepay || line.Topic == promiseHelp {
			x.Statement, x.Reply = line, b.bringReply(listener) // promises.go
			break
		}
		yes := b.agreesToMeet(listener, speaker) // promises.go
		x.Statement, x.Reply, x.Delivery = line, b.promiseReply(listener, yes), "no"
		if yes {
			x.Delivery = "yes"
		}
	case hobbyYesIntent:
		x.Reply, x.Statement = b.hobbyYesReply(listener, speaker), line
	case hobbyNoIntent:
		x.Reply, x.Statement = b.hobbyNoReply(), line
	case showYesIntent:
		x.Reply, x.Statement = b.phrase("perform-yes-reply", "Good. I'll see you there."), line
	case showNoIntent:
		x.Reply, x.Statement = b.phrase("perform-no-reply", "Another time, then."), line
	case helpIntent:
		x.Reply, x.Request = b.helpReply(speaker, listener)
	case workIntent:
		x.Reply, x.WorkGiven = b.workReply(speaker, listener)
	case likeIntent:
		x.Reply, x.Statement, x.Delivery = b.likeReply(listener, line.Topic), line, b.likeKind(listener, line.Topic) // follow_up.go
	case agreeViewIntent, disagreeViewIntent:
		x.Reply, x.Statement = b.viewReply(listener, speaker, line), line // views.go
	case thingIntent:
		x.Reply, x.Statement = b.thingReply(speaker, listener), line // follow_up_thing.go
	case mentionBook:
		x.Reply, x.Statement = b.phrase("reading-mention-reply", "I'd like to hear about it sometime."), line // reading.go
	case mindIntent:
		x.Reply, x.Recalled, x.RecalledAt = b.mindReply(listener)
	case goodsIntent:
		x.Reply = b.goodsReply(listener)
	case eggIntent:
		x.Reply = b.eggReply(listener) // egg_talk.go
	case apologyIntent:
		x.Reply, x.Smoothed = b.apologyAcceptance(listener), true
	case brokeSorryIntent, brokePayIntent:
		said := b.breakageReply(speaker, listener, line) // broke_sorry.go
		x.Reply, x.Statement, x.Smoothed = said.Reply, said.Statement, said.Smoothed
	case thankIntent:
		x.Reply, x.Statement = b.thankReply(listener), line // thanks.go
	case condoleIntent:
		x.Reply, x.Statement = b.condoleReply(listener, line.Topic), line // manners.go
		if b.hasGrief() {
			x.Reply = b.griefReply(speaker, listener, line.Topic) // In their own way (grief.go).
		}
	case swayIntent:
		x.Reply, x.Statement = b.answerSway(listener, speaker), line // big_decision.go
	case oldDaysIntent:
		b.answerOldDays(&x, speaker, listener) // purposes.go
	case gravesideIntent:
		x.Reply, x.Statement = b.gravesideReply(listener, speaker), line // graveside.go
	case consoleIntent:
		x.Reply, x.Consoled, x.Statement = b.consoleReply(), true, line
	case shortIntent:
		x.Reply, x.Statement = b.shortReply(listener), line
	case "ask_supplies":
		prefix := url.PathEscape(b.WorldID) + "/"
		toolID := b.Entities[prefix+"order"].RequestedItem
		tool := b.Entities[toolID]
		x.Reply = b.supplyNeedReply(tool.Name)
		if tool.Placement.HolderID == listener {
			x.Reply = b.supplyHaveReply(tool.Name)
		}
		if b.sawSupplyDelivery(listener, speaker, toolID, prefix+"workbench") {
			if tool.Placement.HolderID != listener {
				x.Reply = b.supplyAskedReply(tool.Name)
			}
			x.Reply += b.supplySawDrawerThanks()
		}
	case "ask_number":
		x.ContactGiver = listener
		x.Number, _ = b.phoneLine(listener)
		x.Reply = b.shareNumberWords(listener)
	case "offer_number":
		x.ContactGiver = speaker
		x.Number, _ = b.phoneLine(speaker)
		x.Reply = b.contactKeepNumberReply()
	case "ask_address":
		x.ContactGiver, x.Address = listener, b.addressOf(listener)
		x.Reply = b.contactAddressReply(x.Address)
	case "offer_address":
		x.ContactGiver, x.Address = speaker, b.addressOf(speaker)
		x.Reply = b.contactKeepAddressReply()
	case "ask_witness":

		x.Statement = line // The account asked about, so a confirmation can be credited to its teller.

		account, _ := b.entryAt(speaker, line.Source)
		if account.Witness != "" {
			b.answerRumor(&x, account, speaker, listener)
			break
		}
		fact, ok := b.originalWitness(account, listener)
		if !ok {
			x.Reply = b.witnessDeniedReply(listener)
			break
		}
		x.Reply = b.sightingWordsBy(fact, listener, speaker, false)
		x.ReplySource = fact.SourceSequence
	case "confirm_source":
		x.Reply = b.confirmSourceReply()
		if source, ok := b.entryAt(listener, line.Source); ok {
			if fact, ok := b.overheardReport(source); ok {
				x.Reply = b.confirmYesPrefix() + b.overheardRelay(source, fact, listener, speaker, false)
			}
		}
	case "confirm":
		x.Reply = b.confirmSaidReply()
		if fact, ok := b.entryAt(listener, line.Source); ok && fact.Overheard {
			x.Reply = b.confirmYesPrefix() + b.overheardAccount(fact, fact.Subject == speaker, fact.Target == speaker, false)
		}
	case "greet":
		x.Statement = line // So the hello is kept (talk_acts.go).
		x.Reply = b.greetReply()
		if b.knowsGreeting(listener, speaker) {
			x.Reply = b.greetKnownReply()
			if b.cameToSee(listener, speaker, b.now) {
				x.Reply = b.phrase("seek-greet-back", "Good to see you.") // They came looking for you (seek.go).
			}
		}
		b.greetWithNews(&x, speaker, listener) // An outgoing person's news, unasked (manners.go).
		if x.Reply == b.greetReply() || x.Reply == b.greetKnownReply() {
			x.Reply = b.lossGreeting(listener, speaker, x.Reply)
		}
	case "notice":
		x.Reply = b.noticeNoReply()
		if view.hasTarget(line.Topic) {
			x.Reply = b.noticeYesReply()
		}
	case AskAboutIntent:
		var lied bool
		x.Statement = line // Kept, so a denial can be found out, a follow-up kept and a view asked after.
		x.Reply, x.ReplySource, lied = b.answerAboutOrDeny(listener, speaker, line.Topic)
		if lied {
			x.Delivery = "denied" // Knowing, they said they didn't (lies_told.go).
		}
	case "ask":
		x.Reply = b.noMemoryReply(line.Topic)
		nothing := x.Reply
		var again *NotebookEntry // Told this asker already: said again only if there's nothing else.
		entries := b.Notebooks[listener]
		worthy := (line.Topic == "news" || line.Topic == moreNewsTopic) && b.hasNewsWorthTelling(listener, speaker)
		for i := len(entries) - 1; i >= 0; i-- {
			fact := entries[i]
			if line.Topic == "hearsay" {
				if sight, ok := b.reportedObservation(fact); ok {
					x.Reply = b.relayWords(fact, sight, listener, speaker, false)
					x.ReplySource = fact.SourceSequence
					break
				}
				if overheard, ok := b.overheardReport(fact); ok {
					x.Reply = b.overheardRelay(fact, overheard, listener, speaker, false)
					x.ReplySource = fact.SourceSequence
					break
				}
				if source, overheard, ok := b.passedOverheard(fact); ok {
					x.Reply = b.passedOverheardWords(fact, source, overheard, listener, speaker)
					x.ReplySource = fact.SourceSequence
					break
				}
				continue
			}
			if line.Topic == "conversation" && fact.Murmur {
				continue
			}
			if line.Topic == "conversation" && fact.Fragment {
				if b.sharesAClearerExchange(listener, speaker) {
					continue
				}
				x.Reply = b.fragmentWords()
				x.Fragment = true
				break
			}
			if line.Topic == "conversation" && fact.Joined {
				// A neighbour asking this same question isn't an answer.
				if fact.GroupQuestion != "" && fact.GroupQuestion == choice.Words {
					continue
				}
				x.Reply = b.tableWords(fact, listener, speaker)
				break
			}
			if line.Topic == "conversation" && fact.Aside {
				if fact.Missed && (fact.Subject == speaker || fact.Target == speaker) {
					x.Reply = b.repeatWords()
					break
				}
				inAside := fact.Subject == speaker || fact.Target == speaker
				if !inAside && b.checkInWith(listener, speaker) {
					continue
				}
				if !(fact.Missed && b.missedTheOtherCircle(listener)) && (!b.holdsBothCircles(listener) || inAside) {
					x.Reply = b.asideWords(fact)
					break
				}
			}
			if line.Topic == "conversation" && (b.holdsBothCircles(listener) || b.missedTheOtherCircle(listener)) && fact.Overheard && fact.Open && (fact.Subject == speaker || fact.Target == speaker) {
				x.Reply = b.overheardCheckIn(fact)
				break
			}
			if line.Topic == "conversation" && b.keptOwnAnswer(listener, fact) {
				continue
			}
			if line.Topic == "conversation" && fact.Answered {
				x.Reply = b.answeredWords(fact, speaker)
				break
			}
			if line.Topic == "conversation" && fact.Open && !fact.Overheard && !fact.Asked && !b.closedCheckIn(listener, fact) {
				x.Reply = b.unansweredWords(fact, speaker)
				break
			}
			if line.Topic == "conversation" && fact.Heard && b.toldAlready(listener, speaker, fact.SourceSequence) {
				if again == nil {
					again = &fact
				}
				continue
			}
			if line.Topic == "conversation" && fact.Heard {
				x.Reply = b.stoodWords(fact, speaker)
				x.ReplySource = fact.SourceSequence
				break
			}
			if line.Topic == "conversation" {
				if words, ok := b.earlyAnswerWords(fact, listener, speaker); ok {
					x.Reply = words
					break
				}
			}
			if line.Topic == "conversation" && fact.Condition != "" && !fact.Heard && !fact.Answered && b.missedAsideWith(listener, speaker) {
				continue
			}
			if (line.Topic == "news" || line.Topic == moreNewsTopic) && (fact.Subject == speaker || fact.Target == speaker) {
				continue // News isn't telling someone what they did themselves (talk_pause.go).
			}
			if worthy && newsSighting(fact) && !b.worthTelling(fact) {
				continue // Someone sitting down isn't news while there's something that is (worth_telling.go).
			}
			if (line.Topic == "sounds" && fact.Action == ActionListen) ||
				((line.Topic == "news" || line.Topic == moreNewsTopic) && newsSighting(fact)) || (line.Topic == "conversation" && fact.Condition != "" && !fact.Heard && !fact.Answered) ||
				(fact.Action == ActionIntroduce && fact.Subject == line.Topic) {
				if b.toldAlready(listener, speaker, fact.SourceSequence) {
					if line.Topic == moreNewsTopic {
						continue // “What else?” asks for something the asker hasn't heard.
					}
					if again == nil {
						again = &fact
					}
					continue
				}
				x.Reply = b.sightingWordsBy(fact, listener, speaker, false)
				x.ReplySource = fact.SourceSequence
				break
			}
		}
		if again != nil && x.Reply == nothing { // Only the one thing to tell, told already: as they said.
			words := b.sightingWordsBy(*again, listener, speaker, false)
			if again.Heard && line.Topic == "conversation" {
				words = b.stoodWords(*again, speaker)
			}
			x.Reply = b.lineAt("told-again", "As I said: {words}", map[string]string{"words": words}, wordMoment{person: listener, key: speaker, tick: b.now})
			x.ReplySource = again.SourceSequence
		}
		if line.Topic == "news" {
			if words, ok := b.shortageWords(listener); ok {
				x.Reply, x.ReplySource = words, 0 // A delivery that didn't come comes first (supply_chains.go).
			} else if words, ok := b.betterWayWords(listener, speaker, townDay(b.now)); ok {
				x.Reply, x.ReplySource = words, 0
			}
		}
	}
	return x
}

func (b *Town) sawSupplyDelivery(witness, helper, tool, drawer string) bool {
	for _, note := range b.Notebooks[witness] {
		if note.Action == ActionPut && note.Subject == helper && note.Target == tool && note.Container == drawer {
			return true
		}
	}
	return false
}

// The reply to an open question when the listener has nothing that fits.
func (b *Town) noMemoryReply(topic string) string {
	switch topic {
	case "hearsay":

		return b.phrase("reply-no-hearsay-firsthand", "Nobody's told me anything lately.")

	case "news", "sounds":
		return b.phrase("reply-no-news", "Nothing comes to mind.")
	case moreNewsTopic:
		return b.phrase("reply-no-more-news", "Nothing else comes to mind.")
	case "conversation":
		return b.phrase("reply-no-conversation", "I don't remember anyone checking in lately.")
	}
	return b.phrase("reply-no-intro", "I don't remember an introduction.")
}

var toldAgainIDs = []string{"told-again", "words-told_again_lead"}

// toldAlready is whether teller has told hearer of this entry of theirs:
// the hearer's notebook keeps who told them what.
func (b *Town) toldAlready(teller, hearer string, source uint64) bool {
	return source != 0 && slices.ContainsFunc(b.Notebooks[hearer], func(e NotebookEntry) bool {
		return e.Subject == teller && e.Reported == source && e.Action == ActionSpeak
	})
}
