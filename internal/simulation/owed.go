// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Follow-ups owed (owner, 24 December 2026: "if a line eludes to follow up
// therer needs to be", then "give them real follow-ups"). Some lines in a
// talk promise something later: the rest of a story, an answer kept back, why
// someone ran off, a visit, looking in on someone grieving, yes or no to
// going out, coming back for a ware at the price haggled, gossip that
// wouldn't be told in company. When one is said, it's kept as owed by the one
// who said it to the other, for a while. Within that while:
//   - the one who owes it brings it up when they next talk; a townsperson
//     goes out to find the other to do it (seek.go), or to the shop for a
//     ware (outings.go);
//   - the one it's owed to may ask after it ("You never finished that
//     story."), and the one who owes it answers it then;
//   - either way it's settled in one exchange, with what it leads to: the
//     story's end, the answer, the reason, the visit, a lift in a grieving
//     person's mood, a trip out together, the price, the gossip (true, as
//     all gossip is).
// Past its while it lapses. The same for the player and the townsfolk, on
// either side: the player's menu offers what they owe and what they're owed.

// Owed is something someone said they'd come back to with another.
type Owed struct {
	With        string
	Kind        string
	Key         string            // What its lines are seeded on.
	Keep        map[string]string `json:",omitempty"` // Words kept from the talk: the ware, the one gossiped about.
	From, Until int64             // The ticks it can be settled between.
}

const (
	owedTale    = "tale"    // The rest of a story.
	owedFlirt   = "flirt"   // An answer to a flirt's question, kept back.
	owedExplain = "explain" // Why they rushed off.
	owedVisit   = "visit"   // Coming by, as promised at parting.
	owedCheckIn = "checkin" // Looking in on someone grieving.
	owedPlan    = "plan"    // Yes or no to going out, once thought over.
	owedHaggle  = "haggle"  // Coming back for a ware at the price haggled.
	owedGossip  = "gossip"  // What they'd tell about someone, another day.

	owedTopic       = "loop/owed/"        // Bringing it up: "loop/owed/tale".
	owedRemindTopic = "loop/owed-remind/" // Asking after it.
	owedAnswerTopic = "loop/owed-answer/" // The player's yes or no to a plan brought up.
	owedThread      = "owed-plan"         // The player's thread, to answer one.
)

// OwedYesLine is the player's yes to a plan someone came back to: what the
// talk opens on, when someone comes back to something with them.
var OwedYesLine = SpeechLine{Topic: owedAnswerTopic + "yes", Intent: "personal", Tone: "plain"}

var owedKinds = []string{owedTale, owedFlirt, owedExplain, owedVisit, owedCheckIn, owedPlan, owedHaggle, owedGossip}

// owedWindow is when each can be settled, in minutes from when it was said:
// from, until. A plan put off is for now or a day or so; a visit, for
// another day.
var owedWindow = map[string][2]int64{
	owedTale:    {60, 7 * minutesPerDay},
	owedFlirt:   {60, 5 * minutesPerDay},
	owedExplain: {60, 4 * minutesPerDay},
	owedVisit:   {6 * 60, 5 * minutesPerDay},
	owedCheckIn: {3 * 60, 3 * minutesPerDay},
	owedPlan:    {10, 2 * minutesPerDay},
	owedHaggle:  {30, 3 * minutesPerDay},
	owedGossip:  {60, 7 * minutesPerDay},
}

// owedYesNo are the kinds whose answer is yes or no.
func owedYesNo(kind string) bool { return kind == owedPlan || kind == owedHaggle }

// owedSeek are the kinds a townsperson goes out to find the other for.
func owedSeek(kind string) bool { return kind != owedPlan && kind != owedHaggle }

// laterOdds: a line that leaves something owed is one in this many, where
// the talk could say one (the others finish there and then), each person
// their own.
var laterOdds = seededNumber{"later odds", 2, 4}

// saysLater reports whether this turn's line, said by id, is one that
// leaves something owed, by the seed.
func (b *Town) saysLater(id string, l *TalkLoop, move string) bool {
	return seededSample(b.Seed, "later/"+l.Key+"/"+move, uint64(l.Turn))%uint64(b.numberOf(id, laterOdds)) == 0
}

