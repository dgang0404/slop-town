// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
)

// The brawler's fights (docs/plans/mods.md, "A brawler's pack" and "Shared
// battle rules"). With a pack that switches on the theme, every fight in town
// goes by these rules in place of fight.go's roll, the player and the
// townsfolk alike. There's no battle screen: a town turn is a round, and a
// square of the map is five feet, so an ordinary blow reaches the next one.
//
//   - Health. A healthy person has 20. The town's wounds follow it: what
//     share is left says whether they look bruised, hurt or down, so healing,
//     the hospital and the talk of the town work as they did.
//   - A blow. A d20 with half the attacker's coordination and their practice,
//     against 8, a quarter of the other's coordination and perception, and
//     theirs. A 1 misses and a 20 is as good as it gets. Short of the defence
//     misses; meeting it, or by 2, glances for half; by 3 to 9 lands clean; by
//     10 does double.
//   - A heavy blow is 2 harder to land and does half as much again.
//   - Defending adds 3 to the defence until their next turn.
//   - Two on one: someone already busy with another is 2 easier to hit.
//   - The law has no edge here. An officer has to get a grip on whoever
//     they've come for, who can twist away, run, or fight it out.
const ThemeBrawl = "brawl"

const (
	ActionDefend ActionKind = "defend"

	brawlHealth  = 20 // A healthy person's, without magic.
	heavyBlow    = "heavy"
	grabbed      = "grab" // An officer's hand on someone, shaken off.
	heavyHarder  = 2      // Off the roll for a heavy blow.
	guardAdds    = 3      // To the defence of someone defending.
	flankAdds    = 2      // To the roll against someone busy with another.
	glanceWithin = 2      // Beating the defence by no more than this glances.
	doubleFrom   = 10     // Beating it by this does double.

	blowMiss, blowGlance, blowClean, blowDouble = "miss", "glance", "clean", "double"
)

var brawlerStarts = seededNumber{"brawler starts", 4, 6} // The player's fighting at the start: they've done this before.

// Fighter is how someone stands in the brawler's fights. It lasts from their
// first one, so a wound isn't rounded away between two.
type Fighter struct {
	Health int
	Hurt   int   // The town's wounds when it was last set: once they've healed or grown elsewhere, health follows them.
	Guard  int64 `json:",omitempty"` // The tick they last put their guard up.

	Thing      string   `json:",omitempty"` // What they've snatched up (brawl_hand.go), and
	ThingUntil int64    `json:",omitempty"` // how long until they'd look for another.
	Held       string   `json:",omitempty"` // The made weapon they have out (brawl_arms.go), by its item,
	Board      string   `json:",omitempty"` // and the shield on their arm.
	Noticed    []string `json:",omitempty"` // Who's seen it out on NoticedDay.
	NoticedDay int64    `json:",omitempty"`
	WarnedBy   string   `json:",omitempty"` // The officer who's told them to put it away,
	WarnedAt   int64    `json:",omitempty"` // when,
	TakenAt    int64    `json:",omitempty"` // and when it was taken,
	Taken      string   `json:",omitempty"` // and what it was.

	Leant      int   `json:",omitempty"` // What those beside them have taken (brawl_beside.go),
	LeantUntil int64 `json:",omitempty"` // and until when it counts.
	Robbed     bool  `json:",omitempty"` // Pockets gone through since they went down (brawl_town.go).

	// With magic (brawl_magic.go).
	Kind        string `json:",omitempty"` // Their kind of magic now.
	Shield      int    `json:",omitempty"` // Shield and mana are one.
	ShieldAt    int64  `json:",omitempty"` // When Shield was last brought up to date.
	HitAt       int64  `json:",omitempty"` // Their last hit taken.
	Fired       bool   `json:",omitempty"` // Cast since the last change.
	SavedMana   int    `json:",omitempty"` // Slop sets the previous shield aside.
	Recovery    int    `json:",omitempty"` // Sixteenths of the next shield point.
	MendFrom    int64  `json:",omitempty"` // When the caster can heal from another splash.
	CastAt      int64  `json:",omitempty"`
	FireWaste   int64  `json:",omitempty"`
	FastSince   int64  `json:",omitempty"` // Second speed uses three turns of fire per turn.
	SwitchFrom  int64  `json:",omitempty"` // When they can change kind again.
	PowerUntil  int64  `json:",omitempty"` // Pace or flight lasts until this tick.
	PowerFrom   int64  `json:",omitempty"` // When their power is ready again.
	Effect      string `json:",omitempty"` // The kind that soaks or chills them,
	EffectUntil int64  `json:",omitempty"` // until this tick.
}

