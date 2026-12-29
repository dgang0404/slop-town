// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Every grown-up has a birthday and an age, spread about, that goes up by one
// a year and on the day itself.
func TestAgesAndBirthdays(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	days, ages := map[TownDate]bool{}, map[int]bool{}
	ids := []string{b.playerID()}
	for n := 1; n <= b.townsfolkCount(); n++ {
		ids = append(ids, b.TownsfolkID(n))
	}
	for _, id := range ids {
		born, ok := b.Birthday(id)
		if ok == b.isChild(id) {
			t.Fatal("birthday", id, ok)
		}
		if !ok {
			if b.Age(id, 0) != 0 {
				t.Fatal("a child's age", id)
			}
			continue
		}
		days[born], ages[b.Age(id, 0)] = true, true
		up := 0
		for day := int64(1); day < 2*b.daysPerYear(); day++ {
			today := b.calendarDay(day)
			on := today.Day == born.Day && today.Season == born.Season
			if older := b.Age(id, day*minutesPerDay) - b.Age(id, (day-1)*minutesPerDay); older != 0 && !on || on && older != 1 {
				t.Fatal(id, "born", born, "on", today, "older by", older)
			} else {
				up += older
			}
			if b.aboutYou(id, day*minutesPerDay).Today != on {
				t.Fatal("the day itself", id, today)
			}
		}
		if up < 1 || up > 2 {
			t.Fatal(id, "grew older", up, "times in two years")
		}
	}
	if len(days) < 20 || len(ages) < 25 {
		t.Fatal("all alike", len(days), len(ages))
	}
	you := b.aboutYou(b.playerID(), 0)
	t.Logf("%+v", you)
	if you.Age < 18 || you.Birthday == "" || you.Address == "" {
		t.Fatalf("%+v", you)
	}
}

// The player's own choice of age and birthday stands, and the seed fills in
// what they leave.
func TestAChosenBirthday(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	id := b.playerID()
	seeded, _ := b.Birthday(id)
	b.Self = &Self{Age: 34, BornMonth: "January", BornDay: "25"}
	if err := b.Self.validate(nil); err != nil {
		t.Fatal(err)
	}
	if d, _ := b.Birthday(id); d != (TownDate{Day: 5, Month: "January", Season: "winter"}) || b.Age(id, 0) != 34 || b.Age(id, b.daysPerYear()*minutesPerDay) != 35 {
		t.Fatal(d, b.Age(id, 0))
	}
	b.Self = &Self{BornMonth: "october"}
	if d, _ := b.Birthday(id); d.Month != "October" || d.Season != "autumn" {
		t.Fatal(d, seeded)
	}
	b.Self = &Self{BornDay: "2"}
	if d, _ := b.Birthday(id); d.Month != seeded.Month {
		t.Fatal(d, seeded)
	}
	for _, s := range []Self{{Age: 17}, {Age: 71}, {BornDay: "32"}, {BornMonth: "Smarch"}} {
		if s.validate(nil) == nil {
			t.Fatal("allowed", s)
		}
	}
}
