// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// A visit warms the one visited (story pulls; the owner's decisions of 12
// December 2026). Someone who comes to find you and talks with you may be
// liked a step more for it, and a visit that lasts counts for more: each
// half hour of talk has its own chance, so a long afternoon can build two or
// three steps where a quick hello builds one at most. It's the same for the
// player and the townsfolk. A visit is a talk while:
//   - the speaker came out looking for the listener and found them (seek.go);
//   - or the speaker is a guest in the listener's home.
//
// Whether it warms them is up to the one visited, by their nature and the
// seed: each person's readiness is a seeded 50 to 80 in a hundred; a warm
// person's is higher by 20, and a prickly person's is halved. Someone worn
// out by people warms to nobody (affection.go), nor does someone in raw
// grief (grief.go).
const (
	visitWarmMin, visitWarmMax = 50, 80 // In a hundred: someone's readiness to warm to a visitor.
	visitWarmEvery             = 30     // Minutes: each half hour of a visit has its own chance.
)

// Seeded: each draws its own (seeded_number.go).
var (
	visitWarmWarm = seededNumber{"visit warm warm", 15, 25} // What a warm person adds.
)

// visiting reports whether this talk is the speaker visiting the listener.
func (b *Town) visiting(speaker, listener string, tick int64) bool {
	if b.cameToSee(speaker, listener, tick) {
		return true
	}
	home := b.homeOf(listener)
	return home != nil && b.homeAt(b.Entities[speaker].Placement.Cell) == home && b.homeOf(speaker) != home
}

// visitWarmth warms the one visited, if they're ready to, at most once each
// half hour for each visitor.
func (b *Town) visitWarmth(e Event) {
	speaker, listener := e.ActorID, e.Payload.Target
	if speaker == listener || b.Entities[listener].Kind != Actor || !b.visiting(speaker, listener, e.Tick) {
		return
	}
	if b.hasGrief() && b.mourns(listener) != "" && b.griefWay(listener) == griefRaw {
		return // Raw grief isn't warmed yet (grief.go, manners.go).
	}
	them := b.Entities[listener]
	if last, ok := them.VisitWarmed[speaker]; ok && e.Tick-last < visitWarmEvery && e.Tick >= last {
		return
	}
	readiness := visitWarmMin + int(seededSample(b.Seed, "visit/warm/"+listener, 0)%(visitWarmMax-visitWarmMin+1))
	switch {
	case b.warm(listener):
		readiness += b.numberOf(listener, visitWarmWarm)
	case b.prickly(listener):
		readiness /= 2
	}
	readiness += 10 * them.Loss.level(softened)
	them.VisitWarmed = setDay(them.VisitWarmed, speaker, max(e.Tick, 1))
	b.Entities[listener] = them
	if b.chance("visit/warm/"+listener+"/"+speaker, uint64(e.Tick/visitWarmEvery), uint64(100), int64(readiness)) {
		b.warmTo(listener, speaker)
	}
}

// setDay returns a copy of days with who's entry set.
func setDay(days map[string]int64, who string, day int64) map[string]int64 {
	next := make(map[string]int64, len(days)+1)
	for k, v := range days {
		next[k] = v
	}
	next[who] = day
	return next
}

// validVisitWarmth checks the marks: only in a sized town, only people.
func (b *Town) validVisitWarmth(id string, e SpatialEntity) error {
	if len(e.VisitWarmed) == 0 {
		return nil
	}
	if e.Kind != Actor {
		return fmt.Errorf("invalid visit warmth for %q", id)
	}
	for other, tick := range e.VisitWarmed { // The tick each visitor last tried.
		if other == id || b.Entities[other].Kind != Actor || tick < 1 {
			return fmt.Errorf("invalid visit warmth for %q", id)
		}
	}
	return nil
}