// owedListIDs are the follow-ups' word lists, and the lines that leave one
// owed, for laterPhraseIDs.
func owedListIDs() []string {
	ids := []string{"words-flirt_recall", "words-tale_end_later", "words-tale_end_later_back", "words-flirt_ask_later", "words-gossip_ask_later", "words-bye_closes_later", "words-comfort_end_later", "words-plan_closes_later", "words-haggle_end_later"}
	for _, kind := range owedKinds {
		parts := []string{"", "_back", "_remind", "_remind_back"}
		if owedYesNo(kind) {
			parts = []string{"", "_remind", "_remind_yes", "_remind_no"}
			if kind == owedPlan {
				parts = append(parts, "_yes", "_no")
			} else {
				parts = append(parts, "_back")
			}
		}
		for _, p := range parts {
			ids = append(ids, "words-owed_"+kind+p)
		}
	}
	return ids
}

// owe keeps something id said they'd come back to with other, in place of
// any of the same kind already owed them.
func (b *Town) owe(id, other, kind, key string, keep map[string]string) {
	e := b.Entities[id]
	w := owedWindow[kind]
	next := slices.DeleteFunc(slices.Clone(e.Owing), func(o Owed) bool { return o.Until < b.now || o.With == other && o.Kind == kind })
	kept := maps.Clone(keep)
	maps.DeleteFunc(kept, func(k, _ string) bool { return strings.HasPrefix(k, "!") && strings.Contains(k, "/") }) // Not what was said in that talk (saidMark).
	next = append(next, Owed{With: other, Kind: kind, Key: key, Keep: kept, From: b.now + w[0], Until: b.now + w[1]})
	e.Owing = next
	b.Entities[id] = e
}

// owedTo is what id owes other and can settle now, if anything.
func (b *Town) owedTo(id, other string) (Owed, bool) {
	for _, o := range b.Entities[id].Owing {
		if o.With == other && o.From <= b.now && b.now <= o.Until && b.owedFits(id, o) {
			return o, true
		}
	}
	return Owed{}, false
}

// owedFits reports whether it can still be settled as things stand: an
// answer to a flirt only while they could still fancy each other; a ware
// only in its shop.
func (b *Town) owedFits(id string, o Owed) bool {
	switch o.Kind {
	case owedFlirt:
		return b.canFancy(id, o.With) || b.Entities[id].Partner == o.With
	case owedHaggle:
		return b.Entities[id].Placement.Cell.FloorID == o.Keep["!shop"] && b.Entities[o.With].Placement.Cell.FloorID == o.Keep["!shop"]
	case owedGossip:
		who := o.Keep["!who"]
		return who != "" && b.Entities[who].Kind == Actor
	}
	return true
}

// settle takes away what id owed other of this kind.
func (b *Town) settle(id, other, kind string) {
	e := b.Entities[id]
	next := slices.DeleteFunc(slices.Clone(e.Owing), func(o Owed) bool { return o.With == other && o.Kind == kind })
	if len(next) == 0 {
		next = nil
	}
	e.Owing = next
	b.Entities[id] = e
}

// owedDue is someone this townsperson owes a follow-up they'd go out to
// find them for, settled now if they found them, or "".
func (b *Town) owedDue(id string) string {
	for _, o := range b.Entities[id].Owing {
		if t := b.Entities[o.With]; owedSeek(o.Kind) && o.From <= b.now && b.now <= o.Until && !t.Dead && !t.Gone && t.Kind == Actor && b.owedFits(id, o) {
			return o.With
		}
	}
	return ""
}

// owedShop is the shop this townsperson means to go back to for a ware
// they said they'd think over, or "".
func (b *Town) owedShop(id string) string {
	for _, o := range b.Entities[id].Owing {
		if o.Kind == owedHaggle && o.From <= b.now && b.now <= o.Until {
			return o.Keep["!shop"]
		}
	}
	return ""
}

// owedHaggleAt is a ware this townsperson said they'd think over at this
// shop, to take up now they're back.
func (b *Town) owedHaggleAt(id, shop string) (Owed, bool) {
	for _, o := range b.Entities[id].Owing {
		if o.Kind == owedHaggle && o.Keep["!shop"] == shop && o.From <= b.now && b.now <= o.Until {
			return o, true
		}
	}
	return Owed{}, false
}