// Blow is one attack as the brawler's rules settle it.
type Blow struct {
	How     string // miss, glance, clean or double.
	Heavy   bool   `json:",omitempty"`
	Flanked bool   `json:",omitempty"`
	Unseen  bool   `json:",omitempty"` // Struck from hiding (brawl_unseen.go).
	Kind    string `json:",omitempty"` // A spell's kind, or empty for a blow.
	Shield  int    `json:",omitempty"` // How much of it the shield took.
	Beside  int    `json:",omitempty"` // How much those beside them took (brawl_beside.go).
	Thing   string `json:",omitempty"` // What was in the hand (brawl_hand.go),
	Broke   bool   `json:",omitempty"` // and whether it broke.
	Shot    bool   `json:",omitempty"` // From a distance (brawl_arms.go).
}

func (b *Town) brawls() bool { return !b.NoFights && b.allows(ThemeBrawl) }

func (b *Town) mostHealth() int {
	if b.spells() {
		return spellHealth
	}
	return brawlHealth
}

// woundsFor are the town's wounds for the health left.
func woundsFor(health, most int) int {
	switch {
	case health <= 0:
		return downAt
	case health >= most:
		return 0
	}
	return 5 - min(4, health*5/most) // 80% and up is 1, then 2, 3, 4 and 5.
}

// healthFor is the health someone with the town's wounds has: the middle of
// the band.
func healthFor(hurt, most int) int {
	switch {
	case hurt <= 0:
		return most
	case hurt >= downAt:
		return 0
	}
	return most * (11 - 2*hurt) / 10
}

// fighter is how someone stands now.
func (b *Town) fighter(id string, e SpatialEntity) Fighter {
	most := b.mostHealth()
	if e.Fighter == nil {
		f := Fighter{Health: healthFor(e.Hurt, most), Hurt: e.Hurt}
		if b.spells() {
			f.Kind = b.naturalKind(id)
			f.Shield, f.ShieldAt = mostShield(f.Kind), b.now
		}
		return f
	}
	f := *e.Fighter
	if b.spells() {
		b.recoverShield(&f)
	}
	if f.ThingUntil > 0 && f.ThingUntil <= b.now || e.down() {
		f.Thing, f.ThingUntil = "", 0
	}
	b.checkHands(id, e, &f) // brawl_arms.go
	if f.LeantUntil > 0 && f.LeantUntil <= b.now {
		f.Leant, f.LeantUntil = 0, 0
	}
	if f.Hurt != e.Hurt {
		f.Health, f.Hurt = healthFor(e.Hurt, most), e.Hurt
		f.Robbed = f.Robbed && e.down()
	}
	return f
}

// What practice adds, for fighting: to harm at 1, 4, 7 and 10, to the roll at
// 2, 5 and 8, and to the defence at 3, 6 and 9.
func practiceHarm(skill int) int    { return (skill + 2) / 3 }
func practiceRoll(skill int) int    { return min(3, (skill+1)/3) }
func practiceDefence(skill int) int { return skill / 3 }

// brawlDefence is how hard someone is to hit now.
func (b *Town) brawlDefence(id string, skill int) int {
	e := b.Entities[id]
	defence := 8 + (atLeastOne(e.Coordination)+atLeastOne(e.Perception))/4 + practiceDefence(skill)
	if b.guarding(id) {
		defence += guardAdds
	}
	return defence
}

