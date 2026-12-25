// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// A missed round taken on (the round walked for real, last part; owner, 24
// December 2026). A round that didn't go leaves its letters for the next,
// but someone at the post office on shift can take it out late instead:
//   - The player, by starting the round game there (job_games.go).
//   - A townsperson at work there, once a day for each missed round, by the
//     seed and their nature: a warm person more often.
// It sets out then, with whatever letters are waiting, and is walked like
// any round (post_walk.go). What is saved is who took which round and the
// minute it went, so every letter's arrival still follows from the save.

// TakenRound is a missed round someone took out late.
type TakenRound struct {
	Day    int64
	Name   string // The round's name: morning or afternoon.
	By     string
	Minute int64 // The minute of the day it set out.
}

var takesRoundIn = seededNumber{"takes round in", 8, 14} // A day's chance: warm out of this many.

// takenRounds puts the rounds taken out late in place of the missed ones.
func (b *Town) takenRounds(rounds []postRound, day int64) []postRound {
	for _, t := range b.TakenRounds {
		if t.Day != day {
			continue
		}
		for i := range rounds {
			if rounds[i].name == t.Name && rounds[i].carrier == "" {
				rounds[i].carrier, rounds[i].minute = t.By, t.Minute
			}
		}
	}
	return rounds
}

// missedRound is today's round that didn't go and could still be taken out
// by this person: they work at the post office and are on shift, letters
// are waiting, and it's not so late that the next round would beat it.
func (b *Town) missedRound(id string, tick int64) (postRound, bool) {
	po := b.postOffice()
	if po == nil || !worksAt(po, id) || b.Entities[id].Kind != Actor || !b.Entities[id].aware() {
		return postRound{}, false
	}
	day, minute := townDay(tick), b.ClockMinute(tick)
	if _, _, start, end, ok := b.workShiftOf(id); !ok || minute < start || minute >= end || b.offWork(id, day) {
		return postRound{}, false
	}
	rounds := b.postRoundsOn(po, day)
	for i, r := range rounds {
		if r.carrier != "" || minute < r.minute {
			continue
		}
		if i+1 < len(rounds) && minute >= rounds[i+1].minute-int64(b.number(postWalk)) {
			continue // The next round will take them soon enough.
		}
		if slices.ContainsFunc(b.Letters, func(l letter) bool {
			return !l.Delivered && l.Tick+b.minutes(postCollect) <= tick
		}) {
			return r, true
		}
	}
	return postRound{}, false
}

// takeRound sets a missed round out now, in this person's hands.
func (b *Town) takeRound(id string, r postRound, tick int64) {
	b.TakenRounds = append(slices.Clip(b.TakenRounds), TakenRound{Day: townDay(tick), Name: r.name, By: id, Minute: b.ClockMinute(tick)})
}

// offersToTakeRound is whether a townsperson at work takes a missed round
// out: once a day for each, by the seed and how warm they are.
func (b *Town) offersToTakeRound(id string, tick int64) bool {
	po := b.postOffice()
	if id == b.playerID() || po == nil || b.Entities[id].Placement.Cell.FloorID != po.FloorID {
		return false // At work in the post office.
	}
	r, ok := b.missedRound(id, tick)
	if !ok {
		return false
	}
	if !b.chance(fmt.Sprintf("post/take/%s/%s", id, r.name), uint64(townDay(tick)), uint64(b.numberOf(id, takesRoundIn)), int64(b.Entities[id].Warm)) {
		return false
	}
	b.takeRound(id, r, tick)
	return true
}

// validTakenRounds checks each taken round: a real round, someone who works
// at the post office, and a minute of the day.
func (b *Town) validTakenRounds() error {
	po := b.postOffice()
	for i, t := range b.TakenRounds {
		if po == nil || t.Day < 1 || t.Name != roundMorning && t.Name != roundAfternoon || !worksAt(po, t.By) || t.Minute < 0 || t.Minute >= minutesPerDay ||
			slices.ContainsFunc(b.TakenRounds[:i], func(o TakenRound) bool { return o.Day == t.Day && o.Name == t.Name }) {
			return fmt.Errorf("invalid taken round")
		}
	}
	return nil
}
