// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Thanks for a kindness (docs/plans/rich-talk.md, the acts): not only for
// something told today (thanks.go), but for a hand at work, a gift, or
// comfort. The one helped keeps the latest kindness the other did them, and
// under Thank… may thank them for it, today or the next day: “Thanks for
// the hand earlier.” Thanked, it's spent; being thanked pleases the other
// and warms them to the speaker. The same for the player and the townsfolk.

const (
	kindHand    = "hand"    // A hand at their work (lend_a_hand.go).
	kindGift    = "gift"    // A gift given them (shop_needs.go).
	kindComfort = "comfort" // Comfort when they were low or grieving (ways.go, loops.go, feelings_told.go).

	thankKindTopic = "thank-kind/" // And the kindness.
	kindJustNow    = 15            // Minutes within which a kindness was "just now", in the same talk.
)

var kindnessIDs = []string{"words-thank_hand", "words-thank_gift", "words-thank_comfort", "words-thank_hand_back", "words-thank_gift_back", "words-thank_comfort_back", "kind-earlier", "kind-yesterday", "kind-now"}

// kindnessDone keeps, on the one helped, the kindness the other did them.
func (b *Town) kindnessDone(helped, by, kind string, tick int64) {
	if helped == by || b.Entities[helped].Kind != Actor || b.Entities[by].Kind != Actor {
		return
	}
	b.changeBond(helped, by, func(r *Bond) { r.Kindness, r.KindAt = kind, tick })
}

// kindToThank is a kindness this one may thank the other for: done today or
// yesterday, and not thanked yet.
func (b *Town) kindToThank(id, other string) (string, int64, bool) {
	r := b.Entities[id].Bonds[other]
	if r.Kindness == "" || townDay(r.KindAt) < townDay(b.now)-1 || r.KindAt > b.now {
		return "", 0, false
	}
	return r.Kindness, r.KindAt, true
}

// thankKindChoice is Thank… for a kindness, if there's one.
func (b *Town) thankKindChoice(id, other string) (DialogueChoice, bool) {
	kind, at, ok := b.kindToThank(id, other)
	if !ok || !b.hasWordList("thank_"+kind) {
		return DialogueChoice{}, false
	}
	when := b.phrase("kind-earlier", "earlier")
	if b.now-at <= kindJustNow {
		when = b.phrase("kind-now", "just now") // In the same talk.
	}
	if townDay(at) < townDay(b.now) {
		when = b.phrase("kind-yesterday", "yesterday")
	}
	words := fillVars(b.pickWord("thank_"+kind, fmt.Sprintf("%s/%s/%d", id, other, at)), map[string]string{"when": when})
	return DialogueChoice{Line: SpeechLine{Topic: thankKindTopic + kind, Intent: "personal", Tone: "warm"}, Words: words}, true
}

func thankKindLine(line SpeechLine) bool {
	return len(line.Topic) > len(thankKindTopic) && line.Topic[:len(thankKindTopic)] == thankKindTopic
}

// thankKind is the thanks and the answer, in the other's own words.
func (b *Town) thankKind(id, other string, c DialogueChoice) spatialEffect {
	kind := c.Line.Topic[len(thankKindTopic):]
	x := Exchange{Statement: c.Line, Words: c.Words}
	for _, list := range []string{"thank_" + kind + "_back", "free_thanks_back"} {
		if b.hasWordList(list) {
			x.Reply = b.pickWord(list, fmt.Sprintf("%s/%s/%d", other, id, b.now))
			break
		}
	}
	return b.socialEffect(id, other, x)
}

// noteThankKind: the kindness is spent, and the one thanked is pleased.
func (b *Town) noteThankKind(event Event) {
	x := event.Payload.Dialogue
	if !thankKindLine(x.Statement) {
		return
	}
	id, other := event.ActorID, event.Payload.Target
	b.changeBond(id, other, func(r *Bond) { r.Kindness, r.KindAt = "", 0 })
	person := b.Entities[other]
	if person.Kind != Actor {
		return
	}
	feel(&person.Pleased, &person.PleasedFade, &person.Embarrassed, &person.EmbarrassedFade, b.pleasedStepFor(other), FeltPleased, FeltMorePleased, FeltEased)
	b.Entities[other] = person
	b.warmTo(other, id)
}
