// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Tone changes delivery, never the intent's permission or its source.
var deliveries = []string{"gently", "bluntly", "teasing"}

func toneIDs() []string {
	ids := []string{"tone-welcomed", "tone-welcomed-low", "tone-bristled"}
	for _, tone := range deliveries {
		ids = append(ids, "tone-"+tone)
		for _, key := range []string{"check", "news", "help", "mind", "work"} {
			ids = append(ids, toneLines(tone, key)...)
		}
	}
	return ids
}

// Each delivery has several ways to ask the same thing.
func toneLines(tone, key string) []string {
	id := "tone-" + tone + "-" + key
	return []string{id, id + "-2", id + "-3"}
}

func toneTopic(line SpeechLine) string {
	switch line {
	case checkInQuestion:
		return "check"
	case NewsLine:
		return "news"
	case HelpLine:
		return "help"
	case WorkLine:
		return "work"
	case MindLine:
		return "mind"
	}
	return ""
}

func (b *Town) tonesFor(speaker, listener string) []string {
	if b.knowsForTalk(speaker, listener) && b.mourns(listener) == "" && (b.outgoingNow(speaker) >= traitMiddle || b.likes(speaker, listener)) {
		return deliveries
	}
	return deliveries[:2]
}

func (b *Town) toneChoice(speaker, listener string, line SpeechLine, tone string) DialogueChoice {
	m := wordMoment{person: speaker, tick: b.now, key: fmt.Sprintf("tone/%s/%s/%s/%d", tone, speaker, listener, townDay(b.now))}
	words := b.fragment(toneLines(tone, toneTopic(line)), m, nil)
	line.Tone = tone
	return DialogueChoice{Line: line, Group: b.phrase("tone-"+tone, ""), Words: words}
}

func (b *Town) toneChoices(speaker, listener string, choices []DialogueChoice) []DialogueChoice {
	for _, c := range choices {
		if toneTopic(c.Line) == "" {
			continue
		}
		for _, tone := range b.tonesFor(speaker, listener) {
			if next := b.toneChoice(speaker, listener, c.Line, tone); next.Words != "" {
				choices = append(choices, next)
			}
		}
	}
	return choices
}

// ToneReception is the listener's reading of a delivery in this moment.
// It is available to later social rules, never a decision about consent.
func (b *Town) ToneReception(speaker, listener, tone string) string {
	return b.toneReception(speaker, listener, tone, 0)
}

// toneReception reads a delivery with the words' fit (careful_words.go) beside it.
func (b *Town) toneReception(speaker, listener, tone string, words int) string {
	a, e := b.Entities[speaker], b.Entities[listener]
	if speaker == listener || a.Kind != Actor || e.Kind != Actor {
		return ""
	}
	if day, fell := e.Rows[speaker]; fell && day == townDay(b.now) {
		return "bristled" // Fallen out today: no question is welcome (loops.go).
	}
	ease := e.Mood + e.Trust[speaker] - e.Irritated
	if b.likes(listener, speaker) {
		ease += e.Warm
	}
	if b.recognizes(listener, speaker) {
		ease += b.charmNow(a)
	}
	var fit, strain int
	switch tone {
	case "gently":
		fit, strain = e.Warm+e.Careful+maxOutgoing-a.Outgoing, e.Nerves
	case "bluntly":
		fit, strain = maxOutgoing-e.Warm+a.Outgoing, e.Careful+e.Nerves
	case "teasing":
		fit, strain = e.Outgoing+b.charmNow(a), e.Careful+e.Embarrassed
	default:
		return ""
	}
	// Draw against both sides. Both a miss and a welcome stay possible.
	yes, no := max(1, fit+ease+max(0, words)), max(1, strain-ease-min(0, words))
	if b.chance("delivery/"+speaker+"/"+listener, uint64(b.now), uint64(yes+no), int64(yes)) {
		return "welcomed"
	}
	return "bristled"
}