// guarding reports whether someone's guard is still up: for one round, the
// others' blows until their next turn. The player moves first in a turn, so
// theirs lasts the turn; a townsperson's lasts into the next.
func (b *Town) guarding(id string) bool {
	up := b.fighter(id, b.Entities[id]).Guard
	return up > 0 && (up == b.now || up == b.now-1 && id != b.playerID())
}

// Count only participants in reach of the target. A bystander is
// neither an ally nor a second attacker. In town infer sides from
// recent exchanges connected to this blow, including a new entrant.
func (b *Town) flanked(id, attacker string) bool {
	if !b.nearFoe(id, attacker) {
		return false
	}
	side := map[string]int{id: -1, attacker: 1}
	if b.practiceSide[attacker] != 0 {
		for who, team := range b.practiceSide {
			if b.nearFoe(id, who) {
				side[who] = -1
				if team == b.practiceSide[attacker] {
					side[who] = 1
				}
			}
		}
	} else {
		for {
			n := len(side)
			for i := len(b.Fights) - 1; i >= 0; i-- {
				f := b.Fights[i]
				if !f.activeAt(b.now) {
					continue
				}
				a, v := f.Attacker, f.Victim
				if side[a] == 0 {
					a, v = v, a
				}
				if side[a] != 0 && side[v] == 0 && b.nearFoe(id, v) {
					side[v] = -side[a]
				}
			}
			if n == len(side) {
				break
			}
		}
	}
	balance, attackers, here, there := 0, 0, 0, 0
	for who, team := range side {
		balance += team
		if team == 1 {
			attackers++
		}
		at := b.Entities[who].Placement.Cell
		if at == b.Entities[id].Placement.Cell {
			here++
		}
		if at == b.Entities[attacker].Placement.Cell {
			there++
		}
	}
	return balance > 0 || balance == 0 && attackers > 1 && there == 1 && here > 1
}

func (b *Town) nearFoe(id, other string) bool {
	at, there := b.Entities[id].Placement.Cell, b.Entities[other].Placement.Cell
	return b.Entities[other].aware() && at.FloorID == there.FloorID && inReach(at, there)
}

// blowHow settles a roll against a defence.
func blowHow(die, bonus, defence int) string {
	over := die + bonus - defence
	switch {
	case die == 1:
		return blowMiss
	case die == 20 || over >= doubleFrom:
		return blowDouble
	case over < 0:
		return blowMiss
	case over <= glanceWithin:
		return blowGlance
	}
	return blowClean
}

// blowHarm is a clean blow's harm made heavier, halved or doubled, rounded
// down once.
func blowHarm(clean int, how string, heavy bool) int {
	n, of := clean, 1
	if heavy {
		n, of = n*3, 2
	}
	switch how {
	case blowMiss:
		return 0
	case blowGlance:
		of *= 2
	case blowDouble:
		n *= 2
	}
	return max(1, n/of)
}

