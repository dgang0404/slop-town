// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "math"

// Distances in feet, from the arcade's shots.go. The town targets a person
// directly. A clean hit centres the volley, a glance already reduces it.
func spellFeet(a, z CellPosition) float64 {
	return 5 * math.Hypot(float64(a.X-z.X), float64(a.Y-z.Y))
}

func spellShare(kind, against string, feet float64) float64 {
	between := func(low, high float64) float64 { return max(0, min(1, (feet-low)/(high-low))) }
	switch kind {
	case kindFire:
		if feet > 90 {
			return 0
		}
		burning := 1 - .5*between(45, 90)
		if against == kindGas {
			// Each of the nine sparks lights gas. Cap the whole volley.
			return min(2.4, 9*.3*burning)
		}
		return 2.4 * (1 - .8*between(6, 38)) * burning
	case kindElectric:
		if feet > 300 {
			return 0
		}
		return .55 + .85*between(15, 110)
	case kindGas:
		if feet > 160 {
			return 0
		}
	default:
		if feet > 150 {
			return 0
		}
	}
	return 1
}

// Divide only once, after the hit and distance have both been accounted for.
func spellDamage(base int, how string, share float64) int {
	if how == blowMiss || share <= 0 {
		return 0
	}
	if how == blowGlance {
		share /= 2
	}
	if how == blowDouble {
		share *= 2
	}
	return max(1, int(float64(base)*share+1e-9))
}

// A burst in town only hurts active opponents. A passer-by is on neither
// side. Slop can heal Slop users on either side, including the caster.
func (b *Town) splash(event Event) {
	p := event.Payload
	if !b.spells() || event.Kind != "actor_attacked" && event.Kind != "slop_mended" {
		return
	}
	kind := kindSlop
	if event.Kind == "actor_attacked" {
		if p.Blow == nil || p.Blow.How == blowMiss {
			return
		}
		kind = p.Blow.Kind
	}
	radius := 8.0
	switch kind {
	case kindSlop:
		radius = 6
	case kindGas:
	case kindIce:
		radius = 0 // The blade also catches opponents sharing the square.
	default:
		return
	}
	from := event.ActorID
	caster := b.Entities[from]
	center := b.Entities[p.Target].Placement.Cell
	sight := b.opaqueCells(center.FloorID)
	base := 2 + (atLeastOne(caster.Intellect)-1)/2 + practiceHarm(caster.Magic)
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		at := e.Placement.Cell
		if id == p.Target || e.Dead || e.down() || at.FloorID != center.FloorID || b.building(at) != b.building(center) {
			continue
		}
		feet := spellFeet(center, at)
		if feet > radius || !sight.canSee(center.X, center.Y, at.X, at.Y) {
			continue
		}
		share := 1.0
		if radius > 0 {
			share -= .5 * feet / radius
		}
		f := b.fighter(id, e)
		if kind == kindSlop && f.Kind == kindSlop {
			amount := base + 2
			if id == from {
				if f.MendFrom > event.Tick || f.Health >= spellHealth {
					continue
				}
				amount = 3
				f.MendFrom = event.Tick + 3
				e.Fighter = &f
				b.Entities[id] = e
			}
			b.mendedBySlop(Event{Kind: "slop_mended", Payload: EventPayload{Target: id, Value: uint64(math.Round(float64(amount) * share))}})
			continue
		}
		if id == from || !b.fightingAt(from, id, event.Tick) || b.inBout(id) {
			continue
		}
		die := 1 + int(seededSample(b.Seed, "cast/"+from+"/"+id, uint64(event.Tick))%20)
		blow := Blow{Kind: kind, How: blowHow(die, b.rollBonus(from, caster, caster.Magic), b.brawlDefence(id, e.Magic))}
		if blow.How == blowMiss {
			continue
		}
		through := b.shielded(&blow, spellDamage(base, blow.How, share), id, f)
		hit := event
		hit.Kind = "actor_attacked"
		hit.Payload = EventPayload{Target: id, Delta: int64(through), Blow: &blow, Destination: at}
		b.struck(hit)
		b.witnessFight(hit)
	}
}
