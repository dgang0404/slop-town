// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
)

// Introverted and outgoing moments offer different ways to talk at a table,
// not more or fewer (group-talk-feelings.md §5, owner decisions 3 and 7).
// Which one a moment is depends on the asker's readiness in the circle.
const (
	askQuietlyIntent = "ask_quietly" // Introverted: one person answers just you.
	drawInIntent     = "draw_in"     // Outgoing: bring the quietest person at the table into the talk.
)

// tableWays lists the lines this actor can say at the table now.
//   - In the middle of the scale: the questions to the whole table.
//   - Introverted (readiness 3 or less): a quiet question to each person, in
//     place of asking the whole table when most of them are strangers.
//   - Outgoing (readiness 7 or more): the whole-table questions, and drawing
//     the quietest person in by name.
func (b *Town) tableWays(actor string, members []string) []DialogueChoice {
	if b.Entities[actor].Outgoing == 0 {
		return slices.Clone(tableQuestions)
	}
	circle := append(slices.Clone(members), actor)
	readiness := b.readinessIn(actor, circle)
	var ways []DialogueChoice
	familiar := 0
	for _, id := range members {
		if b.familiar(actor, id) {
			familiar++
		}
	}
	direct := readiness > introvertedLevel || familiar*2 > len(members)
	if direct {
		ways = slices.Clone(tableQuestions)
	}
	if direct || b.Phrases["social-listen-in"] != "" {
		first := len(ways)
		ways = append(ways, DialogueChoice{Line: HelpLine, Words: b.helpIntentWords()})
		if b.thoughtful(actor) {
			ways = append(ways, DialogueChoice{Line: MindLine, Words: b.mindWords()})
		}
		// A public joke needs no private history or particular target.
		if b.Phrases["social-shake"] != "" {
			for _, joke := range b.jokeChoices(actor, members[0]) {
				switch joke.Line.Topic {
				case "pun", "dry", "silly", "rain", "verse", "jest-present", "jest-historical", "jest-future":
					if joke.Line.Intent == "joke" && joke.Words != "" {
						joke.Group = "Tell a joke…"
						ways = append(ways, joke)
					}
				}
			}
		}
		if !direct {
			for i := first; i < len(ways); i++ {
				q := &ways[i]
				q.Label = b.socialLine(actor, members[0], "gap") + " " + q.Words
				if q.Line != HelpLine && q.Line != MindLine {
					continue
				}
				q.Line.Intent = "wait_gap"
			}
		}
	}
	// Someone who isn't introverted in the moment can cut in on the table's talk.
	if readiness > introvertedLevel {
		for _, speaker := range b.groupSpeakers(actor, members) {
			ways = append(ways, b.cutInLines(speaker)...)
		}
	}
	// Anyone can hear out someone who just complained, or complain when irritated.
	ways = append(ways, b.complaintLines(actor, members)...)
	switch {
	case readiness <= introvertedLevel:
		if b.Phrases["social-listen-in"] != "" {
			ways = append(ways, b.socialChoice(actor, members[0], "listen-in", "listen_circle"))
			for _, q := range tableQuestions {
				q.Line.Intent = "wait_gap"
				q.Words = b.socialLine(actor, members[0], "gap") + " " + q.Words
				ways = append(ways, q)
			}
		}
		for _, id := range members {
			if b.familiar(actor, id) || b.knowsForTalk(actor, id) {
				ways = append(ways, b.oneAtTable(id, askQuietlyIntent, "quiet", b.socialLine(actor, id, "quiet")+" ")...)
			}
		}
	case readiness >= outgoingLevel:
		quietest := ""
		for _, id := range members {
			if quietest == "" || b.readinessIn(id, circle) < b.readinessIn(quietest, circle) {
				quietest = id
			}
		}
		ways = append(ways, b.oneAtTable(quietest, drawInIntent, "warm", "Draw in ")...)
	}
	return ways
}

func (b *Town) oneAtTable(id, intent, tone, label string) []DialogueChoice {
	var lines []DialogueChoice
	for _, q := range tableQuestions {
		line := q.Line
		line.Intent, line.Tone, line.To = intent, tone, id
		lines = append(lines, DialogueChoice{Line: line, Words: label + b.theWho(b.Entities[id].Name) + ": “" + q.Words + "”"})
	}
	return lines
}

