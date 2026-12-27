// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// What's to hand, with the brawler's pack (docs/plans/mods.md, "A brawler's
// pack"): in a fight, someone can snatch up whatever's near, and hit harder
// with it until it breaks or the fight's gone by. It takes their turn. The
// same for everyone but the law, who carry their own. Never guns.
const ActionGrab ActionKind = "grab"

// handy is something that can be snatched up: what it adds to a blow's harm
// and to the roll, and how many in a hundred good hits break it.
type handy struct {
	id, name     string
	harm, roll   int
	breaks       uint64
	indoors, out bool
}

var handies = []handy{
	{"bottle", "a bottle", 1, 1, 60, true, true},
	{"chair", "a chair", 3, -2, 35, true, false},
	{"stick", "a stick", 1, 0, 20, false, true},
	{"stone", "a loose stone", 2, -1, 0, false, true},
	{"tray", "a tin tray", 1, 0, 10, true, false},
}

// Seeded: each draws its own (seeded_number.go).
var (
	holdsOn  = seededNumber{"holds on", 10, 20} // Minutes someone keeps hold of what they snatched up.
	snatches = seededNumber{"snatches", 10, 30} // Out of a hundred: how readily the rashest reach for something, each turn.
)

func handyOf(id string) (handy, bool) {
	i := slices.IndexFunc(handies, func(h handy) bool { return h.id == id })
	if i < 0 {
		return handy{}, false
	}
	return handies[i], true
}

func (b *Town) handyName(id string) string {
	h, _ := handyOf(id)
	return b.packLine("hand-"+id, h.name)
}

// toHand is what's nearest to snatch up where someone stands, by the seed.
func (b *Town) toHand(id string) handy {
	at := b.Entities[id].Placement.Cell
	indoors := b.building(at) != ""
	var fits []handy
	for _, h := range handies {
		if indoors && h.indoors || !indoors && h.out {
			fits = append(fits, h)
		}
	}
	return fits[seededSample(b.Seed, "to-hand/"+id+"/"+at.FloorID, uint64(townDay(b.now)))%uint64(len(fits))]
}

// canGrab reports whether someone in a fight has their hands free, and hasn't
// already had the one thing within reach.
func (b *Town) canGrab(id string) bool {
	e := b.Entities[id]
	return b.brawls() && !b.isOfficer(id) && e.aware() && b.underAttack(id) && e.HeldUntil == 0 && b.fighter(id, e).ThingUntil == 0 && b.fighter(id, e).Held == ""
}

func (b *Town) planGrab(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if !b.brawls() {
		return spatialEffect{}, b.invalidRequest("fail-unknown-action", "Unknown spatial action.")
	}
	if !b.underAttack(id) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-grab-peace", "You're not in a fight, so there's nothing to snatch up.")}
	}
	if !b.canGrab(id) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.packLine("fail-grab-had", "There's nothing else within reach.")}
	}
	h := b.toHand(id)
	f := b.fighter(id, actor)
	f.Thing, f.ThingUntil = h.id, b.now+b.minutesOf(id, holdsOn)
	actor.Fighter, actor.Seated, actor.HiddenBehind = &f, false, ""
	return spatialEffect{kind: "actor_grabbed", payload: EventPayload{Body: h.id}, entityID: id, entity: actor,
		message: fillVars(b.packLine("brawl-grab", "You snatch up {thing}."), map[string]string{"thing": b.handyName(h.id)})}, nil
}

// swung settles whether what someone's holding broke on a blow.
func (b *Town) swung(id string, f *Fighter, blow *Blow) {
	h, ok := handyOf(f.Thing)
	if !ok {
		return
	}
	blow.Thing = h.id
	if (blow.How == blowClean || blow.How == blowDouble) && seededSample(b.Seed, "hand-breaks/"+id, uint64(b.now))%100 < h.breaks {
		blow.Broke, f.Thing = true, "" // ThingUntil stays: there's nothing else within reach yet.
	}
}

// handTold is what was in the hand that struck, after the blow's own line.
func (b *Town) handTold(blow Blow, who string) string {
	if blow.Thing == "" || blow.Shot {
		return ""
	}
	if a, ok := armOf(blow.Thing); ok { // brawl_arms.go
		if blow.How != blowClean && blow.How != blowDouble {
			return ""
		}
		return " " + fillVars(b.packLine("brawl-arms-hit", "The {thing} makes it worse."), map[string]string{"thing": a.name})
	}
	id, whose := "swung", "your"
	if blow.Broke {
		id = "broke"
	}
	if who != "you" {
		whose = b.theName(who) + "'s"
	}
	line := map[string]string{"swung": "There's {thing} in {whose} hand.", "broke": "What was {thing} comes apart in {whose} hand."}[id]
	return " " + fillVars(b.packLine("brawl-hand-"+id, line), map[string]string{"thing": b.handyName(blow.Thing), "whose": whose})
}
