// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Magic in the brawler's fights (docs/plans/mods.md, "Shared battle rules"),
// with the brawler's pack and the magical mod both on. The same for everyone.
//
//   - Kinds. Five sit in a ring, each strong against the next: ice, water,
//     fire, gas, electric, and round to ice. Whoever uses a kind is that kind.
//     The sixth, slop, sits outside it.
//   - The shield is mana. Health is 10 and the shield 10 (13 for water and
//     ice). A spell costs a point and a blow is free. A hit comes off the
//     shield first, and what gets through comes off the health. The ring counts
//     for both. Three turns
//     after the last hit it starts recovering, three points in four turns, three times as fast
//     behind a guard.
//   - Slop is free to cast and has no shield. It heals whoever is slop, and
//     hurts everyone else. Guarding as slop gives back a little health and
//     lets out a blast all round.
//   - Powers. Fire doubles your pace, gas flies out of a fist's reach, and
//     electric is somewhere else at once. Water soaks and ice chills whoever
//     they hit, and both bite harder when mana is low.
//   - Changing kind can go with a spell. A switch after casting starts a wait.
//     Cycling without casting is free.
const ThemeMagic = "magic"

const (
	ActionCast   ActionKind = "cast"
	ActionSwitch ActionKind = "switch"
	ActionPower  ActionKind = "power"
	ActionLand   ActionKind = "land"

	kindFire, kindGas, kindElectric, kindIce, kindWater, kindSlop = "fire", "gas", "electric", "ice", "water", "slop"

	spellHealth    = 10 // Health where people have a shield too.
	fullShield     = 10
	steadyShield   = 3 // More of it for water and ice, which have no power to use.
	shieldRests    = 3
	manaPoint      = 16 // One quarter of a point, split again for a soaking.
	manaRate       = 12 // Three points in four turns.
	guardRate      = 3
	fireLasts      = 30
	flatCost       = 3
	switchWait     = 4
	powerLasts     = 20 // Turns of flight.
	powerWaits     = 4  // Turns between powers.
	effectLasts    = 3  // Turns someone is soaked or chilled.
	chillHarder    = 2  // Off a chilled fighter's roll.
	blastReach     = 5  // Five feet a square, twenty-five feet in all.
	teleportReach  = 20 // Squares: a hundred feet.
	mostMagic      = 10
	untrainedMagic = 1
)

// magicKinds are the five in the ring, each strong against the one after it.
var magicKinds = []string{kindIce, kindWater, kindFire, kindGas, kindElectric}

func (b *Town) spells() bool { return b.allows(ThemeBrawl) && b.allows(ThemeMagic) }

// ringed is the harm a spell does, by the ring, to the shield and the health
// alike: half as much again from the kind they're weak to (twice for electric on ice), half from the one they beat, a quarter
// from their own. Slop has no part in it.
func ringed(harm int, from, to string) int {
	if harm <= 0 {
		return 0
	}
	i, j := slices.Index(magicKinds, from), slices.Index(magicKinds, to)
	switch {
	case i < 0 || j < 0:
	case i == j:
		harm /= 4
	case from == kindElectric && to == kindIce:
		harm *= 2 // Ice has more of a shield to get through (owner, 28 December 2026).
	case (i+1)%len(magicKinds) == j:
		harm = harm * 3 / 2
	case (j+1)%len(magicKinds) == i:
		harm /= 2
	}
	return max(1, harm)
}

// naturalKind is the kind someone takes to first.
func (b *Town) naturalKind(id string) string {
	return magicKinds[seededSample(b.Seed, "magic/kind/"+id, 0)%uint64(len(magicKinds))]
}

func mostShield(kind string) int {
	switch kind {
	case kindSlop:
		return 0
	case kindWater, kindIce:
		return fullShield + steadyShield
	}
	return fullShield
}

// recoverShield brings a fighter's shield up to now.
func (b *Town) recoverShield(f *Fighter) {
	if b.now <= f.ShieldAt {
		return
	}
	from := f.ShieldAt
	if f.HitAt > 0 {
		from = max(from, f.HitAt+shieldRests)
	}
	// A cast occupies two thirds of the following second in the arcade.
	// A whole turn here represents a second, so only one third can recover.
	if b.now > from {
		ticks := min(b.now-from, int64(fullShield+steadyShield)*manaPoint)
		amount := int(ticks) * manaRate
		if f.CastAt > 0 && f.CastAt == from {
			amount -= manaRate * 2 / 3
		}
		addMana(f, amount)
	}
	f.ShieldAt = b.now
}

func addMana(f *Fighter, amount int) {
	total := f.Recovery + amount
	f.Shield = min(mostShield(f.Kind), f.Shield+total/manaPoint)
	f.Recovery = total % manaPoint
	if f.Shield == mostShield(f.Kind) {
		f.Recovery = 0
	}
}

