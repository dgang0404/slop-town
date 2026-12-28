// SPDX-License-Identifier: GPL-3.0-or-later
package maps

import (
	"math"
	"slices"

	"github.com/dgang0404/slop-town/internal/underslop"
)

// furnish fills one room: ramps at its doorways, then something in the blocks
// between the lanes.
func (b *builder) furnish(i int) {
	rm := b.rooms[i]
	if rm.stairs {
		b.stairWell(rm)
		return
	}
	// raised notes the sides of the room with a doorway above its floor.
	var raised [4]bool
	for y := rm.y; y < rm.y+rm.h; y++ {
		for x := rm.x; x < rm.x+rm.w; x++ {
			for d := east; d <= south; d++ {
				level, open := b.doors[faceOf(rm.storey, x, y, d)]
				if !open || level <= rm.floor {
					continue
				}
				raised[d] = true
				b.doorRamp(x, y, d, rm.floor, level)
			}
		}
	}

	balcony := side(-1)
	if !b.city && b.storeys == 1 && rm.high >= 20 && rm.w*rm.h >= 2 && b.oneIn(2) {
		balcony = b.balcony(rm, raised)
	}

	// The blocks between the lanes: half ones along the walls, whole ones where
	// four squares meet.
	xs, ys := gaps(float64(rm.x), rm.w), gaps(float64(rm.y), rm.h)
	platforms := map[[2]int]float64{}
	for iy, y := range ys {
		for ix, x := range xs {
			r := rect{x[0], y[0], x[1], y[1]}
			if balcony == south && iy == 0 || balcony == north && iy == len(ys)-1 ||
				balcony == west && ix == 0 || balcony == east && ix == len(xs)-1 {
				continue
			}
			if b.city {
				b.cityBlock(r, rm)
				continue
			}
			if high := b.fill(i, r); high > 0 {
				platforms[[2]int{ix, iy}] = high
			}
		}
	}
	// Bridges between platforms of the same height, over the lanes.
	for iy := range ys {
		for ix := range xs {
			high := platforms[[2]int{ix, iy}]
			if high != bridgeHigh {
				continue
			}
			if ix+1 < len(xs) && platforms[[2]int{ix + 1, iy}] == high {
				b.box(rect{xs[ix][1], ys[iy][1] - 8, xs[ix+1][0], ys[iy][1] - 2}, rm.floor+high-1, rm.floor+high, b.ledge)
			}
			if iy+1 < len(ys) && platforms[[2]int{ix, iy + 1}] == high {
				b.box(rect{xs[ix][1] - 8, ys[iy][1], xs[ix][1] - 2, ys[iy+1][0]}, rm.floor+high-1, rm.floor+high, b.ledge)
			}
		}
	}

	// Low cover where lanes cross. There's always 7 feet or more to pass, and
	// it's low enough to jump. The way in is left clear.
	for y := range rm.h {
		for x := range rm.w {
			if rm.x+x+rm.y+y == 0 && rm.storey == 0 || !b.oneIn(3) {
				continue
			}
			cx, cy := (float64(rm.x+x)+.5)*square, (float64(rm.y+y)+.5)*square
			o := b.between(-2, 2)
			b.turned(cx, cy, b.r.IntN(4), underslop.Box(-3, o-1, 3, o+1, rm.floor, rm.floor+3, b.cover))
		}
	}
}

// gaps lists where the blocks lie along one side of a room.
func gaps(from float64, squares int) [][2]float64 {
	at := from * square
	out := [][2]float64{{at + 1, at + block}}
	for i := 1; i < squares; i++ {
		mid := at + float64(i)*square
		out = append(out, [2]float64{mid - block, mid + block})
	}
	end := at + float64(squares)*square
	return append(out, [2]float64{end - block, end - 1})
}

// doorRamp leads up from a room's floor to a higher doorway: a slope or steps.
func (b *builder) doorRamp(x, y int, d side, floor, level float64) {
	cx, cy := (float64(x)+.5)*square, (float64(y)+.5)*square
	rise := level - floor
	from, to := square/2-1-2*rise, square/2-1
	if b.oneIn(2) {
		b.turned(cx, cy, int(d), underslop.RampEast(from, -lane/2, to, lane/2, floor, floor, level, b.rise))
		return
	}
	for i := range int(rise) {
		s := from + float64(i)*2
		b.turned(cx, cy, int(d), underslop.Box(s, -lane/2, s+2, lane/2, floor, floor+float64(i+1), b.rise))
	}
}

