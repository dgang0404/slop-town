// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"
)

var jokeStyles = []string{"pun", "tease", "dry", "silly", "dark", "reserved"}

// Personal draws stay stable across saves. An occasion uses a separate stream.
func (b *Town) rangeFor(key string, low, high int) int {
	return low + int(seededSample(b.Seed, key, 0)%uint64(high-low+1))
}
func (b *Town) humour(id string) string {
	return jokeStyles[b.rangeFor("humour/"+id, 0, len(jokeStyles)-1)]
}
func (b *Town) taste(id, style string) int {
	n := b.rangeFor("taste/"+id+"/"+style, 1, maxOutgoing)
	if b.humour(id) == "reserved" {
		return min(n, b.rangeFor("reserve/"+id, 1, introvertedLevel))
	}
	if style == b.humour(id) {
		return max(n, outgoingLevel)
	}
	return n
}
func (b *Town) solemn(id string) bool {
	return b.funeralOn(b.now) && b.Entities[id].Placement.Cell.FloorID == b.funeralPlace()
}
func (b *Town) jokeChoices(id, other string) []DialogueChoice {
	if b.solemn(id) || b.solemn(other) {
		return nil
	}
	style := b.humour(id)
	a := b.Entities[id]
	roll := uint64(townDay(b.now))
	if a.Comic == nil && style == "reserved" && !b.chance("joke/try/"+id, roll, noticeOutOf, int64(a.Charm+a.Outgoing)) {
		return nil
	}
	alt := jokeStyles[seededSample(b.Seed, "joke/alt/"+id, roll)%uint64(len(jokeStyles)-1)]
	if b.weatherAt(b.now) == "rain" {
		alt = "rain"
	}
	if style == "reserved" {
		style = alt
	}
	if b.isChild(id) { // Jokes about funerals and debts sit oddly with the young.
		if style == "dark" {
			style = "silly"
		}
		if alt == "dark" {
			alt = "silly"
		}
	}
	choices := []DialogueChoice{b.socialChoice(id, other, style, "joke")}
	if alt != style && b.chance("joke/extra/"+id, roll, maxOutgoing, int64(a.Curious)) {
		choices = append(choices, b.socialChoice(id, other, alt, "joke"))
	}
	if style == "dry" || style == "silly" || style == "pun" {
		era := b.Era
		if era != eraHistorical && era != eraFuture {
			era = eraPresent
		}
		topic := "jest-" + era
		if style == "pun" {
			topic = "verse"
		}
		choices = append(choices, b.socialChoice(id, other, topic, "joke"))
	}
	if m := a.Comic; m != nil && m.Tick < b.now {
		topic := m.Kind
		if shared := b.Entities[other].Comic; shared != nil && shared.Sequence == m.Sequence {
			if topic == "spilled" {
				topic = "callback"
			} else {
				topic = "zero"
			}
		}
		choices = append(choices, b.socialChoice(id, other, topic, "joke"))
	}
	choices = append(choices, b.inJokeChoice(id, other)...)
	choices = append(choices, b.drinkJokes(id, other, choices)...) // drunk_humour.go
	return append(choices, b.teaseChoices(id, other)...)
}
func (b *Town) amused(id, teller, style string, tick int64) bool {
	a := b.Entities[id]
	familiar, weighed := 0, 0
	if b.knowsForTalk(id, teller) {
		familiar = b.rangeFor("familiar/laugh/"+id, 1, introvertedLevel)
	}
	if b.distrusts(id, teller) || b.mourns(id) != "" {
		weighed = -a.Careful
	}
	// A check of how well it's told, by how much they like that sort of joke.
	return b.check("laugh/"+id+"/"+teller+"/"+style, uint64(tick), b.rangeFor("laugh/target/"+id, 11, 14)+modifier(a.Nerves),
		b.taste(id, style)-traitMiddle, a.Mood, modifier(b.charmNow(b.Entities[teller])), familiar, weighed, b.drinkHumour(id, teller, style)) // drunk_humour.go
}
func (b *Town) tellJoke(id, other string, c DialogueChoice) spatialEffect {
	outcome, gesture := "flat", "blank"
	if b.amused(other, id, b.jokeStyle(c.Line, other), b.now) {
		outcome, gesture = "laugh", "grin"
	} else if c.Line.Topic == "tease" || c.Line.Intent == teaseIntent {
		outcome = "sting"
	}
	x := Exchange{Statement: c.Line, Words: c.Words, Reply: b.socialLine(other, id, outcome), Gesture: b.socialLine(other, id, gesture), Delivery: outcome}
	return b.socialEffect(id, other, x)
}
func (b *Town) laughWeight(id string) int {
	if b.humour(id) == "reserved" {
		return b.rangeFor("rare/"+id, 2, maxFeeling)
	}
	return 1
}
func (b *Town) rememberJoke(e Event) {
	a, z, x := e.ActorID, e.Payload.Target, e.Payload.Dialogue
	if !isJoke(x.Statement) {
		return
	}
	if x.Statement.Topic == inJokeTopic {
		b.spendInJoke(a, z) // Brought back once, it's spent.
	} else if x.Delivery == "laugh" && x.Statement.Topic != "zero" && x.Statement.Topic != "callback" {
		b.keepInJoke(a, z, e.Tick)
		b.keepInJoke(z, a, e.Tick)
	}
	switch x.Delivery {
	case "laugh":
		if x.Statement.Topic == "zero" || x.Statement.Topic == "callback" || x.Statement.Topic == inJokeTopic {
			b.trustMore(z, a)
			b.warmTo(a, z)
		}
		for range b.laughWeight(z) {
			b.warmTo(z, a)
		}
	case "sting":
		b.coolTo(z, a)
		b.drunkSting(a, z, e.Tick) // drunk_humour.go
	}
}
func (b *Town) jokeReactions(e Event) []reaction {
	a, z := e.ActorID, e.Payload.Target
	switch e.Payload.Dialogue.Delivery {
	case "laugh":
		return []reaction{{who: z, about: a, feeling: feelPleased, steps: 1}, {who: a, about: z, feeling: feelPleased, steps: b.laughWeight(z), ownLine: true}}
	case "sting":
		return []reaction{{who: z, about: a, feeling: feelIrritated, steps: b.rangeFor("sting/"+z, 1, maxFeeling)}, {who: a, about: z, feeling: feelEmbarrassed, steps: 1, ownLine: true}}
	}
	return []reaction{{who: a, about: z, feeling: feelEmbarrassed, steps: b.rangeFor("flop/"+a, 1, maxFeeling), ownLine: true}}
}

