// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Sleep quality (docs/plans/food-and-sleep.md, step 8; the owner's decisions
// of 9 December 2026). In a sized town, how well someone sleeps, 1 to 5, is
// worked out as they lie down, from the day since they last woke. It's
// hidden: nobody sees the number, and the player only feels the result.
//
// What makes it worse, a point each:
//   - going to bed without having eaten since waking;
//   - tired out from walking, with no rest;
//   - upset: low in spirits, worn out by people, grieving, or since waking
//     having seen someone fall or struck, heard of a death or been hurt;
//   - going to bed very late, after one in the morning.
//
// Guilt varies by person. Someone who since waking struck a blow, made up
// a rumour or did the mystery's deed lies awake if they're careful or
// focused (two points), sleeps fine if they're prickly and easygoing, and
// otherwise it's drawn from the seed whether it costs them a point.
//
// What makes it better, a point each: having eaten since waking; a day's
// work that counted as practice; a friendly talk that counted toward charm;
// and good spirits at bedtime.
//
// Three or more points better than worse is a 5, one or two a 4, even a 3,
// one or two worse a 2, three or more a 1. One night in six the seed moves
// it a step either way. A 5 is only possible after a good day (more better
// than worse), and a 1 only after a bad one.
//
// On waking, a 5 gives a boost: the mood lifts a step, “You wake up
// rested.” A 1 brings on the irritable ailment: the mood drops a step,
// “You're irritable.”, until a night of 3 or better puts it right. The same
// rules hold for the player and the townsfolk.
const (
	sleepWorst = 1
	sleepBest  = 5
	lateBed    = 60     // Clock minutes: from one in the morning…
	lateBedEnd = 5 * 60 // …until five, going to bed is very late.
)

// Irritable is the felt ailment of a bad night.
const Irritable PerceptionKind = "irritable"

func (b *Town) sleepQualityOn() bool { return b.hungerOn() }

// sleepTally counts what since waking makes this person's night better and worse.
func (b *Town) sleepTally(id string, e SpatialEntity, tick int64) (better, worse int) {
	since := e.WokeAt
	fed := e.AteBy > since
	if fed {
		better++
	} else {
		worse++
	}
	if e.Fatigue >= fatigueLimit {
		worse++
	}
	if b.upsetSince(id, e, since) {
		worse++
	}
	if minute := b.ClockMinute(tick); minute >= lateBed && minute < lateBedEnd {
		worse++
	}
	if b.draughty(id) {
		worse++ // building_parts.go
	}
	if e.disturbed(since) {
		worse++ // building_noise.go
	}
	if b.coldHome(id, tick) {
		worse++ // building_fit.go
	}
	worse += b.guilt(id, e, since)
	for _, t := range []int64{e.StrengthTick, e.IntellectTick, e.CoordinationTick, e.FightingTick, e.PerceptionTick, e.MakeTick} {
		if t > since {
			better++ // A day's work that counted.
			break
		}
	}
	if e.CharmTick > since {
		better++
	}
	if b.feelsGood(e) {
		better++
	}
	if b.innBed(id, e) {
		better++ // A proper bed, for once (inn.go).
	}
	return better, worse
}

// upsetSince reports whether something since waking leaves this person upset at bedtime.
func (b *Town) upsetSince(id string, e SpatialEntity, since int64) bool {
	if b.feelsLow(e) || b.wornOut(e) || b.mourns(id) != "" || (e.Hurt > 0 && e.HurtTick > since) {
		return true
	}
	notes := b.Notebooks[id]
	for i := len(notes) - 1; i >= 0 && notes[i].Tick > since; i-- {
		if notes[i].Action == SightFall || notes[i].Action == SightAttack {
			return true
		}
	}
	return slices.ContainsFunc(b.passings(), func(p Passing) bool { // Word of a death since waking, to all but the one who did it.
		return p.Found && p.FoundTick > since && id != b.killerOf(p)
	})
}

