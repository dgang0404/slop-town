// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"slices"
)

// Pickpockets, with the brawler's pack (owner, 22 December 2026;
// docs/plans/mods.md, "A brawler's pack"). A seeded few of the townsfolk are
// at it, from their nature, and nothing shown says who. Anyone can try, the
// player too.
//
//   - The hand. A check: how deft and how practised they are, with a crowd or
//     poor light to help, against how much the other notices. A little of
//     what's in the pocket comes away. A near miss comes away empty and
//     unfelt. A bad miss is felt, and taken as a blow would be.
//   - Those looking on roll for themselves to see it.
//   - Whoever it was done to finds out later, by the lighter pocket, and never
//     who did it.
const (
	ActionPickPocket ActionKind = "pick_pocket"

	crookPockets = "pockets" // What someone who's a crook does (SpatialEntity.Crook).

	pickDone, pickMissed, pickFelt = "done", "missed", "felt"

	pickTarget   = 10 // Before how much the other notices.
	feltBy       = 5  // Missing by this or more is felt.
	coverHelps   = 2  // A crowd, or poor light.
	crowdOf      = 3  // Others near enough to make a crowd.
	pickSight    = 5  // Squares off that someone might see it.
	seesPickFrom = 13 // What an onlooker has to beat.
	mostFingers  = 10
)

// Seeded: each draws its own (seeded_number.go).
var (
	peoplePerThief = seededNumber{"people per thief", 40, 70}
	thiefFingers   = seededNumber{"thief fingers", 3, 6}
	pickOutOf      = seededNumber{"pick out of", 60, 150} // Minutes beside someone that a thief takes to try it.
	missesMoney    = seededNumber{"misses money", 15, 90} // Minutes before someone finds a pocket lighter.
	pickShare      = seededNumber{"pick share", 20, 60}   // Out of a hundred of what's in the pocket.
)

// seedCrooks picks who's at it: the coldest and most careless, near enough.
func (b *Town) seedCrooks() {
	if !b.brawls() {
		return
	}
	var could []string
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		e.Fingers = 1
		b.Entities[id] = e
		if b.isTownsfolk(id) && !b.isChild(id) && !b.isOfficer(id) && id != b.Guide && !e.Dead {
			could = append(could, id)
		}
	}
	slices.Sort(could)
	bent := func(id string) int {
		e := b.Entities[id]
		return e.Quick() + 10 - e.Careful + b.rangeFor("crook/"+id, 0, 8)
	}
	slices.SortStableFunc(could, func(x, y string) int { return cmp.Compare(bent(y), bent(x)) })
	for _, id := range could[:min(len(could), b.townsfolkCount()/b.number(peoplePerThief))] {
		e := b.Entities[id]
		e.Crook, e.Fingers = crookPockets, b.numberOf(id, thiefFingers)
		b.Entities[id] = e
	}
	b.seedBurglars(could) // brawl_burglars.go
}

// canPick reports whether there's a pocket in reach to try.
func (b *Town) canPick(id, target string) bool {
	e, them := b.Entities[id], b.Entities[target]
	return b.brawls() && id != target && them.Kind == Actor && !them.Dead && !them.down() && them.WardUntil == 0 && e.HeldUntil == 0 &&
		!b.isChild(target) && inReach(e.Placement.Cell, them.Placement.Cell) && !b.underAttack(id) && e.PickedDay != townDay(b.now)
}

// cover is what the place does for a hand in a pocket.
func (b *Town) cover(id, target string) int {
	at, near := b.Entities[target].Placement.Cell, 0
	for _, other := range b.sortedActors() {
		if o := b.Entities[other]; other != id && other != target && o.Placement.Cell.FloorID == at.FloorID && chebyshev(o.Placement.Cell, at) <= 2 {
			near++
		}
	}
	helps := 0
	if near >= crowdOf {
		helps += coverHelps
	}
	if b.dimAt(at) {
		helps += coverHelps
	}
	return helps
}

