// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// The law comes (version 265, docs/plans/law-and-combat.md, step 3).
//
//   - Fetched. An officer who learns of a fight, by seeing it, hearing a shout
//     near it or answering the station phone about it, sends every officer
//     after whoever started it: more than one comes.
//   - Taken away. Reaching them, wherever they've gone (into a shop, or to
//     their own front door), an officer takes hold of them and walks them to
//     the cell at the back of the station. There's no fighting the law in
//     the base game: an officer is hard to land a blow on, and the taking
//     isn't a fight.
//   - Time served follows the harm done: an hour, and an hour more for every
//     wound they dealt in that fight, up to twelve. In the cell they can wait,
//     rest, listen, talk and shout, and nothing else. When the time is up the
//     cell is unlocked and they're out on the street.
//   - Remembered. The town keeps a record of every offence. Whoever sees
//     someone taken away remembers it, tells it on, and trusts them less; so
//     does anyone who hears it from someone they trust.
const (
	SightArrest ActionKind = "taken_away" // Seeing an officer take someone away.
)

// Seeded: each draws its own (seeded_number.go).
var (
	pursueFor  = seededNumber{"pursue for", 2 * 60, 4 * 60}   // Minutes the law keeps after an offender.
	mostServed = seededNumber{"most served", 8 * 60, 16 * 60} // The longest anyone is held.
	lawDefence = seededNumber{"law defence", 4, 8}            // How much harder an officer is to land a blow on.
)

// Offence is the town's record of someone taken away for a fight.
type Offence struct {
	Offender, Victim, Officer string
	Harm                      int // Wounds dealt.
	Tick                      int64
}

// started is who started the fight near a place in the last half hour, and
// how much harm they did in it.
func (b *Town) started(at CellPosition, tick int64) (offender, victim string, harm int) {
	for _, f := range b.Fights {
		if tick-f.Tick > b.minutes(answerFor) || f.At.FloorID != at.FloorID || chebyshev(f.At, at) > shoutReach {
			continue
		}
		if offender == "" {
			offender, victim = f.Attacker, f.Victim
		}
		if f.Attacker == offender {
			harm += f.Harm
		}
	}
	return offender, victim, harm
}

// fetchLaw sends every officer who can come after whoever started the fight
// near a place.
func (b *Town) fetchLaw(at CellPosition, caller string, tick int64) bool {
	bz := b.station()
	if bz == nil || b.shopDown(bz) { // Nowhere to hold anybody until it's back (building_ruin.go).
		return false
	}
	offender, victim, harm := b.started(at, tick)
	if offender == "" || b.Entities[offender].HeldUntil > 0 {
		return false
	}
	if caller == "" || caller == offender {
		caller = victim
	}
	for _, id := range staffOf(bz) {
		if id == offender || !b.Entities[id].aware() || b.Entities[id].HeldUntil > 0 {
			continue
		}
		b.endCallout(id)
		b.Callouts = append(slices.Clip(b.Callouts), Callout{Officer: id, Caller: caller, At: at, Since: tick, Offender: offender, Victim: victim, Harm: harm})
	}
	b.recruitCallouts(Callout{Caller: caller, At: at, Since: tick, Offender: offender, Victim: victim, Harm: harm}) // join_law.go
	return true
}

// pursue is an officer's step after an offender, and taking them away on
// reaching them.
func (b *Town) pursue(id string, e SpatialEntity, c Callout, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	them := b.Entities[c.Offender]
	if b.shopDown(b.station()) || them.HeldUntil > 0 || them.Kind != Actor || tick-c.Since > b.minutes(pursueFor) && !c.ForGood {
		b.endCallout(id)
		return spatialEffect{}, false
	}
	at, there := e.Placement.Cell, them.Placement.Cell
	home := b.homeAt(there)
	if at.FloorID == there.FloorID && inReach(at, there) {
		if b.flying(c.Offender) && !b.flying(id) { // Up in the air, out of a hand's reach (brawl_magic.go).
			if cast, ok := b.castMove(id, c.Offender, false); ok {
				return act(cast), true
			}
			return spatialEffect{}, true
		}
		if effect, ok := b.lawsMove(id, e, c, act); ok {
			return effect, true // Not come quietly (brawl.go).
		}
		return b.arrest(id, e, c), true
	}
	if home != nil && at == home.Outside {
		effect := b.arrest(id, e, c)
		effect.payload.Verdict = "door" // A knock, and they're taken from the step.
		return effect, true
	}
	goal := there
	switch shop := b.businessAt(there); {
	case shop != nil && at.FloorID != shop.FloorID:
		if b.businessAt(at) != nil || b.atHome(at) {
			return act(Proposal{Action: ActionGoOut}), true
		}
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: shop.FloorID}}), true
	case shop == nil && (b.businessAt(at) != nil || b.atHome(at)):
		return act(Proposal{Action: ActionGoOut}), true
	case home != nil:
		goal = home.Outside // To their door.
	}
	next, dir, ok := b.routeStep(at, func(cell CellPosition) bool {
		return cell == goal || cell.FloorID == there.FloorID && inReach(cell, there)
	})
	if !ok {
		return spatialEffect{}, true // Waiting for a way through.
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}, true
	}
	return effect, true
}

