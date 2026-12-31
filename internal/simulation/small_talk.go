// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// Small talk (story pulls; the owner's decision of 12 December 2026).
// Townsfolk who are free in the same place, a shop, a workplace in a quiet
// moment or the street, may stop for a word with someone they know. Before
// this they worked, shopped and walked past each other without a word, so
// friendly talk (chat_warmth.go) had nothing to warm and every friendship
// drained away.
//
// Each free minute out of the house with someone they could talk to near,
// someone may start a chat, by their nature and the seed: an outgoing person
// more often, an introvert less, though still now and then. They talk with someone they know within talking
// reach (sound reaches them; listen.go), who is free too, walking over to
// them first if they aren't beside them. The same two
// don't chat again for a seeded four to eight hours. What they say is what
// two people who know each other say (pairConversation in resident.go).
//
// Townsfolk start the story knowing nobody but the player, so small talk is
// also how they meet: a stranger standing right beside them may get an
// introduction instead, at half the chance. They know without one the people
// they work with, their near neighbours (a house or two along the same
// street), family, and anyone they have feelings for, liking or trust.
// At home they chat with the people they live with, which keeps family
// liking and trust from fading (the owner's decision, 12 December 2026).
// A player free to listen gets the same draw, then chooses their own reply.
const (
	smallTalkReach                   = 3              // Squares, as sound goes: within talking reach.
	smallTalkNeighbours              = 2              // House numbers apart on the same street: near neighbours.
	smallTalkGapMin, smallTalkGapMax = 4 * 60, 8 * 60 // Minutes before the same two chat again.
)

// Seeded: each draws its own (seeded_number.go).
var (
	smallTalkGoOver = seededNumber{"small talk go over", 2, 5} // Minutes someone keeps going over to chat before giving it up.
)

// smallTalkChance is how likely, in a thousand, this person is to start a
// chat in a free minute with someone near: seeded for each person, and by
// how outgoing they are.
func (b *Town) smallTalkChance(id string) int {
	chance := 50 + int(seededSample(b.Seed, "smalltalk/chance/"+id, 0)%51) // 50 to 100.
	e := b.Entities[id]
	out := b.outgoingNow(id)
	switch {
	case out >= outgoingLevel:
		chance += chance / 2
	case out > 0 && out <= introvertedLevel:
		chance /= 2
	}
	return chance / (1 + e.Loss.level(closedOff))
}

// smallTalkFree reports whether this person could stop for a word now.
func (b *Town) smallTalkFree(id string, tick int64) bool {
	e := b.Entities[id]
	return b.isTownsfolk(id) && e.aware() && e.HeldUntil == 0 && !b.residentBusy(id, tick) && e.PausedUntil <= tick &&
		!strings.HasPrefix(e.Outing, seekPrefix)
}

// talkSpot reports whether these two are where they could chat: both out of
// doors or in a shop, or both at home in the home they share. A guest in
// someone's home is a visit instead (visit_warmth.go).
func (b *Town) talkSpot(id, other string) bool {
	mine, theirs := b.homeAt(b.Entities[id].Placement.Cell), b.homeAt(b.Entities[other].Placement.Cell)
	if mine == nil && theirs == nil {
		return true
	}
	return mine != nil && mine == theirs && mine.livesIn(id) && mine.livesIn(other)
}