func (b *Town) planPickPocket(view Observation, actor SpatialEntity, target string) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	if !b.brawls() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	them := b.Entities[target]
	vars := map[string]string{"name": b.theName(target), "Name": capitalize(b.theName(target))}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", fillVars(b.packLine(line, fallback), vars)}
	}
	switch {
	case target == id || them.Kind != Actor:
		return no("fail-pick-who", "Pick a person's pocket.")
	case b.isChild(target):
		return no("fail-pick-child", "You're not picking a child's pocket.")
	case them.down():
		return no("fail-pick-down", "{Name} is down. You could rob them.")
	case !inReach(actor.Placement.Cell, them.Placement.Cell):
		return spatialEffect{}, b.walkOverFirst(view, target)
	case actor.PickedDay == townDay(b.now):
		return no("fail-pick-again", "Once a day is pushing it already.")
	case !b.canPick(id, target):
		return no("fail-pick-now", "Not now.")
	}
	die := 1 + int(seededSample(b.Seed, "pick/"+id+"/"+target, uint64(b.now))%20)
	notices := pickTarget + modifier(them.Perception)
	if !them.aware() {
		notices -= coverHelps // Asleep.
	}
	over := die + modifier(actor.Coordination) + actor.Fingers/2 + b.cover(id, target) - notices
	how, took := pickDone, b.inPockets(target)*int64(b.numberOf(id, pickShare))/100
	switch {
	case die == 1 || die != 20 && over <= -feltBy:
		how, took = pickFelt, 0
	case die != 20 && over < 0 || took == 0:
		how, took = pickMissed, 0
	}
	b.practice(&actor.Fingers, &actor.FingersPractice, &actor.FingersTick, mostFingers, b.now)
	actor.PickedDay = townDay(b.now)
	vars["amount"] = b.amount(took)
	line := map[string]string{
		pickDone:   "Your hand's in and out of {name}'s pocket, and {amount} comes with it.",
		pickMissed: "Your fingers find nothing worth having in {name}'s pocket. They don't turn round.",
		pickFelt:   "{Name}'s hand closes on your wrist.",
	}[how]
	return spatialEffect{kind: "pocket_picked", payload: EventPayload{Target: target, Value: uint64(took), Body: how, Destination: them.Placement.Cell},
		message: fillVars(b.packLine("brawl-pick-"+how, line), vars), entityID: id, entity: actor}, nil
}

// picked is a hand in a pocket, done or caught, on everyone who knows of it.
func (b *Town) picked(event Event) {
	if event.Kind != "pocket_picked" {
		return
	}
	thief, victim, at := event.ActorID, event.Payload.Target, event.Payload.Destination
	t, v := b.Entities[thief], b.Entities[victim]
	if took := min(int64(event.Payload.Value), max(0, v.Money)); took > 0 {
		v.Money -= took
		t.Money += took
		if v.MissedAt == 0 {
			v.MissedAt = event.Tick + b.minutesOf(victim, missesMoney)
		}
		v.Missed += took
		t.WrongAt = event.Tick // Weighs on their night (sleep_quality.go).
		b.Entities[thief], b.Entities[victim] = t, v
	}
	caught := func(who string) {
		b.sawCrime(who, event, victim, SightPick) // crime_talk.go
		b.trustLess(who, thief, 2)
		b.coolTo(who, thief)
		b.reactToFight(who, thief, victim, event.Tick)
	}
	var saw []string
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if id == thief || id == victim || !e.aware() || e.Placement.Cell.FloorID != at.FloorID || chebyshev(e.Placement.Cell, at) > pickSight {
			continue
		}
		if id != b.playerID() && (b.sameGang(id, thief) || b.isFamily(id, thief)) {
			continue // They look the other way.
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(thief) || !view.hasTarget(victim) || !b.seesPick(id, event) {
			continue
		}
		saw = append(saw, id)
	}
	if event.Payload.Body != pickFelt && len(saw) == 0 {
		return
	}
	if event.Payload.Body == pickFelt || event.Payload.Value > 0 {
		b.Fights = append(slices.Clip(b.Fights), Fight{Attacker: thief, Victim: victim, At: at, Tick: event.Tick}) // So a shout brings the law for the thief (arrest.go).
	}
	if event.Payload.Body == pickFelt {
		caught(victim)
	}
	for _, id := range saw {
		caught(id)
	}
}

