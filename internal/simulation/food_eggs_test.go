// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func eggsIn(b *Town, holder string) int {
	n := 0
	for _, e := range b.Entities {
		if e.Placement.HolderID == holder && e.Egg != "" && !e.Gone {
			n++
		}
	}
	return n
}

func TestTheCoopLaysEachMorning(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	coop := b.coopID()
	if b.Entities[coop].Kind != Container || eggsIn(b, coop) != b.coopHolds() {
		t.Fatal("the coop isn't full on the first morning", eggsIn(b, coop))
	}
	if larder := b.homeLarder(); larder == "" || eggsIn(b, larder) != pantryEggs {
		t.Fatal("the home isn't stocked", larder)
	}
	// Eat two from the coop: the same day they stay eaten, the next morning it fills again.
	player := b.playerID()
	eaten := 0
	for id, e := range b.Entities {
		if e.Placement.HolderID == coop && eaten < 2 {
			e.Placement = Placement{HolderID: player}
			b.Entities[id] = e
			eaten++
		}
	}
	b.layEggs(60)
	if eggsIn(b, coop) != b.coopHolds()-2 {
		t.Fatal("the coop laid twice in one day")
	}
	next := int64(1) // Six the next morning, wherever the clock starts.
	for townDay(next) < 2 || b.ClockMinute(next) < layingMinute {
		next++
	}
	b.layEggs(next - 1)
	if eggsIn(b, coop) != b.coopHolds()-2 {
		t.Fatal("the coop laid before morning")
	}
	b.layEggs(next)
	if eggsIn(b, coop) != b.coopHolds() {
		t.Fatal("the coop didn't fill in the morning", eggsIn(b, coop))
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestEatingAnEggCracksItOpen(t *testing.T) {
	b := &Town{ContentVersion: foodEggVersion}
	if got := b.eatLine(SpatialEntity{Name: "bacon egg", Egg: "pig"}); got != "You crack open the bacon egg and eat the rashers of bacon inside." {
		t.Fatal(got)
	}
	if got, _ := journalRememberedVerb(b, "You crack open the bacon egg and eat the rashers of bacon inside."); got != "I cracked open the bacon egg and ate the rashers of bacon inside." {
		t.Fatal(got)
	}
	if b.validEgg("x", SpatialEntity{Egg: "goose", Food: true}) == nil {
		t.Fatal("a goose egg")
	}
	if (&Town{ContentVersion: foodEggVersion - 1}).validEgg("x", SpatialEntity{Egg: "hen", Food: true}) == nil {
		t.Fatal("an egg in an older town")
	}
}

func TestCountWords(t *testing.T) {
	for in, want := range map[string]string{"bacon egg": "bacon eggs", "box": "boxes", "berry": "berries", "key": "keys"} {
		if Plural(in) != want {
			t.Fatal(in, Plural(in))
		}
	}
	if CountWord(3) != "three" || CountWord(40) != "40" {
		t.Fatal(CountWord(3))
	}
}