// smallTalk is a townsperson with nothing else to do this minute starting a
// chat, perhaps, or going over to the one they meant to chat with.
func (b *Town) smallTalk(scope Scope, id, listener string, tick int64, planned spatialEffect) spatialEffect {
	walking := planned.kind == "actor_moved" && b.strolling(id, b.Entities[id], tick) // Out on their way, they may stop for a word (stroll.go).
	if planned.kind != "" && !walking || !b.smallTalkFree(id, tick) {
		return planned
	}
	e := b.Entities[id]
	if other, since := e.SmallTalkWith, e.SmallTalkSince; other != "" {
		e.SmallTalkWith, e.SmallTalkSince = "", 0
		b.Entities[id] = e
		talkedSince := false
		if last, ok := e.SmallTalked[other]; ok && last >= since {
			talkedSince = true // They've had a word since setting out (townsfolk_acts.go): no need to go over.
		}
		if !talkedSince && tick-since <= b.minutesOf(id, smallTalkGoOver) && b.chatWithinReach(scope, id, other, listener, tick) {
			return b.goOverToChat(scope, id, other, tick, since)
		}
	}
	// The draw is keyed by person and minute. Check it before looking around.
	if !b.chance("smalltalk/start/"+id, uint64(tick), uint64(1000), int64(b.smallTalkChance(id))) {
		return planned
	}
	var near, strangers, paused []string
	// Slot zero is the player, when free. The rest are the usual townsfolk.
	for k := 0; k <= b.townsfolkCount(); k++ {
		other := listener
		if k != 0 {
			other = b.TownsfolkID(k)
		}
		if other == "" || other == id || !b.chatWithinReach(scope, id, other, listener, tick) {
			continue
		}
		if !b.knowsForTalk(id, other) {
			strangers = append(strangers, other)
			continue
		}
		if b.avoids(id, other) {
			continue // They owe them, and can't say why (purposes.go).
		}
		if last, ok := e.SmallTalked[other]; ok && tick-last < b.smallTalkGap(id, other, tick) && !b.sawTogether(id, other, last, tick) {
			if other != listener && b.besideSpeaker(id, other) {
				paused = append(paused, other)
			}
			continue
		}
		near = append(near, other)
	}
	// A private chat may still be resting when another person joins.
	// Only a public question can take this route.
	if len(near) == 0 && len(paused) > 0 {
		if talk := b.openNearbyGroup(scope, id, paused, tick); talk.kind != "" {
			return talk
		}
	}
	// The street regulars are outside the numbered neighbours above.
	// With no private chat lined up, they can complete a circle.
	if len(near) == 0 && len(paused) == 0 {
		for _, role := range tableRoles {
			if b.besideSpeaker(id, b.worldPrefix()+role) {
				if talk := b.regularGroup(scope, id, tick); talk.kind != "" {
					return talk
				}
				break
			}
		}
	}
	if len(near) == 0 && len(strangers) == 0 {
		return planned
	}
	if len(near) == 0 {
		if seededSample(b.Seed, "smalltalk/meet/"+id, uint64(tick))%2 != 0 {
			return planned // Half the chance, for a stranger.
		}
		near = strangers
	}
	other := near[seededSample(b.Seed, "smalltalk/who/"+id, uint64(tick))%uint64(len(near))]
	b.growClose(id, other, townDay(tick)) // courtship.go
	return b.goOverToChat(scope, id, other, tick, tick)
}

// goOverToChat is a step toward the one they mean to chat with, or, once
// beside them, the chat itself: an introduction, if they've never met.
func (b *Town) goOverToChat(scope Scope, id, other string, tick, since int64) spatialEffect {
	e := b.Entities[id]
	// Try the group before walking closer for a private word. Diagonal
	// neighbours are already close enough for the group.
	if other != b.playerID() && b.besideSpeaker(id, other) && b.knowsForTalk(id, other) {
		talk := b.residentGroup(scope, id, other, tick)
		if talk.kind == "actor_listened" {
			return talk
		}
		if answer := talk.payload.Target; answer != "" && (answer == other || b.chatWithinReach(scope, id, answer, "", tick) && !b.avoids(id, answer)) {
			if last, ok := e.SmallTalked[answer]; !ok || tick-last >= b.smallTalkGap(id, answer, tick) || b.sawTogether(id, answer, last, tick) {
				b.markChat(id, answer, tick)
				talk.entity.SmallTalked = b.Entities[id].SmallTalked
				return talk
			}
		}
	}
	if theirs := b.Entities[other].Placement.Cell; !inReach(e.Placement.Cell, theirs) {
		e.SmallTalkWith, e.SmallTalkSince = other, max(since, 1)
		if effect, ok := b.walkUpTo(id, e, theirs); ok {
			return effect
		}
		return spatialEffect{}
	}
	if other == b.playerID() {
		return b.openPlayerChat(scope, id, other, tick)
	}
	if !b.knowsForTalk(id, other) {
		effect, failure := b.resolveSpatial(id, Proposal{Scope: scope, Action: ActionIntroduce, Args: ActionArgs{Target: other}})
		if failure != nil {
			return spatialEffect{}
		}
		return effect
	}
	me, them := b.Entities[id], b.Entities[other]
	b.markChat(id, other, tick)
	talk := b.pairConversation(Event{Scope: scope, Tick: tick}, id, other)
	if talk.kind == "" || talk.entityID != id || talk.payload.Target != other {
		b.Entities[id], b.Entities[other] = me, them
		return spatialEffect{} // Only what they say themselves, on their own turn.
	}
	return talk
}

