// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Seeking someone out (docs/plans/food-and-sleep.md, step 12). Anyone with
// a reason to see a person goes to find them, by the same rule for the
// player and the townsfolk as the one sought. Nobody knows where anyone is,
// so a seeker looks where the person is likely to be:
//   - at work, during their shift;
//   - at home, before nine in the morning or from six in the evening, or
//     all day while they're in mourning, as anyone in town would expect;
//   - otherwise at the bakery, where the town gathers.
//
// Anyone seen on the way is walked up to. At the place, the seeker looks
// around it: a home's rooms, a shop's floor. If the person isn't there, or
// nobody answers the door, the seeker gives up for the day, and the meeting
// is missed. The town isn't a map to its people: the place is the thing
// reasoned about, never the square someone stands on.
type seekState int

const (
	seekGoing  seekState = iota // On the way, or looking around.
	seekFound                   // Within reach: say what they came to say.
	seekMissed                  // Not there: given up for the day.
)

// likelyPlace is where someone looking for this person would go now: a
// floor, or the workplace's interior.
func (b *Town) likelyPlace(target string, tick int64) string {
	minute := b.ClockMinute(tick)
	if place, _, start, end, ok := b.workShiftOf(target); ok && minute >= start && minute < end {
		return place
	}
	if start, end, _, ok := b.workShift(target); ok && minute >= start && minute < end {
		return b.InteriorID // The workplace's own staff (cast_homes.go).
	}
	if h := b.homeOf(target); h != nil && (minute < 9*60 || minute >= 18*60 || b.mourns(target) != "") {
		return h.FloorID
	}
	return b.InteriorID
}

// homeWith is the home, townsperson's or player's, on a floor, or nil.
func (b *Town) homeWith(floor string) *Home {
	if b.Home != nil && b.Home.FloorID == floor {
		return b.Home
	}
	return b.homeOn(floor)
}

// seekThere reports whether a square is in the place looked in.
func (b *Town) seekThere(place string, at CellPosition) bool {
	if place == b.InteriorID {
		return b.inPlace(at, place)
	}
	return at.FloorID == place
}

// seekStep is one step of looking for someone: walking up to them when
// they're in sight, or on toward where they're likely to be.
func (b *Town) seekStep(scope Scope, id, target string, tick int64, act func(Proposal) spatialEffect) (spatialEffect, seekState) {
	e, them := b.Entities[id], b.Entities[target]
	if them.Dead || them.HeldUntil > 0 || them.Placement.HolderID != "" || them.Kind != Actor {
		return spatialEffect{}, seekMissed
	}
	at, theirs := e.Placement.Cell, them.Placement.Cell
	if s, err := b.sightOf(scope, id); err == nil && s.hasTarget(target) {
		if inReach(at, theirs) {
			return spatialEffect{}, seekFound
		}
		if effect, ok := b.walkUpTo(id, e, theirs); ok {
			return effect, seekGoing
		}
	}
	place := b.likelyPlace(target, tick)
	if b.seekThere(place, at) {
		if theirs.FloorID == at.FloorID && b.seekThere(place, theirs) {
			if effect, ok := b.walkUpTo(id, e, theirs); ok {
				return effect, seekGoing // Looking around the place.
			}
		}
		return spatialEffect{}, seekMissed
	}
	if b.homeAt(at) != nil || b.businessAt(at) != nil {
		return act(Proposal{Action: ActionGoOut}), seekGoing
	}
	h := b.homeWith(place)
	if h == nil {
		effect := act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: place}})
		if effect.kind == "" {
			return effect, seekMissed // Shut, or no way in.
		}
		return effect, seekGoing
	}
	if at == h.Outside {
		if h.Door == "" {
			return spatialEffect{}, seekMissed
		}
		effect := act(Proposal{Action: ActionKnock, Args: ActionArgs{Target: h.Door}})
		if effect.kind == "door_knocked" && effect.payload.Destination.FloorID == "" {
			return effect, seekMissed // Nobody answered.
		}
		return effect, seekGoing
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == h.Outside })
	if !ok {
		return spatialEffect{}, seekMissed
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}, seekMissed
	}
	return effect, seekGoing
}

