// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"regexp"
	"slices"
)

// Rolls and wounds (version 264, docs/plans/law-and-combat.md, step 2).
// Anyone can attack anyone within reach: the player and the townsfolk by the
// same rules, whether the player sees it or not.
//
//   - A blow. The attacker rolls 1 to 20 and adds half their coordination,
//     against a defence of 8 and a quarter of the other's coordination and
//     perception together. A 20 always lands and hits twice as hard; a 1
//     always misses.
//   - Wounds. A blow that lands does 1 and a quarter of the attacker's
//     strength. Wounds add up, and are told as states, never numbers:
//     bruised, hurt, then down. Someone down can't get up or talk until a
//     wound heals, a step every two hours. Nobody dies of it.
//   - The one hit thinks less of whoever hit them, and trusts them less.
//     So does anyone who sees it, and anyone told of it who trusts the teller.
//   - Reactions by nature. Whoever was hit, and whoever saw it, reacts in
//     their own way. The strong, or those who care for the one hit, step in
//     or hit back; the outgoing shout for help; the rest get away home. An
//     officer who sees it comes, as to a shout.
//   - A fight is heard, as a scuffle, five squares off.
const (
	downAt   = 6 // Wounds at which someone goes down.
	mostHurt = 8 // The most wounds anyone carries.

	ActionAttack ActionKind     = "attack"
	SightAttack  ActionKind     = "hit"      // Seeing someone hit someone else.
	SightSwing   ActionKind     = "swing_at" // In the journal only: a blow at the player that missed.
	Scuffle      PerceptionKind = "scuffle"
)

// Seeded: each draws its own (seeded_number.go).
var (
	reactFor   = seededNumber{"react for", 8, 15}    // Minutes someone keeps up a reaction to a fight.
	keepFights = seededNumber{"keep fights", 45, 90} // Minutes a fight stays in the town's mind, for now.
	healEvery  = seededNumber{"heal every", 90, 150} // Minutes for a wound to heal a step.
)

// Fight is one blow, landed or not, remembered for a while.
type Fight struct {
	Attacker, Victim string
	At               CellPosition // Where the victim stood.
	Tick             int64
	Harm             int `json:",omitempty"` // Wounds the blow did, in a sized town (arrest.go).
}

// Reaction is what someone does about a fight they were in or saw.
type Reaction struct {
	Who, Attacker, Victim string
	How                   string // stepIn, callForHelp or getAway.
	Since                 int64
}

const (
	stepIn      = "step_in"
	callForHelp = "call_for_help"
	getAway     = "get_away"
)

func (e SpatialEntity) down() bool { return e.Hurt >= downAt }

// woundWord is a state for so many wounds: "", bruised, hurt or down.
func woundWord(hurt int) string {
	switch {
	case hurt >= downAt:
		return "down"
	case hurt >= 3:
		return "hurt"
	case hurt >= 1:
		return "bruised"
	}
	return ""
}

func atLeastOne(n int) int { return max(n, 1) }

