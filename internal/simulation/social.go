// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

func (b *Town) socialLine(id, other, key string) string {
	text := b.lineAt("social-"+key, "", map[string]string{"who": b.theName(other)}, wordMoment{person: id, key: other, tick: b.now})
	// Old saves keep the original listening lines in their word lists.
	// Correct them after picking a line, without changing the saved list.
	if key == "listen-in" || key == "listening" {
		text = strings.Replace(text, "the words at the table", "what the others are saying", 1)
		text = strings.Replace(text, "at the table", "nearby", 1)
	}
	return text
}

func (b *Town) socialChoice(id, other, topic, intent string) DialogueChoice {
	return DialogueChoice{Line: SpeechLine{Intent: intent, Topic: topic, Tone: "plain"}, Words: b.socialLine(id, other, topic)}
}

func (b *Town) socialChoices(id, other string) []DialogueChoice {
	if b.Phrases["social-shake"] == "" {
		return nil
	}
	choices := b.answerOffers(id, other)
	choices = append(choices, b.walkChoices(id, other)...) // walk_together.go
	choices = append(choices, b.teachingChoices(id, other)...)
	if b.bossReview(id, other) {
		choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: "review", Intent: "personal", Tone: "plain"}, Words: b.jobLine(id, "review", nil)})
	}
	if b.serving(id, other) {
		choices = append(choices, DialogueChoice{Line: SpeechLine{Intent: "personal", Topic: "serve", Tone: "plain"}, Words: b.servingLine(id, "serve")})
	}
	if r := b.Entities[id].Record; r.Mistake != "" && r.Mistake != other && townDay(r.SawAt) == townDay(b.now) {
		choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: "work-slip", Intent: "personal", Tone: "plain"}, Words: b.jobLine(id, "saw", map[string]string{"who": b.theName(r.Mistake)})})
	}
	if !b.greetedNow(id, other) { // talk_acts.go
		choices = append(choices, b.socialChoice(id, other, "shake", "personal"))
		if b.knowsGreeting(id, other) {
			choices = append(choices, b.socialChoice(id, other, "salute", "personal"))
		}
	}
	if w := b.weddingToTell(id, other); w != nil {
		words := b.lineAt("social-wed-news", "", map[string]string{"one": capitalized(b.theName(w.A)), "other": b.theName(w.Z)}, wordMoment{person: id, key: other, tick: b.now})
		choices = append(choices, DialogueChoice{Line: SpeechLine{Intent: "personal", Topic: "wed-news"}, Words: words})
	}
	choices = append(choices, b.tellingChoices(id, other)...) // telling.go
	choices = append(choices, b.threadChoices(id, other)...)  // threads.go
	if c, ok := b.lookNowChoice(id, other); ok {
		choices = append(choices, c) // A change seen in them (look_back.go).
	}
	if c, ok := b.worryEndChoice(id, other); ok {
		choices = append([]DialogueChoice{c}, choices...) // How a worry ended (worry.go).
	}
	if c, ok := b.dishChoice(id, other); ok {
		choices = append(choices, c) // A meal they were seen eating (dish_back.go).
	}
	if c, ok := b.showTalkChoice(id, other); ok {
		choices = append(choices, c) // Tonight's show, both there to see it (show_talk.go).
	}
	if c, ok := b.lookBackChoice(id, other); ok {
		choices = append([]DialogueChoice{c}, choices...) // Asking whether it's better.
	}
	if c, ok := b.feelBackChoice(id, other); ok {
		choices = append([]DialogueChoice{c}, choices...) // Asking after them comes first (feel_back.go).
	}
	choices = append(b.feelAnswers(id, other), choices...)  // Answering when asked after.
	choices = append(b.dishAnswers(id, other), choices...)  // Answering about a meal (dish_back.go).
	choices = append(b.sorryAnswers(id, other), choices...) // Answering a sorry (loops.go).
	choices = append(b.owedChoices(id, other), choices...)  // What's owed between them, either way (owed.go).
	if l := b.Entities[id].Loop; l != nil && l.With == other {
		choices = append(b.loopChoices(id, other), choices...) // A loop under way comes first (loops.go).
	} else if other != b.playerID() || id == b.playerID() {
		choices = append(choices, b.loopChoices(id, other)...)
	} else if c, ok := b.sorryChoice(id, other); ok {
		choices = append(choices, c) // A townsperson may say sorry to the player.
	}
	choices = append(choices, b.bondChoices(id, other)...)
	choices = append(choices, b.jokeChoices(id, other)...)
	if c, ok := b.thankKindChoice(id, other); ok {
		choices = append(choices, c) // Thanks for a kindness (kindness.go).
	}
	if id != b.playerID() { // The player has these in their full menu (dialogue.go); townsfolk say them as social lines.
		choices = append(choices, b.viewLines(id, other)...)     // Agreeing with a view, or not (views.go).
		choices = append(choices, b.thankLines(id, other)...)    // Thanks for something told (thanks.go).
		choices = append(choices, b.breakageLines(id, other)...) // Sorry for a thing broken (broke_sorry.go).
	}
	choices = append(choices, b.nightTalkChoices(id, other)...) // A night out (night_talk.go).
	choices = append(choices, b.gangAsks(id, other)...)         // gang_talk.go
	choices = append(choices, b.bornAsks(id, other)...)         // Their age and birthday (born_talk.go).
	choices = append(choices, b.seenTells(id, other)...)        // Whom they saw where (seen_where.go).
	choices = append(choices, b.opinionAsks(id, other)...)      // What they make of a matter (opinions.go).
	feelings := b.feelTellChoices(id, other)                    // How they feel (feelings_told.go).
	if id != b.playerID() && len(feelings) > 0 {
		feelings = feelings[:1] // Townsfolk tell the feeling uppermost, and never only that they're all right.
		if feelings[0].Line.Topic == feelTellTopic+"fine" {
			feelings = nil
		}
	}
	choices = append(choices, feelings...)
	if c, ok := b.endTalkChoice(id, other); ok {
		choices = append(choices, c) // A goodbye (talk_acts.go).
	}
	return choices
}

