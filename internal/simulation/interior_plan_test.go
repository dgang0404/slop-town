// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A drawn inside is the seed's: the same every time for one seed, and
// different across seeds. Every square can be walked to from the arrival
// square, the size is in the spec's range, and each fixture stands once,
// against a wall, in its own room.
func TestInteriorsAreDrawnBySeed(t *testing.T) {
	t.Parallel()
	house := interiorSpec{MinWidth: 5, MaxWidth: 9, MinHeight: 4, MaxHeight: 7, Rooms: []roomSpec{
		{Tag: 'L', Fixtures: []byte{'d'}}, // The living room, with the pantry.
		{Tag: 'B', Fixtures: []byte{'b', 'c'}},
		{Tag: 'K'},
	}}
	shop := interiorSpec{MinWidth: 3, MaxWidth: 6, MinHeight: 2, MaxHeight: 4, Rooms: []roomSpec{{Tag: 'S', Fixtures: []byte{'c'}}}}
	for name, spec := range map[string]interiorSpec{"house": house, "shop": shop} {
		plans := map[string]bool{}
		for seed := range int64(60) {
			p, err := planInterior(seed, "test/"+name, spec)
			if err != nil {
				t.Fatal(name, seed, err)
			}
			again, _ := planInterior(seed, "test/"+name, spec)
			if !slices.Equal(p.Plan, again.Plan) || !slices.Equal(p.Rooms, again.Rooms) {
				t.Fatal(name, seed, "not the seed's alone")
			}
			plans[strings.Join(p.Plan, "/")] = true
			checkInterior(t, fmt.Sprint(name, " ", seed), spec, p)
		}
		if len(plans) < 40 {
			t.Fatal(name, "only", len(plans), "different insides in 60 seeds")
		}
	}
}

func checkInterior(t *testing.T, what string, spec interiorSpec, p interiorPlan) {
	t.Helper()
	h, w := len(p.Plan)-2, len(p.Plan[0])-2
	if w < spec.MinWidth || w > spec.MaxWidth || h < spec.MinHeight || h > spec.MaxHeight {
		t.Fatal(what, "size", w, h, p.Plan)
	}
	grid := make([][]byte, len(p.Plan))
	var arrive [2]int
	arrivals := 0
	for y, row := range p.Plan {
		grid[y] = []byte(row)
		for x := range row {
			if (x == 0 || y == 0 || x == w+1 || y == h+1) && row[x] != '#' {
				t.Fatal(what, "no outer wall", p.Plan)
			}
			if (row[x] == '#') != (p.Rooms[y][x] == '#') {
				t.Fatal(what, "rooms and walls disagree", p.Plan, p.Rooms)
			}
			if row[x] == 'e' {
				arrive, arrivals = [2]int{x, y}, arrivals+1
			}
		}
	}
	if arrivals != 1 || p.Rooms[arrive[1]][arrive[0]] != spec.Rooms[0].Tag {
		t.Fatal(what, "not one arrival square in the first room", p.Plan, p.Rooms)
	}
	if !allReached(grid, arrive) {
		t.Fatal(what, "a square can't be reached", p.Plan)
	}
	for _, room := range spec.Rooms {
		if !strings.Contains(strings.Join(p.Rooms, ""), string(room.Tag)) {
			t.Fatal(what, "missing room", string(room.Tag), p.Rooms)
		}
		for _, mark := range room.Fixtures {
			found := 0
			for y, row := range p.Plan {
				for x := range row {
					if row[x] != mark {
						continue
					}
					found++
					walled := p.Plan[y-1][x] == '#' || p.Plan[y+1][x] == '#' || row[x-1] == '#' || row[x+1] == '#'
					if p.Rooms[y][x] != room.Tag || !walled {
						t.Fatal(what, "fixture", string(mark), "out of place", p.Plan, p.Rooms)
					}
				}
			}
			if found != 1 {
				t.Fatal(what, "fixture", string(mark), "stands", found, "times", p.Plan)
			}
		}
	}
}

// A spec that can't be laid out, or names marks the plan uses itself, is
// turned away rather than drawn wrong.
func TestImpossibleInteriorsAreTurnedAway(t *testing.T) {
	t.Parallel()
	for name, spec := range map[string]interiorSpec{
		"no rooms":       {MinWidth: 3, MaxWidth: 3, MinHeight: 3, MaxHeight: 3},
		"too small":      {MinWidth: 2, MaxWidth: 2, MinHeight: 2, MaxHeight: 2, Rooms: []roomSpec{{Tag: 'A'}, {Tag: 'B'}}},
		"wall mark":      {MinWidth: 3, MaxWidth: 3, MinHeight: 3, MaxHeight: 3, Rooms: []roomSpec{{Tag: 'A', Fixtures: []byte{'#'}}}},
		"repeated room":  {MinWidth: 6, MaxWidth: 6, MinHeight: 6, MaxHeight: 6, Rooms: []roomSpec{{Tag: 'A'}, {Tag: 'A'}}},
		"crowded":        {MinWidth: 2, MaxWidth: 2, MinHeight: 2, MaxHeight: 2, Rooms: []roomSpec{{Tag: 'A', Fixtures: []byte{'c', 'd', 'f', 'g'}}}},
		"backwards size": {MinWidth: 5, MaxWidth: 3, MinHeight: 3, MaxHeight: 3, Rooms: []roomSpec{{Tag: 'A'}}},
	} {
		if _, err := planInterior(1, "test/"+name, spec); err == nil {
			t.Fatal(name, "was drawn")
		}
	}
}
