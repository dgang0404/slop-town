// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Building is heard (docs/plans/mods.md, "Building is heard"; the owner, 24
// December 2026). An hour's hammering, sawing or pulling down carries along the
// street, and into the homes on it. The light
// sleepers there may wake (night.go): the easygoing sleep on, more often than
// not, and the prickly wake cross. They
// think a little less of whoever it was, and don't sleep as well for it. The
// player's woken nights go by the same rule.
const (
	hammerCarries = 6  // Squares along the street to somebody's front door.
	sleepsThrough = 11 // To beat, to sleep through it.
)

var noiseIDs = []string{"noise-one", "noise-more"}

var loudWork = []string{siteWorked, extraWorked, insideWorked, ruinWorked, partMended}

// hammering adds whoever an hour's work on a building wakes to what comes of it.
func (b *Town) hammering(id string, effect spatialEffect) spatialEffect {
	if !slices.Contains(loudWork, effect.kind) || effect.entity.BusyUntil <= b.now {
		return effect
	}
	woke := b.hammerWakes(id)
	effect.payload.Woken = strings.Join(woke, " ")
	switch n := len(woke); {
	case n == 1:
		effect.message += " " + b.fillPhrase("noise-one", "A window goes up along the street. It's {name}. “Some of us are trying to sleep!”", map[string]string{"name": b.theName(woke[0])})
	case n > 1:
		effect.message += " " + b.phrase("noise-more", "Windows go up along the street, one after another. You've woken half of it.")
	}
	return effect
}

// hammerWakes is everyone an hour's work here would wake.
func (b *Town) hammerWakes(id string) (out []string) {
	from := b.Entities[id].Placement.Cell
	in := b.homeAt(from)
	if in != nil {
		from = in.Outside
	}
	for _, who := range b.sortedActors() {
		e := b.Entities[who]
		h := b.homeOf(who)
		if who == id || !e.Asleep || e.Dead || h == nil || !b.lightSleeper(who) || !h.onFloor(e.Placement.Cell.FloorID) || h.Outside.FloorID != from.FloorID || manhattanDistance(h.Outside, from) > hammerCarries || h.livesIn(id) {
			continue
		}
		sound := 0
		if b.easygoing(who) {
			sound = 2
		}
		if !b.check("noise/"+who, uint64(b.now), sleepsThrough, sound, modifier(e.Warm)) {
			out = append(out, who)
		}
	}
	return out
}

// woken is what they make of it.
func (b *Town) woken(event Event) {
	for _, who := range strings.Fields(event.Payload.Woken) {
		e := b.Entities[who]
		first := townDay(e.Disturbed) != townDay(event.Tick) || e.Disturbed == 0
		e.Disturbed = event.Tick
		b.Entities[who] = e
		if first && who != b.playerID() {
			b.react(reaction{who: who, about: event.ActorID, feeling: feelIrritated, steps: 1})
		}
	}
}

// disturbed reports whether hammering woke them since they last got up.
func (e SpatialEntity) disturbed(since int64) bool { return e.Disturbed > since }