// guilt is how much a wrong done since waking costs this person's night.
func (b *Town) guilt(id string, e SpatialEntity, since int64) int {
	wronged := e.WrongAt > since || (b.Mystery != nil && b.Mystery.Culprit == id && b.Mystery.Done && b.Mystery.CrimeTick > since)
	switch {
	case !wronged:
		return 0
	case b.careful(id) || b.traitHigh(e.Nerves):
		return 2 // Lies awake over it.
	case b.prickly(id) && b.traitLow(e.Careful):
		return 0 // Sleeps fine.
	}
	return int(seededSample(b.Seed, "sleep-guilt/"+id, uint64(since)) % 2)
}

// sleepQuality is how well this person will sleep, lying down now.
func (b *Town) sleepQuality(id string, e SpatialEntity, tick int64) int {
	better, worse := b.sleepTally(id, e, tick)
	diff := better - worse
	q := 3
	switch {
	case diff >= 3:
		q = 5
	case diff >= 1:
		q = 4
	case diff <= -3:
		q = 1
	case diff <= -1:
		q = 2
	}
	switch seededSample(b.Seed, "sleep/"+id, uint64(tick)) % 12 {
	case 0:
		q--
	case 1:
		q++
	}
	if better <= worse {
		q = min(q, sleepBest-1) // A 5 only after a good day.
	}
	if worse <= better {
		q = max(q, sleepWorst+1) // A 1 only after a bad one.
	}
	return min(max(q, sleepWorst), sleepBest)
}

// lieDown marks someone going to sleep with how well they'll sleep.
func (b *Town) lieDown(id string, e *SpatialEntity, tick int64) {
	b.layDown(e, tick) // sleep_length.go
	if b.sleepQualityOn() {
		e.SleepQuality = b.sleepQuality(id, *e, tick)
		if e.Draught > 0 {
			if e.SleepQuality < (sleepBest+sleepWorst)/2 {
				e.SleepQuality = min((sleepBest+sleepWorst)/2, e.SleepQuality+e.Draught)
			}
			e.Draught = 0
		}
		b.settleDay(e) // The night settles the day's practice (practice_counts.go).
	}
}

// sleptOff applies a night's sleep on waking: a boost after a 5, the
// irritable ailment after a 1, and the ailment put right after a 3 or better.
func (b *Town) sleptOff(id string, e *SpatialEntity) {
	if !b.sleepQualityOn() || e.SleepQuality == 0 {
		return
	}
	was := e.Mood
	switch q := e.SleepQuality; {
	case q == sleepBest:
		e.Mood = min(e.Mood+1, maxMood)
	case q == sleepWorst:
		e.Mood = max(e.Mood-1, -maxMood)
		e.Irritable = true
	case q >= 3:
		e.Irritable = false
	}
	if e.Mood != was {
		e.MoodFade = 0 // A new mood fades at its own pace (mood.go).
		if e.Mood != 0 {
			e.MoodFade = b.moodStepFor(id, e.Mood)
		}
	}
}

// wakeWords is how the player feels on waking, after the night they had.
func (b *Town) wakeWords(e SpatialEntity) string {
	if !b.sleepQualityOn() {
		return b.phrase("wake-up", wakeMessage)
	}
	switch e.SleepQuality {
	case sleepWorst:
		return b.phrase("wake-sleepless", "You wake up, having barely slept.")
	case 2:
		return b.phrase("wake-badly", "You wake up. You slept badly.")
	case 4:
		return b.phrase("wake-well", "You wake up. You slept well.")
	case sleepBest:
		return b.phrase("wake-rested", "You wake up rested.")
	}
	return b.phrase("wake-up", wakeMessage)
}

var sleepPhraseIDs = []string{"scene-irritable", "wake-sleepless", "wake-badly", "wake-well", "wake-rested"}

// validSleepQuality checks the marks: only in a sized town with nights, only people.
func (b *Town) validSleepQuality(id string, e SpatialEntity) error {
	if e.SleepQuality == 0 && !e.Irritable && e.WrongAt == 0 {
		return nil
	}
	if !b.sleepQualityOn() || e.Kind != Actor || e.SleepQuality < 0 || e.SleepQuality > sleepBest || e.WrongAt < 0 {
		return fmt.Errorf("invalid sleep quality for %q", id)
	}
	return nil
}