// owedWords is a follow-up's line, seeded on what's owed. Gossip told later
// is the true thing it would have said then, after a few words to bring it
// back.
func (b *Town) owedWords(o Owed, part string, turn int) string {
	keep := maps.Clone(o.Keep)
	if keep == nil {
		keep = map[string]string{}
	}
	if cue := keep["!question"]; cue != "" && o.Kind == owedFlirt && (part == "" || part == "_remind_back") && b.hasWordList("flirt_recall") {
		reply := b.loopAnswer(cue, "flirt_ask_warm", o.Key, turn, keep)
		return fillVars(b.loopWords("flirt_recall", o.Key, turn, keep), map[string]string{"question": cue, "answer": reply})
	}
	words := b.loopWords("owed_"+o.Kind+part, o.Key, turn, keep)
	if o.Kind == owedGossip && (part == "" || part == "_remind_back") {
		words += " " + b.loopWords("gossip_dish_"+o.Keep[gossipFactKey], o.Key, turn, keep)
	}
	return words
}

// owedChoices are id's follow-ups with other: what they owe them to bring
// up, what other owes them to ask after, and, for the player, the answer to
// a plan someone brought up.
func (b *Town) owedChoices(id, other string) []DialogueChoice {
	var choices []DialogueChoice
	if t := b.Entities[id].Thread; id == b.playerID() && t != nil && t.Kind == owedThread && t.With == other && b.now-t.At <= threadFresh {
		o := Owed{Kind: owedPlan, Key: t.Key, Keep: t.Keep}
		return []DialogueChoice{
			{Line: SpeechLine{Topic: owedAnswerTopic + "yes", Intent: "personal", Tone: "plain"}, Words: b.owedWords(o, "_yes", 1)},
			{Line: SpeechLine{Topic: owedAnswerTopic + "no", Intent: "personal", Tone: "plain"}, Words: b.owedWords(o, "_no", 1)},
		}
	}
	if o, ok := b.owedTo(id, other); ok {
		choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: owedTopic + o.Kind, Intent: "personal", Tone: "plain"}, Words: b.owedWords(o, "", 0)})
	}
	if o, ok := b.owedTo(other, id); ok {
		choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: owedRemindTopic + o.Kind, Intent: "personal", Tone: "plain"}, Words: b.owedWords(o, "_remind", 0)})
	}
	return choices
}

// owedLine reports whether a line is a follow-up's.
func owedLine(line SpeechLine) bool {
	return strings.HasPrefix(line.Topic, owedTopic) || strings.HasPrefix(line.Topic, owedRemindTopic) || strings.HasPrefix(line.Topic, owedAnswerTopic)
}

// owedAct is the act a follow-up goes under in the player's menu.
func owedAct(line SpeechLine) string {
	if strings.HasPrefix(line.Topic, owedAnswerTopic) {
		return "answer"
	}
	if strings.HasPrefix(line.Topic, owedRemindTopic) {
		return "ask"
	}
	switch strings.TrimPrefix(line.Topic, owedTopic) {
	case owedVisit:
		return "greet"
	case owedCheckIn:
		return "ask"
	case owedPlan:
		return "invite"
	case owedHaggle:
		return "chat"
	}
	return "tell" // The rest of a story, an answer, a reason, gossip.
}