// arrest is an officer taking someone to the cell.
func (b *Town) arrest(id string, e SpatialEntity, c Callout) spatialEffect {
	served := int64(min(60*(1+c.Harm), b.number(mostServed)))
	forGood := ""
	if p, ok := b.deathOf(c.Victim); ok && p.By == c.Offender {
		served = b.minutes(killingServed) // brawl_dying.go
	}
	if c.ForGood {
		served, forGood = heldForGood, "for_good" // A named culprit (mystery_law.go).
	}
	b.endCallout(id)
	bz := b.station()
	e.Placement = Placement{Cell: bz.Entry} // Back at the station with them.
	e.Seated = false
	return spatialEffect{kind: "actor_arrested", payload: EventPayload{Target: c.Offender, Victim: c.Victim, Value: uint64(c.Harm), Delta: served, Destination: b.lockUp(), Body: forGood},
		entityID: id, entity: e}
}

// lockUp is the cell: the square at the station farthest from its door.
func (b *Town) lockUp() CellPosition {
	bz := b.station()
	best, far := bz.Entry, -1
	for y, row := range bz.Cells {
		for x, cell := range row {
			c := CellPosition{FloorID: bz.FloorID, X: x, Y: y}
			if !cell.Wall && chebyshev(c, bz.Entry) > far {
				best, far = c, chebyshev(c, bz.Entry)
			}
		}
	}
	return best
}

// takenAway applies an arrest: the offender is in the cell, the fight is
// over, and the town remembers.
func (b *Town) takenAway(event Event) {
	if event.Kind != "actor_arrested" {
		return
	}
	offender := event.Payload.Target
	o := b.Entities[offender]
	from := o.Placement.Cell
	lockUp := func() {
		o := b.Entities[offender]
		o.Placement = Placement{Cell: event.Payload.Destination}
		o.Packets = 0 // The law has them (brawl_trade.go).
		o.HeldUntil = event.Tick + event.Payload.Delta
		if o.BusyWith == ActionStudy && o.ReadingFrom != 0 {
			b.finishStudy(offender, &o, event.Tick) // Count the sitting cut short (reading.go).
		}
		o.Seated, o.HiddenBehind, o.BusyWith, o.BusyUntil, o.ReadingFrom = false, "", "", 0, 0
		b.Entities[offender] = o
	}
	// In a sized town, those beside the arrest see it before the
	// offender is led off; before, only those who could still see them after.
	early := true
	if !early {
		lockUp()
	}
	victim, harm := event.Payload.Victim, int(event.Payload.Value)
	if p, ok := b.deathOf(victim); ok && p.By == offender && !p.Answered {
		p.Answered = true // brawl_dying.go
		b.setPassing(p)
	}
	b.Callouts = slices.DeleteFunc(slices.Clone(b.Callouts), func(c Callout) bool { return c.Offender == offender || c.Officer == offender })
	b.Reactions = slices.DeleteFunc(slices.Clone(b.Reactions), func(r Reaction) bool { return r.Who == offender || r.Attacker == offender })
	b.offerKeepsake(offender) // rewind.go
	if victim != "" && victim != offender {
		b.Record = append(slices.Clip(b.Record), Offence{Offender: offender, Victim: victim, Officer: event.ActorID, Harm: harm, Tick: event.Tick})
	}
	// Those who see it remember.
	entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Target: offender, Action: SightArrest}
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range b.Entities {
			if !yield(id) {
				return
			}
		}
	}) {
		e := b.Entities[id]
		if e.Kind != Actor || !e.aware() || id == event.ActorID || id == offender || e.Placement.Cell.FloorID != from.FloorID || chebyshev(e.Placement.Cell, from) > shoutReach {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(event.ActorID) && !view.hasTarget(offender) {
			continue
		}
		b.appendSighting(id, entry)
		b.trustLess(id, offender, 1)
	}
	if early {
		lockUp()
	}
}

// hearArrest lets a told arrest lower the hearer's trust in whoever was taken.
func (b *Town) hearArrest(event Event) {
	x := event.Payload.Dialogue
	told := func(teller, hearer string, source uint64) {
		fact, ok := b.entryAt(teller, source)
		if source == 0 || !ok || fact.Action != SightArrest || hearer == fact.Target || b.distrusts(hearer, teller) {
			return
		}
		b.trustLess(hearer, fact.Target, 1)
	}
	told(event.ActorID, event.Payload.Target, x.SpeakerSource)
	told(event.Payload.Target, event.ActorID, x.ReplySource)
}

