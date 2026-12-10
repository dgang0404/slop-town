// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Habits of their own, and grief that comes and goes (owner notes, 9
// December 2026: “townsfolk should have different schedules, not all eat and
// sleep the same time and way”; “grieving comes and goes, it's an affect,
// nothing to resolve”; “grieving could bring people together”). From
// mealHabitsVersion, by the same rules for the player and the townsfolk:
//   - Breakfast habits. Each person has a habit drawn once from the seed
//     and their nature: an early riser eats from half past five, most
//     people between half past six and half past seven, a late one between
//     half past seven and half past nine, and some skip breakfast. The
//     minute varies within the habit from day to day. A worker still eats
//     before setting off, or goes without.
//   - Grief at a meal comes and goes. On the day a death comes to light it
//     weighs at every meal. After that, whether it weighs on someone at a
//     meal is drawn afresh each day. It's more likely in the first days and
//     for raw or quiet grievers. It never stops being possible, and it
//     never has to: there's no set time to grieve. When it weighs, company
//     doesn't lift them, and a raw griever bristles at it. When it doesn't,
//     a shared meal comforts them as it would anyone.
//   - Grief shared draws people together. Two people mourning the same
//     person who eat together each warm a step to the other.
const mealHabitsVersion = 248

const (
	habitEarly   = "early"
	habitRegular = "regular"
	habitLate    = "late"
	habitSkip    = "skip"
)

func (b *Town) mealHabits() bool { return b.ContentVersion >= mealHabitsVersion }

// earliestBreakfast is the first minute anyone eats breakfast.
func (b *Town) earliestBreakfast() int64 {
	if b.mealHabits() {
		return 5*60 + 30
	}
	return layingMinute
}

// breakfastHabit is when this person tends to eat, drawn once.
func (b *Town) breakfastHabit(id string) string {
	e := b.Entities[id]
	draw := seededSample(b.Seed, "breakfast-habit/"+id, 0) % 100
	early, late, skip := uint64(20), uint64(20), uint64(10)
	switch {
	case e.Careful >= 7:
		early += 15 // The careful are up and about.
	case e.Outgoing >= 7:
		late += 15 // The outgoing were out late.
	}
	switch {
	case draw < skip:
		return habitSkip
	case draw < skip+early:
		return habitEarly
	case draw < skip+early+late:
		return habitLate
	}
	return habitRegular
}

// skipsBreakfast reports whether this person goes without breakfast by habit.
func (b *Town) skipsBreakfast(id string) bool {
	return b.mealHabits() && b.breakfastHabit(id) == habitSkip
}

// habitMinute is the minute this person means to eat today, within their habit.
func (b *Town) habitMinute(id string, day int64) int64 {
	from, span := int64(6*60+30), int64(60)
	switch b.breakfastHabit(id) {
	case habitEarly:
		from = 5*60 + 30
	case habitLate:
		from, span = 7*60+30, 120
	}
	return from + int64(seededSample(b.Seed, "breakfast/"+id, uint64(day))%uint64(span))
}

// griefWeighs reports whether grief weighs on someone at a meal today.
func (b *Town) griefWeighs(id string, tick int64) bool {
	if !b.hasGrief() || b.mourns(id) == "" {
		return false
	}
	days := townDay(tick) - townDay(b.Mystery.CrimeTick)
	if days <= 1 {
		return true // The day it comes to light, nothing lifts it.
	}
	chance := int64(55)
	switch b.griefWay(id) {
	case griefRaw:
		chance = 80
	case griefQuiet:
		chance = 70
	case griefBrisk:
		chance = 45
	}
	chance = max(chance-10*(days-2), 20) // Easing, but never gone.
	return int64(seededSample(b.Seed, "grief-meal/"+id, uint64(townDay(tick)))%100) < chance
}

// mealWith is how a meal shared with these people feels to id.
func (b *Town) mealWith(id string, with []string, tick int64) {
	e := b.Entities[id]
	if b.griefWeighs(id, tick) {
		if b.griefWay(id) == griefRaw {
			b.irritate(&e, id, 1) // Bristling at company.
		}
	} else {
		feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, b.pleasedStepFor(id), FeltPleased, FeltMorePleased, FeltEased)
	}
	b.Entities[id] = e
	if dead := b.mourns(id); dead != "" && b.hasGrief() {
		for _, other := range with {
			if b.mourns(other) == dead {
				b.warmTo(id, other) // Grief shared draws them together.
			}
		}
	}
}
