// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

var checkInQuestion = SpeechLine{Topic: "condition", Intent: "ask", Tone: "gentle"}

type workCondition string

const (
	doingFine workCondition = "fine"
	needsSeat workCondition = "needs_rest"
	resting   workCondition = "resting"
	relieved  workCondition = "relieved"
	shaken    workCondition = "shaken" // Low in spirits, in a sized town (talk_pause.go).
)

var checkInRemembered = map[workCondition]string{
	doingFine: "felt fine",
	needsSeat: "needed a seat",
	resting:   "had stopped for a breather",
	relieved:  "felt better after a rest",
	shaken:    "were having a hard time",
}

// conditionOf is how someone would say they're holding up: their work
// condition, or, in a sized town, shaken when their spirits are low,
// as after a death in town.
func (b *Town) conditionOf(id string) workCondition {
	e := b.Entities[id]
	c := e.workCondition()
	if (c == doingFine || c == relieved) && b.feelsLow(e) {
		return shaken // A rest helps the legs, not low spirits.
	}
	return c
}

func (actor SpatialEntity) workCondition() workCondition {
	switch {
	case actor.ReliefTurns > 0:
		return relieved
	case actor.SeekingRestSpot || actor.Fatigue == fatigueLimit:
		return needsSeat
	case actor.Seated:
		return resting
	default:
		return doingFine
	}
}