// attack is one blow at someone within reach.
func (b *Town) attack(view Observation, actor SpatialEntity, target string, heavy bool) (spatialEffect, *actionFailure) {
	if b.NoFights {
		return spatialEffect{}, &actionFailure{"action_unavailable", "Fighting is off in this town."}
	}
	them := b.Entities[target]
	if target == view.ObserverID || them.Kind != Actor {
		return spatialEffect{}, b.invalidRequest("fail-attack-who", "You can only attack a person.")
	}
	name := b.theName(target)
	if them.down() {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-attack-down", capitalize(name)+" is down already.")
	}
	at, there := actor.Placement.Cell, them.Placement.Cell
	if !view.hasTarget(target) || at.FloorID != there.FloorID || !inReach(at, there) && !b.shoots(view.ObserverID, target) {
		return spatialEffect{}, b.walkOverFirst(view, target)
	}
	if b.flying(target) != b.flying(view.ObserverID) && !b.shoots(view.ObserverID, target) { // brawl_magic.go
		if b.flying(target) {
			return spatialEffect{}, &actionFailure{"target_unavailable", fillVars(b.packLine("fail-attack-flying", "{Name} is up in the air, out of your reach. Cast at them, or wait for them to come down."), map[string]string{"Name": capitalize(name)})}
		}
		return spatialEffect{}, &actionFailure{"target_unavailable", b.packLine("fail-attack-from-air", "You're up in the air. Cast from here, or land first.")}
	}
	if b.brawls() {
		return b.brawlAttack(view.ObserverID, actor, target, heavy), nil // brawl.go
	}
	roll := 1 + int(seededSample(b.Seed, "attack/"+view.ObserverID+"/"+target, uint64(b.now))%20)
	defence := 8 + (atLeastOne(them.Coordination)+atLeastOne(them.Perception))/4
	if b.isOfficer(target) { // Recruits too (join_law.go).
		defence += b.numberOf(target, lawDefence) // The law is hard to land a blow on (arrest.go).
	}
	damage := 0
	defence += b.fightingEdge(them) // master.go
	aim := atLeastOne(actor.Coordination)/2 + b.fightingEdge(actor) - b.tiredPenalty(view.ObserverID, actor, b.now)
	if roll == 20 || roll > 1 && roll+aim >= defence {
		damage = 1 + atLeastOne(b.strengthNow(actor))/4 + b.fightingWeight(actor)
		if roll == 20 {
			damage *= 2
		}
	}
	vars := map[string]string{"name": name, "Name": capitalize(name)}
	message := b.fillPhrase("fight-miss", "You swing at "+name+" and miss.", vars)
	if damage > 0 {
		message = b.fillPhrase("fight-hit", "You hit "+name+".", vars) + " " + b.woundLine(target, min(them.Hurt+damage, mostHurt))
	}
	return spatialEffect{kind: "actor_attacked", payload: EventPayload{Target: target, Delta: int64(damage), Destination: there},
		message: message, entityID: view.ObserverID, entity: actor}, nil
}

// woundLine is how someone looks with so many wounds.
func (b *Town) woundLine(id string, hurt int) string {
	name := capitalize(b.theName(id))
	vars := map[string]string{"Name": name}
	switch woundWord(hurt) {
	case "down":
		return b.fillPhrase("fight-goes-down", name+" goes down.", vars)
	case "hurt":
		return b.fillPhrase("fight-looks-hurt", name+" looks hurt.", vars)
	}
	return b.fillPhrase("fight-looks-bruised", name+" looks bruised.", vars)
}

// yourWound is how the player feels with so many wounds.
func (b *Town) yourWound(hurt int) string {
	switch woundWord(hurt) {
	case "down":
		return b.phrase("fight-you-down", "You go down, and can't get up.")
	case "hurt":
		return b.phrase("fight-you-hurt", "You're hurt.")
	case "bruised":
		return b.phrase("fight-you-bruised", "You're bruised.")
	}
	return ""
}

// officerSeenMessage is an officer reaching someone else, as the player sees it.
func (b *Town) officerSeenMessage(e Event) string {
	who, whom := capitalize(b.theName(e.ActorID)), b.theName(e.Payload.Target)
	return b.fillPhrase("law-officer-seen", who+" hurries up to "+whom+" and asks what the trouble is.", map[string]string{"Name": who, "name": whom})
}

// struckMessage is a blow at the player, as they feel it.
func (b *Town) struckMessage(e Event) string {
	name := capitalize(b.theName(e.ActorID))
	if e.Payload.Blow != nil {
		return b.blowTold(*e.Payload.Blow, e.ActorID, "you", int(e.Payload.Delta), b.before(e))
	}
	if e.Payload.Delta == 0 {
		return b.fillPhrase("fight-missed-you", name+" swings at you and misses.", map[string]string{"Name": name})
	}
	return b.fillPhrase("fight-hit-you", name+" hits you!", map[string]string{"Name": name}) + " " + b.yourWound(b.Entities[e.Payload.Target].Hurt)
}

// seenFightMessage is a blow between two others, as the player sees it.
func (b *Town) seenFightMessage(e Event) string {
	who, whom := capitalize(b.theName(e.ActorID)), b.theName(e.Payload.Target)
	vars := map[string]string{"Name": who, "name": whom}
	if e.Payload.Blow != nil {
		return b.blowTold(*e.Payload.Blow, e.ActorID, e.Payload.Target, int(e.Payload.Delta), b.before(e))
	}
	if e.Payload.Delta == 0 {
		return b.fillPhrase("fight-seen-miss", who+" swings at "+whom+" and misses.", vars)
	}
	return b.fillPhrase("fight-seen-hit", who+" hits "+whom+".", vars) + " " + b.woundLine(e.Payload.Target, b.Entities[e.Payload.Target].Hurt)
}