func (b *Town) deliver(effect *spatialEffect, c DialogueChoice) {
	speaker, listener := effect.entityID, effect.payload.Target
	x := &effect.payload.Dialogue
	if effect.kind != "actors_conversed" || x.TalkedOverBy != "" || x.Lost || x.CutIn != "" {
		return
	}
	_, reply := b.spokenLines(*x)
	x.Words, x.Reply = c.Words, reply
	x.Delivery = c.Line.Tone
	if !x.Open && reply != "" {
		fit := b.wordFit(listener, b.chosenWords(speaker, listener, c.Line, c.Words))
		if fit != 0 && Note != nil {
			Note(TraceNote{Kind: "words", Text: fmt.Sprintf("%s → %s: the words count %+d", b.Entities[speaker].Name, b.Entities[listener].Name, fit)})
		}
		x.Reception = b.toneReception(speaker, listener, x.Delivery, fit)
		gesture := "tone-" + x.Reception
		if x.Reception == "welcomed" && b.feelsLow(b.Entities[listener]) {
			gesture = "tone-welcomed-low" // Glad to be asked, but in no mood to beam (owner: "the best fit").
		}
		x.Gesture = b.lineAt(gesture, "", nil, wordMoment{person: listener, key: speaker, tick: b.now})
	}
	if x.AskedFor != "" { // Someone else answered first: say so, as chimeIn did.
		effect.message = b.askChimeMessage(speaker, x.AskedFor, listener, x.Words, x.Reply)
		return
	}
	effect.message = b.dialogueMessage(*x, b.Entities[listener].Name) + b.heldNote(*x, listener)
}

func (b *Town) speak(view Observation, listener string, line SpeechLine) (spatialEffect, *actionFailure) {
	if line.Intent == "answer_bond" || line.Intent == "bond" || line.Intent == "personal" || isJoke(line) {
		if b.canTalk(view, listener) && !b.famished(view.ObserverID) {
			for _, c := range b.socialChoices(view.ObserverID, listener) {
				if c.Line == line {
					return b.personalExchange(view.ObserverID, listener, c), nil
				}
			}
		}
		return spatialEffect{}, b.lineUnavailable()
	}
	if line.Intent == "remark" {
		if b.canTalk(view, listener) && !b.famished(view.ObserverID) {
			if c := b.asideFor(view.ObserverID, listener); c.Words != "" && line == c.Line {
				return b.sayAside(view.ObserverID, listener, c), nil
			}
		}
		return spatialEffect{}, b.lineUnavailable()
	}
	chosen := line.Words // Words chosen carefully (careful_words.go).
	line.Words = ""
	if !slices.Contains(deliveries, line.Tone) {
		if chosen != "" {
			return spatialEffect{}, b.lineUnavailable()
		}
		return b.speakPlain(view, listener, line)
	}
	if !b.canTalk(view, listener) || b.famished(view.ObserverID) || !slices.Contains(b.tonesFor(view.ObserverID, listener), line.Tone) {
		return spatialEffect{}, b.lineUnavailable()
	}
	for _, base := range []SpeechLine{checkInQuestion, NewsLine, HelpLine, MindLine, WorkLine} {
		c := b.toneChoice(view.ObserverID, listener, base, line.Tone)
		if c.Line == line && c.Words != "" && chosen != "" {
			shaped, ok := b.Careful(view.ObserverID, listener, SpeechLine{Topic: line.Topic, Intent: line.Intent, Tone: line.Tone, Source: line.Source, To: line.To, Words: chosen})
			if !ok {
				return spatialEffect{}, b.lineUnavailable()
			}
			c.Words = shaped.Line.Words
		}
		if c.Line == line && c.Words != "" {
			effect, failure := b.speakPlain(view, listener, base)
			if failure == nil {
				b.deliver(&effect, c)
			}
			return effect, failure
		}
	}
	return spatialEffect{}, b.lineUnavailable()
}

func (b *Town) residentDelivery(view Observation, listener string, effect *spatialEffect) {
	id := view.ObserverID
	e := b.Entities[id]
	tones := b.tonesFor(id, listener)
	weights := []int{e.Warm + maxOutgoing - e.Outgoing, e.Irritated + maxOutgoing - e.Warm, e.Outgoing}
	total := e.Careful // A plain question is always an option.
	for i := range tones {
		total += weights[i]
	}
	pick := int(seededSample(b.Seed, "delivery/pick/"+id+"/"+listener, uint64(b.now)) % uint64(max(1, total)))
	for i, tone := range tones {
		pick -= weights[i]
		if pick < 0 {
			if c := b.toneChoice(id, listener, checkInQuestion, tone); c.Words != "" {
				c.Words = b.carefulWords(id, listener, c)
				b.deliver(effect, c)
			}
			return
		}
	}
}
