// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"
)

// Asking what's wrong (owner, 23 December 2026; docs/plans/follow-ups.md,
// "Faces that lead somewhere"). Someone who saw a face asks about it while the
// feeling lasts: what's wrong, or for a smile, what's put them in a good mood.
// The answer comes from the real cause, the latest kept memory with that
// feeling, if they're willing to tell it; the same for townsfolk and the player.
const askWrongIntent = "ask_wrong"

var wrongIDs = []string{"words-wrong_ask", "words-wrong_ask_glad", "words-wrong_keep", "words-wrong_glad_keep", "words-wrong_none",
	"words-wrong_shamed", "words-wrong_glad_none", "words-wrong_quarrel", "words-wrong_lie", "words-wrong_help", "words-wrong_wed",
	"words-wrong_drawn", "words-wrong_death", "words-wrong_who", "words-wrong_glad_who", "words-face_glance", "words-face_glance_glad"}

// wrongFresh is how long after seeing a face someone may still ask about it.
const wrongFresh = 3 * 60

// wrongTarget is the d20 target for telling what's behind a feeling.
const wrongTarget = 11

// shownFeeling is the feeling someone's face shows now, if any.
func shownFeeling(e SpatialEntity) string {
	switch {
	case e.Embarrassed > 0:
		return feelEmbarrassed
	case e.Irritated > 0:
		return feelIrritated
	case e.Pleased > 0:
		return feelPleased
	}
	return ""
}

// sawFaceOf reports whether the speaker saw the listener's face lately.
func (b *Town) sawFaceOf(speaker, listener string) bool {
	return slices.ContainsFunc(b.Notebooks[speaker], func(n NotebookEntry) bool {
		return n.Action == SightExpression && n.Subject == listener && n.Tick >= b.now-wrongFresh && n.Tick <= b.now
	})
}

// canAskWrong reports whether the speaker can ask the listener about their face.
func (b *Town) canAskWrong(speaker, listener string) bool {
	return speaker != listener && b.Entities[listener].aware() && shownFeeling(b.Entities[listener]) != "" &&
		b.sawFaceOf(speaker, listener) && !b.actedToday(speaker, "wrong", listener, b.now)
}

func (b *Town) wrongWords(list, key, fallback, name string) string {
	said := fallback
	if b.hasWordList(list) {
		said = b.fillSlots("{~"+list+"}", key)
	}
	return strings.ReplaceAll(said, "{name}", name)
}

// wrongLines is the question, if the speaker saw this listener's face.
func (b *Town) wrongLines(speaker, listener string) []DialogueChoice {
	if !b.canAskWrong(speaker, listener) {
		return nil
	}
	return []DialogueChoice{{Line: SpeechLine{Intent: askWrongIntent, Topic: listener, Tone: "plain"}, Words: b.wrongAsk(speaker, listener)}}
}

func (b *Town) wrongAsk(speaker, listener string) string {
	key := "wrong/ask/" + speaker + "/" + listener + "/" + strconv.FormatInt(b.now, 10)
	if shownFeeling(b.Entities[listener]) == feelPleased {
		return b.wrongWords("wrong_ask_glad", key, "What's put you in such a good mood?", "")
	}
	return b.wrongWords("wrong_ask", key, "Is something the matter?", "")
}

// wrongCause is the kept memory behind the feeling someone shows, if any.
func (b *Town) wrongCause(id string) (KeptMemory, bool) {
	e := b.Entities[id]
	feeling := shownFeeling(e)
	var best KeptMemory
	found := false
	for _, k := range e.Kept {
		if k.Feeling == feeling && k.Tick <= b.now && k.Tick >= b.now-minutesPerDay && (!found || k.Tick > best.Tick) {
			best, found = k, true
		}
	}
	return best, found
}

// tellsWhatsWrong is whether they open up to the one asking: warmer and more
// outgoing people tell more, and more to someone they like and trust.
func (b *Town) tellsWhatsWrong(listener, speaker string) bool {
	if b.distrusts(listener, speaker) {
		return false
	}
	e := b.Entities[listener]
	return b.check("wrong/tell/"+listener+"/"+speaker, uint64(b.now), wrongTarget,
		modifier(e.Warm), modifier(e.Outgoing), e.Affection[speaker]/3, e.Trust[speaker])
}

