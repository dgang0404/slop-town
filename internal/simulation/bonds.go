// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// Records are directional. Mutual choices are written to both notebooks of
// relationships only once an event is committed to the staged town.
type Bond struct {
	RefusedUntil int64
}

func (b *Town) changeBond(a, z string, change func(*Bond)) {
	e := b.Entities[a]
	r := e.Bonds[z]
	change(&r)
	next := maps.Clone(e.Bonds)
	if next == nil {
		next = map[string]Bond{}
	}
	next[z] = r
	e.Bonds = next
	b.Entities[a] = e
}

func (b *Town) adults(a, z string) bool {
	if a == z || b.isChild(a) || b.isChild(z) || b.isFamily(a, z) || b.related(a, z) {
		return false
	}
	for _, id := range []string{a, z} {
		e := b.Entities[id]
		if e.Kind != Actor || e.Dead {
			return false
		}
	}
	return true
}

func (b *Town) canFancy(a, z string) bool {
	if !b.adults(a, z) {
		return false
	}
	who := b.Entities[z].Identity
	switch b.Entities[a].Attraction {
	case "women":
		return who == "woman" || who == "trans woman" || who == "trans-woman"
	case "men":
		return who == "man" || who == "trans man" || who == "trans-man"
	case "nonbinary", "nonbinary people":
		return who == "nonbinary person" || who == "nonbinary"
	case "any", "people of any gender":
		return true
	}
	return false
}

// Someone who feels no attraction can choose companionship on affection alone.
func (b *Town) willing(id, other string, day int64) bool {
	a := b.Entities[id]
	if !b.adults(id, other) || day <= a.Bonds[other].RefusedUntil {
		return false
	}
	need := b.askLevel(id)
	if a.Attraction == "none" || a.Attraction == "no one" {
		return a.Affection[other] >= max(likedLevel, need+b.rangeFor("companionship/"+id, 1, traitMiddle)) && !b.distrusts(id, other)
	}
	strength := a.DrawnTo[other]
	swept := b.rangeFor("swept/"+id, drawnAskCeil, maxDrawn)
	return b.canFancy(id, other) && strength >= need && (b.likes(id, other) || strength >= swept)
}

func eagerness(e SpatialEntity) int { return e.Mood + e.Outgoing - traitMiddle }
func (b *Town) declined(a, z string, day int64) {
	until := day + int64(b.rangeFor("refusal/"+a, 1, b.coolWait(a)))
	for _, p := range [][2]string{{a, z}, {z, a}} {
		b.changeBond(p[0], p[1], func(r *Bond) { r.RefusedUntil = until })
	}
}
