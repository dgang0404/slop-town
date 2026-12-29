// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
)

// Leaving a band, for reasons anybody could see (docs/plans/sound.md, "How bands go";
// owner, 28 December 2026): somebody who's fallen out with one of the others, a band
// that never plays, or somebody in it who keeps not turning up. They say so first, and
// go some days later if it hasn't been put right. Only townsfolk leave by themselves.

const (
	bandWarned = "band_warned" // Its Verdict is one of the reasons, its Body the band's name, its Target whoever it's about.

	leaveRow     = "row"
	leaveIdle    = "idle"
	leaveMissing = "missing"
)

var (
	bandIdleDays  = seededNumber{"days a band can go without playing", 14, 28}
	bandMissedMay = seededNumber{"times somebody can miss the band", 2, 4}
	bandLeaveDays = seededNumber{"days they give a band to put it right", 5, 10}
)

var bandLeavingPhraseIDs = []string{"band-warn-row", "band-warn-idle", "band-warn-missing", "band-warn-note"}

// BandWarning is what somebody's said is wrong, and until when they'll wait.
type BandWarning struct {
	Why, About string
	Until      int64
}

// bandTrouble is what somebody has against staying in their band, if anything.
func (b *Town) bandTrouble(id string, x Band, tick int64) (why, about string) {
	for _, other := range x.Members {
		if other == id {
			continue
		}
		if b.freshRow(id, other) || b.distrustsSomeoneIn(id, []string{other}) {
			return leaveRow, other
		}
		if x.Missed[other] >= b.numberOf(id, bandMissedMay) {
			return leaveMissing, other
		}
	}
	if townDay(tick)-townDay(max(x.Last, x.Since)) > int64(b.numberOf(id, bandIdleDays)) {
		return leaveIdle, ""
	}
	return "", ""
}

// bandMoods is each band's people saying what's wrong, putting up with it, or going.
// Called once a day (bandPractices).
func (b *Town) bandMoods(tick int64) {
	for i := len(b.Bands.List) - 1; i >= 0; i-- {
		for _, id := range slices.Clone(b.Bands.List[i].Members) {
			x := b.Bands.List[i]
			if id == b.playerID() || x.Gig != nil {
				continue
			}
			why, about := b.bandTrouble(id, x, tick)
			warned, told := x.Warned[id]
			switch {
			case why == "" && told:
				b.changeBand(i, func(x *Band) { x.Warned = without(x.Warned, id) }) // Put right.
			case why != "" && (!told || warned.Why != why):
				b.changeBand(i, func(x *Band) {
					x.Warned = maps.Clone(x.Warned)
					if x.Warned == nil {
						x.Warned = map[string]BandWarning{}
					}
					x.Warned[id] = BandWarning{Why: why, About: about, Until: tick + minutesPerDay*int64(b.numberOf(id, bandLeaveDays))}
				})
				b.note(id, bandWarned, EventPayload{Target: about, Body: x.Name, Verdict: why})
			case why != "" && tick >= warned.Until:
				b.note(id, bandKind, EventPayload{Body: x.Name, Verdict: bandLeave})
				if len(b.leavesBand(id)) < 2 {
					goto next // That was the end of it.
				}
			}
		}
	next:
	}
}

func without(m map[string]BandWarning, id string) map[string]BandWarning {
	m = maps.Clone(m)
	delete(m, id)
	if len(m) == 0 {
		return nil
	}
	return m
}

// missedBand counts somebody not turning up to play with their band (playDates).
func (b *Town) missedBand(id, other string) {
	if i := b.bandOfAll([]string{id, other}); i >= 0 {
		b.changeBand(i, func(x *Band) {
			x.Missed = maps.Clone(x.Missed)
			if x.Missed == nil {
				x.Missed = map[string]int{}
			}
			x.Missed[id]++
		})
	}
}

// bandWarnedLine is the player hearing of it, to their face or by a note at home.
func (b *Town) bandWarnedLine(viewer string, event Event, sees bool) string {
	if event.Kind != bandWarned || event.Payload.Body != b.BandName(viewer) {
		return ""
	}
	who := "you"
	if about := event.Payload.Target; about != "" && about != viewer {
		who = b.theName(about)
	}
	words := map[string]string{"name": b.theName(event.ActorID), "Name": capitalize(b.theName(event.ActorID)), "band": event.Payload.Body, "who": who}
	fallback := map[string]string{leaveRow: "I can't go on in {band} with things as they are between me and {who}.", leaveIdle: "{band} never play. If we don't soon, I'm off.", leaveMissing: "We keep waiting for {who}. If it goes on, I'm leaving {band}."}[event.Payload.Verdict]
	line := b.fillPhrase("band-warn-"+event.Payload.Verdict, fallback, words)
	if sees {
		return "“" + line + "” says " + words["name"] + "."
	}
	words["line"] = line
	return b.fillPhrase("band-warn-note", "There's a note from {name}: “{line}”", words)
}
