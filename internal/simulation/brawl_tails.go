// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// Followed and overheard, with the brawler's pack (owner, 22 December 2026).
// Someone with a reason to can keep a little way behind another, wait outside
// where they've gone in, and come close enough to listen when they stop to
// talk: whoever's near enough hears what's said, as anyone does (notebook.go).
// Whoever's followed may notice. Then they can lose them, go in and shut the
// door, turn round and ask, or shout for help. The player can follow someone
// too, and be noticed. The same rules for both.
const (
	ActionTail    ActionKind = "tail"
	ActionFaceOne ActionKind = "face_follower"

	tailFar     = 4  // Squares someone hangs back,
	tailNear    = 2  // and how near they come to listen.
	tailSight   = 14 // Squares they can keep someone in sight from.
	tailNotice  = 8  // Squares anyone might notice them from.
	tailHard    = 14 // What noticing has to beat, and a follower's coordination.
	tailTell    = 12 // What asking has to beat for a straight answer.
	tailLooks   = 3  // Minutes between looks round.
	tailListens = 5  // Minutes they stay close after something's said.
	tailGrudge  = -3 // How little someone likes a person to follow them for it.

	tailBlood, tailDislike, tailHouse = "blood", "dislike", "house" // Why.

	tailSpotted, tailGone, tailLost, tailCaught, tailFled = "spotted", "gone", "lost", "caught", "fled"
)

// Seeded: each draws its own (seeded_number.go).
var (
	tailsOften = seededNumber{"tails someone", 3, 12} // Out of a hundred days, for someone who has a reason and the chance.
	tailLasts  = seededNumber{"tail lasts", 20, 60}   // Minutes.
	tailShaken = seededNumber{"tail shaken", 4, 8}    // Minutes out of sight before they give up.
)

// Tail is someone following another.
type Tail struct {
	Whom    string
	Since   int64
	Until   int64
	SeenAt  int64  // When they last had them in sight.
	Near    int64  `json:",omitempty"` // Close in, to listen, until then.
	Spotted int64  `json:",omitempty"` // When the other noticed.
	Why     string `json:",omitempty"`
	Told    string `json:",omitempty"` // What the player was last told of how it's going, so it's said only when that changes.
}

// TailWord is what the player's to be told of a tail, on its tick.
type TailWord struct {
	Kind, Who string
	Tick      int64
	Listened  bool `json:",omitempty"`
}

// keepsInSight is whether one person could see another from so far.
func (b *Town) keepsInSight(id, other string, reach int) bool {
	at, there := b.Entities[id].Placement.Cell, b.Entities[other].Placement.Cell
	return at.FloorID == there.FloorID && chebyshev(at, there) <= reach && b.opaqueCells(at.FloorID).canSee(at.X, at.Y, there.X, there.Y)
}

// tailCause is why someone would follow another, or "".
func (b *Town) tailCause(id, whom string) string {
	switch {
	case b.sameGang(id, whom) || b.isFamily(id, whom) || b.likes(id, whom):
		return ""
	case b.badBlood(id, whom) > 0:
		return tailBlood
	case b.Entities[id].Affection[whom] <= tailGrudge:
		return tailDislike
	case b.Entities[id].Crook == crookBurglar && b.homeOf(whom) != nil:
		return tailHouse
	}
	return ""
}

func (b *Town) followable(id string) bool {
	e := b.Entities[id]
	return e.Kind == Actor && !e.Dead && !e.down() && e.HeldUntil == 0 && !b.isChild(id)
}

// startTails has someone with a reason, and the person in front of them, take
// it into their head.
func (b *Town) startTails(tick int64) {
	day := townDay(tick)
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		e := b.Entities[id]
		if e.Tailing != nil || e.TailDay == day || e.TripKind != "" || b.isChild(id) || b.isOfficer(id) || !b.outdoors(e.Placement.Cell) ||
			!b.chance("tails/"+id, uint64(day), 100, int64(b.numberOf(id, tailsOften))) || !b.freeForTrip(id) || b.grieving(id) || b.crimeTonight(id) || b.underAttack(id) {
			continue
		}
		for _, whom := range b.sortedActors() {
			why := ""
			if whom != id && b.followable(whom) && b.outdoors(b.Entities[whom].Placement.Cell) && b.keepsInSight(id, whom, tailSight) {
				why = b.tailCause(id, whom)
			}
			if why == "" {
				continue
			}
			e.TailDay = day
			e.Tailing = &Tail{Whom: whom, Since: tick, Until: tick + b.minutesOf(id, tailLasts), SeenAt: tick, Why: why}
			b.Entities[id] = e
			break
		}
	}
}