// walkUpTo is a step toward someone in the same place.
func (b *Town) walkUpTo(id string, e SpatialEntity, theirs CellPosition) (spatialEffect, bool) {
	next, dir, ok := b.routeStep(e.Placement.Cell, func(c CellPosition) bool { return inReach(c, theirs) })
	if !ok {
		return spatialEffect{}, false
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, failure == nil
}

// gaveUp marks a seeker giving up for the day, on whatever they do last.
func (b *Town) gaveUp(id string, effect *spatialEffect, tick int64) {
	day := townDay(tick)
	if effect.entityID == id {
		effect.entity.SoughtDay = day
		return
	}
	e := b.Entities[id]
	e.SoughtDay = day
	b.Entities[id] = e
}

// validSeeking checks the mark: only in a sized town, only people.
func (b *Town) validSeeking(id string, e SpatialEntity) error {
	if e.SoughtDay == 0 {
		return nil
	}
	if !b.sized() || e.Kind != Actor || e.SoughtDay < 0 {
		return fmt.Errorf("invalid seeking for %q", id)
	}
	return nil
}

// Seeking company (step 12; the owner's decisions of 11 December 2026). A
// townsperson's outing may be a person rather than a place: their partner,
// as before, or now and then someone they like, the player as much as
// anyone. They go where that person is likely to be, and may miss them.
// Found, they stay a while with them. Someone the player sees come up to
// them says why they came, and the player's talk menu opens.
const (
	seekPrefix    = "seek:" // An outing to a person, not a place.
	seekOutgoing  = 25      // In a hundred: an outgoing person seeks a friend out on a given day…
	seekMiddling  = 12      // …someone in between…
	seekIntrovert = 5       // …and an introvert.
	CameToSee     = "came_to_see"
	seekForNews   = "news"   // Why they came: to share news…
	seekForFavour = "favour" // …to ask a favour…
	seekForChat   = "chat"   // …or just to see how they are.
)

// cameAbout is the line that answers why someone came: asking their news,
// offering to help, or saying hello.
func cameAbout(why string) SpeechLine {
	switch why {
	case seekForFavour:
		return HelpLine
	case seekForChat:
		return greetingLine
	}
	return NewsLine
}

// friendToSeek is someone this townsperson likes and means to seek out
// today, or "": rarely, by their nature and the seed, at most one a day.
func (b *Town) friendToSeek(id string, day int64) string {
	e := b.Entities[id]
	chance := uint64(seekMiddling)
	switch {
	case e.Outgoing >= outgoingLevel:
		chance = seekOutgoing
	case e.Outgoing > 0 && e.Outgoing <= introvertedLevel:
		chance = seekIntrovert
	}
	if seededSample(b.Seed, "seek/day/"+id, uint64(day))%100 >= chance {
		return ""
	}
	var liked []string
	for other := range e.Affection {
		if b.likes(id, other) && other != e.Partner && !b.Entities[other].Dead && b.Entities[other].Kind == Actor && !b.isFamily(id, other) {
			liked = append(liked, other)
		}
	}
	if len(liked) == 0 {
		return ""
	}
	slices.Sort(liked)
	return liked[seededSample(b.Seed, "seek/who/"+id, uint64(day))%uint64(len(liked))]
}

// seeking is whom this townsperson is out looking for now, or "".
func (b *Town) seeking(id string, tick int64) string {
	e := b.Entities[id]
	day := townDay(tick)
	if who, ok := strings.CutPrefix(e.Outing, seekPrefix); ok && e.OutingDay == day && e.VisitedDay < day {
		return who
	}
	if b.hasGrief() && b.Mystery != nil {
		return b.callOn(id, tick)
	}
	return ""
}

// seekOuting is a townsperson's move on an outing to see someone.
func (b *Town) seekOuting(scope Scope, id string, e SpatialEntity, target string, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	day := townDay(tick)
	if e.VisitedDay >= day {
		if tick >= e.VisitUntil {
			return spatialEffect{}, false // Time to go home.
		}
		them := b.Entities[target].Placement.Cell
		if s, err := b.sightOf(scope, id); err == nil && s.hasTarget(target) && !inReach(e.Placement.Cell, them) {
			if effect, ok := b.walkUpTo(id, e, them); ok {
				return effect, true // Keeping company.
			}
		}
		if talk := b.talkWithSought(scope, id, target, tick); talk.kind != "" {
			return talk, true
		}
		return spatialEffect{}, true
	}
	if b.ClockMinute(tick) >= b.outingStart(id, day)+2*outingWindow+60 {
		return spatialEffect{}, false // Too late: home.
	}
	effect, state := b.seekStep(scope, id, target, tick, act)
	switch state {
	case seekMissed:
		if effect.entityID != id {
			effect = spatialEffect{kind: "", entityID: id, entity: e}
		}
		effect.entity.VisitedDay, effect.entity.VisitUntil = day, tick // The visit is over.
		if effect.kind == "" {
			b.Entities[id] = effect.entity
			return spatialEffect{}, false
		}
		return effect, true
	case seekFound:
		e.VisitedDay, e.VisitUntil = day, tick+b.visitLength(id, day)
		if !b.isTownsfolk(target) && b.Entities[target].aware() {
			words, why := b.cameToSeeWords(scope, id, target)
			return spatialEffect{kind: CameToSee, payload: EventPayload{Target: target, Body: words, Verdict: why}, entityID: id, entity: e, message: words}, true
		}
		b.Entities[id] = e
		if talk := b.talkWithSought(scope, id, target, tick); talk.kind != "" {
			return talk, true
		}
		return spatialEffect{}, true
	}
	return effect, true
}

// talkWithSought is a townsperson talking with the townsperson they came to
// see, once within reach (story pulls, step 2): by the same rules as two
// people at work together, a rumour checked or corrected, a lie confronted,
// a rumour passed on, news told, what's on their mind, or how they are. Not
// again within the half hour. It's the seeker's turn, so only what the
// seeker says is said.
func (b *Town) talkWithSought(scope Scope, id, target string, tick int64) spatialEffect {
	other := b.Entities[target]
	if !b.isTownsfolk(target) || !other.aware() || other.Dead || !inReach(b.Entities[id].Placement.Cell, other.Placement.Cell) {
		return spatialEffect{}
	}
	talk := b.pairConversation(Event{Scope: scope, Tick: tick}, id, target) // They know each other: the seeker likes them.
	if talk.entityID != id || talk.payload.Target != target {
		return spatialEffect{} // Only what the seeker says, on their own turn.
	}
	return talk
}

// cameToSeeWords is what someone says on finding the person they came to
// see, by their nature and the seed: a favour to ask, if they have one the
// person hasn't heard; news, if they have something to tell; or else just
// to see how they are.
func (b *Town) cameToSeeWords(scope Scope, id, target string) (words, why string) {
	name := capitalize(b.called(id))
	vars := map[string]string{"name": name}
	e := b.Entities[id]
	shy := e.Outgoing > 0 && e.Outgoing <= introvertedLevel
	if i, ok := b.openRequest(id); ok && !slices.Contains(b.Quests[i].Told, target) &&
		(!b.warm(id) || seededSample(b.Seed, "seek/why/"+id, uint64(b.now))%2 == 0) {
		if shy {
			return b.fillPhrase("seek-favour-shy", name+" comes up to you. “Sorry to bother you. Could I ask a favour?”", vars), seekForFavour
		}
		return b.fillPhrase("seek-favour", name+" comes up to you. “There you are. Could I ask you a favour?”", vars), seekForFavour
	}
	if b.hasNewsFor(scope, id, target) {
		switch {
		case b.warm(id):
			return b.fillPhrase("seek-news-warm", name+" comes up to you. “There you are! I was hoping I'd see you. Have you heard the latest?”", vars), seekForNews
		case e.Outgoing >= outgoingLevel:
			return b.fillPhrase("seek-news-outgoing", name+" comes up to you. “Oh, good, I found you! I've news.”", vars), seekForNews
		case shy:
			return b.fillPhrase("seek-news-shy", name+" comes up to you. “Oh, hello. I heard something you might want to know.”", vars), seekForNews
		}
		return b.fillPhrase("seek-news", name+" comes up to you. “There you are. Have you heard the latest?”", vars), seekForNews
	}
	switch {
	case b.warm(id):
		return b.fillPhrase("seek-chat-warm", name+" comes up to you. “There you are! I thought I'd come and find you.”", vars), seekForChat
	case e.Outgoing >= outgoingLevel:
		return b.fillPhrase("seek-chat-outgoing", name+" comes up to you. “Oh, good, I found you! How are things?”", vars), seekForChat
	case shy:
		return b.fillPhrase("seek-chat-shy", name+" comes up to you. “Oh, hello. I thought I might find you here.”", vars), seekForChat
	}
	return b.fillPhrase("seek-chat", name+" comes up to you. “There you are. Thought I'd see how you were.”", vars), seekForChat
}

// cameToSee reports whether this townsperson came looking for the other
// today, found them, and is still with them.
func (b *Town) cameToSee(id, other string, tick int64) bool {
	e := b.Entities[id]
	who, ok := strings.CutPrefix(e.Outing, seekPrefix)
	day := townDay(tick)
	return ok && who == other && e.OutingDay == day && e.VisitedDay == day && tick < e.VisitUntil
}

// hasNewsFor reports whether someone has something to tell when asked what
// they've seen: a sighting of their own, not “Nothing comes to mind.”
func (b *Town) hasNewsFor(scope Scope, id, target string) bool {
	view, err := b.Observe(scope, id)
	if err != nil {
		return false
	}
	return b.answer(target, view, DialogueChoice{Line: NewsLine}).ReplySource != 0
}

var seekPhraseIDs = []string{"seek-favour-shy", "seek-favour", "seek-news-warm", "seek-news-outgoing", "seek-news-shy", "seek-news",
	"seek-chat-warm", "seek-chat-outgoing", "seek-chat-shy", "seek-chat", "seek-greet-back"}
