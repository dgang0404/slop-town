// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const checkInWords = "How are you holding up?"

var checkInQuestion = SpeechLine{Topic: "condition", Intent: "ask", Tone: "gentle"}

type workCondition string

const (
	doingFine workCondition = "fine"
	needsSeat workCondition = "needs_rest"
	resting   workCondition = "resting"
	relieved  workCondition = "relieved"
	shaken    workCondition = "shaken" // Low in spirits, from talkPauseVersion (talk_pause.go).
)

var checkInAnswers = map[workCondition]struct{ reply, remembered string }{
	doingFine: {"Doing all right, thank you.", "felt fine"},
	needsSeat: {"I could use a place to sit.", "needed a seat"},
	resting:   {"I'm taking a breather.", "had stopped for a breather"},
	relieved:  {"Better. I needed that rest.", "felt better after a rest"},
	shaken:    {"Not so good, to be honest. It's been a hard day.", "were having a hard time"},
}

// conditionOf is how someone would say they're holding up: their work
// condition, or, from talkPauseVersion, shaken when their spirits are low,
// as after a death in town.
func (b *Bakery) conditionOf(id string) workCondition {
	e := b.Entities[id]
	c := e.workCondition()
	if c == doingFine && b.ContentVersion >= talkPauseVersion && e.Mood <= -moodShown {
		return shaken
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
func (b *Bakery) checkIn(view Observation, listener string) (spatialEffect, *actionFailure) {
	if !b.canTalk(view, listener) {
		return spatialEffect{}, targetUnavailable()
	}
	x := Exchange{Question: checkInQuestion, Condition: b.conditionOf(listener)}
	if b.ContentVersion < conversationContentVersion {
		// Existing explicit check-ins predate structured conversation memories.
		words, reply := x.lines()
		x = Exchange{Words: words, Reply: reply}
	} else if b.holdsCheckIn(view, listener) {
		// Sitting is visible. Someone who can see both people may answer before the person asked.
		x.Condition, x.Open, x.Words = "", true, checkInWords
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

func (b *Bakery) holdsCheckIn(view Observation, listener string) bool {
	if b.ContentVersion < answerFirstVersion || !b.Entities[listener].Seated {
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

func (x Exchange) lines() (string, string) {
	if x.Words != "" || x.Condition == "" {
		return x.Words, x.Reply
	}
	return checkInWords, checkInAnswers[x.Condition].reply
}

func (x Exchange) message(listenerName string) string {
	words, reply := x.lines()
	said := "You say, “" + words + "”"
	if reply == "" {
		return said
	}
	return said + "\nThe " + listenerName + " replies, “" + reply + "”"
}

// The participant can report what was said even if the coworker's condition
// has changed since. A later listener can confirm who spoke to whom.
func (e NotebookEntry) checkInAccount(name string, aboutHearer, confirm bool) string {
	who := "the " + name
	if aboutHearer {
		who = "you"
	}
	if confirm {
		if aboutHearer {
			who = "me"
		}
		if e.Asked {
			return "So you checked in on " + who + "?"
		}
		if aboutHearer {
			return "So I checked in on you?"
		}
		return "So " + who + " checked in on you?"
	}
	state := checkInAnswers[e.Condition].remembered
	if e.Asked {
		attribution := "They said they "
		if aboutHearer {
			attribution = "You said you "
		}
		return "I checked in on " + who + ". " + attribution + state + "."
	}
	if aboutHearer {
		return "You checked in on me. I told you I " + state + "."
	}
	return "The " + name + " checked in on me. I told them I " + state + "."
}

func (b *Bakery) earlyAnswerWords(fact NotebookEntry, owner, speaker string) (string, bool) {
	if b.ContentVersion < answerFirstVersion || fact.Action != ActionSpeak || fact.Reported == 0 {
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
	who := "The " + b.Entities[fact.Subject].Name
	if fact.Subject == speaker {
		who = "You"
	}
	about, verb := "the "+b.Entities[cited.Target].Name, "was"
	if cited.Target == speaker {
		about, verb = "you", "were"
	}
	return who + " said " + about + " " + verb + " taking a breather.", true
}

func (b *Bakery) ownAnswerJournal(owner string, fact NotebookEntry) string {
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

func (b *Bakery) keptOwnAnswer(owner string, fact NotebookEntry) bool {
	if b.ContentVersion < answerFirstVersion || !fact.Overheard || fact.Condition == "" {
		return false
	}
	for _, e := range b.Notebooks[owner] {
		if e.Answered && e.Subject == fact.Target && e.SourceSequence < fact.SourceSequence {
			return true
		}
	}
	return false
}

func (b *Bakery) answeredWords(fact NotebookEntry, speaker string) string {
	about, verb := "the "+b.Entities[fact.Subject].Name, "was"
	if fact.Subject == speaker {
		about, verb = "you", "were"
	}
	return "I said " + about + " " + verb + " taking a breather."
}

func (b *Bakery) closedCheckIn(owner string, fact NotebookEntry) bool {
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

func (b *Bakery) unansweredWords(fact NotebookEntry, speaker string) string {
	who := "The " + b.Entities[fact.Subject].Name
	if fact.Subject == speaker {
		who = "You"
	}
	return who + " asked how I was holding up. I haven't answered."
}

// A rested listener who heard both circles can answer the one they were asked about.
func (b *Bakery) holdsBothCircles(owner string) bool {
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
func (b *Bakery) missedTheOtherCircle(owner string) bool {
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

func (b *Bakery) repeatWords() string {
	return "Could you say that again? I missed what you said."
}

// A check-in with this person stays their account after another circle was heard.
func (b *Bakery) checkInWith(owner, asker string) bool {
	for _, e := range b.Notebooks[owner] {
		if e.Condition != "" && !e.Heard && !e.Answered && !e.Asked && e.Subject == asker {
			return true
		}
	}
	return false
}

// A later check-in does not replace the line this person was already missed on.
func (b *Bakery) missedAsideWith(owner, asker string) bool {
	for _, e := range b.Notebooks[owner] {
		if e.Aside && e.Missed && (e.Subject == asker || e.Target == asker) {
			return true
		}
	}
	return false
}

// The heavy answer lands on the person who asked, not on everyone who is later told.
func (b *Bakery) carriesTheNews(listener, about string) bool {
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

func (b *Bakery) fragmentWords() string {
	return "I heard “after closing.” I don't know who spoke."
}

// The listener already shared a conversation they understood with this person.
func (b *Bakery) sharesAClearerExchange(owner, with string) bool {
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

func (b *Bakery) murmurWords() string {
	return "I heard a murmur."
}

func (b *Bakery) asideWords(fact NotebookEntry) string {
	if fact.Elsewhere {
		return "I was following another conversation. I missed what they said."
	}
	if fact.Missed {
		return "The " + b.Entities[fact.Subject].Name + " and the " + b.Entities[fact.Target].Name + " spoke at once. I missed what they said."
	}
	heard := "I heard the " + b.Entities[fact.Subject].Name + " speak from the other table."
	if fact.Complaint {
		heard = complaintAside(b.Entities[fact.Subject].Name)
	}
	if fact.Witness != "" {
		heard = "I heard the " + b.Entities[fact.Subject].Name + " tell the " + b.Entities[fact.Target].Name + " that the " + b.Entities[fact.Witness].Name + " saw them sit down."
		if fact.From != "" || fact.About != fact.Target {
			heard = "I heard the " + b.Entities[fact.Subject].Name + " tell the " + b.Entities[fact.Target].Name + " that " + b.passedClaim(fact, "")
		}
	}
	if !fact.Yielded {
		return heard
	}
	return heard + " The " + b.Entities[fact.Target].Name + " let them go first."
}

func (b *Bakery) stoodWords(fact NotebookEntry, speaker string) string {
	who := "The " + b.Entities[fact.Subject].Name
	if fact.Subject == speaker {
		who = "You"
	}
	return who + " said I was taking a breather."
}

func (e NotebookEntry) overheardCheckIn(asker, listener string) string {
	if e.Open {
		return "I heard the " + asker + " ask the " + listener + " how they were holding up."
	}
	return e.overheardAccount(asker, listener, false, false, false)
}

func (e NotebookEntry) overheardAccount(asker, listener string, aboutAsker, aboutListener, confirm bool) string {
	whoAsked, whoAnswered := "the "+asker, "the "+listener
	state := checkInAnswers[e.Condition].remembered
	if confirm {
		if aboutAsker {
			whoAsked = "me"
		}
		if aboutListener {
			whoAnswered = "me"
		}
		return "So you heard " + whoAsked + " check in on " + whoAnswered + "?"
	}
	if aboutAsker {
		whoAsked = "you"
	}
	if aboutListener {
		whoAnswered = "you"
	}
	return "I heard " + whoAsked + " check in on " + whoAnswered + ". They said they " + state + "."
}
