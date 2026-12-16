// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strconv"
)

// Interiors are drawn by the seed from a place kind's spec (world
// generation, round two, owner 16 December 2026: "the game will feel stale
// if it's always the same"). A plan uses the same marks as the fixed plans
// it replaces: '#' a wall, '.' floor, 'e' where people arrive, and each
// fixture's own mark ('c' a store, 'b' a bed, and so on), with a second
// grid saying which room each square is in.

// interiorSpec is what a kind of place asks of its inside: a range of sizes
// (the floor inside the outer walls) and its rooms, the first being the one
// people arrive in.
type interiorSpec struct {
	MinWidth, MaxWidth   int
	MinHeight, MaxHeight int
	Rooms                []roomSpec
}

// roomSpec is one room: its mark in the rooms grid and the fixtures that
// stand in it, each by its mark.
type roomSpec struct {
	Tag      byte
	Fixtures []byte
}

// interiorPlan is a drawn inside, rows north to south.
type interiorPlan struct {
	Plan  []string // Walls, floor, the arrival square and fixtures.
	Rooms []string // Each square's room tag, or '#' for a wall.
}

// interiorTries is how many draws are made before a spec is turned away as
// one that cannot be laid out.
const interiorTries = 64

// planInterior draws an inside for a spec. The same seed and stream always
// give the same plan.
func planInterior(seed int64, stream string, spec interiorSpec) (interiorPlan, error) {
	if err := spec.valid(); err != nil {
		return interiorPlan{}, err
	}
	for try := range interiorTries {
		s := stream + "/" + strconv.Itoa(try)
		if p, ok := drawInterior(seed, s, spec); ok {
			return p, nil
		}
	}
	return interiorPlan{}, fmt.Errorf("no layout for %s", stream)
}

func (spec interiorSpec) valid() error {
	if len(spec.Rooms) == 0 || spec.MinWidth < 2 || spec.MinHeight < 2 || spec.MaxWidth < spec.MinWidth || spec.MaxHeight < spec.MinHeight {
		return fmt.Errorf("invalid interior spec")
	}
	seen := map[byte]bool{'#': true, '.': true, 'e': true}
	for _, r := range spec.Rooms {
		if seen[r.Tag] {
			return fmt.Errorf("invalid room tag %q", r.Tag)
		}
		seen[r.Tag] = true
		for _, f := range r.Fixtures {
			if f == '#' || f == '.' || f == 'e' {
				return fmt.Errorf("invalid fixture mark %q", f)
			}
		}
	}
	return nil
}

// region is a rectangle of floor, inside walls, in grid squares.
type region struct{ x, y, w, h int }