// Both witnesses must remember the same event for a private callback.
type ComicMoment struct {
	Sequence       uint64
	Tick           int64
	Kind, Reaction string
}

func (b *Town) comicWitnesses(e Event) {
	kind := ""
	switch {
	case e.Kind == "item_dropped" && !e.Payload.Quiet && b.Entities[e.Payload.Target].DropSound != "":
		kind = "spilled"
	case e.Payload.Euchre != nil && e.Payload.Euchre.Phase == "over" && min(e.Payload.Euchre.Score[0], e.Payload.Euchre.Score[1]) == 0:
		kind = "shutout"
	default:
		return
	}
	if b.Phrases["social-snort"] == "" {
		return
	}
	for _, id := range b.sortedActors() {
		a := b.Entities[id]
		if !a.aware() || id == e.ActorID || !b.amused(id, e.ActorID, "silly", e.Tick) {
			continue
		}
		view, err := b.sightOf(e.Scope, id)
		if err != nil || !view.hasTarget(e.ActorID) {
			continue
		}
		m := &ComicMoment{Sequence: e.Sequence, Tick: e.Tick, Kind: kind}
		if kind == "spilled" || b.solemn(id) {
			m.Reaction = "contain"
			if b.chance("suppress/"+id, e.Sequence, uint64(maxOutgoing+a.Careful+a.Nerves), int64(b.taste(id, "silly")+a.Outgoing)) {
				m.Reaction = "escape"
				for _, w := range b.sortedActors() {
					v, err := b.sightOf(e.Scope, w)
					if err == nil && b.Entities[w].aware() && v.hasTarget(id) && b.withinEarshot(w, a.Placement.Cell, conversationReach) {
						b.appendSighting(w, NotebookEntry{Action: SightExpression, Expression: "snort", Tick: e.Tick, SourceSequence: e.Sequence, Subject: id})
					}
				}
			}
		}
		a.Comic = m
		b.Entities[id] = a
		if m.Reaction == "" {
			b.react(reaction{who: id, about: e.ActorID, feeling: feelPleased, steps: b.laughWeight(id)})
		}
	}
}