// brawlAttack is a blow by the brawler's rules. The reach and the rest are
// checked already (fight.go).
func (b *Town) brawlAttack(id string, actor SpatialEntity, target string, heavy bool) spatialEffect {
	them := b.Entities[target]
	die := 1 + int(seededSample(b.Seed, "attack/"+id+"/"+target, uint64(b.now))%20)
	blow := Blow{Heavy: heavy, Flanked: b.flanked(target, id), Unseen: b.unseenBy(id, target)}
	bonus := b.rollBonus(id, actor, actor.Fighting)
	if heavy {
		bonus -= heavyHarder
	}
	if blow.Flanked || blow.Unseen {
		bonus += flankAdds
	}
	f, other := b.fighter(id, actor), b.fighter(target, them)
	thing, _ := handyOf(f.Thing)                            // Nothing adds nothing.
	if a, ok := b.inHand(id); ok && !b.boxing(id, target) { // brawl_arms.go
		thing = handy{id: a.name, harm: a.harm, roll: a.roll}
		blow.Thing, blow.Shot = a.name, a.far
		if a.far && inReach(actor.Placement.Cell, them.Placement.Cell) {
			thing.roll -= closeShot
		}
		if a.far {
			blow.Heavy, heavy = false, false // The bow does the work, not the arm.
		}
	}
	defence := b.brawlDefence(target, them.Fighting) + b.covered(target, blow.Shot, blow.Flanked || blow.Unseen)
	blow.How = blowHow(die, bonus+thing.roll, defence)
	b.swung(id, &f, &blow)
	harm := caughtOut(blowHarm(2+thing.harm+(atLeastOne(b.strengthNow(actor))-1)/2+practiceHarm(actor.Fighting), blow.How, heavy), blow)
	f.Guard = 0             // Striking drops the guard,
	actor.HiddenBehind = "" // and gives a hiding place away (brawl_unseen.go).
	actor.Fighter = &f
	kind := "actor_attacked"
	if b.boxing(id, target) { // Agreed, so it's no crime (brawl_ring.go).
		kind, harm = "bout_blow", (harm+ringSoft-1)/ringSoft
	}
	harm = b.shielded(&blow, harm, target, other) // brawl_magic.go
	return spatialEffect{kind: kind, payload: EventPayload{Target: target, Delta: int64(harm), Destination: them.Placement.Cell, Blow: &blow},
		message: b.blowTold(blow, "you", target, harm, other), entityID: id, entity: actor}
}

// rollBonus is what someone adds to a blow or a spell.
func (b *Town) rollBonus(id string, e SpatialEntity, skill int) int {
	bonus := atLeastOne(e.Coordination)/2 + practiceRoll(skill) - b.tiredPenalty(id, e, b.now)
	if b.suffers(id, kindIce) {
		bonus -= chillHarder
	}
	return bonus
}

// blowTold is a blow in words, what the shield made of it, and how it leaves
// whoever it hit, who stood as f before it.
func (b *Town) blowTold(blow Blow, who, whom string, through int, f Fighter) string {
	line := ""
	if blow.Kind != "" {
		line = b.spellTold(blow, who, whom, through, f)
	} else {
		line = b.blowLine(blow, who, whom) + b.handTold(blow, who)
	}
	line = b.unseenTold(blow, who, whom) + line
	line += b.besideTold(blow, whom) + b.shieldTold(blow, whom, through, f)
	if through > 0 {
		hurt := woundsFor(f.Health-through, b.mostHealth())
		if whom == "you" {
			return line + " " + b.yourWound(hurt)
		}
		return line + " " + b.woundLine(whom, hurt)
	}
	return line
}

// takeBlow is the harm of a blow on whoever it hit.
func (b *Town) takeBlow(id string, e *SpatialEntity, harm int, blow Blow, tick int64) {
	f := b.fighter(id, *e)
	f.Health = max(0, f.Health-harm)
	if blow.Beside > 0 {
		f.Leant, f.LeantUntil = f.Leant+blow.Beside, tick+b.minutesOf(id, leansFor)
	}
	if b.spells() && harm+blow.Shield > 0 {
		f.Recovery = 0
		f.Shield, f.ShieldAt, f.HitAt = max(0, f.Shield-blow.Shield), tick, tick
		if harm > 0 && (blow.Kind == kindWater || blow.Kind == kindIce) { // The shield keeps the effect off too.
			f.Effect, f.EffectUntil = blow.Kind, tick+effectLasts
		}
		if harm > 0 && blow.Kind == kindWater {
			// The shield already pauses for the duration of a soaking.
			f.PowerFrom = max(f.PowerFrom, tick) + 1
		}
	}
	f.Hurt = woundsFor(f.Health, b.mostHealth())
	e.Hurt, e.Fighter = f.Hurt, &f
}