// lowMana reports whether a kind is down to where it runs hot: 40% for ice,
// 30% for the others.
func lowMana(f Fighter) bool {
	if f.Kind == kindIce {
		return f.Shield*10 <= mostShield(f.Kind)*4
	}
	return f.Kind != kindSlop && f.Shield*10 <= mostShield(f.Kind)*3
}

func (b *Town) flying(id string) bool {
	e := b.Entities[id]
	return e.Fighter != nil && e.Fighter.Kind == kindGas && e.Fighter.PowerUntil > b.now && b.outdoors(e.Placement.Cell)
}

func (b *Town) quickened(id string) bool {
	f := b.Entities[id].Fighter
	return f != nil && f.Kind == kindFire && f.PowerUntil > b.now
}

func (b *Town) suffers(id, effect string) bool {
	f := b.Entities[id].Fighter
	return f != nil && f.Effect == effect && f.EffectUntil > b.now
}

// strides is how many squares someone covers in a turn.
func (b *Town) strides(id string) int {
	n := 1
	if b.runs(id) {
		n = 2 // running.go
	}
	if b.quickened(id) {
		if b.Entities[id].Fighter.FastSince != 0 {
			n *= 3
		} else {
			n *= 2
		}
	}
	if b.suffers(id, kindIce) {
		n = max(1, n/2)
	}
	return n
}

// changeKind makes a fighter another kind, or says why not.
func (b *Town) changeKind(f *Fighter, kind string) *actionFailure {
	if kind != kindSlop && !slices.Contains(magicKinds, kind) {
		return &actionFailure{"invalid_request", b.packLine("fail-magic-kind", "There's fire, water, ice, electric, gas and slop.")}
	}
	if f.Kind == kind {
		return &actionFailure{"action_unavailable", fillVars(b.packLine("fail-magic-same", "You're {kind} already."), map[string]string{"kind": kind})}
	}
	if wait := f.SwitchFrom - b.now; f.Fired && wait > 0 {
		return &actionFailure{"action_unavailable", fillVars(b.packLine("fail-magic-wait", "You can't change again yet. Turns to wait: {n}."), map[string]string{"n": strconv.FormatInt(wait, 10)})}
	}
	if f.PowerUntil > b.now {
		f.PowerFrom = b.now + powerWaits
	}
	f.PowerUntil, f.FastSince, f.FireWaste = 0, 0, 0
	if f.Fired {
		f.SwitchFrom = b.now + switchWait
	}
	f.Fired = false
	if f.Kind == kindSlop {
		f.Shield, f.SavedMana = f.SavedMana, 0
	}
	if kind == kindSlop {
		f.SavedMana = f.Shield
	}
	f.Recovery = 0
	f.Kind = kind
	f.Shield = min(f.Shield, mostShield(kind))
	f.ShieldAt = b.now
	return nil
}

func (b *Town) noSpells() *actionFailure {
	if b.brawls() {
		return &actionFailure{"invalid_request", b.packLine("fail-magic-off", "There's no magic in this town.")}
	}
	return b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
}

