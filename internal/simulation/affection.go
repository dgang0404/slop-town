// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// Affection is how much one person likes another (group-talk-feelings.md §1,
// owner decision 5). It is one-way: the clerk can like the guest while the
// guest feels nothing in particular for the clerk. It is separate from trust,
// which comes later. It grows through what people do: someone who pleases you,
// by thanking you or drawing you into the talk, is liked a little more. It
// doesn't fade, and nothing lowers it yet. Nothing announces it; it shows
// only in how readily someone speaks with a liked person around.
const (
	maxAffection = 10
	likedLevel   = 3 // From here, the person counts as liked in the company shift. A placeholder to tune.
)

// warmTo makes id like toward a step more. The map is replaced, not changed in
// place, because staged turns share entity values with the committed state.
func (b *Bakery) warmTo(id, toward string) {
	e := b.Entities[id]
	if b.ContentVersion < affectionVersion || id == toward || e.Kind != Actor || b.Entities[toward].Kind != Actor || e.Affection[toward] >= maxAffection {
		return
	}
	liking := maps.Clone(e.Affection)
	if liking == nil {
		liking = map[string]int{}
	}
	liking[toward]++
	e.Affection = liking
	b.Entities[id] = e
}

// likes reports whether id likes other enough to feel at ease around them.
func (b *Bakery) likes(id, other string) bool {
	return b.ContentVersion >= affectionVersion && id != other && b.Entities[id].Affection[other] >= likedLevel
}

func (b *Bakery) likesSomeoneIn(id string, circle []string) bool {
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
func (b *Bakery) advanceAffection(events []Event) {
	if b.ContentVersion < affectionVersion {
		return
	}
	for _, e := range events {
		if e.Kind != "actors_conversed" {
			continue
		}
		x := e.Payload.Dialogue
		if x.Statement.Intent == drawInIntent {
			b.warmTo(e.Payload.Target, e.ActorID)
		}
		if x.Reply != "" && thanks(x.Reply) {
			b.warmTo(e.ActorID, e.Payload.Target)
		}
	}
}

func (b *Bakery) validAffection(id string, e SpatialEntity) bool {
	if e.Affection == nil {
		return true
	}
	if b.ContentVersion < affectionVersion || e.Kind != Actor || len(e.Affection) == 0 {
		return false
	}
	for other, level := range e.Affection {
		if other == id || b.Entities[other].Kind != Actor || level < 1 || level > maxAffection {
			return false
		}
	}
	return true
}