// planDefend is guarding until the next turn.
func (b *Town) planDefend(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if !b.brawls() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	if now := b.fighter(id, actor); b.practiceSide[id] == 0 && !b.underAttack(id) && !b.inBout(id) && (now.Kind != kindSlop || now.Health == b.mostHealth()) { // Slop mends by guarding, after a fight too.
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-defend", "Nobody's at you just now.")}
	}
	f := b.fighter(id, actor)
	f.Guard = b.now
	message, body := b.packLine("brawl-defend", "You put your guard up."), ""
	if !b.inBout(id) && b.guardMagic(&f) {
		message, body = b.packLine("brawl-blast", "You crouch, and slop bursts out of you all round. Some of what hurt doesn't."), kindSlop
	}
	f.Hurt = woundsFor(f.Health, b.mostHealth())
	actor.Hurt = f.Hurt
	actor.Fighter, actor.Seated, actor.HiddenBehind = &f, false, ""
	return spatialEffect{kind: "actor_defended", payload: EventPayload{Body: body}, message: message, entityID: id, entity: actor}, nil
}

// Remembering an old blow is different from still being in the fight.
func (f Fight) activeAt(tick int64) bool {
	return f.Tick <= tick && tick-f.Tick <= 3
}

func (b *Town) underAttack(id string) bool {
	return b.inFightAt(id, b.now)
}

func (b *Town) inFightAt(id string, tick int64) bool {
	return slices.ContainsFunc(b.Fights, func(f Fight) bool {
		return (f.Victim == id || f.Attacker == id) && f.activeAt(tick)
	})
}

// InAFight includes ordinary fights and ring bouts. The available
// actions still depend on the town's rules.
func (s Scene) InAFight(b *Town) bool {
	return b.inBout(s.ObserverID) || b.inFightAt(s.ObserverID, s.tick)
}

// Down reports whether the observer is still unable to get up.
func (s Scene) Down(b *Town) bool {
	return b.Entities[s.ObserverID].down()
}

// before is how whoever a blow hit stood before it, for telling it after.
func (b *Town) before(e Event) Fighter {
	f := b.fighter(e.Payload.Target, b.Entities[e.Payload.Target])
	f.Health += int(e.Payload.Delta)
	return f
}

// blowLine is a blow in words: from "you" at someone, from someone at "you",
// or between two others.
func (b *Town) blowLine(blow Blow, who, whom string) string {
	id, vars := "seen", map[string]string{}
	switch {
	case who == "you":
		id = "you"
		vars["name"] = b.theName(whom)
	case whom == "you":
		id = "at-you"
		vars["name"] = b.theName(who)
	default:
		vars["name"], vars["whom"] = b.theName(who), b.theName(whom)
	}
	vars["Name"] = capitalize(vars["name"])
	how := blow.How
	if blow.Shot {
		how = "shot-" + how
		vars["thing"] = blow.Thing
	}
	if blow.Heavy {
		how = "heavy-" + how
	}
	line := fillVars(b.packLine("brawl-"+id+"-"+how, brawlLines[id+"-"+how]), vars)
	if blow.Flanked && blow.How != blowMiss && id == "you" {
		line = b.packLine("brawl-flank", "They're busy with someone else.") + " " + line
	}
	return line
}