// struck applies a blow: the wound, the victim's view of whoever hit them,
// what they do about it, and the town's memory of it.
func (b *Town) struck(event Event) {
	if event.Kind != "actor_attacked" {
		return
	}
	victim, attacker := event.Payload.Target, event.ActorID
	e := b.Entities[victim]
	wasDown := e.down()
	if event.Payload.Delta > 0 || event.Payload.Blow != nil && event.Payload.Blow.Shield+event.Payload.Blow.Beside > 0 {
		if event.Payload.Blow != nil {
			b.takeBlow(victim, &e, int(event.Payload.Delta), *event.Payload.Blow, event.Tick) // brawl.go
		} else {
			e.Hurt = min(e.Hurt+int(event.Payload.Delta), mostHurt)
		}
		e.HurtTick = event.Tick
	}
	b.irritate(&e, victim, 2)
	b.Entities[victim] = e
	if a, ok := b.Entities[attacker]; ok && b.sleepQualityOn() {
		a.WrongAt = event.Tick // Weighs on their night (sleep_quality.go).
		b.Entities[attacker] = a
	}
	b.trustLess(victim, attacker, 2)
	b.coolTo(victim, attacker)
	b.coolTo(victim, attacker)
	b.Fights = append(slices.DeleteFunc(slices.Clone(b.Fights), func(f Fight) bool { return event.Tick-f.Tick > b.minutes(keepFights) }),
		Fight{Attacker: attacker, Victim: victim, At: event.Payload.Destination, Tick: event.Tick, Harm: b.harmRecorded(event)})
	b.reactToFight(victim, attacker, victim, event.Tick)
	if e.down() {
		b.Reactions = slices.DeleteFunc(slices.Clone(b.Reactions), func(r Reaction) bool { return r.Who == victim })
		if !wasDown {
			b.sink(victim, attacker, event.Tick) // brawl_dying.go
		}
	}
}

// harmRecorded is the wounds a blow did, kept in a sized town.
func (b *Town) harmRecorded(event Event) int {
	if event.Payload.Blow != nil && event.Payload.Delta > 0 { // The brawler's health, as the town's wounds.
		return max(1, int(event.Payload.Delta)*downAt/b.mostHealth())
	}
	return int(event.Payload.Delta)
}

// witnessFight records the blow for everyone else who saw both people. They
// think less of whoever struck, and react.
func (b *Town) witnessFight(event Event) {
	if event.Kind != "actor_attacked" {
		return
	}
	attacker, victim := event.ActorID, event.Payload.Target
	where := event.Payload.Destination
	entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: attacker, Target: victim, Action: SightAttack}
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range b.Entities {
			if !yield(id) {
				return
			}
		}
	}) {
		e := b.Entities[id]
		if e.Kind != Actor || !e.aware() || id == attacker || id == victim || e.Placement.Cell.FloorID != where.FloorID ||
			chebyshev(e.Placement.Cell, where) > shoutReach {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(attacker) || !view.hasTarget(victim) {
			continue
		}
		if event.Payload.Delta > 0 {
			b.appendSighting(id, entry) // A swing that missed isn't worth telling.
		}
		if !b.standsUpFor(id, attacker, victim) { // Nobody thinks less of the one they're defending for hitting back.
			b.trustLess(id, attacker, 1)
			b.coolTo(id, attacker)
		}
		b.reactToFight(id, attacker, victim, event.Tick)
	}
}

// hearFight lets a told blow shape the hearer's view of whoever struck,
// unless they distrust the teller.
func (b *Town) hearFight(event Event) {
	x := event.Payload.Dialogue
	told := func(teller, hearer string, source uint64) {
		fact, ok := b.entryAt(teller, source)
		if source == 0 || !ok || fact.Action != SightAttack || hearer == fact.Subject || b.distrusts(hearer, teller) {
			return
		}
		b.coolTo(hearer, fact.Subject)
	}
	told(event.ActorID, event.Payload.Target, x.SpeakerSource)
	told(event.Payload.Target, event.ActorID, x.ReplySource)
}