// stairWell is a square with a ramp winding up round an open shaft. You can walk
// up, or jump down the middle and bounce.
func (b *builder) stairWell(rm room) {
	foot, h := rm.floor-storey, square/2
	x, y := (float64(rm.x)+.5)*square, (float64(rm.y)+.5)*square
	const w = 8.0
	in := h - w
	low := foot - slab
	if rm.storey+1 == b.storeys-1 {
		low = foot - deep
	}
	b.turned(x, y, rm.turn,
		underslop.Box(-h, -h, h, h, low, foot, b.floor),
		// Up along the south, east, north and west sides.
		underslop.RampEast(-in, -h, in, -in, foot, foot, foot+6, b.rise),
		underslop.Box(in, -h, h, -in, foot, foot+6, b.rise),
		underslop.RampNorth(in, -in, h, in, foot, foot+6, foot+12, b.rise),
		underslop.Box(in, in, h, h, foot+11, foot+12, b.rise),
		underslop.RampEast(-in, in, in, h, foot+11, foot+18, foot+12, b.rise),
		underslop.Box(-h, in, -in, h, foot+17, foot+18, b.rise),
		underslop.RampNorth(-h, -in, -in, in, foot+17, foot+24, foot+18, b.rise),
		// The floor at the top, along the south and east sides.
		underslop.Box(-h, -h, h, -in, foot+22, foot+24, b.floor),
		underslop.Box(in, -in, h, h, foot+22, foot+24, b.floor),
	)
}

// balcony runs along one long wall of a room, 12 feet up, over any doorways
// there, with a ramp at one end. It needs a wall with no doorway above the
// room's own floor, and says which it took.
func (b *builder) balcony(rm room, raised [4]bool) side {
	d := side(b.r.IntN(4))
	for range 4 {
		long := rm.h
		if d == north || d == south {
			long = rm.w
		}
		if long >= 2 && !raised[d] {
			break
		}
		d = (d + 1) % 4
	}
	r := rm.rect()
	long, half := r.far(), r.wide()/2
	if d == north || d == south {
		long, half = r.wide(), r.far()/2
	}
	if long < 2*square || raised[d] {
		return -1
	}
	const high, wide = 12.0, 8.0
	x, y := r.mid()
	// Drawn as the east wall, then turned.
	z, h := rm.floor, long/2
	solids := []underslop.Solid{
		underslop.RampNorth(half-1-wide, -h+1, half-1, -h+block, z, z, z+high, b.rise),
		underslop.Box(half-1-wide, -h+block, half-1, h-1, z+high-1, z+high, b.ledge),
	}
	for s := square; s < long; s += square {
		solids = append(solids, underslop.Pillar(half-wide, -h+s, 1, 6, z, z+high-1, b.post))
	}
	b.turned(x, y, int(d), solids...)
	return d
}

const bridgeHigh = 10.0 // Platforms this high can have bridges between them.

// fill puts something in a block. It gives the height of a platform, if that's
// what it was, to build bridges from.
func (b *builder) fill(i int, r rect) float64 {
	rm := b.rooms[i]
	z := rm.floor
	big := r.wide() > 20 && r.far() > 20
	roof := z + rm.high
	pit := func() {
		if rm.storey < b.storeys-1 {
			b.shaft(i, r)
			return
		}
		b.pit(i, r.in(.5))
	}
	draw := func(weights ...int) int {
		sum := 0
		for _, w := range weights {
			sum += w
		}
		n := b.r.IntN(sum)
		for k, w := range weights {
			if n < w {
				return k
			}
			n -= w
		}
		return 0
	}
	if b.storeys > 1 { // Caves.
		sides := 7
		if b.kind == Frozen {
			sides = 5
		}
		for _, h := range b.under[rm.storey] {
			if h.x0 < r.x1 && h.x1 > r.x0 && h.y0 < r.y1 && h.y1 > r.y0 {
				b.terrace(r, sides, z)
				return 0
			}
		}
		deeper := 2
		if b.kind == Foggy {
			deeper = 5
		}
		switch draw(4, 4, deeper, 2, 1) {
		case 0:
			b.rock(r, sides, z, roof)
		case 1:
			b.terrace(r, sides, z)
		case 2:
			pit()
		case 3:
			b.shards(r, z, roof)
		}
		return 0
	}
	weights := [6]int{3, 3, 3, 3, 2, 1} // Pillars, crates, low walls, platform, pit, nothing.
	switch b.kind {
	case Flooded:
		weights[4] = 7
	case Foggy:
		weights[4] = 5
	case Crackling:
		weights[1] = 6
	case Frozen:
		weights[0] = 6
	}
	if big {
		weights[3] += 3
	}
	switch draw(weights[:]...) {
	case 0:
		b.pillars(r, z, roof)
	case 1:
		b.crates(r, z)
	case 2:
		b.lowWalls(r, z)
	case 3:
		return b.platform(r, z)
	case 4:
		pit()
	}
	return 0
}