// brawlLines are the lines when a pack brings none of its own.
var brawlLines = map[string]string{
	"you-miss": "You swing at {name} and miss.", "you-glance": "You catch {name} a glancing blow.",
	"you-clean": "You hit {name} squarely.", "you-double": "You hit {name} as hard as you've ever hit anyone.",
	"you-shot-miss": "You let fly at {name} with the {thing}, and miss.", "you-shot-glance": "It only grazes {name}.",
	"you-shot-clean": "You catch {name} squarely with the {thing}.", "you-shot-double": "You couldn't have aimed the {thing} at {name} any better.",
	"at-you-shot-miss": "{Name} lets fly at you with the {thing}, and misses.", "at-you-shot-glance": "{Name}'s {thing} only grazes you.",
	"at-you-shot-clean": "{Name} catches you squarely with the {thing}.", "at-you-shot-double": "{Name}'s {thing} finds you, and it couldn't have been worse.",
	"seen-shot-miss": "{Name} lets fly at {whom} with the {thing}, and misses.", "seen-shot-glance": "{Name}'s {thing} only grazes {whom}.",
	"seen-shot-clean": "{Name} catches {whom} squarely with the {thing}.", "seen-shot-double": "{Name}'s {thing} finds {whom}, and it couldn't have been worse.",
	"you-heavy-miss": "You put your weight into it, and {name} isn't there.", "you-heavy-glance": "Your heavy blow only clips {name}.",
	"you-heavy-clean": "You put your weight behind it, and {name} feels it.", "you-heavy-double": "Your heavy blow lifts {name} off their feet.",
	"at-you-miss": "{Name} swings at you and misses.", "at-you-glance": "{Name} catches you a glancing blow.",
	"at-you-clean": "{Name} hits you squarely.", "at-you-double": "{Name} hits you so hard your ears ring.",
	"at-you-heavy-miss": "{Name} winds up a heavy blow, and you're out of its way.", "at-you-heavy-glance": "{Name}'s heavy blow only clips you.",
	"at-you-heavy-clean": "{Name} puts their weight behind it, and you feel it.", "at-you-heavy-double": "{Name}'s heavy blow lifts you off your feet.",
	"seen-miss": "{Name} swings at {whom} and misses.", "seen-glance": "{Name} catches {whom} a glancing blow.",
	"seen-clean": "{Name} hits {whom} squarely.", "seen-double": "{Name} hits {whom} hard enough to hear.",
	"seen-heavy-miss": "{Name} winds up a heavy blow at {whom} and misses.", "seen-heavy-glance": "{Name}'s heavy blow only clips {whom}.",
	"seen-heavy-clean": "{Name} puts their weight behind it, and {whom} feels it.", "seen-heavy-double": "{Name}'s heavy blow lifts {whom} off their feet.",
}

// StandingInFight is the player's own health while they're in a fight, or "":
// the numbers are theirs alone. Everyone else shows how they look.
func (b *Town) StandingInFight(id string) string {
	if !b.brawls() {
		return ""
	}
	f := b.fighter(id, b.Entities[id])
	line := fillVars(b.packLine("brawl-standing", "Health {health} of {most}."), map[string]string{"health": strconv.Itoa(f.Health), "most": strconv.Itoa(b.mostHealth())})
	if b.spells() && f.Kind != kindSlop {
		line += " " + fillVars(b.packLine("brawl-standing-shield", "{Kind}, shield {shield} of {most}."),
			map[string]string{"Kind": capitalize(f.Kind), "shield": strconv.Itoa(f.Shield), "most": strconv.Itoa(mostShield(f.Kind))})
		if f.Shield == 0 && f.Health > 0 {
			line += " " + b.packLine("fail-cast-mana", "You've no mana left to cast with. Guard while it recovers.")
		}
	} else if b.spells() {
		line += " " + b.packLine("brawl-standing-slop", "Slop, no shield.")
	}
	return line + b.besideStanding(id, f)
}

// brawlMove is what a townsperson does in a fight with a foe in reach, by
// their nature and how they stand: the careful guard when they're worse off,
// the strong and rash swing hard, now and then.
func (b *Town) brawlMove(id, foe string) Proposal {
	e, f := b.Entities[id], b.fighter(id, b.Entities[id])
	roll := func(what string) uint64 { return seededSample(b.Seed, "brawl/"+what+"/"+id, uint64(b.now)) % 100 }
	if f.Health*5 <= b.mostHealth()*2 && f.Guard < b.now-1 && roll("guard") < uint64(20+4*e.Perception) {
		return Proposal{Action: ActionDefend}
	}
	if cast, ok := b.castMove(id, foe, true); ok {
		return cast // brawl_magic.go
	}
	if ready, ok := b.armsMove(id); ok {
		return ready // brawl_arms.go
	}
	if b.canGrab(id) && int(roll("snatch")) < b.numberOf(id, snatches)*e.Quick()/10 {
		return Proposal{Action: ActionGrab} // brawl_hand.go
	}
	if roll("heavy") < uint64(3*atLeastOne(b.strengthNow(e))+2*e.Quick()) {
		return Proposal{Action: ActionAttack, Args: ActionArgs{Target: foe, Body: heavyBlow}}
	}
	return Proposal{Action: ActionAttack, Args: ActionArgs{Target: foe}}
}