func drawInterior(seed int64, stream string, spec interiorSpec) (interiorPlan, bool) {
	pick := func(what string, n int) int { // 0 to n-1.
		if n <= 1 {
			return 0
		}
		return int(seededSample(seed, stream+"/"+what, 0) % uint64(n))
	}
	w := spec.MinWidth + pick("width", spec.MaxWidth-spec.MinWidth+1)
	h := spec.MinHeight + pick("height", spec.MaxHeight-spec.MinHeight+1)
	grid := make([][]byte, h+2)
	for y := range grid {
		grid[y] = make([]byte, w+2)
		for x := range grid[y] {
			grid[y][x] = '.'
			if x == 0 || y == 0 || x == w+1 || y == h+1 {
				grid[y][x] = '#'
			}
		}
	}
	// Split the largest room in two along its longer side, with a wall and
	// a doorway, until there are as many as the spec asks for.
	regions := []region{{1, 1, w, h}}
	var doorways [][2]int
	for n := 1; n < len(spec.Rooms); n++ {
		big := 0
		for i, r := range regions {
			if r.w*r.h > regions[big].w*regions[big].h {
				big = i
			}
		}
		r := regions[big]
		salt := "split/" + strconv.Itoa(n)
		var a, c region
		switch {
		case r.w >= r.h && r.w >= 5: // A wall running north to south.
			at := r.x + 2 + pick(salt, r.w-4)
			door := r.y + pick(salt+"/door", r.h)
			for y := r.y; y < r.y+r.h; y++ {
				grid[y][at] = '#'
			}
			grid[door][at] = '.'
			doorways = append(doorways, [2]int{at, door})
			a, c = region{r.x, r.y, at - r.x, r.h}, region{at + 1, r.y, r.x + r.w - at - 1, r.h}
		case r.h >= 5: // A wall running east to west.
			at := r.y + 2 + pick(salt, r.h-4)
			door := r.x + pick(salt+"/door", r.w)
			for x := r.x; x < r.x+r.w; x++ {
				grid[at][x] = '#'
			}
			grid[at][door] = '.'
			doorways = append(doorways, [2]int{door, at})
			a, c = region{r.x, r.y, r.w, at - r.y}, region{r.x, at + 1, r.w, r.y + r.h - at - 1}
		default:
			return interiorPlan{}, false // Too small for another room.
		}
		regions[big] = a
		regions = append(regions, c)
	}
	// The order the seed gives the rooms their parts; the first keeps the
	// arrival square on its outer wall.
	order := make([]int, len(regions))
	for i := range order {
		order[i] = i
	}
	shuffle(seed, stream+"/rooms", order)
	rooms := make([][]byte, h+2)
	for y := range rooms {
		rooms[y] = make([]byte, w+2)
		for x := range rooms[y] {
			rooms[y][x] = '#'
		}
	}
	for i, ri := range order {
		r := regions[ri]
		for y := r.y; y < r.y+r.h; y++ {
			for x := r.x; x < r.x+r.w; x++ {
				rooms[y][x] = spec.Rooms[i].Tag
			}
		}
	}
	for i := len(doorways) - 1; i >= 0; i-- { // A doorway belongs to the room on its first side; a later one sits inside a room, so it goes first.
		x, y := doorways[i][0], doorways[i][1]
		if grid[y][x-1] != '#' && grid[y][x+1] != '#' {
			rooms[y][x] = rooms[y][x-1]
		} else {
			rooms[y][x] = rooms[y-1][x]
		}
	}
	isDoorway := func(x, y int) bool {
		for _, d := range doorways {
			if d[0] == x && d[1] == y {
				return true
			}
		}
		return false
	}
	byDoorway := func(x, y int) bool {
		for _, d := range doorways {
			if abs(d[0]-x)+abs(d[1]-y) <= 1 {
				return true
			}
		}
		return false
	}
	// The arrival square: the first room's floor against the outer wall.
	var edge [][2]int
	first := spec.Rooms[0].Tag
	for y := 1; y <= h; y++ {
		for x := 1; x <= w; x++ {
			if rooms[y][x] == first && grid[y][x] == '.' && !byDoorway(x, y) && (x == 1 || y == 1 || x == w || y == h) {
				edge = append(edge, [2]int{x, y})
			}
		}
	}
	if len(edge) == 0 {
		return interiorPlan{}, false
	}
	e := edge[pick("arrive", len(edge))]
	grid[e[1]][e[0]] = 'e'
	// Each fixture against a wall in its own room, off the arrival square,
	// beside no doorway, and not on another fixture.
	for i, room := range spec.Rooms {
		for j, mark := range room.Fixtures {
			var spots [][2]int
			for y := 1; y <= h; y++ {
				for x := 1; x <= w; x++ {
					if rooms[y][x] != room.Tag || grid[y][x] != '.' || isDoorway(x, y) || byDoorway(x, y) || abs(x-e[0])+abs(y-e[1]) <= 1 {
						continue
					}
					if grid[y-1][x] == '#' || grid[y+1][x] == '#' || grid[y][x-1] == '#' || grid[y][x+1] == '#' {
						spots = append(spots, [2]int{x, y})
					}
				}
			}
			if len(spots) == 0 {
				return interiorPlan{}, false
			}
			s := spots[pick("fixture/"+strconv.Itoa(i)+"/"+strconv.Itoa(j), len(spots))]
			grid[s[1]][s[0]] = mark
		}
	}
	if !allReached(grid, e) {
		return interiorPlan{}, false
	}
	p := interiorPlan{}
	for y := range grid {
		p.Plan = append(p.Plan, string(grid[y]))
		p.Rooms = append(p.Rooms, string(rooms[y]))
	}
	return p, true
}

// allReached reports whether every square that isn't a wall can be walked
// to from the arrival square.
func allReached(grid [][]byte, from [2]int) bool {
	seen := map[[2]int]bool{from: true}
	queue := [][2]int{from}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
			n := [2]int{c[0] + d[0], c[1] + d[1]}
			if n[1] < 0 || n[1] >= len(grid) || n[0] < 0 || n[0] >= len(grid[n[1]]) || grid[n[1]][n[0]] == '#' || seen[n] {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
		}
	}
	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] != '#' && !seen[[2]int{x, y}] {
				return false
			}
		}
	}
	return true
}
