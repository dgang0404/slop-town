// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// The night settles the day's practice: a fair night keeps it, a 5 adds a
// session but never a level, a bad night loses some, strength needs the
// day's meal, and hungry labour trains nothing.
func TestTheNightSettlesTheDaysPractice(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	id := b.TownsfolkID(1)
	base := b.Entities[id]
	base.Strength, base.StrengthPractice, base.Intellect, base.IntellectPractice = 5, 0, 5, 0
	base.WokeAt, base.AteBy, base.Hungry = 100, 200, false
	b.markDay(&base)
	practised := base
	practised.StrengthPractice, practised.IntellectPractice = 4, 3 // Four and three sessions today; five make a level.
	for q, want := range map[int][2]int{1: {2, 1}, 2: {2, 2}, 3: {4, 3}, 4: {4, 3}, 5: {4, 4}} {
		e := practised
		e.SleepQuality = q
		b.settleDay(&e)
		if got := [2]int{e.StrengthPractice, e.IntellectPractice}; got != want || e.Strength != 5 {
			t.Fatal("a night of", q, "left", got, "want", want, "level", e.Strength)
		}
	}
	// No practice, nothing raised.
	idle := base
	idle.SleepQuality = 5
	b.settleDay(&idle)
	if idle.StrengthPractice != 0 || idle.IntellectPractice != 0 {
		t.Fatal("sleep raised an idle day", idle.StrengthPractice, idle.IntellectPractice)
	}
	// A level reached today stays, even after a bad night.
	levelled := base
	levelled.Strength, levelled.StrengthPractice, levelled.SleepQuality = 6, 1, 1
	b.settleDay(&levelled)
	if levelled.Strength != 6 || levelled.StrengthPractice != 0 {
		t.Fatal("a bad night took a level", levelled.Strength, levelled.StrengthPractice)
	}
	// Strength without the day's meal is lost; study isn't.
	unfed := practised
	unfed.AteBy, unfed.SleepQuality = 0, 4
	b.settleDay(&unfed)
	if unfed.StrengthPractice != 0 || unfed.IntellectPractice != 3 {
		t.Fatal("unfed", unfed.StrengthPractice, unfed.IntellectPractice)
	}
	// Hungry labour trains nothing.
	hungry := base
	hungry.Hungry = true
	if b.practiseStrength(&hungry, 5000) || hungry.StrengthPractice != 0 {
		t.Fatal("hungry labour trained strength")
	}
	fed := base
	b.practiseStrength(&fed, 5000)
	if fed.StrengthPractice != 1 {
		t.Fatal("fed labour didn't train", fed.StrengthPractice)
	}
	b.Entities[id] = practised
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Over a played day and night, everyone wakes with their day marked.
func TestEveryoneWakesWithTheDayMarked(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	waitMinutes(t, c, minutesPerDay, "day")
	b := c.town
	marked := 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		if b.Entities[b.TownsfolkID(n)].DayStart.Marked {
			marked++
		}
	}
	if marked < b.townsfolkCount()*3/4 {
		t.Fatal(marked, "of", b.townsfolkCount(), "woke with the day marked")
	}
}