// planCast is one spell at someone in sight, with a change of kind first if
// one is named.
func (b *Town) planCast(view Observation, actor SpatialEntity, target, kind string) (spatialEffect, *actionFailure) {
	if b.NoFights {
		return spatialEffect{}, &actionFailure{"action_unavailable", "Fighting is off in this town."}
	}
	id := view.ObserverID
	if !b.spells() {
		return spatialEffect{}, b.noSpells()
	}
	if b.inBout(id) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-ring-magic", "Fists only in the ring.")}
	}
	them := b.Entities[target]
	if target == id || them.Kind != Actor || them.Dead {
		return spatialEffect{}, &actionFailure{"invalid_request", b.packLine("fail-cast-who", "Cast at a person.")}
	}
	name := b.theName(target)
	if them.down() {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-attack-down", capitalize(name)+" is down already.")
	}
	if actor.Placement.Cell.FloorID != them.Placement.Cell.FloorID || !view.hasTarget(target) {
		return spatialEffect{}, b.targetUnavailable()
	}
	f := b.fighter(id, actor)
	if kind != "" && kind != f.Kind {
		if failure := b.changeKind(&f, kind); failure != nil {
			return spatialEffect{}, failure
		}
	}
	other := b.fighter(target, them)
	share := spellShare(f.Kind, other.Kind, spellFeet(actor.Placement.Cell, them.Placement.Cell))
	if share == 0 {
		return spatialEffect{}, &actionFailure{"target_unavailable", b.packLine("fail-cast-far", "That spell won't reach.")}
	}
	extra := 0
	if f.Kind != kindSlop {
		if f.Shield < 1 {
			return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-cast-mana", "You've no mana left to cast with. Hit them, guard, or give it a few turns.")}
		}
		if (f.Kind == kindWater || f.Kind == kindIce) && lowMana(f) {
			extra = 1
		}
		f.Shield--
	}
	f.Fired, f.CastAt = true, b.now
	f.Guard, f.ShieldAt = 0, max(f.ShieldAt, b.now)
	b.practice(&actor.Magic, &actor.MagicPractice, &actor.MagicTick, mostMagic, b.now)
	actor.Fighter, actor.Seated, actor.HiddenBehind = &f, false, ""
	die := 1 + int(seededSample(b.Seed, "cast/"+id+"/"+target, uint64(b.now))%20)
	blow := Blow{Kind: f.Kind, Flanked: b.flanked(target, id), Unseen: b.unseenBy(id, target)}
	bonus := b.rollBonus(id, actor, actor.Magic)
	if blow.Flanked || blow.Unseen {
		bonus += flankAdds
	}
	defence := b.brawlDefence(target, them.Magic) + b.covered(target, true, blow.Flanked || blow.Unseen) // brawl_arms.go
	if them.HiddenBehind != "" {
		defence += flankAdds // Some of them is behind something.
	}
	blow.How = blowHow(die, bonus, defence)
	base := 2 + (atLeastOne(actor.Intellect)-1)/2 + practiceHarm(actor.Magic) + extra
	harm := spellDamage(base, blow.How, share)
	if f.Kind == kindSlop && other.Kind == kindSlop {
		healed := min(base+2, b.mostHealth()-other.Health)
		return spatialEffect{kind: "slop_mended", payload: EventPayload{Target: target, Value: uint64(max(0, healed))}, entityID: id, entity: actor,
			message: fillVars(b.packLine("brawl-mend", "The slop runs over {name} and closes what's open."), map[string]string{"name": name})}, nil
	}
	through := b.shielded(&blow, caughtOut(harm, blow), target, other)
	return spatialEffect{kind: "actor_attacked", payload: EventPayload{Target: target, Delta: int64(through), Destination: them.Placement.Cell, Blow: &blow},
		message: b.blowTold(blow, "you", target, through, other), entityID: id, entity: actor}, nil
}

// shielded takes a blow's harm off the shield first, notes how much, and is what
// reaches the health. The ring has its say before either (owner, 28 December 2026:
// it "needs to still work on the shields"), but not over a fist or a shot.
func (b *Town) shielded(blow *Blow, harm int, id string, f Fighter) int {
	blow.Beside = min(max(0, harm), b.besideLeft(id, f)) // brawl_beside.go
	harm -= blow.Beside
	if !b.spells() || harm <= 0 {
		return harm
	}
	if blow.Kind != "" && !blow.Shot {
		harm = ringed(harm, blow.Kind, f.Kind)
	}
	blow.Shield = min(harm, f.Shield)
	if harm -= blow.Shield; harm > 0 && blow.Shot {
		harm = shotThrough(harm, blow.Thing, f.Kind)
	}
	// A single hit cannot fell a person using Slop at full health.
	if f.Kind == kindSlop && f.Health == spellHealth {
		harm = min(harm, spellHealth-1)
	}
	return harm
}

// planSwitch is changing kind and nothing else.
func (b *Town) planSwitch(id string, actor SpatialEntity, kind string) (spatialEffect, *actionFailure) {
	if !b.spells() {
		return spatialEffect{}, b.noSpells()
	}
	if b.inBout(id) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-ring-magic", "Fists only in the ring.")}
	}
	f := b.fighter(id, actor)
	if failure := b.changeKind(&f, kind); failure != nil {
		return spatialEffect{}, failure
	}
	actor.Fighter = &f
	return spatialEffect{kind: "magic_changed", payload: EventPayload{Body: kind}, entityID: id, entity: actor,
		message: fillVars(b.packLine("brawl-switch-"+kind, "You change to {kind}."), map[string]string{"kind": kind})}, nil
}

// fireSpeed keeps the remaining heat in ordinary turns. A second press
// spends it three times as fast. Keep the last partial turn when easing off.
func (f *Fighter) fireSpeed(now int64) {
	switch {
	case f.PowerUntil <= now:
		f.FastSince = 0
		f.PowerUntil = now + fireLasts
	case f.FastSince == 0:
		left := f.PowerUntil - now
		f.FastSince = now
		f.PowerUntil = now + (left+flatCost-1)/flatCost
		f.FireWaste = (f.PowerUntil-now)*flatCost - left
	default:
		f.FastSince = 0
		f.PowerUntil = now + (f.PowerUntil-now)*flatCost - f.FireWaste
		f.FireWaste = 0
	}
	f.PowerFrom = f.PowerUntil + powerWaits
}