func chebyshev(a, c CellPosition) int {
	return max(abs(a.X-c.X), abs(a.Y-c.Y))
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// reactToFight sets what someone does about a fight, by their nature. The player
// decides for themselves; an officer comes, as to a shout.
func (b *Town) reactToFight(id, attacker, victim string, tick int64) {
	if b.recruitOnShift(id, tick) {
		b.fetchLaw(b.Entities[victim].Placement.Cell, victim, tick) // A recruit fetches the law (join_law.go).
		return
	}
	if id == b.playerID() || !b.Entities[id].aware() {
		return
	}
	if bz := b.station(); bz != nil && slices.Contains(staffOf(bz), id) {
		if b.fetchLaw(b.Entities[victim].Placement.Cell, victim, tick) {
			return // Every officer comes for whoever started it (arrest.go).
		}
		if !slices.ContainsFunc(b.Callouts, func(c Callout) bool { return c.Officer == id }) {
			b.Callouts = append(slices.Clip(b.Callouts), Callout{Officer: id, Caller: victim, At: b.Entities[victim].Placement.Cell, Since: tick})
		}
		return
	}
	if b.standsUpFor(id, attacker, victim) {
		return // They're already standing up for this one, who has only hit back.
	}
	e := b.Entities[id]
	nudge := int(seededSample(b.Seed, "react/"+id+"/"+attacker, uint64(tick))%4) - 1 // -1 to 2: no two alike.
	strong := b.strengthNow(e)+nudge >= b.strengthNow(b.Entities[attacker])
	how := getAway
	switch {
	case id == victim && (strong || e.Warm+nudge <= 3):
		how = stepIn // Hit back.
	case id != victim && b.sameGang(id, victim) && !b.sameGang(id, attacker):
		how = stepIn // Their own (brawl_gangs.go).
	case id != victim && (b.isFamily(id, victim) || b.likes(id, victim)) && strong:
		how = stepIn
	case id != victim && e.Strength+nudge >= 8 && e.Warm >= 6:
		how = stepIn
	case e.Outgoing+nudge >= 5:
		how = callForHelp
	}
	b.Reactions = append(slices.DeleteFunc(slices.Clone(b.Reactions), func(r Reaction) bool { return r.Who == id }),
		Reaction{Who: id, Attacker: attacker, Victim: victim, How: how, Since: tick})
}

// standsUpFor reports whether someone has stepped in on one side of a fight.
func (b *Town) standsUpFor(id, whom, against string) bool {
	return slices.ContainsFunc(b.Reactions, func(r Reaction) bool {
		return r.Who == id && r.How == stepIn && r.Attacker == against && r.Victim == whom
	})
}

// endReaction takes someone's reaction off.
func (b *Town) endReaction(id string) {
	b.Reactions = slices.DeleteFunc(slices.Clone(b.Reactions), func(r Reaction) bool { return r.Who == id })
}

// reactTurn is someone's move in answer to a fight.
func (b *Town) reactTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	i := slices.IndexFunc(b.Reactions, func(r Reaction) bool { return r.Who == id })
	if i < 0 {
		return spatialEffect{}, false
	}
	r := b.Reactions[i]
	if tick-r.Since > b.minutesOf(id, reactFor) {
		b.endReaction(id)
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	switch r.How {
	case callForHelp:
		b.endReaction(id)
		return act(Proposal{Action: ActionShout}), true
	case getAway:
		home := b.homeOf(id)
		switch {
		case home == nil || b.homeAt(at) == home:
			b.endReaction(id)
			return spatialEffect{}, false
		case b.homeAt(at) != nil || b.businessAt(at) != nil:
			return act(Proposal{Action: ActionGoOut}), true
		}
		if power, ok := b.escapeMove(id, home.Outside); ok {
			if effect := act(power); effect.kind != "" {
				return effect, true // brawl_magic.go
			}
		}
		return act(Proposal{Action: ActionGoHome}), true
	}
	foe := r.Attacker
	them := b.Entities[foe]
	if them.down() && b.robs(id, foe) {
		b.endReaction(id)
		return act(Proposal{Action: ActionRob, Args: ActionArgs{Target: foe}}), true // brawl_town.go
	}
	if them.down() || !them.aware() && foe != b.playerID() || them.Placement.Cell.FloorID != at.FloorID {
		b.endReaction(id)
		return spatialEffect{}, false
	}
	if !b.stillFighting(foe, tick) && tick > r.Since {
		b.endReaction(id) // They've stopped: so does this one.
		return spatialEffect{}, false
	}
	if b.brawls() {
		if move, ok := b.coverMove(id, foe); ok {
			if effect := act(move); effect.kind != "" {
				return effect, true
			}
		}
	}
	if !inReach(at, them.Placement.Cell) {
		if cast, ok := b.castMove(id, foe, false); ok {
			if effect := act(cast); effect.kind != "" {
				return effect, true // From where they stand, if they can see them (brawl_magic.go).
			}
		}
		if a, ok := armOf(b.Entities[b.carriesArm(id)].wareName()); ok && a.far && b.brawls() {
			if ready, ok := b.armsMove(id); ok {
				return act(ready), true
			}
		}
		if b.shoots(id, foe) {
			if effect := act(Proposal{Action: ActionAttack, Args: ActionArgs{Target: foe}}); effect.kind != "" {
				return effect, true
			}
		}
	}
	if inReach(at, them.Placement.Cell) {
		if b.brawls() {
			return act(b.brawlMove(id, foe)), true // brawl.go
		}
		return act(Proposal{Action: ActionAttack, Args: ActionArgs{Target: foe}}), true
	}
	// Follow the same visible approach as the player for Fire speed.
	// If sight is lost, keep the ordinary single step around cover.
	if b.quickened(id) {
		if effect := act(Proposal{Action: ActionApproach, Args: ActionArgs{Target: foe}}); effect.kind != "" {
			return effect, true
		}
	}
	goal := them.Placement.Cell
	next, dir, ok := b.routeStep(at, func(cell CellPosition) bool { return inReach(cell, goal) })
	if !ok {
		b.endReaction(id)
		return spatialEffect{}, false
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}, true
	}
	return effect, true
}