// heldAllows is what someone in the cell can do.
func heldAllows(action ActionKind) bool {
	switch action {
	case ActionWait, ActionRest, ActionListen, ActionShout, ActionSpeak, ActionGreet, ActionIntroduce, ActionExamine, ActionRefuse, ActionRead, ActionToilet:
		return true
	}
	return false
}

// release lets someone out of the cell when their time is up.
func (b *Town) release(id string, e SpatialEntity, action ActionKind) spatialEffect {
	e.HeldUntil = 0
	e.Placement = Placement{Cell: b.station().Outside}
	message := b.releasedLine()
	if action == ActionWait {
		message = b.waitMessage() + "\n" + message // Told as news, in a long wait.
	}
	return spatialEffect{kind: "actor_released", entityID: id, entity: e, message: message}
}

func (b *Town) releasedLine() string {
	return b.phrase("law-released", "An officer unlocks the cell. You're free to go, and step out onto the street.")
}

// servedWords is how long someone is held, in words.
func servedWords(minutes int64) string {
	hours := (minutes + 30) / 60
	if hours <= 1 {
		return "an hour"
	}
	if hours > 10 {
		return []string{"eleven", "twelve"}[min(hours, 12)-11] + " hours"
	}
	return numberWord(int(hours)) + " hours"
}

// arrestMessage is an arrest, told to whoever was taken.
func (b *Town) arrestMessage(e Event) string {
	name := b.theName(e.ActorID)
	if e.Payload.Verdict == "door" {
		return b.fillPhrase("law-arrested-you-door", "There's a knock at your door. "+capitalize(name)+" is on the step. “There you are. You're coming with me.” "+
			capitalize(name)+" walks you to the "+b.Law.Name+" and locks you in the cell. You're to be held for "+servedWords(e.Payload.Delta)+".",
			map[string]string{"name": name, "Name": capitalize(name), "place": b.Law.Name, "time": servedWords(e.Payload.Delta)})
	}
	return b.fillPhrase("law-arrested-you", capitalize(name)+" takes hold of your arm. “That's enough of that. You're coming with me.” "+
		capitalize(name)+" walks you to the "+b.Law.Name+" and locks you in the cell. You're to be held for "+servedWords(e.Payload.Delta)+".",
		map[string]string{"name": name, "Name": capitalize(name), "place": b.Law.Name, "time": servedWords(e.Payload.Delta)})
}

// arrestSeenMessage is an arrest, as an onlooker sees it.
func (b *Town) arrestSeenMessage(e Event) string {
	who, whom := capitalize(b.theName(e.ActorID)), b.theName(e.Payload.Target)
	return b.fillPhrase("law-arrest-seen", who+" takes "+whom+" away to the "+b.Law.Name+".", map[string]string{"Name": who, "name": whom, "place": b.Law.Name})
}

// arrestPhrase is "Caspian Achterberg take Lina Rossi away", for reports.
func (b *Town) arrestPhrase(fact NotebookEntry, me, you string) string {
	who, whom := b.personName(fact.Subject), b.personName(fact.Target)
	switch fact.Subject {
	case me:
		who = "me"
	case you:
		who = "you"
	}
	switch fact.Target {
	case me:
		whom = "me"
	case you:
		whom = "you"
	}
	return b.fillPhrase("observed-taken-away", who+" take "+whom+" away", map[string]string{"who": who, "whom": whom})
}

func (b *Town) validArrestSighting(owner string, e NotebookEntry) error {
	if b.Entities[e.Subject].Kind != Actor || b.Entities[e.Target].Kind != Actor || e.Subject == e.Target || e.Subject == owner || e.Target == owner {
		return fmt.Errorf("invalid arrest sighting for %q at sequence %d", owner, e.SourceSequence)
	}
	return nil
}

// validArrests checks who is held and the town's record.
func (b *Town) validArrests() error {
	for id, e := range b.Entities {
		if e.HeldUntil != 0 && (e.Kind != Actor || e.HeldUntil < 0 || b.station() == nil) {
			return fmt.Errorf("invalid hold for %q", id)
		}
	}
	for _, o := range b.Record {
		if b.Entities[o.Offender].Kind != Actor || b.Entities[o.Victim].Kind != Actor || b.Entities[o.Officer].Kind != Actor || o.Harm < 0 || o.Tick < 0 {
			return fmt.Errorf("invalid offence")
		}
	}
	for _, c := range b.Callouts {
		if c.Offender != "" && (b.Entities[c.Offender].Kind != Actor) {
			return fmt.Errorf("invalid callout")
		}
	}
	return nil
}
