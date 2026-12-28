// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// Telling someone you're trans, or gender fluid (docs/plans/relationships.md; owner, 20
// December 2026: "they should tell you themselves").
//
//   - It comes only from the person themselves. Nobody notices, guesses or
//     hints, and no line anywhere says whether anyone could tell.
//   - They tell someone they trust, with nobody else near enough to hear.
//     How much trust that takes is each person's own, by seed and nature, and
//     some never say it.
//   - Whoever they tell takes it kindly, in their own words, and it's kept
//     between the two: no notebook holds it, so it can't become news.
//   - The player can tell someone they know in the same way, or never do.
const (
	tellSelf       = "tell-self"
	tellSelfThanks = "tell-self-thanks"
)

// TellThanksLine answers someone who has just told the player.
var TellThanksLine = SpeechLine{Intent: "personal", Topic: tellSelfThanks, Tone: "plain"}

var tellingPhraseIDs = []string{"tell-self-open", "tell-self-plain", "tell-self-after", "tell-self-reply", "tell-self-thanks"}

func telling(topic string) bool { return topic == tellSelf || topic == tellSelfThanks }

// hasThisToTell reports whether someone is trans or gender fluid, by their
// saved identity.
func (b *Town) hasThisToTell(id string) bool {
	e := b.Entities[id]
	return e.Kind == Actor && e.IdentityPhrase != "" && (strings.HasPrefix(e.Identity, "trans") || e.Identity == "gender fluid person") && !b.isChild(id)
}

// alreadyKnows reports whether other was told, or is family or a partner from
// before the game began, who has long known.
func (b *Town) alreadyKnows(id, other string) bool {
	e := b.Entities[id]
	bond := e.Bonds[other]
	switch {
	case bond.ToldSelf > 0:
		return true
	case e.Partner == other:
		return bond.Since == 0 // They met before the game.
	case id == b.playerID() || other == b.playerID():
		h := b.Home // A cousin is family. Someone who only lets a room isn't.
		return b.related(id, other) || h != nil && h.Reason == "cousin" && (h.Host == id || h.Host == other)
	}
	return b.related(id, other) || b.isFamily(id, other)
}

// outOfEarshot reports whether nobody but these two could hear them talk.
func (b *Town) outOfEarshot(id, other string) bool {
	for _, who := range b.sortedActors() {
		if who == id || who == other || !b.Entities[who].aware() {
			continue
		}
		for _, speaker := range []string{id, other} {
			if b.withinEarshot(who, b.Entities[speaker].Placement.Cell, conversationReach) {
				return false
			}
		}
	}
	return true
}

// couldTell is what a telling always needs, whoever chooses it.
func (b *Town) couldTell(id, other string) bool {
	return id != other && b.hasThisToTell(id) && b.Entities[other].aware() && b.Entities[other].Kind == Actor && !b.isChild(other) && !b.alreadyKnows(id, other)
}

// trustsWithThis reports whether id trusts other enough, by their own measure:
// less for an outgoing person, more for a private one. Some never would.
func (b *Town) trustsWithThis(id, other string) bool {
	if b.rangeFor("tell-self/never/"+id, 0, 5) == 0 {
		return false
	}
	e := b.Entities[id]
	need := b.rangeFor("tell-self/trust/"+id, 1, 6) - modifier(e.Outgoing)
	if b.holds(id, valuePrivacy) {
		need += b.rangeFor("tell-self/private/"+id, 1, 3)
	}
	bond := e.Bonds[other]
	return b.likes(id, other) && !bond.AtOdds && !bond.Estranged && e.Trust[other] >= min(max(need, 1), maxAffection)
}