// planPower is the kind's own power: pace, flight, or being elsewhere.
func (b *Town) planPower(view Observation, actor SpatialEntity, place string, byName bool) (spatialEffect, *actionFailure) {
	id := view.ObserverID
	if !b.spells() {
		return spatialEffect{}, b.noSpells()
	}
	if b.inBout(id) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-ring-magic", "Fists only in the ring.")}
	}
	f := b.fighter(id, actor)
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", fillVars(b.packLine(line, fallback), map[string]string{"kind": f.Kind, "n": strconv.FormatInt(max(0, f.PowerFrom-b.now), 10)})}
	}
	switch {
	case place != "" && f.Kind != kindElectric:
		return no("fail-power-teleport", "Only electric gets you there at once. You're {kind}.")
	case f.Kind == kindWater || f.Kind == kindIce:
		return no("fail-power-none", "Being {kind} has no power to use. It's in your shield, and in every hit.")
	case f.Kind == kindSlop:
		return no("fail-power-slop", "Slop's power is in guarding: defend.")
	case f.PowerUntil > b.now && f.Kind != kindFire:
		return no("fail-power-on", "It's still going.")
	case f.PowerUntil <= b.now && f.PowerFrom > b.now:
		return no("fail-power-wait", "Not yet. Turns to wait: {n}.")
	}
	message := ""
	switch f.Kind {
	case kindFire:
		f.fireSpeed(b.now)
		if f.FastSince != 0 {
			message = b.packLine("brawl-power-race", "You race flat out. The heat burns away faster.")
		} else {
			message = b.packLine("brawl-power-fire", "Heat runs down your legs. You're twice as quick.")
		}
	case kindGas:
		if !b.outdoors(actor.Placement.Cell) {
			return no("fail-power-inside", "There's no room to fly in here.")
		}
		f.PowerUntil, f.PowerFrom = b.now+powerLasts, b.now+powerLasts+powerWaits
		message = b.packLine("brawl-power-gas", "You let go of the ground, and hang in the air out of reach.")
	case kindElectric:
		if place == "" {
			return no("fail-power-where", "Say where: teleport to someone or something you can see.")
		}
		to, failure := b.landing(view, actor, place, byName)
		if failure != nil {
			return spatialEffect{}, failure
		}
		actor.Placement.Cell = to
		f.PowerFrom = b.now + powerWaits
		message = b.packLine("brawl-power-electric", "There's a crack, and you're standing somewhere else.")
	}
	if lowMana(f) {
		f.PowerFrom = f.PowerUntil
	}
	f.Guard = 0
	actor.Fighter, actor.Seated, actor.HiddenBehind = &f, false, ""
	return spatialEffect{kind: "magic_power", payload: EventPayload{Body: f.Kind, Destination: actor.Placement.Cell}, entityID: id, entity: actor, message: message}, nil
}

// landing is the square a teleport comes down on: the one named, or a free
// one beside whoever or whatever is.
func (b *Town) landing(view Observation, actor SpatialEntity, place string, byName bool) (CellPosition, *actionFailure) {
	from := actor.Placement.Cell
	var goal CellPosition
	if strings.HasPrefix(place, squarePrefix) {
		at, ok := squareOf(place, from.FloorID)
		if !ok {
			return from, b.targetUnavailable()
		}
		goal = at
	} else {
		ref, failure := b.selectTarget(view, place, byName, "")
		if failure != nil {
			return from, failure
		}
		goal = b.Entities[ref].Placement.Cell
	}
	best, found := from, false
	for _, at := range b.landings(from) {
		if chebyshev(at, goal) <= 1 && (!found || manhattanDistance(at, goal) < manhattanDistance(best, goal)) {
			best, found = at, true
		}
	}
	if !found {
		return from, &actionFailure{"target_unavailable", b.packLine("fail-power-far", "There's nowhere clear to land there, in sight and in reach.")}
	}
	return best, nil
}

// landings are the free squares in sight that a teleport reaches.
func (b *Town) landings(from CellPosition) []CellPosition {
	opaque := b.opaqueCells(from.FloorID)
	taken := map[CellPosition]bool{from: true}
	for _, e := range b.Entities {
		if e.Kind == Actor && e.Placement.Cell.FloorID == from.FloorID {
			taken[e.Placement.Cell] = true
		}
	}
	var out []CellPosition
	for y := max(0, from.Y-teleportReach); y <= min(len(opaque)-1, from.Y+teleportReach); y++ {
		for x := max(0, from.X-teleportReach); x <= min(len(opaque[y])-1, from.X+teleportReach); x++ {
			at := CellPosition{FloorID: from.FloorID, X: x, Y: y}
			if _, door := b.doorAt(at); !door && !taken[at] && !opaque[y][x] && b.isFloorCell(at) && b.building(at) == b.building(from) && opaque.canSee(from.X, from.Y, x, y) {
				out = append(out, at)
			}
		}
	}
	return out
}

