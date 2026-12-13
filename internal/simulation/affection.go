// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// Affection is how much one person likes another (group-talk-feelings.md §1,
// owner decision 5). It is one-way: the clerk can like the guest while the
// guest feels nothing in particular for the clerk. It is separate from trust,
// which comes later. It grows through what people do: someone who pleases you,
// by thanking you or drawing you into the talk, is liked a little more. It
// doesn't fade. From witnessReactsVersion a lie that uses your name lowers
// it a step (witness_reacts.go). Nothing announces it; it shows
// only in how readily someone speaks with a liked person around.
const (
	maxAffection = 10
	likedLevel   = 3 // From here, the person counts as liked in the company shift. A placeholder to tune.
)

// warmTo makes id like toward a step more. The map is replaced, not changed in
// place, because staged turns share entity values with the committed state.
func (b *Town) warmTo(id, toward string) {
	e := b.Entities[id]
	if b.ContentVersion < affectionVersion || id == toward || e.Kind != Actor || b.Entities[toward].Kind != Actor || e.Affection[toward] >= maxAffection || b.wornOut(e) {
		return
	}
	pace := b.warmingPace(&e, id, toward) // Clashes and kinship (kinship.go).
	if pace == 0 {
		b.Entities[id] = e // Half a step, kept for next time.
		return
	}
	e.Affection = stepUp(e.Affection, toward)
	if b.warm(toward) && e.Affection[toward] < maxAffection {
		e.Affection = stepUp(e.Affection, toward) // A warm person is liked sooner.
	}
	if pace == 2 && e.Affection[toward] < maxAffection {
		e.Affection = stepUp(e.Affection, toward) // Kindred spirits.
	}
	if b.holds(id, valueFamily) && b.isFamily(id, toward) && e.Affection[toward] < maxAffection {
		e.Affection = stepUp(e.Affection, toward) // Someone who values family (values.go).
	}
	e.AffectionFade = b.renewed(e.AffectionFade, e.Affection, toward, b.affectionStepOf(id))
	b.Entities[id] = e
}

// stepUp returns a copy of levels with toward one higher.
func stepUp(levels map[string]int, toward string) map[string]int {
	next := maps.Clone(levels)
	if next == nil {
		next = map[string]int{}
	}
	next[toward]++
	return next
}

// likes reports whether id likes other enough to feel at ease around them.
func (b *Town) likes(id, other string) bool {
	return b.ContentVersion >= affectionVersion && id != other && b.Entities[id].Affection[other] >= likedLevel
}

func (b *Town) likesSomeoneIn(id string, circle []string) bool {
	for _, other := range circle {
		if b.likes(id, other) {
			return true
		}
	}
	return false
}

// advanceAffection applies this turn's pleasing moments. The speaker is
// pleased by a reply that thanks them, and likes the one who replied a little
// more. Someone drawn into the talk likes the one who drew them in.
func (b *Town) advanceAffection(events []Event) {
	if b.ContentVersion < affectionVersion {
		return
	}
	for _, e := range events {
		if e.Kind != "actors_conversed" {
			continue
		}
		b.visitWarmth(e) // visit_warmth.go
		b.chatWarmth(e)  // chat_warmth.go
		x := e.Payload.Dialogue
		if x.Statement.Intent == drawInIntent {
			b.warmTo(e.Payload.Target, e.ActorID)
		}
		if x.Reply != "" && thanks(x.Reply) {
			b.warmTo(e.ActorID, e.Payload.Target)
		}
	}
}

func (b *Town) validAffection(id string, e SpatialEntity) bool {
	return b.validLevels(id, e, e.Affection, affectionVersion)
}

// validLevels checks a one-way relationship stat: only for actors, toward
// other actors, from 1 to 10, and only from the version that added it.
func (b *Town) validLevels(id string, e SpatialEntity, levels map[string]int, from int) bool {
	if levels == nil {
		return true
	}
	if b.ContentVersion < from || e.Kind != Actor || len(levels) == 0 {
		return false
	}
	for other, level := range levels {
		if other == id || b.Entities[other].Kind != Actor || level < 1 || level > maxAffection {
			return false
		}
	}
	return true
}
