// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// A rowdier town, with the brawler's pack (docs/plans/mods.md, "A brawler's
// pack"). The same for everyone in it.
//
//   - Bad days. Now and then someone wakes up spoiling for it: about 2 in 100
//     in a calm town, 8 in a rowdy one and 20 in a wild one, more for the
//     nervy, the careless and the cold and hardly any for the calm. On a bad
//     day, and near someone they don't care for, they may throw a punch. A
//     bad day takes one person into one fight of their own making.
//   - Knocked out. At no health someone lies where they fell until a wound
//     heals. Whoever passes can carry them to the hospital (care.go).
//   - Robbed. Someone who's down can have their pockets gone through, once,
//     by anyone with the stomach for it. Whoever sees it takes it as they'd
//     take a blow.
const (
	RowdyCalm  = "calm"
	RowdyRowdy = "rowdy"
	RowdyWild  = "wild"

	ActionRob ActionKind = "rob"

	badDayCalm, badDayRowdy, badDayWild = 20, 80, 200 // In a thousand, for a middling temper.
	middlingTemper                      = 15
)

// Seeded: each draws its own (seeded_number.go).
var (
	pocketShare = seededNumber{"pocket share", 15, 45} // Out of a hundred of what someone has, what's in their pockets.
	punchOutOf  = seededNumber{"punch out of", 40, 90} // Minutes beside someone, on a bad day, that a punch takes to come.
	robsUnder   = seededNumber{"robs under", 25, 60}   // Out of a hundred: how readily the coldest go through pockets.
)

// Rowdinesses are the new-game menu's choices, quietest first.
func Rowdinesses() []string { return []string{RowdyCalm, RowdyRowdy, RowdyWild} }

func validRowdiness(how string) error {
	if how != "" && !slices.Contains(Rowdinesses(), how) {
		return fmt.Errorf("unknown rowdiness %q: calm, rowdy or wild", how)
	}
	return nil
}

// temper is how quick someone is to flare, from 0 to 30: their nerves, and
// how little warmth and care they have.
func (b *Town) temper(id string) int {
	e := b.Entities[id]
	return max(0, e.Nerves+e.Quick()+10-e.Careful)
}

// badDay reports whether someone woke up spoiling for it today.
func (b *Town) badDay(id string) bool {
	if !b.brawls() || b.isChild(id) {
		return false
	}
	in := map[string]int{RowdyCalm: badDayCalm, RowdyWild: badDayWild}[b.Rowdiness]
	if in == 0 {
		in = badDayRowdy
	}
	return b.chance("bad-day/"+id, uint64(townDay(b.now)), 1000, int64(in*b.temper(id)/middlingTemper))
}

// roughTurn is a punch thrown on a bad day at someone standing too near.
func (b *Town) roughTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	bad := b.badDay(id)
	if !bad && b.gangOf(id) < 0 || b.isOfficer(id) || e.Hurt > 0 || e.LashedDay == townDay(b.now) || b.atHome(e.Placement.Cell) || b.underAttack(id) {
		return spatialEffect{}, false
	}
	for _, other := range b.sortedActors() {
		o := b.Entities[other]
		if other == id || !o.aware() || !inReach(e.Placement.Cell, o.Placement.Cell) || b.isChild(other) || b.isOfficer(other) ||
			b.isFamily(id, other) || b.likes(id, other) || o.HeldUntil > 0 {
			continue
		}
		in, of := int64(1), b.numberOf(id, punchOutOf)
		if feud := b.badBlood(id, other); feud > 0 {
			in, of = int64(feud), b.numberOf(id, feudOutOf) // brawl_gangs.go
		} else if !bad {
			continue
		}
		if b.distrusts(id, other) || e.Irritated > 0 {
			in *= 3
		}
		if !b.chance("punch/"+id+"/"+other, uint64(b.now), uint64(of), in) {
			continue
		}
		effect := act(b.brawlMove(id, other))
		if effect.kind != "actor_attacked" {
			return spatialEffect{}, false
		}
		effect.entity.LashedDay = townDay(b.now)
		return effect, true
	}
	return spatialEffect{}, false
}

// robs reports whether a townsperson would go through the pockets of someone
// they've just put down: the cold and the careless, some days.
func (b *Town) robs(id, down string) bool {
	return b.brawls() && !b.isOfficer(id) && !b.isFamily(id, down) && !b.likes(id, down) && b.canRob(id, down) &&
		b.chance("robs/"+id, uint64(townDay(b.now)), 100, int64(b.numberOf(id, robsUnder)*(b.temper(id)-middlingTemper)/middlingTemper))
}

