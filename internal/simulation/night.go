// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Night (docs/plans/food-and-sleep.md, step 5; the owner's decisions of 9
// December 2026: “night is a real time of day”, townsfolk “should have
// different schedules, not all eat and sleep the same time and way”, and,
// asked before building, sleepers miss what happens). In a sized town,
// on the minute clock, everyone goes home and sleeps:
//   - A bedtime of their own. Each townsperson's bedtime follows their
//     breakfast habit (meal_habits.go): an early riser turns in from half
//     past nine, most people from half past ten, a late one from half past
//     eleven to one, and one who skips breakfast keeps no fixed hours. It
//     varies a little from night to night. A worker never turns in before
//     their workplace closes and they've had time to walk home.
//   - Waking. They wake shortly before their breakfast, or between six and
//     eight if they skip it, and always in time for work.
//   - Asleep, they miss things. A sleeper sees nothing, hears nothing,
//     can't be talked to and doesn't answer the door. Others see them
//     asleep. A loud sound, a knock or a thud, wakes a light sleeper, by
//     nature: the careful sleep lighter.
//   - The same for the player. While the player sleeps they're asleep too.
//
// The mystery's two people stay up while the crime is under way (crime.go);
// once it's done, or put off to the next evening, they go to bed like
// anyone.
func (b *Town) nightOn() bool {
	return b.MinuteClock && b.ClockRules >= longActionsOnTownTime
}

// tickAt is the tick of a minute past midnight on a day, which may run past
// midnight into the next.
func tickAt(day, minute int64) int64 { return (day-1)*minutesPerDay + minute - dayStartMinute }

// eveningOf is the day whose evening, and the night after it, a tick belongs to.
func (b *Town) eveningOf(tick int64) int64 {
	if b.ClockMinute(tick) < 12*60 {
		return townDay(tick) - 1
	}
	return townDay(tick)
}

// bedTick is when this person turns in on a day's evening.
func (b *Town) bedTick(id string, day int64) int64 {
	from, span := int64(22*60+30), uint64(60)
	switch b.breakfastHabit(id) {
	case habitEarly:
		from = 21*60 + 30
	case habitLate:
		from, span = 23*60+30, 90
	case habitSkip:
		from, span = 22*60, 180
	}
	bed := tickAt(day, from+int64(seededSample(b.Seed, "bedtime/"+id, uint64(day))%span))
	if _, door, _, closes, ok := b.workShiftOf(id); ok {
		walk := int64(b.streetSteps(b.homeOf(id).Outside, door) + 15)
		bed = max(bed, tickAt(day, closes)+walk)
	}
	if _, end, walk, ok := b.workShift(id); ok {
		bed = max(bed, tickAt(day, end)+walk+15) // The workplace's staff (cast_homes.go).
	}
	return bed
}

// wakeTick is when this person wakes after a day's evening.
func (b *Town) wakeTick(id string, day int64) int64 {
	morning := day + 1
	saved := b.now
	b.now = tickAt(morning, 12*60) // The morning's own shift, not this evening's.
	defer func() { b.now = saved }()
	minute := 6*60 + int64(seededSample(b.Seed, "wake/"+id, uint64(morning))%120)
	if !b.skipsBreakfast(id) {
		minute = b.breakfastMinute(id, morning) - 10 - int64(seededSample(b.Seed, "wake/"+id, uint64(morning))%20)
	}
	if b.worksShifts(id) {
		_, start, _ := b.outingPlan(id, morning)
		minute = min(max(minute, b.lieIn(id, morning)), start-15) // long_day.go
	}
	if leave, ok := b.setsOffForWork(id); ok {
		minute = min(minute, leave-15) // The workplace's staff (cast_homes.go).
	}
	return tickAt(morning, max(minute, 5*60))
}