// A crate still helps against spells from the side. Prefer one that
// also breaks the line of sight. If none is within reach, spend a
// step getting behind one, then reassess the threat next turn.
func (b *Town) coverMove(id, foe string) (Proposal, bool) {
	e := b.Entities[id]
	if e.HiddenBehind != "" || b.flying(id) || b.nearFoe(id, foe) && !b.flying(foe) {
		return Proposal{}, false
	}
	f := b.fighter(id, e)
	if f.Health*2 > b.mostHealth() && (!b.spells() || f.Kind == kindSlop || 2*f.Shield > mostShield(f.Kind)) {
		return Proposal{}, false
	}
	if !b.seesPerson(id, foe) || !b.spells() && !b.shoots(foe, id) {
		return Proposal{}, false
	}
	from, threat := e.Placement.Cell, b.Entities[foe].Placement.Cell
	var fallback Proposal
	for _, cover := range b.containersOn(from.FloorID) {
		if !b.Entities[cover].ProvidesCover || manhattanDistance(from, b.Entities[cover].Placement.Cell) > 2 {
			continue
		}
		mask := b.withCover(b.opaqueCells(from.FloorID), cover)
		if b.canHideBehind(e, cover) {
			hide := Proposal{Action: ActionHide, Args: ActionArgs{Target: cover}}
			if !mask.canSee(threat.X, threat.Y, from.X, from.Y) {
				return hide, true
			}
			if b.spells() {
				fallback = hide
			}
			continue
		}
		if fallback.Action != "" {
			continue
		}
		for _, d := range []Direction{North, East, South, West} {
			at, _ := from.neighbor(d)
			if !b.isFloorCell(at) || b.frontDoorway(at) || inReach(at, threat) || mask.canSee(threat.X, threat.Y, at.X, at.Y) {
				continue
			}
			step, fail := b.move(id, e, d)
			if fail == nil && step.yieldID == "" && step.entity.Placement.Cell == at && b.canHideBehind(step.entity, cover) {
				fallback = Proposal{Action: ActionMove, Args: ActionArgs{Direction: d}}
				break
			}
		}
	}
	return fallback, fallback.Action != ""
}

// stillFighting reports a blow by id this minute or the last.
func (b *Town) stillFighting(id string, tick int64) bool {
	return slices.ContainsFunc(b.Fights, func(f Fight) bool { return f.Attacker == id && tick-f.Tick <= 1 })
}

