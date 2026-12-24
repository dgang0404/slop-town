// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestPluralsReadRight(t *testing.T) {
	for one, many := range map[string]string{
		"small shelf": "small shelves", "bread knife": "bread knives", "wool scarf": "wool scarves", "loaf": "loaves",
		"roof tile": "roof tiles", "chef": "chefs", "cliff": "cliffs", "nugget egg": "nugget eggs", "box": "boxes",
		"bag of apples": "bags of apples", "berry": "berries", "toy": "toys", "guy": "guys",
	} {
		if got := Plural(one); got != many {
			t.Errorf("%s: %s, want %s", one, got, many)
		}
	}
}
