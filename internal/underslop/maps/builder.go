// SPDX-License-Identifier: GPL-3.0-or-later
package maps

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/dgang0404/slop-town/internal/underslop"
)

// rect is a piece of floor.
type rect struct{ x0, y0, x1, y1 float64 }

func (r rect) wide() float64           { return r.x1 - r.x0 }
func (r rect) far() float64            { return r.y1 - r.y0 }
func (r rect) mid() (float64, float64) { return (r.x0 + r.x1) / 2, (r.y0 + r.y1) / 2 }
func (r rect) in(d float64) rect       { return rect{r.x0 + d, r.y0 + d, r.x1 - d, r.y1 - d} }

// builder gathers one area's solids. Its own corner is at 0, 0 with the top
// floor at 0; done moves it all into place.
type builder struct {
	plan
	look
	r *rand.Rand
	m underslop.Map

	cells []int // The room each square is in, by storey, then north, then east.
	rooms []room
	doors map[face]float64 // The height of the way through each open side.
	// Pits and shafts are kept until the floors are laid round them.
	holes map[int][]rect
	// under is what's below a shaft, by storey, and is kept low so nobody
	// falls down behind something.
	under map[int][]rect
	built []standing // The houses so far.
}

// room is a rectangle of squares on one floor.
type room struct {
	storey, x, y, w, h int
	floor, high        float64
	stairs             bool // A square with a stair well; it's on this storey and the one below.
	turn               int  // Which way round the stairs go.
}

func (r room) rect() rect {
	return rect{float64(r.x) * square, float64(r.y) * square, float64(r.x+r.w) * square, float64(r.y+r.h) * square}
}

// face is the east or north side of a square.
type face struct {
	storey, x, y int
	side         side
}

func faceOf(s, x, y int, d side) face {
	switch d {
	case west:
		return face{s, x - 1, y, east}
	case south:
		return face{s, x, y - 1, north}
	}
	return face{s, x, y, d}
}

func (b *builder) add(s ...underslop.Solid) { b.m.Solids = append(b.m.Solids, s...) }

func (b *builder) box(r rect, bottom, top float64, c underslop.Colour) {
	if r.wide() > .01 && r.far() > .01 && top-bottom > .01 {
		b.add(underslop.Box(r.x0, r.y0, r.x1, r.y1, bottom, top, c))
	}
}

func (b *builder) mark(x0, y0, x1, y1, z float64, c underslop.Colour) {
	b.m.Marks = append(b.m.Marks, underslop.Mark{From: underslop.Vec{X: x0, Y: y0, Z: z}, To: underslop.Vec{X: x1, Y: y1, Z: z}, Colour: c})
}

func (b *builder) between(lo, hi float64) float64 { return lo + (hi-lo)*b.r.Float64() }
func (b *builder) oneIn(n int) bool               { return b.r.IntN(n) == 0 }

// turned adds solids drawn round 0, 0, turned by quarters and moved to a place.
func (b *builder) turned(x, y float64, quarters int, solids ...underslop.Solid) {
	sin, cos := [4]float64{0, 1, 0, -1}[quarters&3], [4]float64{1, 0, -1, 0}[quarters&3]
	for _, s := range solids {
		s.Corners = slices.Clone(s.Corners)
		for i, p := range s.Corners {
			s.Corners[i] = underslop.Point{X: x + p.X*cos - p.Y*sin, Y: y + p.X*sin + p.Y*cos}
		}
		s.SlopeX, s.SlopeY = s.SlopeX*cos-s.SlopeY*sin, s.SlopeX*sin+s.SlopeY*cos
		b.add(s)
	}
}