// planLand ends a flight.
func (b *Town) planLand(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if !b.spells() {
		return spatialEffect{}, b.noSpells()
	}
	if !b.flying(id) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-land", "You're on the ground already.")}
	}
	f := b.fighter(id, actor)
	f.PowerUntil, f.PowerFrom = 0, b.now+powerWaits
	if lowMana(f) {
		f.PowerFrom = b.now
	}
	actor.Fighter = &f
	return spatialEffect{kind: "magic_changed", payload: EventPayload{Body: ActionLandBody}, entityID: id, entity: actor, message: b.packLine("brawl-land", "You come down, and your heels find the ground.")}, nil
}

// ActionLandBody marks a change that is a landing.
const ActionLandBody = "land"

// guardMagic is what guarding does besides: more of the shield back, or for
// slop a point of health and a blast all round.
func (b *Town) guardMagic(f *Fighter) (blast bool) {
	if !b.spells() {
		return false
	}
	if f.Kind != kindSlop {
		if f.HitAt == 0 || b.now-f.HitAt > shieldRests {
			rate := manaRate
			if f.CastAt > 0 && b.now == f.CastAt+1 {
				rate /= 3
			}
			addMana(f, rate*(guardRate-1))
		}
		return false
	}
	if f.PowerFrom > b.now {
		return false
	}
	f.PowerFrom = b.now + powerWaits
	if f.Health*10 <= b.mostHealth() {
		f.PowerFrom = b.now + 1
	}
	f.Health = min(b.mostHealth(), f.Health+2)
	return true
}

// mendedBySlop is a slop spell on someone who is slop.
func (b *Town) mendedBySlop(event Event) {
	if event.Kind != "slop_mended" || event.Payload.Value == 0 {
		return
	}
	e := b.Entities[event.Payload.Target]
	f := b.fighter(event.Payload.Target, e)
	f.Health = min(b.mostHealth(), f.Health+int(event.Payload.Value))
	f.Hurt = woundsFor(f.Health, b.mostHealth())
	e.Hurt, e.Fighter = f.Hurt, &f
	b.Entities[event.Payload.Target] = e
}

// blasted is everyone within twenty-five feet of a slop's guard: two points back for
// whoever is slop, a point off everyone else. It's a blow like any other to
// those it hurts, and to whoever sees.
func (b *Town) blasted(event Event) {
	if event.Kind == "actor_attacked" || event.Kind == "slop_mended" {
		b.splash(event)
		return
	}
	if event.Kind != "actor_defended" || event.Payload.Body != kindSlop {
		return
	}
	from := b.Entities[event.ActorID].Placement.Cell
	sight := b.opaqueCells(from.FloorID)
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		at := e.Placement.Cell
		if id == event.ActorID || e.Dead || e.down() || at.FloorID != from.FloorID || (at.X-from.X)*(at.X-from.X)+(at.Y-from.Y)*(at.Y-from.Y) > blastReach*blastReach || !sight.canSee(from.X, from.Y, at.X, at.Y) || b.building(at) != b.building(from) {
			continue
		}
		f := b.fighter(id, e)
		if f.Kind == kindSlop {
			b.mendedBySlop(Event{Kind: "slop_mended", ActorID: event.ActorID, Payload: EventPayload{Target: id, Value: 2}})
			continue
		}
		blow := Blow{How: blowClean, Kind: kindSlop}
		through := b.shielded(&blow, 1, id, f)
		hit := Event{Kind: "actor_attacked", Scope: event.Scope, ActorID: event.ActorID, Tick: event.Tick, Sequence: event.Sequence,
			Payload: EventPayload{Target: id, Delta: int64(through), Destination: at, Blow: &blow}}
		b.struck(hit)
		b.witnessFight(hit)
	}
}

// giveMagic sets how practised everyone is with magic in a new town.
func (b *Town) giveMagic() {
	if !b.spells() {
		return
	}
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		e.Magic = untrainedMagic
		if id != b.playerID() {
			e.Magic += int(seededSample(b.Seed, "magic/"+id, 0)%2) + max(0, atLeastOne(e.Intellect)-6)/2 // 1 or 2, and more for a good head.
		}
		b.Entities[id] = e
	}
}