// seesPick is an onlooker's roll to see a hand in a pocket. A hand that's
// felt is seen by anyone looking.
func (b *Town) seesPick(id string, event Event) bool {
	return event.Payload.Body == pickFelt || event.Payload.Value > 0 &&
		b.check("sees-pick/"+id+"/"+event.ActorID, uint64(event.Tick), seesPickFrom+b.cover(event.ActorID, event.Payload.Target), modifier(b.Entities[id].Perception))
}

// pickedTold is what the player sees or feels of somebody else's hand.
func (b *Town) pickedTold(viewer string, sees bool, e Event) string {
	if e.Kind != "pocket_picked" || e.ActorID == viewer {
		return ""
	}
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID)), "whom": b.theName(e.Payload.Target)}
	switch {
	case e.Payload.Target == viewer && e.Payload.Body == pickFelt:
		return fillVars(b.packLine("brawl-picked-you", "There's a hand in your pocket. It's {name}'s."), map[string]string{"name": b.theName(e.ActorID)})
	case e.Payload.Target == viewer || !sees || !b.Entities[viewer].aware() ||
		b.Entities[viewer].Placement.Cell.FloorID != e.Payload.Destination.FloorID || chebyshev(b.Entities[viewer].Placement.Cell, e.Payload.Destination) > pickSight || !b.seesPick(viewer, e):
		return ""
	case e.Payload.Body == pickFelt:
		return fillVars(b.packLine("brawl-picked-caught", "{whom} has caught {name} with a hand in their pocket."), map[string]string{"whom": capitalize(b.theName(e.Payload.Target)), "name": b.theName(e.ActorID)})
	}
	return fillVars(b.packLine("brawl-picked-seen", "{Name}'s hand goes into {whom}'s pocket and comes out again. {whom} never turns."), vars)
}

// missMoney is everyone whose pocket is lighter finding it out, once they do.
// It gives the player's line, if it's their turn to.
func (b *Town) missMoney(tick int64) {
	if !b.brawls() {
		return
	}
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if e.MissedAt == 0 || tick < e.MissedAt || !e.aware() {
			continue
		}
		e.FoundMissing, e.FoundAt, e.Missed, e.MissedAt = e.Missed, tick, 0, 0
		b.irritate(&e, id, 2)
		b.Entities[id] = e
	}
}

// missedTold is the player's own pocket, found lighter this minute.
func (b *Town) missedTold(id string, tick int64) string {
	e := b.Entities[id]
	if e.FoundAt != tick || e.FoundMissing == 0 {
		return ""
	}
	return fillVars(b.packLine("brawl-missed", "Your pocket's lighter than it was. {amount} is gone, and you never felt a thing."), map[string]string{"amount": capitalize(b.amount(e.FoundMissing))})
}

// pocketTurn is a thief's try at someone standing near, by the same rules.
func (b *Town) pocketTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if e.Crook != crookPockets || e.PickedDay == townDay(b.now) || b.atHome(e.Placement.Cell) || b.onShift(id) || b.grieving(id) {
		return spatialEffect{}, false
	}
	for _, other := range b.sortedActors() {
		if !b.canPick(id, other) || b.isFamily(id, other) || b.likes(id, other) || b.sameGang(id, other) || b.isOfficer(other) || b.inPockets(other) == 0 {
			continue
		}
		if b.chance("tries/"+id+"/"+other, uint64(b.now), uint64(b.numberOf(id, pickOutOf)), int64(1+b.cover(id, other)/coverHelps)) {
			if effect := act(Proposal{Action: ActionPickPocket, Args: ActionArgs{Target: other}}); effect.kind != "" {
				return effect, true
			}
		}
	}
	return spatialEffect{}, false
}

func (b *Town) validCrook(e SpatialEntity) bool {
	return (e.Crook == "" || slices.Contains([]string{crookPockets, crookBurglar, crookFence}, e.Crook) && b.brawls() && e.Kind == Actor) && e.Fingers >= 0 && e.Fingers <= mostFingers &&
		(e.Fingers == 0 || b.brawls()) && e.Missed >= 0 && (e.Missed == 0) == (e.MissedAt == 0)
}