// build makes an area from its plan.
func build(p plan, first bool, r *rand.Rand) *builder {
	b := &builder{plan: p, look: looks[p.kind], r: r}
	b.m.Name, b.m.Air = p.kind.String(), b.look.air
	// Stairs are placed at random and can cut a corner off; if so, try again.
	for try := 0; !b.layOut(try > 50); try++ {
	}
	b.shell(first)
	for i := range b.rooms {
		b.furnish(i)
	}
	b.floors()

	mid := square / 2
	for _, d := range [underslop.MaxPlayers][2]float64{{0, -3}, {0, 3}, {-3, 0}, {3, 0}} {
		at := underslop.Vec{X: mid + d[0], Y: mid + d[1], Z: b.rooms[b.cell(0, 0, 0)].floor}
		face := 90.0
		if p.in == south {
			face = 0
		}
		b.m.Starts = append(b.m.Starts, underslop.Start{At: at, Face: underslop.Degrees(face)})
	}
	// One group waits just inside the way out, where the lane is always clear. The
	// engine finds the rest their places.
	lair := underslop.Vec{X: p.exitAt.X - p.at.X, Y: p.exitAt.Y - p.at.Y, Z: p.exitAt.Z - p.at.Z}
	if p.out == east {
		lair.X -= 10
	} else {
		lair.Y -= 10
	}
	b.m.Lairs = []underslop.Lair{{Start: underslop.Start{At: lair, Face: underslop.Degrees(225)}}}
	b.m.Leans = leans[p.kind]
	lowest := -float64(p.storeys-1)*storey - 2*deep
	b.m.Inside = underslop.Space{Lo: underslop.Vec{Z: lowest},
		Hi: underslop.Vec{X: float64(p.wide) * square, Y: float64(p.far) * square, Z: 200}}
	b.done()
	return b
}

// done moves the area from its own corner to its place in the Underslop.
func (b *builder) done() {
	at := b.at
	for i := range b.m.Solids {
		s := &b.m.Solids[i]
		for j := range s.Corners {
			s.Corners[j].X += at.X
			s.Corners[j].Y += at.Y
		}
		s.Bottom += at.Z
		s.Top += at.Z
	}
	move := func(v *underslop.Vec) { v.X, v.Y, v.Z = v.X+at.X, v.Y+at.Y, v.Z+at.Z }
	for i := range b.m.Marks {
		move(&b.m.Marks[i].From)
		move(&b.m.Marks[i].To)
	}
	for i := range b.m.Trim {
		f := &b.m.Trim[i]
		move(&f.A)
		move(&f.B)
		move(&f.C)
	}
	for i := range b.m.Eyes {
		move(&b.m.Eyes[i].At)
	}
	for i := range b.m.Starts {
		move(&b.m.Starts[i].At)
	}
	for i := range b.m.Lairs {
		move(&b.m.Lairs[i].At)
	}
	move(&b.m.Inside.Lo)
	move(&b.m.Inside.Hi)
}

func (b *builder) cell(s, x, y int) int {
	return b.cells[(s*b.far+y)*b.wide+x]
}

func (b *builder) set(s, x, y, room int) { b.cells[(s*b.far+y)*b.wide+x] = room }

func (b *builder) within(x, y int) bool { return x >= 0 && y >= 0 && x < b.wide && y < b.far }

// exit is the square with the way out.
func (b *builder) exit() (x, y int) {
	if b.out == east {
		return b.wide - 1, b.outAt
	}
	return b.outAt, b.far - 1
}

func (b *builder) base(s int) float64 { return -float64(s) * storey }

