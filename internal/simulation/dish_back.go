// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// A dish coming back (docs/plans/follow-ups.md, part 4). Someone who saw
// another eat something may ask about it an hour or more later, that day or
// the next: "How was the fish pie?" The answer is true to the eater's own
// taste, seeded for each person and food, so they say the same of it every
// time. The one who asked closes it, minded to try it or to steer clear.
// The player asks and is asked the same way, and answers in their own words.

const (
	dishTopic   = "dish-back"
	dishReply   = "dish-back-reply/" // The player's answer: liked, or not.
	dishKind    = "dish"
	dishLikedIn = 4 // Of this many foods, all but one are to someone's taste.
)

// DishLikedLine is the player's answer, liked, offered first.
var DishLikedLine = SpeechLine{Topic: dishReply + "liked", Intent: "personal", Tone: "plain"}

var dishBackIDs = []string{"words-dish_back_ask", "words-dish_back_liked", "words-dish_back_not", "words-dish_back_try", "words-dish_back_steer"}

// likesFood is whether this food is to this person's taste: seeded, so it
// never changes.
func (b *Town) likesFood(id, food string) bool {
	return seededSample(b.Seed, "taste/"+id+"/"+food, 0)%dishLikedIn != 0
}

// dishSeen is the last meal this person saw the other eat, at least an hour
// ago, today or yesterday, and not yet asked about.
func (b *Town) dishSeen(id, other string) (NotebookEntry, bool) {
	entries := b.Notebooks[id]
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if townDay(e.Tick) < townDay(b.now)-1 {
			break
		}
		if e.Subject != other || e.Action != ActionEat || b.Entities[e.Target].Name == "" {
			continue
		}
		if b.now-e.Tick < feelBackAfter || b.Entities[id].DishAsked[other] > e.Tick {
			return NotebookEntry{}, false
		}
		return e, true
	}
	return NotebookEntry{}, false
}

func (b *Town) dishWords(id, other string, seen NotebookEntry) string {
	return strings.ReplaceAll(b.pickWord("dish_back_ask", fmt.Sprintf("dish/%s/%s/%d", id, other, seen.Tick)), "{food}", b.Entities[seen.Target].Name)
}

// dishChoice is asking about it.
func (b *Town) dishChoice(id, other string) (DialogueChoice, bool) {
	seen, ok := b.dishSeen(id, other)
	if !ok || b.Phrases[wordListPrefix+"dish_back_ask"] == "" || !b.knowsForTalk(id, other) {
		return DialogueChoice{}, false
	}
	return DialogueChoice{Line: SpeechLine{Topic: dishTopic, Intent: "personal", Tone: "plain"}, Words: b.dishWords(id, other, seen)}, true
}

// dishBack asks; a townsperson answers by their taste, the player chooses.
func (b *Town) dishBack(id, other string, c DialogueChoice) spatialEffect {
	seen, ok := b.dishSeen(id, other)
	if !ok {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	e := b.Entities[id]
	e.DishAsked = setDay(e.DishAsked, other, seen.Tick+1)
	b.Entities[id] = e
	key := fmt.Sprintf("dish/%s/%s/%d", id, other, seen.Tick)
	words := b.dishWords(id, other, seen)
	if other == b.playerID() {
		p := b.Entities[other]
		p.Thread = &TalkThread{With: id, Kind: dishKind, Step: dishKind, Key: key, At: b.now}
		b.Entities[other] = p
		effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words})
		effect.entity = e
		return effect
	}
	reply, close := "dish_back_not", "dish_back_steer"
	if b.likesFood(other, b.Entities[seen.Target].Name) {
		reply, close = "dish_back_liked", "dish_back_try"
	}
	effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words, Reply: b.pickWord(reply, key), ThreadOn: b.pickWord(close, key)})
	effect.entity = e
	return effect
}

// dishAnswers are the player's answers when asked about what they ate.
func (b *Town) dishAnswers(id, other string) []DialogueChoice {
	t := b.Entities[id].Thread
	if t == nil || t.Step != dishKind || t.With != other || b.now-t.At > threadFresh {
		return nil
	}
	return []DialogueChoice{
		{Line: DishLikedLine, Words: b.pickWord("dish_back_liked", t.Key)},
		{Line: SpeechLine{Topic: dishReply + "not", Intent: "personal", Tone: "plain"}, Words: b.pickWord("dish_back_not", t.Key)},
	}
}

// dishAnswer is the player's answer; the one who asked closes it.
func (b *Town) dishAnswer(id, other string, c DialogueChoice) spatialEffect {
	e := b.Entities[id]
	t := e.Thread
	if t == nil || t.Step != dishKind || t.With != other {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	how, _ := strings.CutPrefix(c.Line.Topic, dishReply)
	close := "dish_back_steer"
	if how == "liked" {
		close = "dish_back_try"
	}
	e.Thread = nil
	b.Entities[id] = e
	effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: b.pickWord("dish_back_"+how, t.Key), Reply: b.pickWord(close, t.Key)})
	effect.entity = e
	return effect
}

func dishLine(line SpeechLine) bool {
	return line.Topic == dishTopic || strings.HasPrefix(line.Topic, dishReply)
}

// validDishAsked checks the meals asked about: someone else's.
func validDishAsked(b *Town, id string, asked map[string]int64) error {
	for other, at := range asked {
		if _, ok := b.Entities[other]; !ok || other == id || at < 1 {
			return fmt.Errorf("invalid meal asked about by %q", id)
		}
	}
	return nil
}