// watchTails is each minute's look at who's following whom.
func (b *Town) watchTails(tick int64) {
	if !b.brawls() {
		return
	}
	if tick%10 == 0 {
		b.startTails(tick)
	}
	player := b.playerID()
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if e.Tailing == nil {
			continue
		}
		t := *e.Tailing
		if b.keepsInSight(id, t.Whom, tailSight) {
			t.SeenAt = tick
		}
		switch {
		case !e.aware() || e.HeldUntil != 0 || b.underAttack(id) || !b.followable(t.Whom), tick >= t.Until,
			tick-t.SeenAt > b.minutesOf(id, tailShaken):
			b.endTail(id)
			if id == player {
				b.tailWord(tailLost, t.Whom, tick, false)
			} else if t.Whom == player && t.Spotted > 0 {
				b.tailWord(tailGone, id, tick, false)
			}
			continue
		case t.Spotted == 0 && (tick-t.Since)%tailLooks == tailLooks-1 && b.Entities[t.Whom].aware() && b.keepsInSight(t.Whom, id, tailNotice) &&
			b.check("tail/"+t.Whom+"/"+id, uint64(tick), tailHard+modifier(e.Coordination), b.eye(t.Whom)):
			if t.Whom == player {
				t.Spotted = tick
				b.tailWord(tailSpotted, id, tick, t.Near >= tick)
				break
			}
			b.trustLess(t.Whom, id, 2)
			b.coolTo(t.Whom, id)
			b.endTail(id)
			if id == player {
				b.tailWord(tailCaught, t.Whom, tick, false)
			}
			continue
		}
		e.Tailing = &t
		b.Entities[id] = e
	}
}

func (b *Town) endTail(id string) {
	e := b.Entities[id]
	e.Tailing = nil
	b.Entities[id] = e
}

func (b *Town) tailWord(kind, who string, tick int64, listened bool) {
	e := b.Entities[b.playerID()]
	e.TailTold = &TailWord{Kind: kind, Who: who, Tick: tick, Listened: listened}
	b.Entities[b.playerID()] = e
}

// noteTails is what's said bringing a follower closer, and a shout sending
// them off.
func (b *Town) noteTails(event Event) {
	if !b.brawls() || event.Kind != "actors_conversed" && event.Kind != "alarm_raised" && event.Kind != "follower_faced" {
		return
	}
	for _, id := range b.sortedActors() {
		t := b.Entities[id].Tailing
		if t == nil {
			continue
		}
		switch {
		case event.Kind == "follower_faced" && id == event.Payload.Target && t.Whom == event.ActorID:
			b.endTail(id)
		case event.Kind == "alarm_raised" && t.Whom == event.ActorID && b.withinEarshot(id, event.Payload.Destination, shoutReach):
			b.endTail(id)
			if t.Whom == b.playerID() {
				b.tailWord(tailFled, id, event.Tick, false)
			}
		case event.Kind == "actors_conversed" && (t.Whom == event.ActorID || t.Whom == event.Payload.Target):
			next := *t
			next.Near = event.Tick + tailListens
			e := b.Entities[id]
			e.Tailing = &next
			b.Entities[id] = e
		}
	}
}

// tailStep is a step after someone, or nothing for hanging back where they are.
func (b *Town) tailStep(id string, e SpatialEntity) (spatialEffect, *actionFailure) {
	t := e.Tailing
	at, there := e.Placement.Cell, b.Entities[t.Whom].Placement.Cell
	mine, theirs := b.building(at), b.building(there)
	switch {
	case mine != theirs && mine != "":
		return b.goOut(id, e)
	case mine != theirs && b.businessAt(there) != nil && b.placeOpen(b.businessAt(there).FloorID, b.now):
		in, failure := b.enterBusiness(id, e, b.businessAt(there))
		if failure != nil && failure.code == "locked" {
			return spatialEffect{}, nil // Locked behind them: outside, till they come out.
		}
		return in, failure
	case mine != theirs:
		return spatialEffect{}, nil // Outside, till they come out.
	}
	gap := tailFar
	if t.Near >= b.now {
		gap = tailNear
	}
	if at.FloorID == there.FloorID && chebyshev(at, there) <= gap && b.keepsInSight(id, t.Whom, gap) {
		return spatialEffect{}, nil
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool {
		_, door := b.doorAt(c) // A doorway's no place to hang about, and may be locked.
		return !door && c.FloorID == there.FloorID && chebyshev(c, there) <= gap
	})
	if !ok || next == at {
		return spatialEffect{}, nil
	}
	step, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil && failure.code == "locked" {
		return spatialEffect{}, nil // No way after them just now.
	}
	return step, failure
}

// tailTurn is a townsperson's minute behind someone.
func (b *Town) tailTurn(id string, e SpatialEntity) (spatialEffect, bool) {
	if e.Tailing == nil {
		return spatialEffect{}, false
	}
	if b.residentBusy(id, b.now) || b.dueAtWork(id, b.now) {
		b.endTail(id)
		return spatialEffect{}, false
	}
	effect, failure := b.tailStep(id, e)
	if failure != nil {
		return spatialEffect{}, true
	}
	return effect, true
}