// layOut shares the squares out into rooms and joins them with doorways, like
// a maze with some loops in it. It says false if some room can't be reached.
func (b *builder) layOut(plain bool) bool {
	b.cells = make([]int, b.storeys*b.far*b.wide)
	for i := range b.cells {
		b.cells[i] = -1
	}
	b.rooms, b.doors, b.holes, b.under = nil, map[face]float64{}, map[int][]rect{}, map[int][]rect{}
	ex, ey := b.exit()

	// Stairs from each storey to the next.
	for s := range b.storeys - 1 {
		for n := 0; ; n++ {
			x, y := b.r.IntN(b.wide), b.r.IntN(b.far)
			taken := b.cell(s, x, y) >= 0 || x+y == 0 || x == ex && y == ey
			if n > 200 {
				return false
			}
			if taken {
				continue
			}
			b.set(s, x, y, len(b.rooms))
			b.set(s+1, x, y, len(b.rooms))
			b.rooms = append(b.rooms, room{storey: s, x: x, y: y, w: 1, h: 1, floor: b.base(s), high: storey - slab, stairs: true, turn: b.r.IntN(4)})
			break
		}
	}

	// Rooms: halls a square wide and two or three long, and big rooms often.
	sizes := [][2]int{{1, 2}, {2, 1}, {1, 3}, {3, 1}, {2, 2}, {2, 2}, {2, 2}, {2, 3}, {3, 2}, {3, 3}, {1, 1}}
	for s := range b.storeys {
		for y := range b.far {
			for x := range b.wide {
				if b.cell(s, x, y) >= 0 {
					continue
				}
				w, h := 1, 1
				if b.city {
					w, h = b.wide, b.far
				} else if !plain {
					want := sizes[b.r.IntN(len(sizes))]
					w, h = want[0], want[1]
				}
				for !b.free(s, x, y, w, 1) {
					w--
				}
				for !b.free(s, x, y, w, h) {
					h--
				}
				rm := room{storey: s, x: x, y: y, w: w, h: h, floor: b.base(s), high: storey - slab}
				if b.storeys == 1 {
					rm.floor = float64(b.r.IntN(3)) * 3
					rm.high = 20 + float64(b.r.IntN(3))*4
					if w*h >= 4 {
						rm.high += 8 // Room to fly.
					}
					if b.city {
						rm.floor, rm.high = 0, 70
					}
					// The passages in and out are level with the area's floor.
					if x+y == 0 || ex >= x && ex < x+w && ey >= y && ey < y+h {
						rm.floor = 0
					}
				}
				for j := range h {
					for i := range w {
						b.set(s, x+i, y+j, len(b.rooms))
					}
				}
				b.rooms = append(b.rooms, rm)
			}
		}
	}

	// Doorways, in a random order: first every one that joins two parts not yet
	// joined, then a few more for loops.
	var faces []face
	for s := range b.storeys {
		for y := range b.far {
			for x := range b.wide {
				for _, d := range []side{east, north} {
					dx, dy := d.step()
					if !b.within(x+dx, y+dy) || b.cell(s, x, y) == b.cell(s, x+dx, y+dy) {
						continue
					}
					if b.opens(s, x, y, d) && b.opens(s, x+dx, y+dy, d.opposite()) {
						faces = append(faces, face{s, x, y, d})
					}
				}
			}
		}
	}
	b.r.Shuffle(len(faces), func(i, j int) { faces[i], faces[j] = faces[j], faces[i] })
	part := make([]int, len(b.rooms))
	for i := range part {
		part[i] = i
	}
	var root func(int) int
	root = func(i int) int {
		if part[i] != i {
			part[i] = root(part[i])
		}
		return part[i]
	}
	joined := 1
	for _, f := range faces {
		dx, dy := f.side.step()
		p, q := b.cell(f.storey, f.x, f.y), b.cell(f.storey, f.x+dx, f.y+dy)
		if root(p) == root(q) && b.r.IntN(10) >= 4 {
			continue
		}
		if root(p) != root(q) {
			part[root(p)] = root(q)
			joined++
		}
		b.doors[f] = b.base(f.storey)
		if b.storeys == 1 {
			b.doors[f] = max(b.rooms[p].floor, b.rooms[q].floor)
		}
	}
	return joined == len(b.rooms)
}

func (b *builder) free(s, x, y, w, h int) bool {
	for j := range h {
		for i := range w {
			if !b.within(x+i, y+j) || b.cell(s, x+i, y+j) >= 0 {
				return false
			}
		}
	}
	return true
}

