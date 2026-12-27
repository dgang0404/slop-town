// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Practice made to count (docs/plans/food-and-sleep.md, step 9; the owner's
// decisions of 9 December 2026). In a sized town, the day's practice is
// settled by the night after it:
//   - Each stat's level and sessions are marked on waking. Lying down, the
//     sessions gained since then are settled by how well they'll sleep
//     (sleep_quality.go). A night of 3 or 4 keeps them all. A 5 keeps them
//     and adds one more session to each stat practised, but never the one
//     that would raise a level: levels don't come from sleeping. A 2 loses
//     half of them, rounded down, and a 1 half, rounded up. A level already
//     reached stays.
//   - With no practice that day, sleep raises nothing.
//
// Food fuels hard work:
//   - Hungry, labour trains nothing toward strength (hunger.go): no session
//     counts while hungry.
//   - Strength gained on a day without eating is lost that night: the work
//     needs the meal after it as well as before.
//
// The same rules hold for the player and the townsfolk.

// statMark is one stat's level and sessions, as they were on waking.
type statMark struct {
	Level    int `json:",omitempty"`
	Sessions int `json:",omitempty"`
}

// dayMark is every stat as it was on waking, once someone has woken.
type dayMark struct {
	Marked bool        `json:",omitempty"`
	Stats  [6]statMark `json:",omitzero"`
}

// dayStats are the stats the night settles, in dayMark's order.
var dayStats = [6]string{"strength", "intellect", "charm", "coordination", "perception", "fighting"}

// dayStat is one of dayStats on this person.
func (e *SpatialEntity) dayStat(stat string) (level, sessions *int) {
	if stat == "fighting" {
		return &e.Fighting, &e.FightingPractice
	}
	level, sessions, _ = e.statPractice(stat) // jobs.go
	return level, sessions
}

func (b *Town) practiceCountsOn() bool { return b.sleepQualityOn() }

// hungryLabour reports whether hard work trains nothing now: hungry, in a sized town.
func (b *Town) hungryLabour(e SpatialEntity) bool {
	return e.Hungry && b.practiceCountsOn()
}

// markDay keeps every stat as it is on waking.
func (b *Town) markDay(e *SpatialEntity) {
	if !b.practiceCountsOn() {
		return
	}
	e.DayStart.Marked = true
	for i, stat := range dayStats {
		level, sessions := e.dayStat(stat)
		e.DayStart.Stats[i] = statMark{Level: *level, Sessions: *sessions}
	}
}

// settleDay settles the day's practice as someone lies down, by how well
// they'll sleep and whether they've eaten since waking.
func (b *Town) settleDay(e *SpatialEntity) {
	if !b.practiceCountsOn() || !e.DayStart.Marked || e.SleepQuality == 0 {
		return
	}
	fed := e.AteBy > e.WokeAt
	for i, stat := range dayStats {
		level, sessions := e.dayStat(stat)
		start := e.DayStart.Stats[i]
		gained := *sessions - start.Sessions
		if *level != start.Level {
			gained = *sessions + 1 // A level reached today stays; what's past it is the day's.
		}
		if gained <= 0 {
			continue
		}
		lose := 0
		switch {
		case stat == "strength" && !fed:
			lose = gained // Hard work needs the meal after it.
		case e.SleepQuality == sleepWorst:
			lose = (gained + 1) / 2
		case e.SleepQuality == 2:
			lose = gained / 2
		}
		*sessions = max(*sessions-lose, 0)
		needed := b.abilitySessions(*level)
		if stat == "fighting" {
			needed = b.sessionsFor(*level) // Not one of the abilities everyone has.
		}
		if e.SleepQuality == sleepBest && lose == 0 && *level < maxStat && *sessions+1 < needed {
			*sessions++ // A little more, never a level.
		}
	}
}

// validDayMark checks the marks: only in a sized town with nights, only people.
func (b *Town) validDayMark(id string, e SpatialEntity) error {
	if !e.DayStart.Marked && e.DayStart.Stats == [6]statMark{} {
		return nil
	}
	if !b.practiceCountsOn() || e.Kind != Actor || !e.DayStart.Marked {
		return fmt.Errorf("invalid day's practice for %q", id)
	}
	for _, s := range e.DayStart.Stats {
		if s.Level < 0 || s.Level > maxStat || s.Sessions < 0 {
			return fmt.Errorf("invalid day's practice for %q", id)
		}
	}
	return nil
}
