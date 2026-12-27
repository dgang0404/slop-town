// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A bigger town has a few gangs, by the seed: small, friends with each other,
// each with a place of its own, and no officers or children among them.
func TestGangs(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, brawlPack(t)).town
	b.now = tickAt(1, 12*60)
	t.Log("people", b.townsfolkCount(), "gangs", len(b.Gangs))
	if len(b.Gangs) < 2 || len(b.Gangs) > 5 {
		t.Fatal("gangs", len(b.Gangs))
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, g := range b.Gangs {
		if len(g.Members) < 3 || len(g.Members) > 5 {
			t.Fatal("members", len(g.Members))
		}
		for _, id := range g.Members {
			if b.isOfficer(id) || b.isChild(id) {
				t.Fatal("not a gang's sort", id)
			}
			for _, other := range g.Members {
				if id != other && !b.likes(id, other) {
					t.Error(id, "doesn't like", other, b.Entities[id].Affection[other])
				}
			}
		}
	}

	// Hit one, and another who sees steps in, however strong whoever did it.
	one, two, rival := b.Gangs[0].Members[0], b.Gangs[0].Members[1], b.Gangs[1].Members[0]
	withTraits(b, two, func(e *SpatialEntity) { e.Strength, e.Asleep = 1, false })
	withTraits(b, rival, func(e *SpatialEntity) { e.Strength = 10 })
	b.reactToFight(two, rival, one, b.now)
	if n := len(b.Reactions); n != 1 || b.Reactions[0].How != stepIn {
		t.Fatal("left them to it", b.Reactions)
	}

	// Bad blood: worse for a blow, less for a quiet day, and none among friends.
	was := b.badBlood(one, rival)
	if was < 1 || b.badBlood(one, two) != 0 {
		t.Fatal("bad blood", was, b.badBlood(one, two))
	}
	before := b.Gangs
	b.stirred(Event{Kind: "actor_attacked", ActorID: rival, Tick: b.now, Payload: EventPayload{Target: one}})
	worse := b.badBlood(one, rival)
	if worse != min(mostBlood, was+bloodPerBlow) || b.badBlood(rival, one) != worse {
		t.Fatal("after a blow", was, worse)
	}
	if before[0].Blood[before[1].Turf] != was {
		t.Fatal("changed a town that was only staged from")
	}
	b.now = tickAt(3, 12*60)
	if b.badBlood(one, rival) != worse-2 {
		t.Fatal("two quiet days", worse, b.badBlood(one, rival))
	}
	b.now = tickAt(40, 12*60)
	if b.badBlood(one, rival) != 0 {
		t.Fatal("it never cools")
	}
	b.Content = nil
	if b.formGangs(); b.validGangs() == nil {
		t.Fatal("gangs without the pack")
	}
}

// Some evenings a gang goes to its place, and home again.
func TestAGangsEvening(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, brawlPack(t))
	b := c.town
	nights, together := 0, 0
	for day := int64(1); day <= 60; day++ {
		for _, g := range b.Gangs {
			n := 0
			for _, id := range g.Members {
				if b.onTurfNight(id, day) {
					n++
				}
			}
			if n > 0 {
				nights++
			}
			if n > 1 {
				together++
			}
		}
	}
	t.Log("evenings", nights, "together", together, "of", 60*len(b.Gangs))
	if nights == 0 || nights == 60*len(b.Gangs) || together < nights/2 {
		t.Fatal("evenings", nights, "together", together)
	}

	// One goes: from home, out and in at the door, and is seen to belong.
	g := b.Gangs[0]
	id, other := g.Members[0], g.Members[1]
	withTraits(b, id, func(e *SpatialEntity) { e.Asleep = false })
	for day := int64(1); ; day++ {
		if day == 200 {
			t.Fatal("never went")
		}
		b.now = tickAt(day, tripFrom+tripSpread)
		if b.onTurfNight(id, day) && !b.turfShut(g, b.now) && !b.onShift(id) && b.freeForTrip(id) {
			break
		}
	}
	act := func(p Proposal) spatialEffect {
		p.Scope = Scope{"town", "main"}
		effect, failure := b.resolveSpatial(id, p)
		if failure != nil {
			t.Fatal(failure)
		}
		return effect
	}
	home := b.homeOf(id)
	withTraits(b, id, func(e *SpatialEntity) {
		e.Asleep, e.TripDay, e.TripKind, e.TripUntil = false, 0, "", 0
		if b.homeAt(e.Placement.Cell) != home {
			t.Fatal("not at home")
		}
	})
	if effect, ok := b.turfTurn(id, b.Entities[id], b.now, act); !ok || b.Entities[id].TripKind != turfTripKind || effect.kind == "" {
		t.Fatal("stayed in", ok, effect.kind)
	}
	// All the way there on foot, and in or about the door.
	for range 400 {
		if b.onTurf(g, b.Entities[id].Placement.Cell) {
			break
		}
		effect, ok := b.turfTurn(id, b.Entities[id], b.now, act)
		if !ok {
			t.Fatal("gave up on the way", b.Entities[id].Placement.Cell)
		}
		if effect.entityID == id {
			b.Entities[id] = effect.entity
		}
	}
	inside := Placement{Cell: b.Entities[id].Placement.Cell}
	if !b.onTurf(g, inside.Cell) {
		t.Fatal("never got there", inside.Cell, b.businessOn(g.Turf).Outside)
	}
	for _, m := range []string{id, other} {
		withTraits(b, m, func(e *SpatialEntity) { e.Placement, e.Asleep = inside, false })
	}
	if _, ok := b.turfTurn(id, b.Entities[id], b.now, act); !ok || b.Entities[id].TripUntil <= b.now {
		t.Fatal("didn't stay")
	}
	if b.gangLook(id) == "" {
		t.Fatal("nothing to see")
	}
	withTraits(b, other, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.homeOf(other).Outside} })
	for _, m := range g.Members[2:] {
		withTraits(b, m, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.homeOf(m).Outside} })
	}
	if b.gangLook(id) != "" {
		t.Fatal("alone, and it showed")
	}
	b.now = b.Entities[id].TripUntil
	if effect, ok := b.turfTurn(id, b.Entities[id], b.now, act); !ok || b.Entities[id].TripKind != "" || effect.kind == "" {
		t.Fatal("never left", ok, effect.kind)
	}
}
