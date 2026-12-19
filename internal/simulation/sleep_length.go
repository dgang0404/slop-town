// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strconv"
)

// Sleep length (docs/plans/food-and-sleep.md, step 10; the owner's
// decisions of 9 December 2026). In a sized town with nights:
//   - A nap. Anyone can lie down in their own bed for 1 to 4 hours (`nap`,
//     `nap 3`). It's sleep: a napper sees and hears nothing, as at night. It
//     rests the legs, as resting does, but it isn't a night: it doesn't
//     settle the day's practice or start a new day. It counts partly toward
//     a day's sleep: each hour napped puts off being exhausted by two.
//   - A long night. The player can sleep for 5 to 14 hours (`sleep 10`),
//     and 8 when they don't say. Waking after more than 10 hours asleep
//     brings on grogginess: dull senses for the morning, the first three
//     hours awake.
//   - A day awake. A whole day without sleep brings on exhaustion: tiring
//     sooner on the street, as hunger does, slow work (kneading, watering)
//     taking twice as long, and missing half of what's said nearby. A night's
//     sleep puts it right, and a nap may hold it off a while.
//   - A short night. Waking from under four hours asleep, by a knock or by
//     choice, counts as a nap, not a night, toward being exhausted.
//
// The same rules hold for the player and the townsfolk. Nothing is shown as
// a number: the player feels “You're groggy.” or “You're exhausted.”
const (
	napShortest   = 60      // Minutes: a nap is 1 to 4 hours…
	napLongest    = 4 * 60  //
	nightShortest = 5 * 60  // …and a night 5 to 14.
	nightLongest  = 14 * 60 //
	overslept     = 10 * 60 // More than this asleep, and they wake groggy.
	fullNight     = 4 * 60  // Under this, a night counts as a nap.
	napWorth      = 2       // Each minute napped puts off exhaustion by two.
)

// Seeded: each draws its own (seeded_number.go).
var (
	groggyFor  = seededNumber{"groggy for", 2 * 60, 4 * 60} // How long after waking they stay groggy.
	groggyDull = seededNumber{"groggy dull", 3, 5}          // Groggy or exhausted, senses are this much duller, out of 20.
)

// Groggy and Exhausted are the felt ailments of sleeping too long and too little.
const (
	Groggy    PerceptionKind = "groggy"
	Exhausted PerceptionKind = "exhausted"
)

func (b *Town) sleepLengthOn() bool { return b.hungerOn() }

// checkSleepLength checks how long someone asks to sleep or nap, in minutes.
func (b *Town) checkSleepLength(action ActionKind, minutes int) *actionFailure {
	switch {
	case action == ActionNap && minutes != 0 && (minutes < napShortest || minutes > napLongest):
		return b.invalidRequest("fail-nap-length", "You can nap for 1 to 4 hours.")
	case action == ActionSleep && minutes != 0 && (minutes < nightShortest || minutes > nightLongest):
		return b.invalidRequest("fail-sleep-length", "You can sleep for 5 to 14 hours. For less, take a nap.")
	}
	return nil
}

// sleepMinutes is how long a sleep or nap lasts, as asked or by default.
func (b *Town) sleepMinutes(action ActionKind, asked int) int64 {
	if asked > 0 && b.sleepLengthOn() {
		return int64(asked)
	}
	return b.longMinutes(action)
}

// actionMinutes is how long this person's long action takes: as long as
// asked for a sleep or nap, and twice as long for slow work while exhausted.
func (b *Town) actionMinutes(id string, action ActionKind, asked int) int64 {
	switch minutes := b.longMinutesFor(id, action); {
	case minutes == 0:
		return 0
	case action == ActionSleep || action == ActionNap:
		return b.sleepMinutes(action, asked)
	case (action == ActionWork || action == ActionWater) && b.exhausted(b.Entities[id]):
		return 2 * minutes
	default:
		return minutes
	}
}

// awakeFrom is from when someone's time awake counts.
func awakeFrom(e SpatialEntity) int64 { return max(e.WokeAt, e.RestedAt) }

func (b *Town) exhausted(e SpatialEntity) bool { return e.Exhausted && b.sleepLengthOn() }
func (b *Town) groggy(e SpatialEntity) bool    { return e.Groggy && b.sleepLengthOn() }