// Teasing as an act (docs/plans/rich-talk.md, step 5: joke and tease as acts
// about a topic). Under Joke or tease…, anyone can tease someone they know about
// what they know of them: their work ("Still at the Corner Shop? They'll be
// putting your name over the door."), or the rain, when it rains. The
// general tease from a teasing sense of humour sits here too. A tease lands
// by the listener's taste for teasing, as a joke does by theirs, and falls
// flat as a sting.
//
// In-jokes as follow-ups. A joke or tease that lands is kept in mind by both,
// at each one's own pace (followUpDays). On a later day either may bring it
// back ("I still laugh about the other day, you know."); it lands by the
// listener's own favourite sort of humour, and brings the two a step closer,
// as a callback does. Brought back once, it's spent.

const (
	teaseIntent  = "tease"
	followInJoke = "injoke"
	inJokeTopic  = "injoke"
)

var teaseIDs = []string{"words-tease_work", "words-tease_rain", "words-in_joke"}

func (b *Town) humourWords(list, key, fallback string, slots map[string]string) string {
	said := fallback
	if b.hasWordList(list) {
		said = b.fillSlots("{~"+list+"}", key)
	}
	for k, v := range slots {
		said = strings.ReplaceAll(said, "{"+k+"}", v)
	}
	return said
}

// teaseChoices are the teases someone could make to this listener.
func (b *Town) teaseChoices(id, other string) []DialogueChoice {
	if b.solemn(id) || b.solemn(other) || b.mourns(other) != "" || !b.knowsForTalk(id, other) && !b.tipsy(id) {
		return nil // A drinker teases even those they barely know (drunk_humour.go).
	}
	key := "tease/" + id + "/" + other + "/" + strconv.FormatInt(townDay(b.now), 10)
	var out []DialogueChoice
	if z := b.workplaceOf(other); z != nil && z != b.workplaceOf(id) {
		place := b.placeName(z.FloorID)
		out = append(out, DialogueChoice{Line: SpeechLine{Intent: teaseIntent, Topic: "tease-work", Tone: "plain"},
			Words: b.humourWords("tease_work", key+"/work", "Still at {place}? They'll be putting your name over the door.", map[string]string{"place": place})})
	}
	if b.weatherAt(b.now) == "rain" {
		out = append(out, DialogueChoice{Line: SpeechLine{Intent: teaseIntent, Topic: "tease-rain", Tone: "plain"},
			Words: b.humourWords("tease_rain", key+"/rain", "Did you swim here?", nil)})
	}
	return out
}

// inJokeChoice is an in-joke this speaker shares with the listener, to bring back.
func (b *Town) inJokeChoice(id, other string) []DialogueChoice {
	if !b.hasInJoke(id, other) || b.solemn(id) || b.solemn(other) {
		return nil
	}
	words := b.humourWords("in_joke", "injoke/"+id+"/"+strconv.FormatInt(b.now, 10), "I still laugh about the other day, you know.", nil)
	return []DialogueChoice{{Line: SpeechLine{Intent: "joke", Topic: inJokeTopic, Tone: "plain"}, Words: words}}
}

func (b *Town) hasInJoke(id, other string) bool {
	for _, f := range b.Entities[id].FollowUps {
		if f.Kind == followInJoke && f.With == other && townDay(f.Since) < townDay(b.now) && b.followUpLive(id, f) {
			return true
		}
	}
	return false
}

func (b *Town) keepInJoke(id, other string, tick int64) {
	e := b.Entities[id]
	e.FollowUps = append(slices.DeleteFunc(slices.Clone(e.FollowUps), func(f FollowUp) bool {
		return f.Kind == followInJoke && f.With == other || !b.followUpLive(id, f)
	}), FollowUp{With: other, About: other, Kind: followInJoke, Since: tick})
	if len(e.FollowUps) > followUpsMost {
		e.FollowUps = e.FollowUps[len(e.FollowUps)-followUpsMost:]
	}
	b.Entities[id] = e
}

func (b *Town) spendInJoke(id, other string) {
	for _, pair := range [][2]string{{id, other}, {other, id}} {
		e := b.Entities[pair[0]]
		e.FollowUps = slices.DeleteFunc(slices.Clone(e.FollowUps), func(f FollowUp) bool { return f.Kind == followInJoke && f.With == pair[1] })
		b.Entities[pair[0]] = e
	}
}

// jokeStyle is the sort of humour a line is, for how it lands.
func (b *Town) jokeStyle(line SpeechLine, listener string) string {
	switch {
	case line.Intent == teaseIntent:
		return "tease"
	case line.Topic == inJokeTopic:
		return b.humour(listener) // Their own favourite: shared, it lands easier.
	case line.Topic == "drink-joke":
		return "silly"
	}
	return line.Topic
}

func isJoke(line SpeechLine) bool { return line.Intent == "joke" || line.Intent == teaseIntent }
