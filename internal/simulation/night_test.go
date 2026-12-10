// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Everyone goes home to sleep at their own time, sees nothing while asleep,
// and is up again in the morning.
func TestEveryoneSleepsAtTheirOwnTime(t *testing.T) {
	c := townWith(t, 2, TownVillage, 0, -1, nil)
	bedtimes := map[int64]bool{}
	asleep := map[string]bool{}
	for minute := range 19*60 + 30 { // Until half past two.
		waitMinutes(t, c, 1, fmt.Sprint("night-", minute))
		b := c.town
		for n := 1; n <= b.townsfolkCount(); n++ {
			id := b.TownsfolkID(n)
			e := b.Entities[id]
			if e.Asleep && !asleep[id] {
				asleep[id] = true
				bedtimes[b.ClockMinute(c.clock.Tick())] = true
				if b.homeAt(e.Placement.Cell) != b.homeOf(id) {
					t.Fatal(id, "fell asleep away from home")
				}
			}
		}
	}
	b := c.town
	if len(asleep) < b.townsfolkCount()*3/4 || len(bedtimes) < 3 {
		t.Fatal("not everyone went to bed, or all at once:", len(asleep), "of", b.townsfolkCount(), len(bedtimes), "bedtimes")
	}
	for id := range asleep {
		if !b.Entities[id].Asleep {
			continue
		}
		if s, err := b.sightOf(c.scope, id); err == nil {
			for other := range b.Entities {
				if s.hasTarget(other) {
					t.Fatal(id, "sees", other, "in their sleep")
				}
			}
		}
		if b.Entities[id].aware() {
			t.Fatal(id, "is aware in their sleep")
		}
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	for id := range asleep { // Others see them asleep.
		if !b.Entities[id].Asleep {
			continue
		}
		moveTo(b, player, Placement{Cell: b.Entities[id].Placement.Cell})
		view, err := b.Observe(c.scope, player)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(view.Text, b.Entities[id].Name+" is asleep.") { // The terminal drops “The” before a name.
			t.Fatalf("%q", view.Text)
		}
		break
	}
	waitMinutes(t, c, 8*60, "morning") // Until half past ten.
	for n := 1; n <= c.town.townsfolkCount(); n++ {
		if id := c.town.TownsfolkID(n); c.town.Entities[id].Asleep {
			t.Fatal(id, "is still asleep at half past ten")
		}
	}
}

// A knock or a thud wakes a light sleeper, never a heavy one, and a quieter
// sound wakes nobody.
func TestALoudSoundWakesALightSleeper(t *testing.T) {
	b := townWith(t, 2, TownVillage, 0, -1, nil).town
	light, heavy := 0, 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		e := b.Entities[id]
		e.Asleep = true
		b.Entities[id] = e
		if b.wokenBy(id, Footsteps) {
			t.Fatal("footsteps woke", id)
		}
		woke := b.wokenBy(id, Knock)
		if woke != b.lightSleeper(id) {
			t.Fatal(id, "woke", woke, "but light sleeper", b.lightSleeper(id))
		}
		if woke {
			light++
		} else {
			heavy++
		}
	}
	if light == 0 || heavy == 0 {
		t.Fatal("everyone sleeps alike:", light, heavy)
	}
	if old := (&Town{ContentVersion: nightVersion - 1, MinuteClock: true}); old.nightOn() {
		t.Fatal("an older town has nights")
	}
}