// castMove is what a townsperson does with their magic on a foe in sight, or
// false when a fist, or walking over, is the better way.
func (b *Town) castMove(id, foe string, near bool) (Proposal, bool) {
	if !b.spells() || !b.seesPerson(id, foe) {
		return Proposal{}, false
	}
	e := b.Entities[id]
	f, them := b.fighter(id, e), b.fighter(foe, b.Entities[foe])
	cast := func(body string) (Proposal, bool) {
		kind := body
		if kind == "" {
			kind = f.Kind
		}
		if spellShare(kind, them.Kind, spellFeet(e.Placement.Cell, b.Entities[foe].Placement.Cell)) == 0 {
			return Proposal{}, false
		}
		return Proposal{Action: ActionCast, Args: ActionArgs{Target: foe, Body: body}}, true
	}
	roll := func(what string) uint64 { return seededSample(b.Seed, "cast/"+what+"/"+id, uint64(b.now)) % 100 }
	if f.Kind == kindSlop {
		if f.Health*2 <= b.mostHealth() && f.PowerFrom <= b.now {
			return Proposal{Action: ActionDefend}, true
		}
		if them.Kind == kindSlop {
			if f.SavedMana > 0 && (!f.Fired || b.now >= f.SwitchFrom) {
				return cast(b.naturalKind(id))
			}
			return Proposal{}, false // It would only heal them.
		}
		return cast("")
	}
	// A defender can set aside a depleted shield. A fighter who prefers
	// getting close can use speed or teleport. Flight keeps a caster clear.
	if f.Shield < 1 && them.Kind != kindSlop && (!f.Fired || f.SwitchFrom <= b.now) {
		return cast(kindSlop)
	}
	if power, ok := b.combatPower(id, foe, f, them.Kind, near, roll("power") < uint64(4*atLeastOne(e.Intellect))); ok {
		return power, true
	}
	if f.Shield < 1 || !near && b.quickened(id) && !b.flying(foe) && them.Kind != kindGas && (e.Fighting >= e.Magic || weakFireShot(e.Placement.Cell, b.Entities[foe].Placement.Cell)) {
		return Proposal{}, false
	}
	body := ""
	if !b.flying(id) && (!f.Fired || f.SwitchFrom <= b.now) { // The clever see what beats what.
		if beats := beatenBy(them.Kind); beats != "" && beats != f.Kind && roll("switch") < uint64(6*atLeastOne(e.Intellect)) {
			body = beats
		}
	}
	fist := 2*atLeastOne(b.strengthNow(e)) + 3*e.Fighting
	spell := 2*atLeastOne(e.Intellect) + 3*e.Magic + 10
	if near && roll("fist")%uint64(fist+spell) < uint64(fist) && !b.flying(foe) && !b.flying(id) {
		return Proposal{}, false
	}
	return cast(body)
}

// Fire loses most of its punch at range. Even a caster benefits from
// closing when a volley would carry less than half its close-up force.
func weakFireShot(from, goal CellPosition) bool {
	return spellShare(kindFire, kindWater, spellFeet(from, goal))*2 < spellShare(kindFire, kindWater, 0)
}

// Changing pace costs a turn. Only burn the remaining heat three
// times faster when it lasts to the target and actually saves a turn.
func fasterPursuit(f Fighter, now int64, steps, stride int) bool {
	turns := func(n int) int { return (steps + n - 1) / n }
	if f.PowerUntil <= now {
		return f.PowerFrom <= now && 1+turns(2*stride) < turns(stride)
	}
	fast := turns(3 * stride / 2)
	return f.FastSince == 0 && stride >= 2 && 1+fast < turns(stride) && int64(fast) < (f.PowerUntil-now+flatCost-1)/flatCost
}

// A punch needs a grounded opponent. Spend a turn closing only when
// walking into reach would take longer. A caster can instead step out
// of reach to give an Electric shot room to gather strength.
func (b *Town) combatPower(id, foe string, f Fighter, against string, near, willing bool) (Proposal, bool) {
	e := b.Entities[id]
	from, goal := e.Placement.Cell, b.Entities[foe].Placement.Cell
	if from.FloorID != goal.FloorID {
		return Proposal{}, false
	}
	if b.flying(foe) || b.flying(id) {
		return Proposal{}, false
	}
	melee := e.Fighting > e.Magic || e.Fighting == e.Magic && willing
	steps, stride := manhattanDistance(from, goal)-1, b.strides(id)
	if !near && f.Kind == kindFire && against != kindGas && b.outdoors(from) &&
		(e.Fighting >= e.Magic || weakFireShot(from, goal)) && fasterPursuit(f, b.now, steps, stride) {
		return Proposal{Action: ActionPower}, true
	}
	if f.PowerFrom > b.now || f.PowerUntil > b.now {
		return Proposal{}, false
	}
	if near {
		if f.Shield < 1 {
			return Proposal{}, false
		}
		if f.Kind == kindGas && b.outdoors(from) && (willing || e.Magic > e.Fighting || b.flanked(id, foe)) {
			return Proposal{Action: ActionPower}, true
		}
		if f.Kind == kindElectric && e.Magic > e.Fighting {
			best := from
			sight := b.opaqueCells(from.FloorID)
			for _, at := range b.landings(from) {
				if !inReach(at, goal) && spellFeet(at, goal) > spellFeet(best, goal) && sight.canSee(at.X, at.Y, goal.X, goal.Y) {
					best = at
				}
			}
			if best != from {
				return Proposal{Action: ActionPower, Args: ActionArgs{Target: SquareRef(best.X, best.Y)}}, true
			}
		}
		return Proposal{}, false
	}
	if !melee {
		return Proposal{}, false
	}
	if steps <= stride {
		return Proposal{}, false
	}
	// Changing kind first takes an extra turn. Keep an advantage against
	// Gas rather than switching into its weakest matchup.
	canSwitch := !f.Fired || f.SwitchFrom <= b.now
	if f.Kind != kindElectric && (steps <= 2*stride || !canSwitch || f.Shield <= 1 || e.Fighting <= e.Magic || against == kindGas) {
		return Proposal{}, false
	}
	if slices.ContainsFunc(b.landings(from), func(at CellPosition) bool { return inReach(at, goal) }) {
		if f.Kind == kindElectric {
			return Proposal{Action: ActionPower, Args: ActionArgs{Target: foe}}, true
		}
		// Cast while changing kind. Reconsider the landing next turn.
		return Proposal{Action: ActionCast, Args: ActionArgs{Target: foe, Body: kindElectric}}, true
	}
	return Proposal{}, false
}

