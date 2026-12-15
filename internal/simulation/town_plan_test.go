// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The plan shows the streets, the workplace, the businesses by name, the
// houses with only the character's own named, and where the character is.
func TestTheTownPlan(t *testing.T) {
	t.Parallel()
	for _, size := range []string{TownTown, TownLarge} {
		c := townOf(t, 42, size, 0, nil)
		plan, err := c.TownPlan("town/player")
		if err != nil {
			t.Fatal(err)
		}
		grid := make([][]byte, len(plan.Rows))
		for y, r := range plan.Rows {
			if len(r) != plan.Width {
				t.Fatal(size, "row", y, "is", len(r), "wide, not", plan.Width)
			}
			grid[y] = []byte(r)
		}
		kinds := map[string]int{}
		for _, p := range plan.Places {
			kinds[p.Kind]++
			if p.Y < 0 || p.Y >= plan.Height || p.X < 0 || p.X >= plan.Width || grid[p.Y][p.X] == ' ' {
				t.Fatal(size, "a place off the streets", p)
			}
			if p.Kind == "home" && p.Name != "" {
				t.Fatal(size, "a neighbour's house is named", p)
			}
			grid[p.Y][p.X] = map[string]byte{"workplace": 'W', "business": 'B', "home": 'h', "your home": 'H'}[p.Kind]
		}
		if kinds["your home"] != 1 || kinds["workplace"] != 1 || kinds["business"] == 0 || kinds["home"] == 0 || len(plan.Streets) == 0 {
			t.Fatal(size, kinds, len(plan.Streets))
		}
		if y, x := plan.You.Y, plan.You.X; y < 0 || grid[y][x] == ' ' {
			t.Fatal(size, "the character is off the plan", plan.You)
		} else {
			grid[y][x] = '@'
		}
		var lines []string
		for _, r := range grid {
			lines = append(lines, strings.TrimRight(string(r), " "))
		}
		t.Logf("%s: %d by %d, %v, streets %d\n%s", size, plan.Width, plan.Height, kinds, len(plan.Streets), strings.Join(lines, "\n"))
	}
}
