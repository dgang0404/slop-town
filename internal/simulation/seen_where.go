// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Who was seen where (owner, 24 December 2026: "yes, light notes"). Anyone in
// a shop, a café or any other place of business keeps a short note of the
// people they know whom they see there, and from when until when, and forgets
// it after a few days. Nobody notes a person at their own work, or on the
// street. The player keeps notes as everyone does, and a close look at
// somebody brings back where they were last seen.
//
// Told to someone who was there too, a note checks out, and each trusts the
// other's word a step more. Someone may say another place than the true one:
// the player if they choose, a townsperson on a day their denying side shows.
// Whoever saw that person elsewhere at the time knows it isn't so, and trusts
// the teller less; anyone else believes it, and may find it out later
// (lies_told.go). A true note never contradicts another: nobody is in two
// places at one look around.

// SeenNote is one person seen at one place.
type SeenNote struct {
	Whom, Place string
	From, Until int64
}

const (
	seenTopic    = "seen-where/" // And whom.
	falseTopic   = "seen-false/" // The same, with another place.
	seenSame     = "same"        // The listener saw them there too,
	seenOdd      = "odd"         // or somewhere else at that time,
	seenNew      = "new"         // or not at all.
	seenNoteMost = 12            // Notes someone keeps at once.
)

var seenKept = seededNumber{"seen where kept", 2, 4} // Days before a note is forgotten.

var seenIDs = []string{"words-seen_tell", "words-seen_same", "words-seen_odd", "words-seen_new", "seen-about", "seen-known", "seen-claim"}

func seenLine(line SpeechLine) bool {
	return strings.HasPrefix(line.Topic, seenTopic) || strings.HasPrefix(line.Topic, falseTopic)
}

// noteWhoIsWhere adds to everyone's notes, at each look around.
func (b *Town) noteWhoIsWhere(scope Scope, tick int64) {
	if tick%regularEvery != 0 {
		return
	}
	here := map[string][]string{}
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if floor := e.Placement.Cell.FloorID; e.aware() && !e.Dead && e.HeldUntil == 0 && floor != b.StreetID && b.businessOn(floor) != nil {
			here[floor] = append(here[floor], id)
		}
	}
	for i := range b.Businesses {
		floor := b.Businesses[i].FloorID
		for _, id := range here[floor] {
			var view sight
			for _, whom := range here[floor] {
				if whom == id || worksAt(&b.Businesses[i], whom) || !b.knowsForTalk(id, whom) || b.stillSeen(id, whom, floor, tick) {
					continue
				}
				if view.b == nil {
					var err error
					if view, err = b.sightOf(scope, id); err != nil {
						break
					}
				}
				if view.hasTarget(whom) {
					b.keepSeen(id, SeenNote{Whom: whom, Place: floor, From: tick, Until: tick})
				}
			}
		}
	}
}

// stillSeen lengthens a note from the last look around, if there is one.
func (b *Town) stillSeen(id, whom, place string, tick int64) bool {
	e := b.Entities[id]
	i := slices.IndexFunc(e.Seen, func(n SeenNote) bool {
		return n.Whom == whom && n.Place == place && n.Until == tick-regularEvery
	})
	if i < 0 {
		return false
	}
	e.Seen = slices.Clone(e.Seen)
	e.Seen[i].Until = tick
	b.Entities[id] = e
	return true
}

func (b *Town) keepSeen(id string, n SeenNote) {
	e := b.Entities[id]
	e.Seen = append(b.seenLately(id, n.Until), n)
	if len(e.Seen) > seenNoteMost {
		e.Seen = e.Seen[len(e.Seen)-seenNoteMost:]
	}
	b.Entities[id] = e
}

// seenLately are the notes not yet forgotten, oldest first, as a new list.
func (b *Town) seenLately(id string, tick int64) []SeenNote {
	kept := int64(b.numberOf(id, seenKept)) * minutesPerDay
	var out []SeenNote
	for _, n := range b.Entities[id].Seen {
		if tick-n.Until <= kept {
			out = append(out, n)
		}
	}
	return out
}

// lastSeen is where someone last saw a person.
func (b *Town) lastSeen(id, whom string) (SeenNote, bool) {
	notes := b.seenLately(id, b.now)
	for i := len(notes) - 1; i >= 0; i-- {
		if notes[i].Whom == whom && b.placeName(notes[i].Place) != "" {
			return notes[i], true
		}
	}
	return SeenNote{}, false
}

func (n SeenNote) meets(other SeenNote) bool { return n.From <= other.Until && other.From <= n.Until }

// seenToTell is the note someone would mention to another: one from a time
// they saw the other there too, if there is one, or else the latest.
func (b *Town) seenToTell(id, other string) (SeenNote, bool) {
	notes := b.seenLately(id, b.now)
	var best SeenNote
	for i := len(notes) - 1; i >= 0; i-- {
		n := notes[i]
		if n.Whom == other || !b.knowsForTalk(other, n.Whom) || b.placeName(n.Place) == "" {
			continue
		}
		if slices.ContainsFunc(notes, func(o SeenNote) bool { return o.Whom == other && o.Place == n.Place && o.meets(n) }) {
			return n, true
		}
		if best.Whom == "" {
			best = n
		}
	}
	return best, best.Whom != ""
}