// askOneAtTable puts a table question to one person. They answer for
// themselves: nobody else at the table answers first, and an introverted
// person still says when nothing comes to mind, so the asker never meets
// silence. Someone drawn in by name is pleased to be included.
func (b *Town) askOneAtTable(view Observation, line SpeechLine) (spatialEffect, *actionFailure) {
	var question DialogueChoice
	for _, q := range tableQuestions {
		if q.Line.Topic == line.Topic {
			question = q
		}
	}
	listening, err := b.Observe(view.Scope, line.To)
	if err != nil {
		return spatialEffect{}, b.targetUnavailable()
	}
	x := b.answer(view.ObserverID, listening, question)
	x.Statement = SpeechLine{Topic: tableTopic, Intent: line.Intent}
	if line.Intent == drawInIntent {
		// Answering in front of the table counts as speaking up. A quiet word doesn't.
		members := b.tableMembers(view)
		x.SpokeUp = b.spokeUp(line.To, append(members, view.ObserverID), x.Reply != b.noMemoryReply(question.Line.Topic))
	}
	name := b.Entities[line.To].Name
	message := b.quietAskMessage(name, x.Words, x.Reply)
	if line.Intent == drawInIntent {
		message = b.drawInMessage(name, capitalized(name)+", "+b.lowerOpening(x.Words), x.Reply)
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: line.To, Dialogue: x},
		message: message, entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

func capitalized(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// lowerOpening lower-cases the first letter of words that now follow
// something else, unless they open with "I" or with someone's name: “To be
// plain with you, Lina Rossi introduced herself to me.”
func (b *Town) lowerOpening(words string) string {
	if words == "I" || strings.HasPrefix(words, "I ") || strings.HasPrefix(words, "I'") || strings.HasPrefix(words, "I’") {
		return words
	}
	for _, e := range b.Entities {
		if e.Kind == Actor && e.Name != "" && b.isPersonName(e.Name) && strings.HasPrefix(words, e.Name) {
			return words
		}
	}
	return lowerFirst(words)
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

func (b *Town) listeningToCircle(id string, event Event) bool {
	until := b.Entities[id].ListeningThrough
	if until == 0 || until < event.Tick {
		return false
	}
	return b.besideSpeaker(id, event.ActorID) && b.besideSpeaker(id, event.Payload.Target)
}

// A free chat can open out to the neighbours. A call or a visit
// specifically meant for one person keeps its intended listener.
func (b *Town) residentGroup(scope Scope, speaker, listener string, tick int64) spatialEffect {
	e := b.Entities[speaker]
	if e.Outgoing == 0 || !b.chance("table/way/"+speaker, uint64(tick), noticeOutOf, int64(e.Careful+b.readiness(speaker))) {
		return spatialEffect{}
	}
	return b.groupOpening(scope, speaker, listener, tick)
}

// A group formed in its own right has no private chat to widen.
func (b *Town) groupOpening(scope Scope, speaker, listener string, tick int64) spatialEffect {
	e := b.Entities[speaker]
	if e.Outgoing == 0 || b.famished(speaker) || b.famished(listener) || b.recentConversation(speaker, listener, tick) || b.recentConversation(listener, speaker, tick) {
		return spatialEffect{}
	}
	view, err := b.Observe(scope, speaker)
	if err != nil || !view.hasTarget(listener) {
		return spatialEffect{}
	}
	members := b.tableMembers(view)
	if len(members) < 2 {
		return spatialEffect{}
	}
	ways := b.tableWays(speaker, members)
	if len(ways) == 0 {
		return spatialEffect{}
	}
	line := ways[seededSample(b.Seed, "table/pick/"+speaker, uint64(tick))%uint64(len(ways))].Line
	// Start with something the speaker has a reason to ask about.
	// A direct invitation, private word or interruption keeps its subject.
	if line.Intent == "ask" || line.Intent == "wait_gap" {
		line.Topic = b.groupSubject(speaker, listener, line.Topic)
	}
	switch line.Intent {
	case "ask", helpIntent, mindIntent, "joke", "listen_circle", "wait_gap", askQuietlyIntent, drawInIntent, cutInIntent:
		if talk, fail := b.askTable(view, line); fail == nil {
			if publicQuestion(talk.payload.Dialogue) || line.Intent == "joke" {
				if b.groupResting(speaker, members, tick) {
					return spatialEffect{}
				}
				prev := maps.Clone(e.GroupTalked)
				if prev == nil {
					prev = make(map[string]int64)
				}
				for _, who := range members {
					prev[who] = tick
				}
				talk.entity.GroupTalked = prev
			}
			answer := talk.payload.Target
			if answer == "" || answer != b.playerID() && !b.residentBusy(answer, tick) && !b.famished(answer) {
				return talk
			}
		}
	}
	return spatialEffect{}
}

// Only a new voice can open up a pair's recent conversation. They must
// know someone present, and both neighbours must still be free to talk.
func (b *Town) openNearbyGroup(scope Scope, id string, paused []string, tick int64) spatialEffect {
	for _, other := range paused {
		for _, who := range slices.Sorted(maps.Keys(b.Entities[other].SmallTalked)) {
			last := b.Entities[other].SmallTalked[who]
			// The pair spoke more recently than either spoke with the newcomer.
			if who == id || last <= max(b.Entities[id].SmallTalked[other], b.Entities[id].SmallTalked[who]) || tick-last >= b.smallTalkGap(other, who, tick) || !b.besideSpeaker(id, who) ||
				!b.chatWithinReach(scope, id, who, "", tick) || b.avoids(id, who) {
				continue
			}
			view, err := b.sightOf(scope, id)
			if err != nil || !view.hasTarget(who) {
				continue
			}
			talk := b.residentGroup(scope, id, other, tick)
			if publicQuestion(talk.payload.Dialogue) && b.chatWithinReach(scope, id, talk.payload.Target, "", tick) && !b.avoids(id, talk.payload.Target) {
				return talk
			}
			return spatialEffect{}
		}
	}
	return spatialEffect{}
}

func publicQuestion(x Exchange) bool {
	if x.Statement.Topic != tableTopic || x.Lost || x.Words == "" {
		return false
	}
	switch x.Statement.Intent {
	case askTableIntent, drawInIntent, cutInIntent:
		return true
	}
	return false
}

// Remember who heard a public question separately from private chats.
// Only the speaker needs to store the pair. Check both directions.
func (b *Town) groupResting(id string, members []string, tick int64) bool {
	for _, who := range members {
		last := max(b.Entities[id].GroupTalked[who], b.Entities[who].GroupTalked[id])
		if last > 0 && tick-last < b.smallTalkGap(id, who, tick) {
			return true
		}
	}
	return false
}

// Pick from the speaker's own experience, without reading anyone else's
// notebook to discover whether they have an answer.
func (b *Town) groupSubject(speaker, listener, topic string) string {
	if topic != "sounds" && topic != "hearsay" {
		return topic
	}
	for _, fact := range b.Notebooks[speaker] {
		if topic == "sounds" && fact.Action == ActionListen || topic == "hearsay" && fact.Reported != 0 {
			return topic
		}
	}
	if b.hasNewsWorthTelling(speaker, listener) {
		return "news"
	}
	return "conversation"
}

// Street regulars have their own daily turn, outside the private
// small-talk loop. They can open a public conversation wherever they
// meet two free neighbours, even standing up on their way home.
func (b *Town) regularGroup(scope Scope, id string, tick int64) spatialEffect {
	if !b.chance("smalltalk/start/"+id, uint64(tick), 1000, int64(b.smallTalkChance(id))) || !b.freeForGroup(id, tick) {
		return spatialEffect{}
	}
	view, err := b.sightOf(scope, id)
	if err != nil {
		return spatialEffect{}
	}
	first := ""
	for _, who := range b.residentIDs() {
		if !b.besideSpeaker(id, who) || !view.hasTarget(who) || !b.talkSpot(id, who) || !b.freeForGroup(who, tick) || b.avoids(id, who) {
			continue
		}
		if first == "" {
			first = who
			continue
		}
		talk := b.groupOpening(scope, id, first, tick)
		answer := talk.payload.Target
		if publicQuestion(talk.payload.Dialogue) && answer != b.playerID() && b.freeForGroup(answer, tick) && b.talkSpot(id, answer) && !b.avoids(id, answer) {
			return talk
		}
		break
	}
	return spatialEffect{}
}

func (b *Town) freeForGroup(id string, tick int64) bool {
	e := b.Entities[id]
	return e.PausedUntil <= tick && b.freeForService(id) && !b.onShiftHere(id) && !b.inBout(id) && !b.famished(id)
}