func (b *builder) pillars(r rect, z, roof float64) {
	sides := [kinds]int{Hot: 8, Flooded: 6, Frozen: 5, Crackling: 4, Foggy: 10, City: 8}[b.kind]
	thick := b.between(1.2, 2.5)
	for _, x := range spread(r.x0, r.x1) {
		for _, y := range spread(r.y0, r.y1) {
			b.add(underslop.Pillar(x, y, thick, sides, z, roof, b.post))
		}
	}
}

// spread is one place in the middle of a short side, or two along a long one.
func spread(from, to float64) []float64 {
	if to-from < 20 {
		return []float64{(from + to) / 2}
	}
	return []float64{from + (to-from)/4, to - (to-from)/4}
}

// crates are boxes to hide behind. All can be climbed: each is 3 feet high, or
// 6 with one of 3 beside it.
func (b *builder) crates(r rect, z float64) {
	for _, x := range spread(r.x0, r.x1) {
		for _, y := range spread(r.y0, r.y1) {
			w := b.between(1.7, 2.8)
			b.box(rect{x - w, y - w, x + w, y + w}, z, z+3, b.cover)
			if b.oneIn(2) {
				q := b.r.IntN(4)
				s := underslop.Box(w, -w, w+3, w, z, z+6, b.cover)
				b.turned(x, y, q, s)
			}
		}
	}
}

// lowWalls are bunkers: a bent wall to crouch behind, and sometimes a tall one.
func (b *builder) lowWalls(r rect, z float64) {
	x, y := r.mid()
	h := min(r.wide(), r.far())/2 - 1
	q := b.r.IntN(4)
	b.turned(x, y, q, underslop.Box(-h, -h, h, -h+1.5, z, z+3.5, b.cover),
		underslop.Box(-h, -h+1.5, -h+1.5, h*.4, z, z+3.5, b.cover))
	if b.oneIn(2) {
		b.turned(x, y, q, underslop.Box(h-1.5, -h+5, h, h, z, z+8, b.cover))
	}
}

// facing picks which way to turn a block so that a ramp along its long south
// side, starting at the west end, has lanes and not walls beside both. A ramp
// up to a doorway can stand in a lane by the wall, so a ramp anywhere else could
// be shut in. It gives the block's size as seen after turning.
func (b *builder) facing(r rect) (long, wide float64, quarters int) {
	wall := func(v float64) bool { // Blocks stop a foot or so short of a wall.
		v = math.Mod(v, square)
		return v < 3 || v > square-3
	}
	x0, x1, y0, y1 := !wall(r.x0), !wall(r.x1), !wall(r.y0), !wall(r.y1)
	good := [4]bool{x0 && y0, y0 && x1, x1 && y1, y1 && x0}
	from := b.r.IntN(4)
	for i := range 4 {
		q := (from + i) % 4
		long, wide = r.wide(), r.far()
		if q%2 == 1 {
			long, wide = wide, long
		}
		if good[q] && long >= wide-.01 {
			return long, wide, q
		}
	}
	return r.wide(), r.far(), 0
}

// platform is a raised floor with its own ramp or steps.
func (b *builder) platform(r rect, z float64) float64 {
	big := r.wide() > 20 && r.far() > 20
	high := 4 + float64(b.r.IntN(3))
	if big {
		high = bridgeHigh
	}
	long, wide, q := b.facing(r)
	if big {
		q = 0 // Bridges count on it.
	}
	run, strip := high*1.4, 5.0
	run = min(run, long-3)
	x, y := r.mid()
	x0, x1, y0, y1 := -long/2, long/2, -wide/2, wide/2
	var solids []underslop.Solid
	if b.oneIn(2) {
		solids = append(solids, underslop.RampEast(x0, y0, x0+run, y0+strip, z, z, z+high, b.rise))
	} else {
		n := int(high)
		for i := range n {
			s := run / float64(n)
			solids = append(solids, underslop.Box(x0+float64(i)*s, y0, x0+float64(i+1)*s, y0+strip, z, z+float64(i+1), b.rise))
		}
	}
	bottom := z
	if big {
		bottom = z + high - 1 // Open underneath.
		for _, p := range [][2]float64{{x0 + 1, y1 - 1}, {x1 - 1, y1 - 1}, {x1 - 1, y0 + 1}, {x0 + 1, y0 + strip + 1}} {
			solids = append(solids, underslop.Pillar(p[0], p[1], .9, 6, z, bottom, b.post))
		}
	}
	solids = append(solids, underslop.Box(x0+run, y0, x1, y0+strip, bottom, z+high, b.ledge),
		underslop.Box(x0, y0+strip, x1, y1, bottom, z+high, b.ledge))
	b.turned(x, y, q, solids...)
	return high
}