// falsePlace is where someone would say it was instead: another place open
// at the time, or "".
func (b *Town) falsePlace(id string, n SeenNote) string {
	var open []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.FloorID != n.Place && !b.notShop(bz) && !worksAt(bz, n.Whom) && b.placeOpen(bz.FloorID, n.Until) && b.placeName(bz.FloorID) != "" {
			open = append(open, bz.FloorID)
		}
	}
	if len(open) == 0 {
		return ""
	}
	return open[seededSample(b.Seed, "seen/false/"+id+"/"+n.Whom, uint64(n.From))%uint64(len(open))]
}

// seenTells is telling somebody where a person was seen, once a day to each.
// The player may name another place. A townsperson does on a day their
// denying side shows toward the other, and tells it straight on any other.
func (b *Town) seenTells(id, other string) []DialogueChoice {
	if other == b.playerID() || b.isChild(id) || b.isChild(other) || !b.knowsForTalk(id, other) || b.Entities[id].Bonds[other].SeenTold == townDay(b.now) || !b.hasWordList("seen_tell") {
		return nil
	}
	n, ok := b.seenToTell(id, other)
	if !ok {
		return nil
	}
	say := func(topic, place string) DialogueChoice {
		words := b.pickWord("seen_tell", fmt.Sprintf("%s/%s/%d", id, other, townDay(b.now)))
		return DialogueChoice{Line: SpeechLine{Topic: topic + n.Whom, Intent: "personal", Tone: "plain"}, About: n.Whom,
			Words: capitalize(fillVars(words, b.seenVars(n, place)))}
	}
	truth := say(seenTopic, n.Place)
	place := b.falsePlace(id, n)
	if place == "" || b.prickly(id) {
		return []DialogueChoice{truth}
	}
	lie := say(falseTopic, place)
	switch {
	case id == b.playerID():
		return []DialogueChoice{truth, lie}
	case b.ShadowAt(id, other)[denial].Shows:
		return []DialogueChoice{lie}
	}
	return []DialogueChoice{truth}
}

func (b *Town) seenVars(n SeenNote, place string) map[string]string {
	return map[string]string{"name": b.theName(n.Whom), "them": b.pronounObject(n.Whom), "place": b.placeName(place), "when": lowerFirst(b.whenAgo(n.Until))}
}

// seenAgainst is what the listener's own notes make of it.
func (b *Town) seenAgainst(listener string, said SeenNote) (string, SeenNote) {
	for _, own := range b.seenLately(listener, b.now) {
		if own.Whom != said.Whom || !own.meets(said) {
			continue
		}
		if own.Place == said.Place {
			return seenSame, own
		}
		return seenOdd, own
	}
	return seenNew, said
}

// seenTold is saying it, and the answer.
func (b *Town) seenTold(id, other string, c DialogueChoice) spatialEffect {
	n, ok := b.seenToTell(id, other)
	if !ok {
		return spatialEffect{}
	}
	if strings.HasPrefix(c.Line.Topic, falseTopic) {
		n.Place = b.falsePlace(id, n)
	}
	verdict, own := b.seenAgainst(other, n)
	reply := b.pickWord("seen_"+verdict, fmt.Sprintf("%s/%s/%d", other, id, townDay(b.now)))
	return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words, Delivery: verdict, Reply: capitalize(fillVars(reply, b.seenVars(own, own.Place)))})
}

// noteSeenTold is what comes of it.
func (b *Town) noteSeenTold(event Event) {
	x := event.Payload.Dialogue
	if !seenLine(x.Statement) || x.Delivery == "" {
		return
	}
	teller, listener := event.ActorID, event.Payload.Target
	n, ok := b.seenToTell(teller, listener)
	b.changeBond(teller, listener, func(r *Bond) { r.SeenTold = townDay(event.Tick) })
	switch {
	case x.Delivery == seenSame:
		b.trustMore(listener, teller)
		b.trustMore(teller, listener)
	case x.Delivery == seenOdd:
		b.trustLess(listener, teller, b.lieCost(listener, ""))
		b.coolTo(listener, teller)
	case ok && strings.HasPrefix(x.Statement.Topic, falseTopic):
		claim := b.fillPhrase("seen-claim", "at {place}", map[string]string{"place": b.placeName(b.falsePlace(teller, n))})
		b.keepLie(listener, LieHeard{Liar: teller, About: n.Whom, Claim: claim, Tick: event.Tick})
	}
}

// seenKnown is where someone last saw a person, on a close look, or "".
func (b *Town) seenKnown(id, whom string) string {
	n, ok := b.lastSeen(id, whom)
	if !ok || b.now-n.Until < regularEvery {
		return "" // Standing in front of them.
	}
	return b.fillPhrase("seen-known", "You saw {them} at {place} {when}.", b.seenVars(n, n.Place))
}

// seenAbout is the same, asked what they know of that person.
func (b *Town) seenAbout(id, whom string) string {
	n, ok := b.lastSeen(id, whom)
	if !ok {
		return ""
	}
	return b.fillPhrase("seen-about", "Not much. I saw {them} at {place} {when}.", b.seenVars(n, n.Place))
}

func (b *Town) validSeen(id string, e SpatialEntity) error {
	if len(e.Seen) > seenNoteMost || len(e.Seen) > 0 && e.Kind != Actor {
		return fmt.Errorf("invalid notes of who was where for %q", id)
	}
	for _, n := range e.Seen {
		if n.Whom == id || b.Entities[n.Whom].Kind != Actor || b.businessOn(n.Place) == nil || n.From < 1 || n.Until < n.From {
			return fmt.Errorf("invalid note of who was where for %q", id)
		}
	}
	return nil
}