// layDown marks when someone lies down to sleep or nap.
func (b *Town) layDown(e *SpatialEntity, tick int64) {
	if b.sleepLengthOn() {
		e.SleptAt = tick
	}
}

// wokeFromNight applies how long the night was, on waking: groggy after
// too long, rested after long enough, and a short night counted as a nap.
func (b *Town) wokeFromNight(e *SpatialEntity, from, tick int64) {
	if !b.sleepLengthOn() || e.SleptAt == 0 {
		return
	}
	slept := tick - e.SleptAt
	e.Groggy = slept > overslept
	if slept < fullNight {
		b.napped(e, from, tick)
		return
	}
	e.RestedAt, e.Exhausted, e.SleptAt = tick, false, 0
}

// napped counts a nap, or a short night, partly toward a day's sleep.
func (b *Town) napped(e *SpatialEntity, from, tick int64) {
	if !b.sleepLengthOn() || e.SleptAt == 0 {
		return
	}
	e.RestedAt = min(tick, from+napWorth*(tick-e.SleptAt))
	e.SleptAt = 0
	e.Exhausted = e.Exhausted && tick-e.RestedAt >= minutesPerDay
}

// sleepLengthTurn brings on exhaustion after a day awake, and lifts
// grogginess once the morning's worn on.
func (b *Town) sleepLengthTurn(tick int64) {
	if !b.sleepLengthOn() {
		return
	}
	for id, e := range b.Entities {
		if e.Kind != Actor || e.Dead || e.Asleep {
			continue
		}
		groggy := e.Groggy && tick-e.WokeAt < b.minutesOf(id, groggyFor)
		exhausted := e.Exhausted || tick-awakeFrom(e) >= minutesPerDay
		if groggy != e.Groggy || exhausted != e.Exhausted {
			e.Groggy, e.Exhausted = groggy, exhausted
			b.Entities[id] = e
		}
	}
}

// dulled is how much less someone notices while groggy or exhausted.
func (b *Town) dulled(id string) int {
	if e := b.Entities[id]; b.groggy(e) || b.exhausted(e) {
		return b.numberOf(id, groggyDull)
	}
	return 0
}

// missesWords reports whether someone exhausted misses what's said nearby:
// about half the time, drawn from the seed.
func (b *Town) missesWords(id string, sequence uint64) bool {
	return b.exhausted(b.Entities[id]) && seededSample(b.Seed, "exhausted-ears/"+id, sequence)%2 == 0
}

// napBeginMessage is lying down for a nap.
func (b *Town) napBeginMessage() string {
	return b.phrase("nap-begin", "You settle down for a nap.")
}

// napWakeWords is how the player wakes from a nap.
func (b *Town) napWakeWords() string {
	return b.phrase("nap-wake", "You wake from your nap.")
}

// groggyWakeWords is how the player feels waking now, after too long asleep.
func (b *Town) groggyWakeWords(e SpatialEntity, tick int64, words string) string {
	if !b.sleepLengthOn() || e.SleptAt == 0 || tick-e.SleptAt <= overslept {
		return words
	}
	return words + " " + b.phrase("wake-groggy", "You've slept too long.")
}

// HoursAsked reads how many hours someone asks to sleep or nap, as minutes.
func HoursAsked(word string) (int, bool) {
	hours, err := strconv.Atoi(word)
	return hours * 60, err == nil && hours > 0 && hours <= nightLongest/60
}

var sleepLengthPhraseIDs = []string{"scene-groggy", "scene-exhausted", "nap-begin", "nap-wake", "wake-groggy", "long-keep-napping", "long-stop-napping", "fail-nap-length", "fail-sleep-length"}

// validSleepLength checks the marks: only in a sized town with nights, only people.
func (b *Town) validSleepLength(id string, e SpatialEntity) error {
	if e.SleptAt == 0 && e.RestedAt == 0 && !e.Groggy && !e.Exhausted {
		return nil
	}
	if !b.sleepLengthOn() || e.Kind != Actor || e.SleptAt < 0 || e.RestedAt < 0 {
		return fmt.Errorf("invalid sleep length for %q", id)
	}
	return nil
}

// NapBeginMessage is how lying down for a nap reads, for the terminal's telling.
func (b *Town) NapBeginMessage() string { return b.napBeginMessage() }
