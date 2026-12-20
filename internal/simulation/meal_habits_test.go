// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Across towns, people keep different breakfast habits, and nobody's minute
// is the same every day.
func TestBreakfastHabitsDiffer(t *testing.T) {
	t.Parallel()
	habits := map[string]int{}
	for seed := range int64(8) {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		for n := 1; n <= b.townsfolkCount(); n++ {
			id := b.TownsfolkID(n)
			habits[b.breakfastHabit(id)]++
			if b.skipsBreakfast(id) || b.workplaceOf(id) != nil {
				continue
			}
			minutes := map[int64]bool{}
			for day := int64(1); day <= 5; day++ {
				minutes[b.habitMinute(id, day)] = true
			}
			if len(minutes) < 2 {
				t.Fatal(seed, id, "eats at the same minute every day")
			}
		}
	}
	for _, h := range []string{habitEarly, habitRegular, habitLate, habitSkip} {
		if habits[h] == 0 {
			t.Fatal("nobody keeps the habit", h, habits)
		}
	}
}

// Grief at a meal comes and goes: over many days a mourner has meals it
// weighs on and meals it doesn't, and it never stops being possible.
func TestGriefComesAndGoes(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		b := c.town
		if !found {
			continue
		}
		for _, id := range b.homeOf(b.Mystery.Victim).household() {
			if b.mourns(id) == "" {
				continue
			}
			weighs, eases := 0, 0
			for day := int64(0); day < 30; day++ {
				tick := c.clock.Tick() + day*minutesPerDay
				if b.griefWeighs(id, tick) {
					weighs++
				} else {
					eases++
				}
			}
			if weighs == 0 || eases == 0 {
				t.Fatal(seed, id, "grief always or never weighs", weighs, eases)
			}
			return
		}
	}
	t.Fatal("no mourner found")
}

// Two people mourning the same person who eat together warm to each other.
func TestGriefSharedDrawsTogether(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		b := c.town
		if !found {
			continue
		}
		var mourners []string
		for _, id := range b.homeOf(b.Mystery.Victim).household() {
			if b.mourns(id) != "" {
				mourners = append(mourners, id)
			}
		}
		if len(mourners) < 2 {
			continue
		}
		a, o := mourners[0], mourners[1]
		before := b.Entities[a].Affection[o]
		if before >= maxAffection {
			continue
		}
		// People who clash take two steps to warm to one another.
		halfStep := b.fit(a, o) <= -2 && !b.Entities[a].HalfWarm[o]
		b.mealWith(a, []string{o}, c.clock.Tick())
		if halfStep {
			if !b.Entities[a].HalfWarm[o] || b.Entities[a].Affection[o] != before {
				t.Fatal(seed, "first shared meal should give half a step")
			}
			b.mealWith(a, []string{o}, c.clock.Tick())
			if b.Entities[a].HalfWarm[o] {
				t.Fatal(seed, "second shared meal did not complete the step")
			}
		}
		if b.Entities[a].Affection[o] <= before {
			t.Fatal(seed, "sharing grief didn't draw them together", before, b.Entities[a].Affection[o])
		}
		return
	}
	t.Skip("no household with two mourners in these seeds")
}