// beatenBy is the kind that's strong against this one.
func beatenBy(kind string) string {
	i := slices.Index(magicKinds, kind)
	if i < 0 {
		return ""
	}
	return magicKinds[(i+len(magicKinds)-1)%len(magicKinds)]
}

// escapeMove is a townsperson's power, used to get away.
func (b *Town) escapeMove(id string, home CellPosition) (Proposal, bool) {
	e := b.Entities[id]
	if !b.spells() || !b.outdoors(e.Placement.Cell) {
		return Proposal{}, false
	}
	f := b.fighter(id, e)
	if f.PowerUntil > b.now || f.PowerFrom > b.now {
		return Proposal{}, false
	}
	switch f.Kind {
	case kindFire, kindGas:
		return Proposal{Action: ActionPower}, true
	case kindElectric:
		best, from := e.Placement.Cell, e.Placement.Cell
		if home.FloorID != from.FloorID {
			return Proposal{}, false
		}
		for _, at := range b.landings(from) {
			if manhattanDistance(at, home) < manhattanDistance(best, home) {
				best = at
			}
		}
		if manhattanDistance(best, from) > 2 {
			return Proposal{Action: ActionPower, Args: ActionArgs{Target: SquareRef(best.X, best.Y)}}, true
		}
	}
	return Proposal{}, false
}

// magicOptions offers what can be cast or changed now.
func (b *Town) magicOptions(offer func(ActionKind, ActionArgs)) {
	if !b.spells() {
		return
	}
	offer(ActionLand, ActionArgs{})
	offer(ActionPower, ActionArgs{})
	for _, kind := range append(slices.Clone(magicKinds), kindSlop) {
		offer(ActionSwitch, ActionArgs{Body: kind})
	}
}

// MagicInHand is the observer's own active magic, including the first kind
// before they've thrown anything. No other person's shield is shown.
func (b Town) MagicInHand(scene Scene) string {
	if !b.spells() {
		return ""
	}
	b.now = scene.Tick() + 1
	return b.fighter(scene.ObserverID, b.Entities[scene.ObserverID]).Kind
}

// FightAndTravel reports only the observer's own condition and powers.
func (b Town) FightAndTravel(scene Scene) (standing string, flying, electric bool) {
	id := scene.ObserverID
	b.now = scene.Tick()
	if scene.InAFight(&b) || scene.Down(&b) {
		standing = b.StandingInFight(id)
	}
	if !b.spells() || scene.Down(&b) || b.inBout(id) {
		return standing, false, false
	}
	b.now++
	return standing, b.flying(id), b.fighter(id, b.Entities[id]).Kind == kindElectric
}

// spellTold is a spell in words: how it's thrown, where it goes, and what
// the shield and the ring make of it.
func (b *Town) spellTold(blow Blow, who, whom string, through int, f Fighter) string {
	id, vars := "seen", map[string]string{}
	switch {
	case who == "you":
		id = "you"
		vars["whom"] = b.theName(whom)
	case whom == "you":
		id = "at-you"
		vars["name"], vars["whom"] = b.theName(who), "you"
	default:
		vars["name"], vars["whom"] = b.theName(who), b.theName(whom)
	}
	vars["Name"] = capitalize(vars["name"])
	throw := map[string]string{"you": "You throw {kind} at {whom}.", "at-you": "{Name} throws {kind} at you.", "seen": "{Name} throws {kind} at {whom}."}[id]
	vars["kind"] = blow.Kind
	line := b.packLine("spell-"+id+"-"+blow.Kind, throw) + " " + b.packLine("spell-"+blow.How, map[string]string{
		blowMiss: "It goes wide.", blowGlance: "It only brushes {whom}.", blowClean: "It hits {whom} squarely.", blowDouble: "It hits {whom} full on."}[blow.How])
	return fillVars(line, vars)
}