// markChat has both remember when they last chatted.
func (b *Town) markChat(id, other string, tick int64) {
	me, them := b.Entities[id], b.Entities[other]
	me.SmallTalked = setDay(me.SmallTalked, other, max(tick, 1))
	them.SmallTalked = setDay(them.SmallTalked, id, max(tick, 1))
	b.Entities[id], b.Entities[other] = me, them
}

// knowsForTalk reports whether these two know each other well enough to
// chat: one was introduced to the other, or has feelings for them, or
// they're family, work together, live a house or two apart, or are
// regulars at the same place (regulars.go).
func (b *Town) knowsForTalk(id, other string) bool {
	if b.recognizes(id, other) || b.recognizes(other, id) || b.isFamily(id, other) || b.regulars(id, other) {
		return true
	}
	if w := b.workplaceOf(id); w != nil && w == b.workplaceOf(other) {
		return true
	}
	if h, o := b.homeOf(id), b.homeOf(other); h != nil && o != nil && h.Number > 0 && o.Number > 0 &&
		h.Outside.FloorID == o.Outside.FloorID && max(h.Number-o.Number, o.Number-h.Number) <= smallTalkNeighbours {
		return true
	}
	me, them := b.Entities[id], b.Entities[other]
	return me.Affection[other] > 0 || them.Affection[id] > 0 || me.Trust[other] > 0 || them.Trust[id] > 0
}

// smallTalkGap is how long, by the seed, before these two chat again.
func (b *Town) smallTalkGap(id, other string, tick int64) int64 {
	a, z := min(id, other), max(id, other)
	return int64(smallTalkGapMin) + int64(seededSample(b.Seed, "smalltalk/gap/"+a+"/"+z, uint64(townDay(tick)))%(smallTalkGapMax-smallTalkGapMin+1))
}

// validSmallTalk allows both sides to remember a chat. Only townsfolk set out.
func (b *Town) validSmallTalk(id string, e SpatialEntity) error {
	for other, tick := range e.GroupTalked {
		if other == id || b.Entities[other].Kind != Actor || e.Kind != Actor || tick < 1 {
			return fmt.Errorf("invalid group conversation for %q", id)
		}
	}
	if len(e.SmallTalked) == 0 && e.SmallTalkWith == "" && e.SmallTalkSince == 0 {
		return nil
	}
	player := b.playerID()
	listener := func(who string) bool { return who == player || b.isTownsfolk(who) }
	if !listener(id) || id == player && e.SmallTalkWith != "" {
		return fmt.Errorf("invalid small talk for %q", id)
	}
	for other, tick := range e.SmallTalked {
		if other == id || !listener(other) || tick < 1 {
			return fmt.Errorf("invalid small talk for %q", id)
		}
	}
	if e.SmallTalkWith == id || e.SmallTalkWith != "" && (!listener(e.SmallTalkWith) || e.SmallTalkSince < 0) || e.SmallTalkWith == "" && e.SmallTalkSince != 0 {
		return fmt.Errorf("invalid small talk for %q", id)
	}
	return nil
}

// “Did you see that?” (the owner's decision, 13 December 2026). Two people
// who chatted and are still within talking reach have been in the same place
// since, so either may speak again sooner, when they have seen something
// since then that they haven't mentioned. They pass on their latest sight as
// always (report.go), which is now one from while they were together, and if
// the other saw it too, it checks out (trust.go). Nobody is credited with what
// they didn't see. How soon, a seeded quarter to three quarters of an hour,
// is each person's own; after about a visit's length it no longer counts as
// being together, and the usual gap applies.
const (
	togetherMin, togetherMax = 15, 45 // Minutes after a chat before “Did you see that?”
)

// Seeded: each draws its own (seeded_number.go).
var (
	togetherFor = seededNumber{"together for", 2 * 60, 4 * 60} // Minutes since the chat that still count as one meeting.
)

// sawTogether reports whether id has something new to mention to other,
// seen since their chat at last while the two stayed in the same place.
func (b *Town) sawTogether(id, other string, last, tick int64) bool {
	if tick-last > b.minutes(togetherFor) {
		return false
	}
	if tick-last < int64(togetherMin)+int64(seededSample(b.Seed, "smalltalk/together/"+id, 0)%(togetherMax-togetherMin+1)) {
		return false
	}
	entries := b.Notebooks[id]
	for i := len(entries) - 1; i >= 0 && entries[i].Tick > last; i-- {
		if f := entries[i]; f.isObservation() && f.Subject != other && f.Target != other {
			return true
		}
	}
	return false
}
