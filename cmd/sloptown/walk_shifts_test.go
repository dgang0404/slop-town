// SPDX-License-Identifier: GPL-3.0-or-later
package main

import "testing"

func TestAWalkLeavesOutShifts(t *testing.T) {
	for line, out := range map[string]bool{
		"The Nikolai Yeboah is now to the southwest.": true,
		"Nikolai Yeboah draws closer.":                true,
		"Nikolai Yeboah is now sitting at the table.": false,
		"You notice Nikolai Yeboah to the southwest.": false,
	} {
		if shifting.MatchString(line) != out {
			t.Error(line)
		}
	}
}

func TestAWalkLeavesOutHouseDoors(t *testing.T) {
	for line, out := range map[string]bool{
		"You see the closed Iyer door to the southwest.":                true,
		"You see the closed Salazar door at number 12 to the west.":     true,
		"You see the closed door of the diner to the southeast.":        false,
		"You see the closed door of your home at number 3 to the west.": false,
		"You see Iyer Moreau to the west.":                              false,
	} {
		if houseDoor.MatchString(line) != out {
			t.Error(line)
		}
	}
}