// heal takes a step off wounds about two hours old.
func (b *Town) heal(tick int64) {
	b.letDeedGo(tick)     // rewind.go
	b.sinkAway(tick)      // brawl_dying.go
	b.sendBearers(tick)   // For the dead (laying_out.go).
	b.answerKilling(tick) // brawl_dying.go
	b.mysteryLaw(tick)    // mystery_law.go
	for id, e := range b.Entities {
		if e.Hurt > 0 && e.Sinking == nil && tick-e.HurtTick >= b.minutesOf(id, healEvery) {
			e.Hurt, e.HurtTick = e.Hurt-1, tick
			b.Entities[id] = e
		}
	}
}

// downAllows is what someone down can still do: lie there, listen, or shout.
func downAllows(action ActionKind) bool {
	switch action {
	case ActionWait, ActionRest, ActionListen, ActionShout:
		return true
	}
	return false
}

// foughtNear reports a blow near where a shout came from, in the last half
// hour: what the one who shouted can tell an officer.
func (b *Town) foughtNear(at CellPosition, tick int64) bool {
	return slices.ContainsFunc(b.Fights, func(f Fight) bool {
		return tick-f.Tick <= b.minutes(answerFor) && f.At.FloorID == at.FloorID && chebyshev(f.At, at) <= shoutReach
	})
}

// attackPhrase is "Oskar Novak hit the baker", for reports.
func (b *Town) attackPhrase(fact NotebookEntry, me, you string) string {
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
	return b.fillPhrase("observed-hit", who+" hit "+whom, map[string]string{"who": who, "whom": whom})
}

func (b *Town) validFightSighting(owner string, e NotebookEntry) error {
	if b.Entities[e.Subject].Kind != Actor || b.Entities[e.Target].Kind != Actor || e.Subject == e.Target || e.Subject == owner || e.Target == owner {
		return fmt.Errorf("invalid fight sighting for %q at sequence %d", owner, e.SourceSequence)
	}
	return nil
}

// validFights checks wounds, the fights remembered and the reactions to them.
func (b *Town) validFights() error {
	for id, e := range b.Entities {
		if err := b.validSinking(id, e); err != nil { // brawl_dying.go
			return err
		}
		if err := b.validFighter(id, e); err != nil {
			return err
		}
		if e.Hurt != 0 && (e.Kind != Actor || e.Hurt < 0 || e.Hurt > mostHurt) || e.HurtTick < 0 {
			return fmt.Errorf("invalid wounds for %q", id)
		}
	}
	for _, f := range b.Fights {
		if b.Entities[f.Attacker].Kind != Actor || b.Entities[f.Victim].Kind != Actor || f.Attacker == f.Victim || !b.isFloorCell(f.At) || f.Tick < 0 ||
			f.Harm < 0 {
			return fmt.Errorf("invalid fight")
		}
	}
	seen := map[string]bool{}
	for _, r := range b.Reactions {
		if b.Entities[r.Who].Kind != Actor || b.Entities[r.Attacker].Kind != Actor || b.Entities[r.Victim].Kind != Actor || seen[r.Who] ||
			r.How != stepIn && r.How != callForHelp && r.How != getAway || r.Since < 0 {
			return fmt.Errorf("invalid reaction")
		}
		seen[r.Who] = true
	}
	return nil
}

var (
	youHit  = regexp.MustCompile(`^You hit (.+?)\.`)
	youMiss = regexp.MustCompile(`^You swing at (.+) and miss\.$`)
)

// journalFightLine puts a blow in the player's own words, for the journal.
func journalFightLine(b *Town, sentence string) (string, bool) {
	if m := youHit.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-fight-hit", "I hit "+m[1]+".", map[string]string{"name": m[1]}), true
	}
	if m := youMiss.FindStringSubmatch(sentence); m != nil {
		return b.fillPhrase("journal-fight-miss", "I swung at "+m[1]+" and missed.", map[string]string{"name": m[1]}), true
	}
	return "", false
}

// Fighting reports whether two people have come to blows lately, whoever
// struck first.
func (s Scene) Fighting(b *Town, other string) bool {
	return b.fightingAt(s.ObserverID, other, s.tick)
}
func (b *Town) fightingAt(one, other string, tick int64) bool {
	return b.boxing(one, other) || slices.ContainsFunc(b.Fights, func(f Fight) bool {
		return f.activeAt(tick) && (f.Attacker == one && f.Victim == other || f.Attacker == other && f.Victim == one)
	})
}