// opens says whether a doorway can go in one side of a square. Stairs leave
// only two sides clear on each floor.
func (b *builder) opens(s, x, y int, d side) bool {
	rm := b.rooms[b.cell(s, x, y)]
	if !rm.stairs {
		return true
	}
	// Before turning: north and west at the foot, south and east at the top.
	was := side((int(d) - rm.turn + 4) % 4)
	if s == rm.storey {
		return was == south || was == east
	}
	return was == north || was == west
}

// shell puts up the walls, with their doorways, the roofs, and the passage in.
func (b *builder) shell(first bool) {
	ex, ey := b.exit()
	top := 0.0
	for _, rm := range b.rooms {
		top = max(top, rm.floor+rm.high)
	}
	for s := range b.storeys {
		low, high := b.base(s), b.base(s)+storey-slab
		if s == b.storeys-1 {
			low -= deep
		} else {
			low -= slab
		}
		if b.storeys == 1 {
			high = top
		}
		// A wall runs along a line of the grid until a doorway or a gap.
		run := func(d side, line, count int) {
			from := math.NaN()
			end := func(at float64) {
				if !math.IsNaN(from) {
					b.wall(d, float64(line)*square, from, at, low, high, b.look.wall)
				}
				from = math.NaN()
			}
			for i := range count {
				x, y := line-1, i
				if d == north {
					x, y = i, line-1
				}
				dx, dy := d.step()
				in, on := b.within(x, y), b.within(x+dx, y+dy)
				at := float64(i) * square
				if in && on && b.cell(s, x, y) == b.cell(s, x+dx, y+dy) {
					end(at)
					continue
				}
				if math.IsNaN(from) {
					from = at
				}
				level, open := b.doors[face{s, x, y, d}]
				if !in && !first && s == 0 && i == 0 && d == b.in.opposite() {
					level, open = 0, true // The way in.
				}
				if !on && s == b.storeys-1 && x == ex && y == ey && d == b.out {
					level, open = b.base(s), true // The way out.
				}
				if open {
					l, r := at+block, at+block+lane
					end(l)
					// What's stepped over is floor: its top is level with the floors it joins.
					b.wall(d, float64(line)*square, l, r, low, level, b.floor)
					b.wall(d, float64(line)*square, l, r, level+doorHigh, high, b.look.wall)
					from = r
				}
			}
			end(float64(count) * square)
		}
		for line := range b.wide + 1 {
			run(east, line, b.far)
		}
		for line := range b.far + 1 {
			run(north, line, b.wide)
		}
	}
	all := rect{0, 0, float64(b.wide) * square, float64(b.far) * square}
	if b.storeys > 1 {
		b.box(all, storey-slab, storey, b.look.wall)
	} else {
		for _, rm := range b.rooms {
			b.box(rm.rect(), rm.floor+rm.high, top+slab, b.look.wall)
		}
	}
	if !first {
		b.passageIn()
	}
}

// wall is a piece of wall 2 feet thick along a line of the grid.
func (b *builder) wall(d side, line, from, to, low, high float64, colour underslop.Colour) {
	if d == east {
		b.box(rect{line - 1, from, line + 1, to}, low, high, colour)
	} else {
		b.box(rect{from, line - 1, to, line + 1}, low, high, colour)
	}
}

// passageIn is the way here from the last area, sloping down.
func (b *builder) passageIn() {
	mid := square / 2
	x0, x1 := -passage+1, -1.0
	w := passWide / 2
	drop := b.drop
	solids := []underslop.Solid{
		underslop.RampEast(x0, -w, x1, w, -deep, drop, 0, b.look.floor),
		underslop.Box(x0, -w-2, x1, -w, -deep, drop+16, b.look.wall),
		underslop.Box(x0, w, x1, w+2, -deep, drop+16, b.look.wall),
		underslop.Box(x0, -w-2, x1, w+2, drop+14, drop+16, b.look.wall),
	}
	if b.in == west {
		b.turned(0, mid, 0, solids...)
	} else {
		b.turned(mid, 0, 1, solids...)
	}
	for i := 1; i < 5; i++ { // Lines across the slope, to feel the speed by.
		s := -passage + float64(i)*passage/5
		z := -drop * (s - x1) / (x1 - x0)
		if b.in == west {
			b.mark(s, mid-w, s, mid+w, z, b.line)
		} else {
			b.mark(mid-w, s, mid+w, s, z, b.line)
		}
	}
}