// bedtime sends someone home and to sleep once it's their bedtime.
func (b *Town) bedtime(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.bedDue(id, e, tick) {
		return spatialEffect{}, false
	}
	if effect, ok := b.shelterBedtime(id, e, tick, act); ok {
		return effect, true // At the shelter tonight (shelter.go).
	}
	if effect, ok := b.innBedtime(id, e, tick, act); ok {
		return effect, true // At the inn (inn.go).
	}
	e = b.Entities[id]
	day := b.eveningOf(tick)
	at, home := e.Placement.Cell, b.homeOf(id)
	switch {
	case b.homeAt(at) == home && !home.bedroom(at):
		if effect, ok := b.homeStairStep(at, home.bedFloor(), act); ok {
			return effect, true // Up to bed (upstairs.go).
		}
		fallthrough
	case b.homeAt(at) == home:
		b.lieDown(id, &e, tick) // sleep_quality.go
		e.Asleep, e.WakeAt, e.SleptNight = true, b.wakeTick(id, day), day
		return spatialEffect{kind: "actor_slept", entityID: id, entity: e}, true
	case b.homeAt(at) != nil || b.businessAt(at) != nil:
		return act(Proposal{Action: ActionGoOut}), true
	}
	return act(Proposal{Action: ActionGoHome}), true
}

// bedDue reports whether it's this person's bedtime and they've yet to sleep.
func (b *Town) bedDue(id string, e SpatialEntity, tick int64) bool {
	if !b.nightOn() || e.Asleep {
		return false
	}
	day := b.eveningOf(tick)
	return day >= 1 && e.SleptNight < day && tick >= b.bedTick(id, day) && tick < b.wakeTick(id, day)-30
}

// wakeUp wakes the townsfolk, and the street cast, whose time has come.
func (b *Town) wakeUp(tick int64) {
	if !b.nightOn() {
		return
	}
	for id, e := range b.Entities {
		if !e.Asleep {
			continue
		}
		if id == b.playerID() || tick < e.WakeAt {
			continue // The player wakes when they stop sleeping (town_time.go).
		}
		e.Asleep, e.WakeAt = false, 0
		b.woke(id, &e, tick) // hunger.go
		b.Entities[id] = e
	}
	b.hungerTurn(tick)
	b.drinkTurn(tick)       // heavy_drink.go
	b.sleepLengthTurn(tick) // sleep_length.go
	b.heal(tick)            // fight.go
}

// lightSleeper reports whether a loud sound wakes this person: about a
// third of people, and more of the careful.
func (b *Town) lightSleeper(id string) bool {
	chance := uint64(30)
	if b.careful(id) {
		chance = 60
	}
	return b.chance("light-sleeper/"+id, 0, uint64(100), int64(chance))
}

// wokenBy wakes a light sleeper at a loud sound, and reports whether it did.
func (b *Town) wokenBy(id string, sound PerceptionKind) bool {
	e := b.Entities[id]
	if !b.nightOn() || !e.Asleep || e.Dead || (sound != Knock && sound != Thud) || !b.lightSleeper(id) {
		return false
	}
	e.Asleep, e.WakeAt = false, 0
	b.wokeFromNight(&e, awakeFrom(e), b.now) // sleep_length.go
	b.Entities[id] = e
	return true
}

// asleepLine is how someone asleep looks.
func (b *Town) asleepLine(id string) string {
	name := b.Entities[id].Name
	return b.fillPhrase("scene-asleep", "The "+name+" is asleep.", map[string]string{"name": name})
}

var nightPhraseIDs = []string{"scene-asleep"}

// validNight checks sleep: only in a sized town, and only for the living.
func (b *Town) validNight(id string, e SpatialEntity) error {
	if !e.Asleep && e.WakeAt == 0 && e.SleptNight == 0 {
		return nil
	}
	if !b.nightOn() || e.Kind != Actor || e.Dead || e.WakeAt < 0 || e.SleptNight < 0 || (e.WakeAt != 0 && !e.Asleep) {
		return fmt.Errorf("invalid sleep for %q", id)
	}
	return nil
}