func (b *Town) residentSocial(id, other string) (DialogueChoice, bool) {
	a := b.Entities[id]
	if !b.chance("personal/"+id+"/"+other, uint64(b.now), noticeOutOf, int64(a.Outgoing)) {
		return DialogueChoice{}, false
	}
	choices := notAboutWalking(b.socialChoices(id, other))
	choices = slices.DeleteFunc(choices, func(c DialogueChoice) bool { return c.Line.Intent == "bond" })
	if len(choices) == 0 {
		return DialogueChoice{}, false
	}
	if c, ok := owedPriority(choices); ok {
		return c, true // Something they said they'd come back to comes first (owed.go).
	}
	return choices[seededSample(b.Seed, "greeting/"+id+"/"+other, uint64(townDay(b.now)))%uint64(len(choices))], true
}

func (b *Town) socialEffect(id, other string, x Exchange) spatialEffect {
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: other, Dialogue: x}, message: b.dialogueMessage(x, b.Entities[other].Name), entityID: id, entity: b.Entities[id]}
}

func (b *Town) personalExchange(id, other string, c DialogueChoice) spatialEffect {
	switch c.Line.Intent { // A townsperson's agreeing or thanks, answered as the player's are (dialogue.go).
	case agreeViewIntent, disagreeViewIntent:
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words, Reply: b.viewReply(other, id, c.Line)})
	case brokeSorryIntent, brokePayIntent:
		x := b.breakageReply(id, other, c.Line)
		x.Words = c.Words
		return b.socialEffect(id, other, x)
	case thankIntent:
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words, Reply: b.thankReply(other)})
	}
	if strings.HasPrefix(c.Line.Topic, "teach/") || strings.HasPrefix(c.Line.Topic, "decline-lesson/") {
		return b.answerPupil(id, other, c)
	}
	if lessonTopic(c.Line.Topic) {
		return b.explain(id, other, c)
	}
	if strings.HasPrefix(c.Line.Topic, walkTopic) {
		return b.walkTalk(id, other, c)
	}
	if telling(c.Line.Topic) {
		return b.tellingExchange(id, other, c)
	}
	if loopLine(c.Line) {
		return b.loopTalk(id, other, c) // loops.go
	}
	if c.Line.Topic == "feel-back" {
		return b.feelBack(id, other, c) // feel_back.go
	}
	if c.Line.Topic == worryTopic {
		return b.worryEnd(id, other, c) // worry.go
	}
	if c.Line.Topic == dishTopic {
		return b.dishBack(id, other, c) // dish_back.go
	}
	if nightTalkLine(c.Line) {
		return b.nightTalk(id, other, c) // night_talk.go
	}
	if gangAskLine(c.Line) {
		return b.gangAsked(id, other, c) // gang_talk.go
	}
	if bornAskLine(c.Line) {
		return b.bornAsked(id, other, c) // born_talk.go
	}
	if seenLine(c.Line) {
		return b.seenTold(id, other, c) // seen_where.go
	}
	if opinionAskLine(c.Line) {
		return b.opinionAsked(id, other, c) // opinions.go
	}
	if feelTellLine(c.Line) {
		return b.feelTell(id, other, c) // feelings_told.go
	}
	if thankKindLine(c.Line) {
		return b.thankKind(id, other, c) // kindness.go
	}
	if c.Line.Topic == endTalkTopic {
		return b.endTalk(id, other, c) // talk_acts.go
	}
	if c.Line.Topic == showTalkTopic {
		return b.showTalk(id, other, c) // show_talk.go
	}
	if strings.HasPrefix(c.Line.Topic, dishReply) {
		return b.dishAnswer(id, other, c)
	}
	if c.Line.Topic == lookBackTopic {
		return b.lookBack(id, other, c) // look_back.go
	}
	if strings.HasPrefix(c.Line.Topic, lookNowTopic) {
		return b.lookNow(id, other, c)
	}
	if strings.HasPrefix(c.Line.Topic, feelReply) {
		return b.feelAnswer(id, other, c)
	}
	if threadTalkLine(c.Line) {
		return b.threadTalk(id, other, c) // threads.go
	}
	if c.Line.Topic == "review" {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words, Reply: b.reviewReply(id, other)})
	}
	if c.Line.Topic == "serve" {
		return b.serveTalk(id, other)
	}
	if c.Line.Intent == "answer_bond" {
		return b.answerOffer(id, other, c)
	}
	if c.Line.Intent == "bond" {
		if other == b.playerID() && !unilateral(c.Line.Topic) {
			switch c.Line.Topic {
			case "confess", "tell-date", "rumour-date", "challenge":
			default:
				return b.offer(id, other, c)
			}
		}
		return b.bondExchange(id, other, c)
	}
	if isJoke(c.Line) {
		return b.tellJoke(id, other, c)
	}
	x := Exchange{Statement: c.Line, Words: c.Words}
	if c.Line.Topic == "work-slip" {
		x.Reply = b.jobLine(other, "heard", nil)
		return b.socialEffect(id, other, x)
	}
	key := "salute-back"
	if c.Line.Topic == "wed-news" {
		key = "wed-heard"
	}
	if c.Line.Topic == "shake" {
		key = "wave"
		if !b.distrusts(other, id) && b.ToneReception(id, other, "gently") == "welcomed" {
			key = "hand"
			x.Gesture = b.socialLine(other, id, "grip")
		}
	}
	x.Reply = b.socialLine(other, id, key)
	return b.socialEffect(id, other, x)
}