// under is how far a ceiling hangs below the feet of the walls upstairs, so that
// they don't show through it.
const under = .05

// floors lays the floor of every room round its pits and shafts.
func (b *builder) floors() {
	for i, rm := range b.rooms {
		if rm.stairs {
			continue
		}
		low := rm.floor - slab - under
		if rm.storey == b.storeys-1 {
			low = b.base(rm.storey) - deep
		}
		for _, r := range around(rm.rect(), b.holes[i]) {
			b.box(r, low, rm.floor, b.floor)
			b.floorLines(r, rm.floor)
		}
	}
}

// around cuts a floor into rectangles that leave out some holes.
func around(r rect, holes []rect) []rect {
	ys := []float64{r.y0, r.y1}
	for _, h := range holes {
		ys = append(ys, h.y0, h.y1)
	}
	slices.Sort(ys)
	var out []rect
	for i := 1; i < len(ys); i++ {
		if ys[i]-ys[i-1] < .01 {
			continue
		}
		mid, x := (ys[i]+ys[i-1])/2, r.x0
		var across []rect
		for _, h := range holes {
			if h.y0 < mid && h.y1 > mid {
				across = append(across, h)
			}
		}
		slices.SortFunc(across, func(a, b rect) int { return cmp.Compare(a.x0, b.x0) })
		for _, h := range append(across, rect{r.x1, 0, r.x1, 0}) {
			if h.x0-x > .01 {
				out = append(out, rect{x, ys[i-1], h.x0, ys[i]})
			}
			x = h.x1
		}
	}
	return out
}

// floorLines paints the floor, each kind of area its own way: something to
// feel the speed by.
func (b *builder) floorLines(r rect, z float64) {
	every := func(gap float64, x bool) {
		lo, hi := r.y0, r.y1
		if x {
			lo, hi = r.x0, r.x1
		}
		for v := (math.Floor(lo/gap) + 1) * gap; v < hi-.01; v += gap {
			if x {
				b.mark(v, r.y0, v, r.y1, z, b.line)
			} else {
				b.mark(r.x0, v, r.x1, v, z, b.line)
			}
		}
	}
	scratches := func(per, long float64, square bool) {
		for range int(r.wide() * r.far() / per) {
			x, y, a := b.between(r.x0, r.x1), b.between(r.y0, r.y1), b.between(0, 2*math.Pi)
			for range 2 {
				l := b.between(long/2, long)
				nx, ny := max(r.x0, min(r.x1, x+l*math.Cos(a))), max(r.y0, min(r.y1, y+l*math.Sin(a)))
				if math.Hypot(nx-x, ny-y) > .1 {
					b.mark(x, y, nx, ny, z, b.line)
				}
				x, y = nx, ny
				a += b.between(-1, 1)
				if square {
					a += 1
				}
			}
		}
	}
	switch b.kind {
	case Flooded: // Still water, in ripples.
		every(5, false)
	case Frozen: // Long cracks.
		scratches(180, 16, false)
	case Hot: // Short, sharp cracks.
		scratches(90, 7, true)
	case Crackling: // Rails.
		for v := square / 2; v < r.y1; v += square {
			for _, o := range []float64{-2, 2} {
				if v+o > r.y0 && v+o < r.y1 {
					b.mark(r.x0, v+o, r.x1, v+o, z, b.line)
				}
			}
		}
		every(10, true)
	default:
		every(10, true)
		every(10, false)
	}
}
