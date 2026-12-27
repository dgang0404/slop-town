// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strconv"
	"strings"
)

// Asking someone's age and birthday (owner, 27 December 2026: townsfolk "need
// to tell you their birthday and age, you don't just know"). Neither shows on
// anyone. Asked by someone they know, a grown-up says, or would rather not:
// always if they distrust whoever's asking, and by their nature if the two
// aren't friends yet. What they've said is remembered, and comes back on
// looking at them closely. The Creep Sheet tells it without asking. The
// townsfolk ask each other by the same rules. Where someone likes to go best
// (favourite_places.go) is asked and told in the same way.
const (
	bornAskTopic = "born-ask/" // And what's asked: age or birthday.
	bornToldAge  = "age"
	bornToldDay  = "birthday"
	bornToldFond = "favourite"
	bornWont     = "wont"
	bornSays     = 8 // What asking has to beat, when the two aren't friends.
)

var bornIDs = []string{"words-born_ask_age", "words-born_ask_birthday", "words-born_age", "words-born_birthday", "words-born_birthday_today", "words-born_wont", "words-born_ask_favourite", "words-born_favourite", "words-born_favourite_wont", "born-known-favourite", "born-known-age", "born-known-birthday", "born-known-both"}

func bornAskLine(line SpeechLine) bool { return strings.HasPrefix(line.Topic, bornAskTopic) }

// bornAsks are the questions, for what they haven't said and weren't asked
// today.
func (b *Town) bornAsks(id, other string) []DialogueChoice {
	if other == b.playerID() || !b.knowsForTalk(id, other) || b.isFamily(id, other) || b.isChild(id) || b.isChild(other) {
		return nil
	}
	r := b.Entities[id].Bonds[other]
	if r.BornAsked == townDay(b.now) {
		return nil
	}
	var out []DialogueChoice
	key := fmt.Sprintf("%s/%s/%d", id, other, townDay(b.now))
	for _, what := range []string{bornToldAge, bornToldDay, bornToldFond} {
		if (what == bornToldAge && r.KnowsAge) || (what == bornToldDay && r.KnowsBirthday) || (what == bornToldFond && (r.KnowsFavourite || b.favouritePlace(other) == "")) || !b.hasWordList("born_ask_"+what) {
			continue
		}
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: bornAskTopic + what, Intent: "personal", Tone: "curious"}, Words: b.pickWord("born_ask_"+what, key)})
	}
	return out
}

// bornAsked is the question and what they say to it.
func (b *Town) bornAsked(id, other string, c DialogueChoice) spatialEffect {
	what := strings.TrimPrefix(c.Line.Topic, bornAskTopic)
	x := Exchange{Statement: c.Line, Words: c.Words, Delivery: what}
	list := "born_" + what
	born, ok := b.Birthday(other)
	switch them := b.Entities[other]; {
	case !ok && what != bornToldFond || b.distrusts(other, id),
		!b.likes(other, id) && !b.check("born/"+other+"/"+id+"/"+what, uint64(townDay(b.now)), bornSays, modifier(them.Outgoing), modifier(them.Warm)):
		x.Delivery, list = bornWont, "born_wont"
		if what == bornToldFond {
			list = "born_favourite_wont"
		}
	case what == bornToldDay && b.aboutYou(other, b.now).Today:
		list = "born_birthday_today"
	}
	x.Reply = capitalize(fillVars(b.pickWord(list, fmt.Sprintf("%s/%s/%d", other, id, townDay(b.now))),
		map[string]string{"age": strconv.Itoa(b.Age(other, b.now)), "birthday": birthdayWords(born), "place": b.placeName(b.favouritePlace(other))}))
	return b.socialEffect(id, other, x)
}

func birthdayWords(d TownDate) string { return fmt.Sprintf("day %d of %s", d.Day, d.Season) }

// noteBorn keeps what was said, on whoever asked.
func (b *Town) noteBorn(event Event) {
	x := event.Payload.Dialogue
	if !bornAskLine(x.Statement) || x.Delivery == "" {
		return
	}
	b.changeBond(event.ActorID, event.Payload.Target, func(r *Bond) {
		switch x.Delivery {
		case bornToldAge:
			r.KnowsAge = true
		case bornToldDay:
			r.KnowsBirthday = true
		case bornToldFond:
			r.KnowsFavourite = true
		default:
			r.BornAsked = townDay(event.Tick)
		}
	})
}

// favouriteKnown is where someone has said they like to go, on a close look, or "".
func (b *Town) favouriteKnown(id, other string) string {
	place := b.favouritePlace(other)
	if place == "" || !b.Entities[id].Bonds[other].KnowsFavourite {
		return ""
	}
	return b.fillPhrase("born-known-favourite", "They like {place} best, they've told you.", map[string]string{"place": b.placeName(place)})
}

// bornKnown is what someone knows of another's age and birthday, on a close
// look at them, or "".
func (b *Town) bornKnown(id, other string) string {
	born, ok := b.Birthday(other)
	if !ok || id == other {
		return ""
	}
	r := b.Entities[id].Bonds[other]
	age, day := r.KnowsAge || b.isFamily(id, other), r.KnowsBirthday || b.isFamily(id, other)
	vars := map[string]string{"age": strconv.Itoa(b.Age(other, b.now)), "birthday": birthdayWords(born)}
	switch {
	case age && day:
		return b.fillPhrase("born-known-both", "You know their age, {age}, and their birthday, {birthday}.", vars)
	case age:
		return b.fillPhrase("born-known-age", "You know their age: {age}.", vars)
	case day:
		return b.fillPhrase("born-known-birthday", "You know their birthday: {birthday}.", vars)
	}
	return ""
}