// The menu and the resident routine use the same reach, intent and reply rules.
// An unobserved meeting needs only its participants, question and answer.
func (b *Town) checkIn(view Observation, listener string) (spatialEffect, *actionFailure) {
	if !b.canTalk(view, listener) {
		return spatialEffect{}, b.walkOverFirst(view, listener)
	}
	x := Exchange{Question: checkInQuestion, Condition: b.conditionOf(listener)}
	if words := b.roughened(listener, view.ObserverID, b.checkInReply(x.Condition)); words != b.checkInReply(x.Condition) {
		x.Words, x.Reply = b.checkInWords(), words // Sworn into, by someone who swears (rough_talk.go).
	}

	// Existing explicit check-ins predate structured conversation memories.

	if b.holdsCheckIn(view, listener) {
		// Sitting is visible. Someone who can see both people may answer before the person asked.
		x.Condition, x.Open, x.Words = "", true, b.checkInWords()
		b.holdAnswer(listener, view.ObserverID) // To give in a moment (held_answer.go).
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

func (b *Town) holdsCheckIn(view Observation, listener string) bool {
	if !b.Entities[listener].Seated {
		return false
	}
	asker := view.ObserverID
	for id, e := range b.Entities {
		if e.Kind != Actor || id == asker || id == listener {
			continue
		}
		seen, err := b.sightOf(view.Scope, id)
		if err == nil && seen.hasTarget(asker) && seen.hasTarget(listener) {
			return true
		}
	}
	return false
}

// The participant can report what was said even if the coworker's condition
// has changed since. A later listener can confirm who spoke to whom.
func (b *Town) checkInStatePhrase(c workCondition) string {
	id := map[workCondition]string{
		doingFine: "check-in-state-fine", needsSeat: "check-in-state-needs-seat",
		resting: "check-in-state-resting", relieved: "check-in-state-relieved", shaken: "check-in-state-shaken",
	}[c]
	return b.phrase(id, checkInRemembered[c])
}

func (b *Town) checkInAccount(e NotebookEntry, hearer string, confirm bool) string {
	name := b.Entities[e.Subject].Name
	aboutHearer := e.Subject == hearer
	who := b.theWho(name)
	if aboutHearer {
		who = "you"
	}
	if confirm {
		if aboutHearer {
			who = "me"
		}
		if e.Asked {
			return b.fillPeoplePhrase("check-in-confirm-you", "So you checked in on "+who+"?", map[string]string{"who": who})
		}
		if aboutHearer {
			return b.phrase("check-in-confirm-me-on-you", "So I checked in on you?")
		}
		return b.fillPeoplePhrase("check-in-confirm-on-you", "So "+who+" checked in on you?", map[string]string{"who": who})
	}
	state := b.checkInStateOf(e.Condition, "I")
	if e.Asked {
		if aboutHearer {
			state = b.checkInStateOf(e.Condition, "you")
			return b.fillPeoplePhrase("check-in-report-i-on-you", "I checked in on "+who+". You said you "+state+".", map[string]string{"who": who, "state": state})
		}
		state = b.checkInStateOf(e.Condition, b.pronounSubject(e.Subject))
		said := b.saidOfThemselves(e.Subject, state) + "."
		return b.fillPeoplePhrase("check-in-report-i-on-other", "I checked in on "+who+". "+said, map[string]string{"who": who, "said": said})
	}
	if aboutHearer {
		return b.fillPeoplePhrase("check-in-report-on-me", "You checked in on me. I told you I "+state+".", map[string]string{"state": state})
	}
	return b.fillPeoplePhrase("check-in-report-other-on-me", b.theWhoCap(name)+" checked in on me. I told "+b.pronounObject(e.Subject)+" I "+state+".",
		map[string]string{"name": name, "object": b.pronounObject(e.Subject), "state": state})
}

func (b *Town) earlyAnswerWords(fact NotebookEntry, owner, speaker string) (string, bool) {
	if fact.Action != ActionSpeak || fact.Reported == 0 {
		return "", false
	}
	cited, ok := b.entryAt(fact.Subject, fact.Reported)
	if !ok || !cited.Overheard || !cited.Open || cited.Subject != owner {
		return "", false
	}
	var matched bool
	for _, e := range b.Notebooks[fact.Subject] {
		if e.Answered && e.Subject == cited.Target && e.Condition == resting && e.SourceSequence > cited.SourceSequence && e.SourceSequence <= fact.SourceSequence {
			matched = true
		}
	}
	if !matched {
		return "", false
	}
	who := b.theWhoCap(b.Entities[fact.Subject].Name)
	if fact.Subject == speaker {
		who = "You"
	}
	about, verb := b.theWho(b.Entities[cited.Target].Name), "was"
	if cited.Target == speaker {
		about, verb = "you", "were"
	}
	return b.fillPeoplePhrase("check-in-early-breather", who+" said "+about+" "+verb+" taking a breather.", map[string]string{
		"who": who, "about": about, "verb": verb,
	}), true
}

func (b *Town) ownAnswerJournal(owner string, fact NotebookEntry) string {
	if !b.keptOwnAnswer(owner, fact) {
		return ""
	}
	for _, e := range b.Notebooks[owner] {
		if e.Answered && e.Subject == fact.Target && e.SourceSequence < fact.SourceSequence {
			return b.answeredWords(e, "")
		}
	}
	return ""
}

func (b *Town) keptOwnAnswer(owner string, fact NotebookEntry) bool {
	if !fact.Overheard || fact.Condition == "" {
		return false
	}
	for _, e := range b.Notebooks[owner] {
		if e.Answered && e.Subject == fact.Target && e.SourceSequence < fact.SourceSequence {
			return true
		}
	}
	return false
}

func (b *Town) answeredWords(fact NotebookEntry, speaker string) string {
	about, verb := b.theWho(b.Entities[fact.Subject].Name), "was"
	if fact.Subject == speaker {
		about, verb = "you", "were"
	}
	return b.fillPeoplePhrase("check-in-answered-breather", "I said "+about+" "+verb+" taking a breather.", map[string]string{
		"about": about, "verb": verb,
	})
}

func (b *Town) closedCheckIn(owner string, fact NotebookEntry) bool {
	for _, e := range b.Notebooks[owner] {
		if e.SourceSequence <= fact.SourceSequence {
			continue
		}
		if e.Heard || (e.Condition != "" && !e.Asked && !e.Overheard && !e.Answered && e.Subject == fact.Subject) {
			return true
		}
	}
	return false
}

func (b *Town) unansweredWords(fact NotebookEntry, speaker string) string {
	who := b.theWhoCap(b.Entities[fact.Subject].Name)
	if fact.Subject == speaker {
		who = "You"
	}
	return b.fillPeoplePhrase("check-in-unanswered", who+" asked how I was holding up. I haven't answered.", map[string]string{"who": who})
}

// A rested listener who heard both circles can answer the one they were asked about.
func (b *Town) holdsBothCircles(owner string) bool {
	who := b.Entities[owner]
	if who.Kind != Actor || who.Seated || who.Fatigue != 0 {
		return false
	}
	var checkIn, aside bool
	for _, e := range b.Notebooks[owner] {
		if e.Overheard && e.Open {
			checkIn = true
		}
		if e.Aside && !e.Missed {
			aside = true
		}
	}
	return checkIn && aside
}

// The other circle started together, so this rested listener still owes them a repeat.
func (b *Town) missedTheOtherCircle(owner string) bool {
	who := b.Entities[owner]
	if who.Kind != Actor || who.Seated || who.Fatigue != 0 {
		return false
	}
	var checkIn, missed, heard bool
	for _, e := range b.Notebooks[owner] {
		if e.Overheard && e.Open {
			checkIn = true
		}
		if e.Aside && e.Missed {
			missed = true
		}
		if e.Aside && !e.Missed {
			heard = true
		}
	}
	return checkIn && missed && !heard
}

func (b *Town) repeatWords() string {
	return b.phrase("check-in-repeat", "Could you say that again? I missed what you said.")
}

// A check-in with this person stays their account after another circle was heard.
func (b *Town) checkInWith(owner, asker string) bool {
	for _, e := range b.Notebooks[owner] {
		if e.Condition != "" && !e.Heard && !e.Answered && !e.Asked && e.Subject == asker {
			return true
		}
	}
	return false
}

// A later check-in does not replace the line this person was already missed on.
func (b *Town) missedAsideWith(owner, asker string) bool {
	for _, e := range b.Notebooks[owner] {
		if e.Aside && e.Missed && (e.Subject == asker || e.Target == asker) {
			return true
		}
	}
	return false
}

// The heavy answer lands on the person who asked, not on everyone who is later told.
func (b *Town) carriesTheNews(listener, about string) bool {
	if about == "" {
		return false
	}
	for _, e := range b.Notebooks[listener] {
		if e.Asked && e.Subject == about {
			return true
		}
	}
	return false
}

func (b *Town) fragmentWords() string {
	return b.phrase("check-in-fragment", "I heard “after closing.” I don't know who spoke.")
}

// The listener already shared a conversation they understood with this person.
func (b *Town) sharesAClearerExchange(owner, with string) bool {
	for _, e := range b.Notebooks[owner] {
		if e.Fragment || e.Murmur || e.Missed || (e.Subject != with && e.Target != with) {
			continue
		}
		if e.Condition != "" || e.Overheard || e.Open || e.Answered || e.Heard || e.Aside || e.Asked || e.Bridged {
			return true
		}
	}
	return false
}

func (b *Town) murmurWords() string {
	return b.phrase("check-in-murmur", "I heard a murmur.")
}

func (b *Town) asideWords(fact NotebookEntry) string {
	if fact.Elsewhere {
		return b.phrase("check-in-aside-elsewhere", "I was following another conversation. I missed what they said.")
	}
	if fact.Missed {
		one, other := b.Entities[fact.Subject].Name, b.Entities[fact.Target].Name
		return b.fillPeoplePhrase("check-in-aside-missed", b.theWhoCap(one)+" and "+b.theWho(other)+" spoke at once. I missed what they said.",
			map[string]string{"one": one, "other": other})
	}
	heard := b.fillPeoplePhrase("check-in-aside-other-table", "I heard "+b.theWho(b.Entities[fact.Subject].Name)+" speak from the other table.",
		map[string]string{"name": b.Entities[fact.Subject].Name})
	if fact.Complaint {
		heard = b.complaintAsideLine(b.Entities[fact.Subject].Name)
	}
	if fact.Witness != "" {
		subject, target := b.Entities[fact.Subject].Name, b.Entities[fact.Target].Name
		sat := fact.Target
		if fact.About != "" {
			sat = fact.About
		}
		object, act := b.pronounObject(sat), b.rumorAct(sat, fact.Witness)
		fallback := "I heard the " + subject + " tell the " + target + " that " + b.theWho(b.Entities[fact.Witness].Name) + " saw " + object + act + "."
		heard = b.fillPeoplePhrase("check-in-aside-witness-sit", fallback, map[string]string{
			"subject": subject, "target": target, "witness": b.Entities[fact.Witness].Name, "object": object, "act": act,
		})
		if fact.From != "" || fact.About != fact.Target {
			claim := b.passedClaim(fact, "")
			fallback = "I heard the " + subject + " tell the " + target + " that " + claim
			heard = b.fillPeoplePhrase("check-in-aside-witness-claim", fallback, map[string]string{
				"subject": subject, "target": target, "claim": claim,
			})
		}
	}
	if !fact.Yielded {
		return heard
	}
	return heard + b.fillPeoplePhrase("check-in-aside-yield", " The "+b.Entities[fact.Target].Name+" let "+b.pronounObject(fact.Subject)+" go first.",
		map[string]string{"target": b.Entities[fact.Target].Name, "subject": b.pronounObject(fact.Subject)})
}

func (b *Town) stoodWords(fact NotebookEntry, speaker string) string {
	who := b.theWhoCap(b.Entities[fact.Subject].Name)
	if fact.Subject == speaker {
		who = "You"
	}
	return b.fillPeoplePhrase("check-in-stood", who+" said I was taking a breather.", map[string]string{"who": who})
}

func (b *Town) overheardCheckIn(e NotebookEntry) string {
	if e.Open {
		sub := b.pronounSubject(e.Target)
		verb := "were"
		if sub != "they" {
			verb = "was"
		}
		asker, target := b.Entities[e.Subject].Name, b.Entities[e.Target].Name
		fallback := "I heard the " + asker + " ask the " + target + " how " + sub + " " + verb + " holding up."
		return b.fillPeoplePhrase("overheard-checkin-open", fallback, map[string]string{
			"asker": asker, "target": target, "subject": sub, "verb": verb,
		})
	}
	return b.overheardAccount(e, false, false, false)
}

func (b *Town) overheardAccount(e NotebookEntry, aboutAsker, aboutListener, confirm bool) string {
	whoAsked, whoAnswered := b.theWho(b.Entities[e.Subject].Name), b.theWho(b.Entities[e.Target].Name)
	state := b.checkInStateOf(e.Condition, b.pronounSubject(e.Target))
	if confirm {
		if aboutAsker {
			whoAsked = "me"
		}
		if aboutListener {
			whoAnswered = "me"
		}
		return b.fillPeoplePhrase("overheard-account-confirm",
			"So you heard "+whoAsked+" check in on "+whoAnswered+"?",
			map[string]string{"asked": whoAsked, "answered": whoAnswered})
	}
	if aboutAsker {
		whoAsked = "you"
	}
	if aboutListener {
		whoAnswered = "you"
	}
	said := b.saidOfThemselves(e.Target, state) + "."
	if e.Condition == "" {
		said = b.phrase("overheard-no-answer", "I didn't catch the answer.") // Heard asked, not answered.
	}
	return b.fillPeoplePhrase("overheard-account-report",
		"I heard "+whoAsked+" check in on "+whoAnswered+". "+said,
		map[string]string{"asked": whoAsked, "answered": whoAnswered, "said": said})
}