// planTail is the player following someone, a minute at a time.
func (b *Town) planTail(id string, actor SpatialEntity, whom string) (spatialEffect, *actionFailure) {
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine(line, fallback)}
	}
	if !b.brawls() || whom == id || !b.followable(whom) {
		return no("fail-tail-who", "Follow a grown-up who's up and about.")
	}
	if actor.Tailing == nil || actor.Tailing.Whom != whom {
		if !b.keepsInSight(id, whom, tailSight) {
			return no("fail-tail-sight", "You'd have to have them in sight.")
		}
		actor.Tailing = &Tail{Whom: whom, Since: b.now, Until: b.now + minutesPerDay, SeenAt: b.now}
	}
	name := map[string]string{"name": b.theName(whom), "Name": capitalize(b.theName(whom))}
	effect, failure := b.tailStep(id, actor)
	if failure != nil {
		return effect, failure
	}
	how, line := "step", b.packLine("brawl-tail-step", "You keep a little way behind {name}.")
	if effect.kind == "" {
		effect = spatialEffect{kind: "tail_kept", entityID: id, entity: actor}
		how, line = "wait", b.packLine("brawl-tail-wait", "You hang back, with {name} in sight.")
		if !b.keepsInSight(id, whom, tailSight) {
			how, line = "outside", b.packLine("brawl-tail-outside", "You wait for {name} to show again.")
		}
	}
	t := *actor.Tailing
	if effect.message = ""; t.Told == "" || t.Told != how && (how == "outside" || t.Told == "outside") {
		effect.message = fillVars(line, name) // Not every pause and step of it.
	}
	t.Told = how
	effect.entity.Tailing = &t
	return effect, nil
}

// canFace is whether someone's noticed this person following them, near by.
func (b *Town) canFace(id, who string) bool {
	t := b.Entities[who].Tailing
	return t != nil && t.Whom == id && t.Spotted > 0 && b.Entities[who].aware() && b.keepsInSight(id, who, tailNotice)
}

func (b *Town) planFace(id string, actor SpatialEntity, who string) (spatialEffect, *actionFailure) {
	if !b.canFace(id, who) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-face", "You've no reason to think they're following you.")}
	}
	name := map[string]string{"name": b.theName(who), "Name": capitalize(b.theName(who))}
	line := b.packLine("brawl-face-denied", "You turn round and ask {name} what they want. “Nothing. It's a free street.” But they go another way.")
	if b.check("tail/face/"+id+"/"+who, uint64(b.now), tailTell, modifier(b.charmNow(actor)), practiceRoll(actor.Fighting)) {
		switch b.Entities[who].Tailing.Why {
		case tailBlood:
			line = b.packLine("brawl-face-blood", "You turn round and ask {name} what they want. “We like to know where your lot get to.” They look at you a while, and go.")
		case tailHouse:
			line = b.packLine("brawl-face-house", "You turn round and ask {name} what they want. “Nothing. I was only wondering where you lived.” They go off in a hurry.")
		default:
			line = b.packLine("brawl-face-dislike", "You turn round and ask {name} what they want. “I don't trust you. I wanted to see what you get up to.” Said out loud, it seems to embarrass them, and they go.")
		}
	}
	return spatialEffect{kind: "follower_faced", payload: EventPayload{Target: who}, entityID: id, entity: actor, message: fillVars(line, name)}, nil
}

// tailTold is what the player hears of a tail this minute, if anything.
func (b *Town) tailTold(id string, tick int64) string {
	w := b.Entities[id].TailTold
	if w == nil || w.Tick != tick {
		return ""
	}
	line := ""
	switch w.Kind {
	case tailSpotted:
		line = b.packLine("brawl-tail-spotted", "That's {name} behind you again. {Name} has been following you.")
		if w.Listened {
			line += " " + b.packLine("brawl-tail-listened", "And near enough to have heard you talking.")
		}
	case tailGone:
		line = b.packLine("brawl-tail-gone", "You look back. There's no sign of {name} now.")
	case tailLost:
		line = b.packLine("brawl-tail-lost", "You've lost {name}.")
	case tailCaught:
		line = b.packLine("brawl-tail-caught", "{Name} turns round and looks straight at you. “Are you following me?” There's no going on with it after that.")
	case tailFled:
		line = b.packLine("brawl-tail-fled", "At the shout, {name} turns and makes off.")
	}
	return fillVars(line, map[string]string{"name": b.theName(w.Who), "Name": capitalize(b.theName(w.Who))})
}

// tailing is the person someone's already following, if that's who's meant.
func (b *Town) tailing(id, target string) string {
	t := b.Entities[id].Tailing
	if t != nil && (target == t.Whom || strings.EqualFold(target, b.nameSeenBy(id, t.Whom)) || strings.EqualFold(target, b.Entities[t.Whom].Name)) {
		return t.Whom
	}
	return ""
}

func (b *Town) validTail(id string, e SpatialEntity) error {
	if t := e.Tailing; t != nil && (!b.brawls() || t.Whom == id || b.Entities[t.Whom].Kind != Actor || b.isChild(id) || b.isChild(t.Whom) || t.Since < 0 || t.Until < t.Since || t.SeenAt < t.Since) {
		return fmt.Errorf("invalid follower %q", id)
	}
	if w := e.TailTold; w != nil && b.Entities[w.Who].Kind != Actor {
		return fmt.Errorf("invalid word of a follower for %q", id)
	}
	return nil
}
