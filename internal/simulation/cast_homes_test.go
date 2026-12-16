// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// The staff and the second table have flats on the street. They go home
// to sleep, wake, eat, and are back at work or at their table by noon.
func TestTheStreetCastGoHome(t *testing.T) {
	t.Parallel()
	c := townWith(t, 2, TownVillage, 0, -1, nil)
	b := c.town
	cast := b.castIDs()
	if len(cast) != 4 {
		t.Fatal("expected the two staff and the two at the table:", cast)
	}
	numbers := map[int]bool{}
	for _, h := range b.Homes {
		numbers[h.Number] = true
	}
	for _, id := range cast {
		h := b.homeOf(id)
		if h == nil || b.castHome(h) == b.isStaffMember(id) || h.Door == "" || b.Entities[h.Door].Kind != Door {
			t.Fatal(id, "has no home on the street") // A flat for the two at the table; the staff's household's home (staff.go).
		}
		if (h.Post == CellPosition{}) != b.isStaffMember(id) {
			t.Fatal(id, "has the wrong place for the day")
		}
	}
	if len(numbers) != len(b.Homes) {
		t.Fatal("two homes share a number")
	}
	for _, r := range b.Census() {
		if r.Home == "" {
			t.Fatal(r.ID, "has no home in the census")
		}
	}
	slept := map[string]bool{}
	for minute := range 20 * 60 { // Until three in the morning.
		waitMinutes(t, c, 1, fmt.Sprint("cast-night-", minute))
		b := c.town
		for _, id := range cast {
			e := b.Entities[id]
			if e.Asleep && !slept[id] {
				slept[id] = true
				if b.homeAt(e.Placement.Cell) != b.homeOf(id) {
					t.Fatal(id, "fell asleep away from home")
				}
			}
			if b.isStaffMember(id) && b.ClockMinute(c.clock.Tick()) == 17*60 && !b.atWork(e.Placement.Cell) && !b.offWork(id, 1) { // Unless it's their day off.
				t.Fatal(id, "left work early")
			}
		}
	}
	if len(slept) != len(cast) {
		t.Fatal("not all the cast went to bed:", slept)
	}
	b = c.town
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	waitMinutes(t, c, 4*60, "cast-dawn") // Seven in the morning.
	b = c.town
	for _, id := range cast {
		if b.isStaffMember(id) && b.Entities[id].Asleep {
			t.Fatal(id, "is still asleep at seven")
		}
	}
	// The workplace is a walk up the street now (workplace_floor.go).
	waitMinutes(t, c, 30, "cast-to-work")
	b = c.town
	for _, id := range cast {
		if b.isStaffMember(id) && !b.atWork(b.Entities[id].Placement.Cell) {
			t.Fatal(id, "isn't at work by half past seven")
		}
	}
	waitMinutes(t, c, 4*60+30, "cast-noon") // Noon.
	b = c.town
	for _, id := range cast {
		e := b.Entities[id]
		if e.Asleep || e.Hungry {
			t.Fatal(id, "is asleep or hungry at noon")
		}
		if h := b.homeOf(id); !b.isStaffMember(id) && (e.Placement.Cell != h.Post || !e.Seated) {
			t.Fatal(id, "isn't back at the table by noon")
		}
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}
