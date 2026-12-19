// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// The plan shows the streets and the field, the character's home and where
// they are, and a place only once they've been into it, under the same number
// as the town map's list.
func TestTheTownPlan(t *testing.T) {
	t.Parallel()
	for _, size := range []string{TownTown, TownLarge} {
		c := townOf(t, 42, size, 0, nil)
		b := c.town
		id := b.playerID()
		look := func() (TownPlan, map[string]int) {
			plan, err := c.TownPlan(id)
			if err != nil {
				t.Fatal(err)
			}
			kinds := map[string]int{}
			for y, r := range plan.Rows {
				if len(r) != plan.Width {
					t.Fatal(size, "row", y, "is", len(r), "wide, not", plan.Width)
				}
			}
			for _, p := range plan.Places {
				kinds[p.Kind]++
				if p.Y < 0 || p.Y >= plan.Height || p.X < 0 || p.X >= plan.Width || plan.Rows[p.Y][p.X] == ' ' {
					t.Fatal(size, "a place off the streets", p)
				}
			}
			if y, x := plan.You.Y, plan.You.X; y < 0 || plan.Rows[y][x] == ' ' {
				t.Fatal(size, "the character is off the plan", plan.You)
			}
			return plan, kinds
		}
		plan, kinds := look()
		if kinds["your home"] != 1 || kinds["field"] != 1 || kinds["business"] != 0 || kinds["home"] != 0 || len(plan.Streets) == 0 {
			t.Fatal(size, "before going anywhere", kinds, len(plan.Streets))
		}
		faint := strings.Contains(strings.Join(plan.Rows, ""), ":")
		if faint != (len(b.SideStreets) > 0) {
			t.Fatal(size, "streets not walked yet aren't faint")
		}
		var shop *Business
		for i := range b.Businesses {
			if !b.isWorkplace(&b.Businesses[i]) {
				shop = &b.Businesses[i]
				break
			}
		}
		e := b.Entities[id]
		e.Places = append(slices.Clone(e.Places), shop.FloorID)
		b.Entities[id] = e
		if plan, kinds = look(); kinds["business"] != 1 {
			t.Fatal(size, "a shop they've been into is missing", kinds)
		}
		listed := map[string]string{}
		for _, st := range b.townMap(id).Streets {
			for _, p := range st.Places {
				listed[p.Tag] = p.Name
			}
		}
		for _, p := range plan.Places {
			if p.Tag != "" && listed[p.Tag] != p.Name {
				t.Fatal(size, "numbered differently from the list", p, listed)
			}
		}
	}
}