// pit is a sunken floor with a ramp out.
func (b *builder) pit(i int, r rect) {
	z := b.rooms[i].floor
	bottom := z - pitDeep
	b.holes[i] = append(b.holes[i], r)
	low := b.base(b.rooms[i].storey) - deep
	b.box(r, low, bottom, b.floor)
	b.floorLines(r, bottom)
	long, wide, q := b.facing(r)
	x, y := r.mid()
	b.turned(x, y, q, underslop.RampEast(-long/2, -wide/2, -long/2+11, -wide/2+5, bottom, z, bottom, b.rise))
}

// shaft is a hole through to the cave below: a quick way down.
func (b *builder) shaft(i int, r rect) {
	x, y := r.mid()
	w := min(r.wide(), r.far())/2 - 1
	hole := rect{x - w, y - w, x + w, y + w}
	b.holes[i] = append(b.holes[i], hole)
	b.under[b.rooms[i].storey+1] = append(b.under[b.rooms[i].storey+1], hole)
}

// ring is a rough shape with some corners, all on one circle so that it bulges
// outward everywhere.
func (b *builder) ring(x, y, radius float64, sides int, bottom, top float64, c underslop.Colour) underslop.Solid {
	s := underslop.Solid{Bottom: bottom, Top: top, Colour: c}
	turn := b.between(0, 2*math.Pi)
	for i := range sides {
		a := turn + (float64(i)+b.between(-.3, .3))*2*math.Pi/float64(sides)
		s.Corners = append(s.Corners, underslop.Point{X: x + radius*math.Cos(a), Y: y + radius*math.Sin(a)})
	}
	return s
}

// rock is a great lump from floor to roof that makes a cave's walls crooked.
func (b *builder) rock(r rect, sides int, z, roof float64) {
	x, y := r.mid()
	b.add(b.ring(x, y, min(r.wide(), r.far())/2*b.between(.7, .98), sides, z, roof, b.look.wall))
}

// terrace is a mound in steps of 3 feet, to climb and look out from.
func (b *builder) terrace(r rect, sides int, z float64) {
	x, y := r.mid()
	size := min(r.wide(), r.far()) / 2
	steps := 1 + b.r.IntN(3)
	for k := range steps {
		n := float64(k)
		b.add(b.ring(x, y, size*(1-n*.3), sides, z+n*3, z+n*3+3, b.ledge))
	}
}

// shards stand on the floor and hang from the roof, with room between for
// someone who bounces up there.
func (b *builder) shards(r rect, z, roof float64) {
	for _, x := range spread(r.x0, r.x1) {
		for _, y := range spread(r.y0, r.y1) {
			b.add(b.ring(x, y, b.between(1.2, 2.4), 3+b.r.IntN(3), z, z+b.between(3, 9), b.post))
			b.add(b.ring(x+b.between(-3, 3), y+b.between(-3, 3), b.between(1, 2), 3+b.r.IntN(3), roof-b.between(3, 6), roof, b.post))
		}
	}
}

// cityBlock is one plot of a slop city: a building to go into, a square, or, by
// the cavern's wall, rubble and steps.
func (b *builder) cityBlock(r rect, rm room) {
	z := rm.floor
	if min(r.wide(), r.far()) < 20 {
		switch b.r.IntN(5) {
		case 0:
			b.crates(r, z)
		case 1:
			b.lowWalls(r, z)
		case 2:
			b.pillars(r, z, z+rm.high)
		case 3:
			b.platform(r, z)
		}
		return
	}
	x, y := r.mid()
	if b.oneIn(6) { // A square with a slop vat.
		b.add(underslop.Pillar(x, y, 9, 12, z, z+1, b.ledge), underslop.Pillar(x, y, 5, 12, z+1, z+4, b.post))
		return
	}
	b.house(r.in(2), z, b.r.IntN(4), 1+b.r.IntN(3), b.era())
}

