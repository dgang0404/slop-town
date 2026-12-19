// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Friendly talk warms too (story pulls; the owner's decision of 12 December
// 2026). Liking faded faster than town life built it, so friendships drained
// away and nobody gathered the friends a goal needs. Now everyday talk, at
// work, in the shop or on the street, keeps a friendship going:
//   - a friendly talk renews whatever liking and trust the listener already
//     has for the speaker, so they don't fade that day (fading.go); trust is
//     still built only by deeds;
//   - and it has a chance, by the listener's nature and the seed, to warm
//     them a step: a seeded 30 to 50 in 100, more if they're warm, half if
//     they're prickly.
//
// Once a day for each speaker and listener. A visit is stronger and is
// handled by visit_warmth.go instead. Not every talk is friendly: a
// confrontation, a complaint, a correction, a cut-in, a curt answer,
// a rumor, or questions about a crime warm nobody. Someone in raw grief or
// worn out by people isn't warmed (affection.go). Same for the player.
const (
	chatWarmMin, chatWarmMax = 30, 50 // In a hundred: someone's readiness to warm to a friendly talk (10 to 25 until the owner's decision of 12 December 2026).
)

// Seeded: each draws its own (seeded_number.go).
var (
	chatWarmWarm = seededNumber{"chat warm warm", 5, 15} // What a warm person adds.
)

var unfriendlyIntents = []string{"confront", "complain", "correct", "cut_in", "keep_short", "rumor", "pass_rumor", "ask_witness", roughTalkIntent}

func (b *Town) chatWarmth(e Event) {
	speaker, listener := e.ActorID, e.Payload.Target
	if speaker == listener || b.Entities[listener].Kind != Actor || b.Entities[speaker].Kind != Actor {
		return
	}
	if slices.Contains(unfriendlyIntents, e.Payload.Dialogue.Statement.Intent) || b.visiting(speaker, listener, e.Tick) {
		return
	}
	if b.hasGrief() && b.mourns(listener) != "" && b.griefWay(listener) == griefRaw {
		return
	}
	day := townDay(e.Tick)
	them := b.Entities[listener]
	if them.ChatWarmed[speaker] == day || b.wornOut(them) {
		return
	}
	them.ChatWarmed = setDay(them.ChatWarmed, speaker, day)
	if them.Affection[speaker] > 0 && them.AffectionFade[speaker] > 0 {
		them.AffectionFade = b.renewed(them.AffectionFade, them.Affection, speaker, b.affectionStepOf(listener))
	}
	if them.Trust[speaker] > 0 && them.TrustFade[speaker] > 0 {
		them.TrustFade = b.renewed(them.TrustFade, them.Trust, speaker, b.trustStepOf(listener)) // Keeping in touch keeps trust; deeds build it.
	}
	b.Entities[listener] = them
	readiness := chatWarmMin + int(seededSample(b.Seed, "chat/warm/"+listener, 0)%(chatWarmMax-chatWarmMin+1))
	switch {
	case b.warm(listener):
		readiness += b.numberOf(listener, chatWarmWarm)
	case b.prickly(listener):
		readiness /= 2
	}
	readiness += 10 * them.Loss.level(softened)
	if b.regulars(listener, speaker) {
		readiness += b.numberOf(listener, regularWarm) // A familiar face (regulars.go).
	}
	if b.chance("chat/warm/"+listener+"/"+speaker, uint64(day), uint64(100), int64(readiness)) {
		b.warmTo(listener, speaker)
	}
}

// validChatWarmth checks the marks: only in a sized town, only people.
func (b *Town) validChatWarmth(id string, e SpatialEntity) error {
	if len(e.ChatWarmed) == 0 {
		return nil
	}
	if e.Kind != Actor {
		return fmt.Errorf("invalid chat warmth for %q", id)
	}
	for other, day := range e.ChatWarmed {
		if other == id || b.Entities[other].Kind != Actor || day < 1 {
			return fmt.Errorf("invalid chat warmth for %q", id)
		}
	}
	return nil
}
