// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A big town has one hall with a keeper, and the week's bingo is there on
// every evening it's open for it, and somewhere else when it isn't.
func TestTheVillageHall(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	var hall *Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Kind == villageHallKind {
			if hall != nil || bz.Worker == "" || b.Entities[bz.Worker].Kind != Actor {
				t.Fatal("two halls, or nobody to keep it", bz.Worker)
			}
			hall = bz
		}
	}
	if hall == nil {
		t.Fatal("no village hall")
	}
	if !addedApart(villageHallKind) {
		t.Error("the street's draw could put a second hall up, or start the player there")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	in, out := 0, 0
	for day := int64(2); day < 16; day++ {
		for _, minute := range []int64{9 * 60, bingoFrom, bingoTill - 1} { // The same all day, so nobody sets off for the wrong place.
			b.now = tickAt(day, minute)
			_, place, ok := b.bingoPlace()
			if open := b.openAt(hall, tickAt(day, bingoFrom)); !ok || (place == hall.FloorID) != open {
				t.Fatal("day", day, "minute", minute, "at", place, "with the hall open", open)
			}
			if place == hall.FloorID {
				in++
			} else {
				out++
			}
		}
	}
	t.Log("in the hall", in, "elsewhere", out)
	if in == 0 {
		t.Error("the hall never has it")
	}
	b.now = tickAt(3, bingoFrom)
	b.businessOn(hall.FloorID).Shut = true
	if _, place, ok := b.bingoPlace(); !ok || place == hall.FloorID {
		t.Error("bingo in a hall that's shut for good")
	}
}