// tellingChoices are the player's: to tell someone they know, and to answer
// someone who told them today. Townsfolk choose in tellingTurn.
func (b *Town) tellingChoices(id, other string) []DialogueChoice {
	if id != b.playerID() {
		return nil
	}
	var choices []DialogueChoice
	if bond := b.Entities[other].Bonds[id]; bond.ToldSelf > 0 && !bond.ToldHeard && townDay(bond.ToldSelf) == townDay(b.now) {
		choices = append(choices, DialogueChoice{Line: TellThanksLine, Words: b.tellingLine(id, other, "thanks", "Thank you for telling me.")})
	}
	if b.couldTell(id, other) && b.knowsForTalk(id, other) && b.outOfEarshot(id, other) {
		choices = append(choices, b.tellingChoice(id, other))
	}
	return choices
}

func (b *Town) tellingChoice(id, other string) DialogueChoice {
	how := []string{"open", "plain", "after"}[b.rangeFor("tell-self/how/"+id+"/"+other, 0, 2)] // Each telling in its own way.
	return DialogueChoice{Line: SpeechLine{Intent: "personal", Topic: tellSelf, Tone: "plain"}, Words: b.tellingLine(id, other, how, "I'm {identity}.")}
}

func (b *Town) tellingLine(id, other, key, fallback string) string {
	return b.lineAt("tell-self-"+key, fallback, map[string]string{"identity": b.Entities[id].IdentityPhrase}, wordMoment{person: id, key: other, tick: b.now})
}

func (b *Town) tellingExchange(id, other string, c DialogueChoice) spatialEffect {
	x := Exchange{Statement: c.Line, Words: c.Words}
	if c.Line.Topic == tellSelf && other != b.playerID() { // The player answers for themselves.
		x.Reply = b.tellingLine(other, id, "reply", "Thank you for telling me.")
	}
	return b.socialEffect(id, other, x)
}

// tellingTurn is a townsperson's chance to say it: once a day to someone they
// trust, at a quiet moment beside them.
func (b *Town) tellingTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || id == b.playerID() || !b.hasThisToTell(id) {
		return planned
	}
	e := b.Entities[id]
	if !e.aware() || e.HeldUntil > 0 || e.PausedUntil > tick || b.residentBusy(id, tick) || b.onShift(id) || b.famished(id) {
		return planned
	}
	for _, other := range b.sortedActors() {
		if !inReach(e.Placement.Cell, b.Entities[other].Placement.Cell) || !b.couldTell(id, other) || !b.trustsWithThis(id, other) ||
			b.Entities[other].HeldUntil > 0 || b.residentBusy(other, tick) ||
			!b.chance("tell-self/today/"+id+"/"+other, uint64(townDay(tick)), noticeOutOf, int64(e.Outgoing)) || !b.outOfEarshot(id, other) {
			continue
		}
		return b.tellingExchange(id, other, b.tellingChoice(id, other))
	}
	return planned
}

// applyTelling keeps who was told, and brings the two a little closer.
func (b *Town) applyTelling(e Event) {
	x, id, other := e.Payload.Dialogue, e.ActorID, e.Payload.Target
	if x.Statement.Intent != "personal" {
		return
	}
	switch x.Statement.Topic {
	case tellSelf:
		b.changeBond(id, other, func(r *Bond) { r.ToldSelf, r.ToldHeard = max(e.Tick, 1), x.Reply != "" })
		b.trustMore(other, id)
		b.warmTo(other, id)
		if x.Reply != "" {
			b.warmTo(id, other)
		}
	case tellSelfThanks:
		b.changeBond(other, id, func(r *Bond) { r.ToldHeard = true })
		b.trustMore(other, id)
		b.warmTo(other, id)
	}
}

// tellingReactions: being heard kindly is a relief.
func (b *Town) tellingReactions(e Event) []reaction {
	x := e.Payload.Dialogue
	switch {
	case x.Statement.Topic == tellSelfThanks:
		return []reaction{{who: e.Payload.Target, about: e.ActorID, feeling: feelPleased, steps: 1}}
	case x.Reply != "":
		return []reaction{{who: e.ActorID, about: e.Payload.Target, feeling: feelPleased, steps: 1}}
	}
	return nil
}