// Quick is how readily someone lashes out: the less warm they are, the more.
func (e SpatialEntity) Quick() int { return max(0, 10-e.Warm) }

// shakesOff reports whether someone twists out of an officer's grip: the
// officer's roll against their defence, unless they're down or don't resist.
func (b *Town) shakesOff(officer string, e SpatialEntity, offender string) bool {
	them := b.Entities[offender]
	if !b.brawls() || them.down() || !them.aware() || !b.resists(offender) {
		return false
	}
	die := 1 + int(seededSample(b.Seed, "grab/"+officer+"/"+offender, uint64(b.now))%20)
	return blowHow(die, atLeastOne(e.Coordination)/2+practiceRoll(e.Fighting), b.brawlDefence(offender, them.Fighting)) == blowMiss
}

// resists reports whether someone the law has come for struggles: the player
// always does, being free to stop, and townsfolk by how rash they are.
func (b *Town) resists(id string) bool {
	return id == b.playerID() || b.stillFighting(id, b.now) ||
		seededSample(b.Seed, "resists/"+id, uint64(townDay(b.now)))%10 < uint64(b.Entities[id].Quick())
}

// lawsMove is an officer's move on reaching whoever they've come for: a blow
// for a blow, or a hand on them, which can be shaken off.
func (b *Town) lawsMove(id string, e SpatialEntity, c Callout, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.brawls() || b.Entities[c.Offender].down() {
		return spatialEffect{}, false
	}
	if slices.ContainsFunc(b.Fights, func(f Fight) bool { return f.Attacker == c.Offender && f.Victim == id && b.now-f.Tick <= 2 }) {
		return act(b.brawlMove(id, c.Offender)), true
	}
	if b.shakesOff(id, e, c.Offender) {
		return spatialEffect{kind: "officer_shaken_off", payload: EventPayload{Target: c.Offender, Body: grabbed}, entityID: id, entity: e}, true
	}
	return spatialEffect{}, false
}

// shakenOffLine is an officer losing their grip, as the player sees it.
func (b *Town) shakenOffLine(e Event, viewer string) string {
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID)), "whom": b.theName(e.Payload.Target)}
	if e.Payload.Target == viewer {
		return fillVars(b.packLine("brawl-shaken-you", "{Name} gets a hand on you, and you twist free. Run, or stay and fight it out."), vars)
	}
	return fillVars(b.packLine("brawl-shaken", "{Name} gets a hand on {whom}, who twists free."), vars)
}

func (b *Town) validFighter(id string, e SpatialEntity) error {
	if err := b.validTail(id, e); err != nil {
		return err // brawl_tails.go
	}
	if err := b.validGangsHeard(id, e); err != nil {
		return err // gang_talk.go
	}
	if !b.validCrook(e) {
		return fmt.Errorf("invalid crook %q", id) // brawl_pockets.go
	}
	if f := e.Fighter; f != nil && (!b.brawls() && !b.spells() || e.Kind != Actor || f.Health < 0 || f.Health > b.mostHealth() || f.Hurt < 0 || f.Hurt > mostHurt || f.Guard < 0 || f.Leant < 0 || f.LeantUntil < 0) {
		return fmt.Errorf("invalid fighter %q", id)
	}
	if f := e.Fighter; f != nil && (f.ThingUntil < 0 || f.Thing != "" && (f.ThingUntil == 0 || !slices.ContainsFunc(handies, func(h handy) bool { return h.id == f.Thing }))) {
		return fmt.Errorf("invalid thing in hand for %q", id)
	}
	if e.Fighter != nil {
		if err := b.validArms(id, e.Fighter); err != nil {
			return err
		}
	}
	return b.validMagic(id, e)
}