// shieldTold is what a shield made of a blow, for whoever's it is.
func (b *Town) shieldTold(blow Blow, whom string, through int, f Fighter) string {
	if blow.How == blowMiss || !b.spells() {
		return ""
	}
	whose, line := "your", ""
	if whom != "you" {
		whose = b.theName(whom) + "'s"
	}
	switch {
	case blow.Shield > 0 && through == 0:
		line = b.packLine("shield-held", "{Whose} shield takes it.")
	case blow.Shield > 0:
		line = b.packLine("shield-broke", "The last of {whose} shield goes, and the rest gets through.")
	}
	if through > 0 || blow.Shield > 0 {
		switch {
		case beatenBy(f.Kind) == blow.Kind && blow.Kind != "":
			line += " " + b.packLine("ring-"+blow.Kind, "It's just what {kind} can't stand.")
		case blow.Kind != "" && (blow.Kind == f.Kind || beatenBy(blow.Kind) == f.Kind):
			line += " " + b.packLine("ring-weak", "Against {kind} it hardly bites.")
		}
	}
	if blow.Shot && through > 0 {
		with := "arrow"
		if blow.Thing == blasterName {
			with = blasterName
		}
		switch shotAgainst(blow.Thing, f.Kind) {
		case 1:
			line += " " + b.packLine("shot-strong-"+with, "There's nothing in {kind} to stop it.")
		case -1:
			line += " " + b.packLine("shot-weak-"+with, "{Kind} takes the worst out of it.")
		}
	}
	if line = strings.TrimSpace(line); line == "" {
		return ""
	}
	return " " + fillVars(line, map[string]string{"whose": whose, "Whose": capitalize(whose), "kind": f.Kind, "Kind": capitalize(f.Kind)})
}

// brawlWitness is what the player sees of others' guards, changes and powers.
func (b *Town) brawlWitness(viewer string, sees bool, e Event) string {
	if e.ActorID == viewer {
		return ""
	}
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID)), "name": b.theName(e.ActorID), "kind": e.Payload.Body}
	switch {
	case e.Kind == "slop_mended" && e.Payload.Target == viewer:
		return fillVars(b.packLine("brawl-mended-you", "{Name}'s slop runs over you, and closes what's open."), vars)
	case !sees:
		return ""
	case e.Kind == "actor_defended" && e.Payload.Body == kindSlop:
		return fillVars(b.packLine("brawl-blast-seen", "{Name} crouches, and slop bursts out of them all round."), vars)
	case e.Kind == "actor_defended":
		return fillVars(b.packLine("brawl-defend-seen", "{Name} covers up."), vars)
	case e.Kind == "actor_grabbed":
		vars["thing"] = b.handyName(e.Payload.Body)
		return fillVars(b.packLine("brawl-grab-seen", "{Name} snatches up {thing}."), vars)
	case e.Kind == "arm_readied":
		vars["thing"] = withArticle(b.Entities[e.Payload.Target].Name)
		return fillVars(b.packLine("brawl-ready-seen", "{Name} gets {thing} out."), vars) // brawl_arms.go
	case e.Kind == "magic_power":
		return fillVars(b.packLine("brawl-power-seen-"+e.Payload.Body, "{Name} does something with {kind}."), vars)
	case e.Kind == "magic_changed" && e.Payload.Body == ActionLandBody:
		return fillVars(b.packLine("brawl-land-seen", "{Name} comes down."), vars)
	}
	return ""
}

func (b *Town) validMagic(id string, e SpatialEntity) error {
	if e.Magic < 0 || e.Magic > mostMagic || e.Magic > 0 && !b.spells() {
		return fmt.Errorf("invalid magic for %q", id)
	}
	f := e.Fighter
	if f == nil {
		return nil
	}
	if f.Kind == "" {
		if f.Shield != 0 || b.spells() {
			return fmt.Errorf("invalid shield for %q", id)
		}
		return nil
	}
	if f.SavedMana < 0 || f.SavedMana > mostShield(kindIce) || f.Recovery < 0 || f.Recovery >= manaPoint || f.SavedMana != 0 && f.Kind != kindSlop || !b.spells() || f.Kind != kindSlop && !slices.Contains(magicKinds, f.Kind) || f.Shield < 0 || f.Shield > mostShield(f.Kind) {
		return fmt.Errorf("invalid magic kind for %q", id)
	}
	return nil
}