// owedTalk is a follow-up said: brought up, asked after, or, for the player,
// a plan answered. Townsfolk answer there and then; the player answers a
// plan by their own choice, and anything else as they like.
func (b *Town) owedTalk(id, other string, c DialogueChoice) spatialEffect {
	topic := c.Line.Topic
	me := b.playerID()
	switch {
	case strings.HasPrefix(topic, owedAnswerTopic):
		e := b.Entities[id]
		t := e.Thread
		if t == nil || t.Kind != owedThread || t.With != other {
			return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
		}
		e.Thread = nil
		b.Entities[id] = e
		if strings.HasSuffix(topic, "yes") && b.freeForTrip(id) && b.freeForTrip(other) {
			b.arrangeTrip(other, id, "time", b.now) // Off they go (shared_trip.go).
		}
		effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
		effect.entity = b.Entities[id]
		return effect
	case strings.HasPrefix(topic, owedRemindTopic):
		o, ok := b.owedTo(other, id)
		if !ok {
			return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
		}
		x := Exchange{Statement: c.Line, Words: b.owedWords(o, "_remind", 0)}
		if other != me { // The player answers in their own words: what they owe is on their menu.
			yes := true
			part := "_remind_back"
			if owedYesNo(o.Kind) {
				yes = b.owedYes(other, id, o)
				part = "_remind_no"
				if yes {
					part = "_remind_yes"
				}
			}
			x.Reply = b.owedWords(o, part, 0)
			b.settleOwed(other, id, o, yes)
		}
		effect := b.socialEffect(id, other, x)
		effect.entity = b.Entities[id]
		return effect
	}
	o, ok := b.owedTo(id, other)
	if !ok {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	x := Exchange{Statement: c.Line, Words: b.owedWords(o, "", 0)}
	switch {
	case other == me && o.Kind == owedPlan:
		p := b.Entities[me] // The player answers yes or no.
		p.Thread = &TalkThread{With: id, Kind: owedThread, Step: "owed", Key: o.Key, Keep: maps.Clone(o.Keep), At: b.now}
		b.Entities[me] = p
		b.settle(id, other, o.Kind)
	case other == me:
		b.settleOwed(id, other, o, true) // Said: the player answers as they like.
	default:
		yes := true
		part := "_back"
		if o.Kind == owedPlan {
			yes = b.owedYes(other, id, o)
			part = "_no"
			if yes {
				part = "_yes"
			}
		}
		x.Reply = b.owedWords(o, part, 0)
		b.settleOwed(id, other, o, yes)
	}
	effect := b.socialEffect(id, other, x)
	effect.entity = b.Entities[id]
	return effect
}

// owedYes is whether a plan or a ware is taken up after all: a check on the
// one deciding's nature, and for a plan whether both are free to go.
func (b *Town) owedYes(id, other string, o Owed) bool {
	if o.Kind == owedPlan && (!b.freeForTrip(id) || !b.freeForTrip(other)) {
		return false
	}
	return b.check("owed/"+o.Kind+"/"+o.Key, uint64(b.now), threadTarget, modifier(b.Entities[id].Warm), -modifier(b.Entities[id].Careful))
}

// settleOwed is what settling it leads to, and its taking away. owing is
// the one who owed it.
func (b *Town) settleOwed(owing, owed string, o Owed, yes bool) {
	b.settle(owing, owed, o.Kind)
	switch o.Kind {
	case owedTale, owedExplain:
		b.warmTo(owed, owing) // A story finished, a rush explained.
	case owedFlirt:
		b.growClose(owed, owing, townDay(b.now)) // A little more drawn, both ways (courtship.go).
		b.growClose(owing, owed, townDay(b.now))
	case owedVisit:
		b.warmTo(owed, owing)
		b.warmTo(owing, owed)
	case owedCheckIn:
		b.warmTo(owed, owing)
		e := b.Entities[owed] // Looked in on, as promised: their mood lifts a step.
		e.Mood = min(maxMood, e.Mood+1)
		e.MoodFade = 0
		if e.Mood != 0 {
			e.MoodFade = b.moodStepFor(owed, e.Mood)
		}
		b.Entities[owed] = e
	case owedPlan:
		if yes && b.freeForTrip(owing) && b.freeForTrip(owed) {
			b.arrangeTrip(owed, owing, "time", b.now) // Off they go (shared_trip.go).
		}
	case owedHaggle:
		off, _ := strconv.Atoi(o.Keep["!off"])
		if yes && off >= haggleOff {
			e := b.Entities[owing] // The price stands, for today (shops.go).
			e.Haggled = &Haggled{Shop: o.Keep["!shop"], Ware: o.Keep["haggle_ware"], Day: townDay(b.now), Off: off}
			b.Entities[owing] = e
		}
	case owedGossip:
		b.warmTo(owed, owing) // Shared confidences.
		b.warmTo(owing, owed)
		if who := o.Keep["!who"]; who != "" && b.Entities[owing].Affection[who] == 0 {
			b.coolTo(owed, who)
		}
	}
}

// owedPriority is a follow-up among someone's choices, which a townsperson
// takes before anything else.
func owedPriority(choices []DialogueChoice) (DialogueChoice, bool) {
	i := slices.IndexFunc(choices, func(c DialogueChoice) bool {
		return strings.HasPrefix(c.Line.Topic, owedTopic) || strings.HasPrefix(c.Line.Topic, owedRemindTopic)
	})
	if i < 0 {
		return DialogueChoice{}, false
	}
	return choices[i], true
}

func validOwing(b *Town, id string, owes []Owed) error {
	for _, o := range owes {
		if _, ok := b.Entities[o.With]; !ok || o.With == id || !slices.Contains(owedKinds, o.Kind) || o.Key == "" || o.From > o.Until || o.From < 0 {
			return fmt.Errorf("invalid follow-up owed by %q", id)
		}
	}
	return nil
}