// era is what a slop city was built like. One city keeps to one.
func (b *builder) era() houseStyle {
	if b.style == nil {
		s := houseStyle(b.r.IntN(int(houseStyles)))
		b.style = &s
	}
	return *b.style
}

type houseStyle int

const (
	flatRoofs houseStyle = iota // Square blocks, with a way up to the roof.
	gables                      // Pitched roofs.
	leanTos                     // Roofs all sloping one way.
	houseStyles
)

const (
	houseStorey = 10.0
	houseWall   = 1.0
)

// house is a building to walk into, with stairs inside to each floor, and to
// the roof if it's flat. The front is turned by quarters, 0 being east.
func (b *builder) house(r rect, z float64, front, floors int, style houseStyle) {
	x, y := r.mid()
	h := min(r.wide(), r.far()) / 2
	b.turned(x, y, front, houseSolids(h, z, floors, style, b.look)...)
}

func houseSolids(h, z float64, floors int, style houseStyle, l look) []underslop.Solid {
	var out []underslop.Solid
	box := func(x0, y0, x1, y1, lo, hi float64, c underslop.Colour) {
		if x1-x0 > .01 && y1-y0 > .01 && hi-lo > .01 {
			out = append(out, underslop.Box(x0, y0, x1, y1, lo, hi, c))
		}
	}
	const t = houseWall
	// Stairs climb the two side walls in turn, 4 feet wide and 14 long.
	const stairWide, stairLong = 4.0, 14.0
	for f := range floors {
		lo := z + float64(f)*houseStorey
		hi := lo + houseStorey
		// The front has a door on the ground floor and a window above; the back
		// has windows. The sides are plain, for the stairs.
		gap, sill, head := 2.0, 3.0, 7.0
		if f == 0 {
			gap, sill, head = 2.5, 0, 8
		}
		box(h-t, -h, h, -gap, lo, hi, l.wall)
		box(h-t, gap, h, h, lo, hi, l.wall)
		box(h-t, -gap, h, gap, lo, lo+sill, l.wall)
		box(h-t, -gap, h, gap, lo+head, hi, l.wall)
		box(-h, -h, -h+t, -2, lo, hi, l.wall)
		box(-h, 2, -h+t, h, lo, hi, l.wall)
		box(-h, -2, -h+t, 2, lo, lo+3, l.wall)
		box(-h, -2, -h+t, 2, lo+7, hi, l.wall)
		box(-h+t, -h, h-t, -h+t, lo, hi, l.wall)
		box(-h+t, h-t, h-t, h, lo, hi, l.wall)

		up := f+1 < floors || style == flatRoofs
		s0 := -h + t + 3.0 // Where the stairs begin.
		y0 := -h + t
		if f%2 == 1 {
			y0 = h - t - stairWide
		}
		if up {
			out = append(out, underslop.RampEast(s0, y0, s0+stairLong, y0+stairWide, lo, lo, hi, l.rise))
			// The floor above, round the head of the stairs.
			y1 := y0 + stairWide
			hole := s0 + 2.5
			box(-h+t, -h+t, h-t, y0, hi-1, hi, l.floor)
			box(-h+t, y1, h-t, h-t, hi-1, hi, l.floor)
			box(-h+t, y0, hole, y1, hi-1, hi, l.floor)
			box(s0+stairLong, y0, h-t, y1, hi-1, hi, l.floor)
		}
	}
	top := z + float64(floors)*houseStorey
	switch style {
	case flatRoofs: // A low wall round the roof.
		for q := range 4 {
			s := underslop.Box(h-t, -h, h, h, top, top+2, l.wall)
			if q%2 == 1 {
				s = underslop.Box(-h+t, h-t, h-t, h, top, top+2, l.wall)
			}
			if q >= 2 {
				for i := range s.Corners {
					s.Corners[i].X, s.Corners[i].Y = -s.Corners[i].X, -s.Corners[i].Y
				}
			}
			out = append(out, s)
		}
	case gables:
		out = append(out, underslop.RampNorth(-h-1, -h-1, h+1, 0, top, top+.5, top+.5+(h+1)*.7, l.post),
			underslop.RampNorth(-h-1, 0, h+1, h+1, top, top+.5+(h+1)*.7, top+.5, l.post))
	case leanTos:
		out = append(out, underslop.RampEast(-h-1, -h-1, h+1, h+1, top, top+8, top+1, l.post))
	}
	return slices.Clip(out)
}