func (b *Town) canRob(id, target string) bool {
	e, them := b.Entities[id], b.Entities[target]
	return b.brawls() && id != target && them.Kind == Actor && them.down() && !them.Dead && them.WardUntil == 0 && inReach(e.Placement.Cell, them.Placement.Cell) &&
		(them.Fighter == nil || !them.Fighter.Robbed) && (b.inPockets(target) > 0 || them.Packets > 0)
}

// inPockets is what someone has on them, out of all they have.
func (b *Town) inPockets(id string) int64 {
	return max(0, b.Entities[id].Money) * int64(b.numberOf(id, pocketShare)) / 100
}

// planRob is going through the pockets of someone who's down.
func (b *Town) planRob(view Observation, actor SpatialEntity, target string) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	if !b.brawls() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	them := b.Entities[target]
	if target == id || them.Kind != Actor {
		return spatialEffect{}, b.invalidRequest("fail-attack-who", "You can only attack a person.")
	}
	vars := map[string]string{"name": b.theName(target), "Name": capitalize(b.theName(target))}
	if !them.down() {
		return spatialEffect{}, &actionFailure{"action_unavailable", fillVars(b.packLine("fail-rob-up", "{Name} is on their feet, and would have something to say about that."), vars)}
	}
	if !inReach(actor.Placement.Cell, them.Placement.Cell) {
		return spatialEffect{}, b.walkOverFirst(view, target)
	}
	if !b.canRob(id, target) {
		return spatialEffect{}, &actionFailure{"action_unavailable", fillVars(b.packLine("fail-rob-empty", "{Name} has nothing on them worth taking."), vars)}
	}
	took := b.inPockets(target)
	vars["amount"] = b.amount(took)
	return spatialEffect{kind: "actor_robbed", payload: EventPayload{Target: target, Value: uint64(took), Destination: them.Placement.Cell},
		message: fillVars(b.packLine("brawl-rob", "You go through {name}'s pockets, and take {amount}."), vars), entityID: id, entity: actor}, nil
}

// robbed moves the money, and has whoever saw it think what they would of a
// blow, and do what they'd do.
func (b *Town) robbed(event Event) {
	if event.Kind != "actor_robbed" {
		return
	}
	robber, victim, took := event.ActorID, event.Payload.Target, int64(event.Payload.Value)
	r, v := b.Entities[robber], b.Entities[victim]
	took = min(took, max(0, v.Money))
	f := b.fighter(victim, v)
	f.Robbed = true
	v.Money, v.Fighter = v.Money-took, &f
	r.Money += took
	r.Packets, v.Packets = r.Packets+v.Packets, 0 // brawl_trade.go
	r.WrongAt = event.Tick                        // Weighs on their night (sleep_quality.go).
	b.Entities[robber], b.Entities[victim] = r, v
	b.trustLess(victim, robber, 2)
	b.coolTo(victim, robber)
	b.Fights = append(slices.Clip(b.Fights), Fight{Attacker: robber, Victim: victim, At: event.Payload.Destination, Tick: event.Tick, Harm: 1}) // An hour more in the cell for it.
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if id == robber || id == victim || !e.aware() || e.Placement.Cell.FloorID != event.Payload.Destination.FloorID || chebyshev(e.Placement.Cell, event.Payload.Destination) > shoutReach {
			continue
		}
		view, err := b.sightOf(event.Scope, id)
		if err != nil || !view.hasTarget(robber) || !view.hasTarget(victim) {
			continue
		}
		b.sawCrime(id, event, victim, SightRobbery) // crime_talk.go
		b.trustLess(id, robber, 2)
		b.coolTo(id, robber)
		b.reactToFight(id, robber, victim, event.Tick)
	}
}

// robbedTold is a robbery as the player sees it, or feels it.
func (b *Town) robbedTold(viewer string, sees bool, e Event) string {
	if e.Kind != "actor_robbed" || e.ActorID == viewer {
		return ""
	}
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID)), "whom": b.theName(e.Payload.Target), "amount": b.amount(int64(e.Payload.Value))}
	if e.Payload.Target == viewer {
		return fillVars(b.packLine("brawl-robbed-you", "{Name} goes through your pockets, and leaves you {amount} lighter."), vars)
	}
	if !sees {
		return ""
	}
	return fillVars(b.packLine("brawl-robbed-seen", "{Name} goes through {whom}'s pockets."), vars)
}