// wrongReply is the answer: the cause told, or kept back.
func (b *Town) wrongReply(listener, speaker string) string {
	key := "wrong/reply/" + listener + "/" + strconv.FormatInt(b.now, 10)
	glad := shownFeeling(b.Entities[listener]) == feelPleased
	if !b.tellsWhatsWrong(listener, speaker) {
		if glad {
			return b.wrongWords("wrong_glad_keep", key, "Oh, nothing much.", "")
		}
		return b.wrongWords("wrong_keep", key, "It's nothing. I'm fine.", "")
	}
	cause, ok := b.wrongCause(listener)
	if !ok || cause.About == "" || cause.About == speaker && cause.Kind != memoryHelp && cause.Kind != memoryWed {
		switch {
		case glad:
			return b.wrongWords("wrong_glad_none", key, "Just a good day, that's all.", "")
		case b.Entities[listener].Embarrassed > 0:
			return b.wrongWords("wrong_shamed", key, "I made a fool of myself earlier. Let's leave it.", "")
		}
		return b.wrongWords("wrong_none", key, "Oh, just one of those days.", "")
	}
	name := b.Entities[cause.About].Name
	if cause.About == speaker {
		name = "you"
	}
	switch cause.Kind {
	case memoryQuarel:
		return b.wrongWords("wrong_quarrel", key, "I had words with {name}. It's still with me.", name)
	case memoryLie:
		return b.wrongWords("wrong_lie", key, "{name} told me something that wasn't true.", name)
	case memoryHelp:
		return b.wrongWords("wrong_help", key, "{name} did me a good turn, that's all.", name)
	case memoryWed:
		return b.wrongWords("wrong_wed", key, "I'm married! {name} and me.", name)
	case memoryDrawIn:
		return b.wrongWords("wrong_drawn", key, "{name} brought me into the talk earlier. It was nice.", name)
	case memoryDeath:
		return b.wrongWords("wrong_death", key, "It's {name}. I keep thinking about them.", name)
	}
	if glad {
		return b.wrongWords("wrong_glad_who", key, "It's {name}, really.", name)
	}
	return b.wrongWords("wrong_who", key, "It's {name}. Let's leave it at that.", name)
}

// noteAskedWrong marks the question asked today, for townsfolk and the player.
func (b *Town) noteAskedWrong(event Event) {
	if event.Kind != "actors_conversed" || event.Payload.Dialogue.Statement.Intent != askWrongIntent {
		return
	}
	e := b.Entities[event.ActorID]
	if e.Kind != Actor || b.Entities[event.Payload.Target].Kind != Actor {
		return
	}
	e.ActedOn = withActToday(e.ActedOn, "wrong/"+event.Payload.Target, townDay(event.Tick))
	b.Entities[event.ActorID] = e
}

// askWrongTurn is a townsperson asking someone they're fond of about the face
// they saw.
func (b *Town) askWrongTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if !b.townsfolkCanAct(id, tick, planned) {
		return planned
	}
	e := b.Entities[id]
	day := uint64(townDay(tick))
	for _, other := range b.besideFor(id, tick) {
		if e.Affection[other] < fondLevel || !b.knowsForTalk(id, other) || !b.canAskWrong(id, other) ||
			!b.chance("wrong/turn/"+id+"/"+other, day, townsfolkActOutOf, int64(e.Affection[other]+modifier(e.Warm))) {
			continue
		}
		x := Exchange{Statement: SpeechLine{Intent: askWrongIntent, Topic: other, Tone: "plain"}, Words: b.wrongAsk(id, other)}
		if other != b.playerID() {
			x.Reply = b.wrongReply(other, id)
		}
		return b.socialEffect(id, other, x)
	}
	return planned
}

// A clue to the cause, now and then (owner, 23 December 2026): someone whose
// feeling comes from a person close by, and in sight, keeps glancing at them.
// It holds for an hour at a time, so it isn't told afresh each turn.
const (
	faceClueReach = 5 // Squares away the one behind a feeling may be.
	faceClueOutOf = 3 // A face comes with its clue one hour in this many.
)

func (b *Town) faceClue(id string, at CellPosition, seen func(CellPosition) bool) string {
	cause, ok := b.wrongCause(id)
	if !ok || cause.About == "" || cause.About == id || b.Entities[cause.About].Kind != Actor {
		return ""
	}
	pos, err := b.PositionOf(cause.About)
	if err != nil || pos.FloorID != at.FloorID || manhattanDistance(pos, at) > faceClueReach || !seen(pos) ||
		!b.chance("face/clue/"+id+"/"+cause.About, uint64(b.now/60), faceClueOutOf, 1) {
		return ""
	}
	key := "face/clue/" + id + "/" + strconv.FormatInt(b.now/60, 10)
	if cause.Feeling == feelPleased {
		return b.wrongWords("face_glance_glad", key, "They keep looking over at {name}.", b.Entities[cause.About].Name)
	}
	return b.wrongWords("face_glance", key, "They keep glancing at {name}.", b.Entities[cause.About].Name)
}
