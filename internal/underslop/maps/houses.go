// SPDX-License-Identifier: GPL-3.0-or-later
package maps

import (
	"math"
	"math/rand/v2"

	"github.com/dgang0404/slop-town/internal/underslop"
)

// Era is a way of building houses: a list of plain facts, so that any map maker
// can use these or add its own. Each is told apart by its shape first.
type Era struct {
	Name      string
	Low, High int // How many storeys it has, at the least and the most.
	// Round is how many sides a round house has, all of one storey. Nought is a
	// square house.
	Round int
	// Step is how far each storey stands out past the one below, in feet, or
	// back from it if it's less than nought. Crooked is how far a storey may be
	// shoved to one side.
	Step, Crooked float64
	Roof          Roof
	// Panes are the openings in the back of each storey.
	Panes                    int
	PaneWide, PaneHigh, Sill float64
	Chimneys                 int
	Dress                    Dress
	Wall, Tiles, Pieces      underslop.Colour // The walls, the roof, and what's fixed to them.
}

// Roof is a shape of roof.
type Roof int

const (
	Battlements Roof = iota // Flat, with a toothed wall round it. Flat roofs have stairs to them.
	Steep                   // Two sides to a crooked ridge.
	Hunched                 // Two shoulders and a shallow top.
	Stepped                 // Flat, its front wall rising in steps.
	Slanting                // One long slope with deep eaves.
	Plain                   // Flat, with a low wall and a box on it.
	Dome
	Sheets // Odd sheets, each with a slope of its own.
)

func (r Roof) flat() bool { return r == Battlements || r == Stepped || r == Plain }

// Dress is what's fixed to the front.
type Dress int

const (
	Turrets   Dress = iota
	Beams           // Dark timbers, straight and crossed.
	Bands           // Lines of paler brick.
	Fins            // Tall thin ribs and a fan over the door.
	Sign            // A zigzag and a mast.
	Balconies       // One for each storey above the ground.
	Ports           // Slots in every wall.
	Patches         // Odd pieces nailed on.
)

// Eras are the eras a slop city mixes (docs/plans/arcade-underslop.md).
var Eras = []Era{
	{Name: "old stone", Low: 1, High: 2, Crooked: .3, Roof: Battlements, Panes: 2, PaneWide: 1.6, PaneHigh: 4, Sill: 3, Dress: Turrets,
		Wall: c(0x74, 0x60, 0x90), Tiles: c(0x4c, 0x3c, 0x74), Pieces: c(0x54, 0x4c, 0x66)},
	{Name: "timber-framed", Low: 2, High: 3, Step: .7, Crooked: .5, Roof: Steep, Panes: 2, PaneWide: 3, PaneHigh: 3, Sill: 3.5, Chimneys: 1, Dress: Beams,
		Wall: c(0xa8, 0x90, 0x84), Tiles: c(0x7c, 0x3c, 0x58), Pieces: c(0x3c, 0x26, 0x2c)},
	{Name: "brick terrace", Low: 3, High: 3, Crooked: .3, Roof: Hunched, Panes: 2, PaneWide: 3, PaneHigh: 5, Sill: 2.5, Chimneys: 2, Dress: Bands,
		Wall: c(0x90, 0x40, 0x4c), Tiles: c(0x44, 0x3e, 0x68), Pieces: c(0xa8, 0x84, 0x78)},
	{Name: "twenties", Low: 2, High: 3, Step: -.7, Roof: Stepped, Panes: 3, PaneWide: 2, PaneHigh: 6, Sill: 2, Dress: Fins,
		Wall: c(0x48, 0x74, 0x80), Tiles: c(0x34, 0x54, 0x68), Pieces: c(0xb8, 0x90, 0x48)},
	{Name: "fifties", Low: 1, High: 1, Roof: Slanting, Panes: 1, PaneWide: 14, PaneHigh: 4, Sill: 3, Chimneys: 1, Dress: Sign,
		Wall: c(0x54, 0x90, 0x84), Tiles: c(0xb0, 0x50, 0x60), Pieces: c(0xc0, 0x98, 0x50)},
	{Name: "modern block", Low: 3, High: 4, Roof: Plain, Panes: 3, PaneWide: 4, PaneHigh: 5, Sill: 2, Dress: Balconies,
		Wall: c(0x64, 0x7c, 0xa8), Tiles: c(0x44, 0x58, 0x88), Pieces: c(0x40, 0x5c, 0x94)},
	{Name: "colony pod", Low: 1, High: 1, Round: 10, Roof: Dome, Dress: Ports,
		Wall: c(0x78, 0x9c, 0xb8), Tiles: c(0x54, 0x74, 0xa8), Pieces: c(0xb4, 0x68, 0x40)},
	{Name: "flood salvage", Low: 1, High: 2, Step: .4, Crooked: .9, Roof: Sheets, Panes: 1, PaneWide: 5, PaneHigh: 3, Sill: 3.5, Chimneys: 1, Dress: Patches,
		Wall: c(0x88, 0x5c, 0x3c), Tiles: c(0x64, 0x70, 0x5c), Pieces: c(0x3c, 0x70, 0x70)},
}

// Built is a house: what's solid, and what's only seen.
type Built struct {
	Solids []underslop.Solid
	Trim   []underslop.Fill
}

const (
	houseStorey = 10.0
	houseWall   = 1.0
	doorWide    = 5.0
	doorTall    = 8.0
	steepest    = .95 // The engine takes slopes up to 1.
)

var (
	bone  = c(0xc4, 0xb8, 0x98)
	gloom = c(0x18, 0x10, 0x20)
	ooze  = c(0x8c, 0x44, 0x9c)
)

// House builds one to walk into, standing round 0, 0 with its door to the east.
// Half is half its width, at least 11 feet, and it keeps within 2 feet of that.
// Stairs inside go to each floor, and to the roof if it's flat. Floors and what
// leads up keep the area's own colours.
func House(e *Era, half, z float64, l look, r *rand.Rand) Built {
	h := &houseMaker{Era: e, r: r, z: z, l: l, half: half}
	h.floors = e.Low + r.IntN(e.High-e.Low+1)
	h.top = z + float64(h.floors)*houseStorey
	h.pushX, h.pushY = h.between(-1, 1)*e.Crooked, h.between(-1, 1)*e.Crooked
	if e.Round > 0 {
		h.round()
	} else {
		h.square()
	}
	h.blind()
	h.mouth()
	return h.out
}

type houseMaker struct {
	*Era
	r            *rand.Rand
	l            look
	half, z, top float64
	floors       int
	pushX, pushY float64
	out          Built
}

func (h *houseMaker) between(lo, hi float64) float64 { return lo + (hi-lo)*h.r.Float64() }

// storey is where a storey's middle is and half its width.
func (h *houseMaker) storey(f int) (x, y, half float64) {
	half = h.half - max(0, h.Step)*float64(h.floors-1-f) + min(0, h.Step)*float64(f)
	return h.pushX * float64(f), h.pushY * float64(f), half
}

// doorAt is how far out the front of the ground floor is.
func (h *houseMaker) doorAt() float64 {
	if h.Round > 0 {
		return (h.half-1)*math.Cos(math.Pi/float64(h.Round)) + houseWall/2
	}
	_, _, w := h.storey(0)
	return w
}

func (h *houseMaker) add(s ...underslop.Solid) { h.out.Solids = append(h.out.Solids, s...) }

func (h *houseMaker) box(x0, y0, x1, y1, lo, hi float64, colour underslop.Colour) {
	if x1-x0 > .01 && y1-y0 > .01 && hi-lo > .01 {
		h.add(underslop.Box(x0, y0, x1, y1, lo, hi, colour))
	}
}

func (h *houseMaker) fill(a, b, d underslop.Vec, colour underslop.Colour, light float64) {
	h.out.Trim = append(h.out.Trim, underslop.Fill{A: a, B: b, C: d, Colour: colour, Light: light})
}

func (h *houseMaker) four(a, b, d, e underslop.Vec, colour underslop.Colour, light float64) {
	h.fill(a, b, d, colour, light)
	h.fill(a, d, e, colour, light)
}

func at(x, y, z float64) underslop.Vec { return underslop.Vec{X: x, Y: y, Z: z} }

// front is a flat piece on the front with four corners, each along it and up.
func (h *houseMaker) front(x float64, colour underslop.Colour, light, y0, z0, y1, z1, y2, z2, y3, z3 float64) {
	h.four(at(x, y0, z0), at(x, y1, z1), at(x, y2, z2), at(x, y3, z3), colour, light)
}

func (h *houseMaker) square() {
	const t = houseWall
	const stairWide, stairLong = 4.0, 14.0 // Stairs climb the two side walls in turn.
	// They stay in line all the way up, inside the smallest storey.
	above := float64(h.floors - 1)
	in := h.half - (math.Abs(h.Step)+h.Crooked)*above - t
	for f := range h.floors {
		x, y, w := h.storey(f)
		lo := h.z + float64(f)*houseStorey
		hi := lo + houseStorey
		// wall is one side with holes in it, each from and to along it, and low and
		// high.
		wall := func(x0, x1 float64, holes ...[4]float64) {
			from := y - w
			for _, o := range holes {
				h.box(x0, from, x1, y+o[0], lo, hi, h.Wall)
				h.box(x0, y+o[0], x1, y+o[1], lo, lo+o[2], h.Wall)
				h.box(x0, y+o[0], x1, y+o[1], lo+o[3], hi, h.Wall)
				from = y + o[1]
			}
			h.box(x0, from, x1, y+w, lo, hi, h.Wall)
		}
		if f == 0 {
			wall(x+w-t, x+w, [4]float64{-doorWide / 2, doorWide / 2, 0, doorTall})
		} else {
			wall(x+w-t, x+w, [4]float64{-2, 2, 3, 7})
		}
		var panes [][4]float64
		for i := range h.Panes {
			mid := (float64(i) + .5 - float64(h.Panes)/2) * (2*w - 2) / float64(h.Panes)
			panes = append(panes, [4]float64{mid - h.PaneWide/2, mid + h.PaneWide/2, h.Sill, h.Sill + h.PaneHigh})
		}
		wall(x-w, x-w+t, panes...)
		h.box(x-w+t, y-w, x+w-t, y-w+t, lo, hi, h.Wall)
		h.box(x-w+t, y+w-t, x+w-t, y+w, lo, hi, h.Wall)

		if f+1 == h.floors && !h.Roof.flat() {
			continue
		}
		s0, y0 := -in+3, -in
		if f%2 == 1 {
			y0 = in - stairWide
		}
		y1, hole := y0+stairWide, s0+2.5
		h.add(underslop.RampEast(s0, y0, s0+stairLong, y1, lo, lo, hi, h.l.rise))
		// The floor above, round the head of the stairs.
		h.box(x-w+t, y-w+t, x+w-t, y0, hi-1, hi, h.l.floor)
		h.box(x-w+t, y1, x+w-t, y+w-t, hi-1, hi, h.l.floor)
		h.box(x-w+t, y0, hole, y1, hi-1, hi, h.l.floor)
		h.box(s0+stairLong, y0, x+w-t, y1, hi-1, hi, h.l.floor)
	}
	h.roof()
	h.dress()
}

func (h *houseMaker) roof() {
	const t = houseWall
	x, y, w := h.storey(h.floors - 1)
	top, e := h.top, w+1
	parapet := func(front float64) {
		h.box(x+w-t, y-w, x+w, y+w, top, top+front, h.Wall)
		h.box(x-w, y-w, x-w+t, y+w, top, top+front, h.Wall)
		h.box(x-w+t, y-w, x+w-t, y-w+t, top, top+front, h.Wall)
		h.box(x-w+t, y+w-t, x+w-t, y+w, top, top+front, h.Wall)
	}
	switch h.Roof {
	case Battlements:
		parapet(2)
		for v := -w; v < w-1; v += 4 {
			h.box(x+w-t, y+v, x+w, y+v+2, top+2, top+4, h.Wall)
			h.box(x-w, y+v, x-w+t, y+v+2, top+2, top+4, h.Wall)
		}
	case Stepped:
		parapet(2)
		h.box(x+w-t, y-w*.65, x+w, y+w*.65, top+2, top+4, h.Wall)
		h.box(x+w-t, y-w*.35, x+w, y+w*.35, top+4, top+6.5, h.Pieces)
	case Plain:
		parapet(1.5)
		h.box(x+w-7, y-2.5, x+w-2.5, y+2.5, top, top+6, h.Tiles)
	case Steep:
		ridge := y + h.between(-2, 2)
		high := steepest * (e - math.Abs(ridge-y))
		h.add(underslop.RampNorth(x-e, y-e, x+e, ridge, top, top+.5, top+high, h.Tiles),
			underslop.RampNorth(x-e, ridge, x+e, y+e, top, top+high, top+.5, h.Tiles))
	case Hunched:
		a, b := y-w*h.between(.35, .5), y+w*h.between(.35, .5)
		up := steepest * (e - max(y-a, b-y))
		ridge := (a + b) / 2
		h.add(underslop.RampNorth(x-e, y-e, x+e, a, top, top+.5, top+up, h.Tiles), underslop.RampNorth(x-e, a, x+e, ridge, top, top+up, top+up+2, h.Tiles),
			underslop.RampNorth(x-e, ridge, x+e, b, top, top+up+2, top+up, h.Tiles), underslop.RampNorth(x-e, b, x+e, y+e, top, top+up, top+.5, h.Tiles))
	case Slanting:
		e = w + 1.8
		h.add(underslop.RampEast(x-e, y-e, x+e, y+e, top, top+1, top+7, h.Tiles))
	case Sheets:
		from := y - e
		for i := range 3 {
			to := y - e + 2*e*float64(i+1)/3
			lo, hi := h.between(1, 3), h.between(4, 7)
			if h.r.IntN(2) == 0 {
				lo, hi = hi, lo
			}
			colour := h.Tiles
			if i == 1 {
				colour = h.Pieces
			}
			h.add(underslop.RampEast(x-e, from, x+e, to, top, top+lo, top+hi, colour))
			from = to
		}
	}
}

func (h *houseMaker) dress() {
	const off = .08
	for f := range h.floors {
		first := len(h.out.Trim)
		x, y, w := h.storey(f)
		x += w + off
		lo := h.z + float64(f)*houseStorey
		hi := lo + houseStorey
		strip := func(y0, z0, y1, z1, thick float64) {
			dy, dz := y1-y0, z1-z0
			l := math.Hypot(dy, dz) * 2 / thick
			dy, dz = dy/l, dz/l
			h.front(x, h.Pieces, .85, y+y0-dz, z0+dy, y+y1-dz, z1+dy, y+y1+dz, z1-dy, y+y0+dz, z0-dy)
		}
		switch h.Dress {
		case Beams:
			for _, v := range []float64{-w + .4, -3.4, 3.4, w - .4} {
				strip(v, lo, v, hi, .8)
			}
			strip(-w, hi-.4, w, hi-.4, .8)
			if f > 0 {
				strip(-w, lo+.4, w, lo+.4, .8)
			}
			for _, s := range []float64{-1, 1} {
				strip(s*(w-.8), lo+.8, s*3.8, lo+3.4, .5)
			}
		case Bands:
			for _, v := range []float64{.6, 8.8} {
				if v > doorTall || f > 0 {
					strip(-w, lo+v, w, lo+v, .5)
				} else {
					strip(-w, lo+v, -doorWide/2, lo+v, .5)
					strip(doorWide/2, lo+v, w, lo+v, .5)
				}
			}
		case Fins:
			for _, v := range []float64{-w + .6, -w * .78, w * .78, w - .6} {
				strip(v, lo, v, hi, .5)
			}
		case Balconies:
			if f > 0 {
				h.box(x-off, y-w*.85, x-off+1.4, y+w*.85, lo-.8, lo, h.Tiles)
				h.box(x-off+1.1, y-w*.85, x-off+1.4, y+w*.85, lo, lo+2.4, h.Pieces)
			}
		case Patches:
			for i := range 4 {
				v, u, a, b := h.between(3.5, w-2), h.between(1.5, 8), h.between(1, 2), h.between(.6, 1.4)
				if h.r.IntN(2) == 0 {
					v = -v
				}
				k, colour := h.between(-.6, .6), []underslop.Colour{h.Pieces, h.Tiles, c(0xa0, 0x70, 0x48)}[h.r.IntN(3)]
				h.front(x+.02*float64(i), colour, .9, y+v-a, lo+u-b-k, y+v+a, lo+u-b+k, y+v+a, lo+u+b+k, y+v-a, lo+u+b-k)
			}
		}
		// The two plain sides wear the same.
		cx, cy, _ := h.storey(f)
		for _, t := range h.out.Trim[first:] {
			for _, s := range []float64{-1, 1} {
				turn := func(v underslop.Vec) underslop.Vec { return at(cx-s*(v.Y-cy), cy+s*(v.X-cx), v.Z) }
				h.fill(turn(t.A), turn(t.B), turn(t.C), t.Colour, t.Light)
			}
		}
	}
	x, y, w := h.storey(0)
	switch h.Dress {
	case Turrets:
		for _, s := range []float64{-1, 1} {
			cx, cy := x+w-.9, y+s*(w-.9)
			h.add(underslop.Pillar(cx, cy, 2, 8, h.z, h.top+3.5, h.Pieces))
			h.tube([]underslop.Vec{at(cx, cy, h.top+3.5), at(cx+h.between(-.8, .8), cy+h.between(-.8, .8), h.top+9)}, []float64{2.5, 0}, 8, h.Tiles)
		}
	case Fins: // A fan over the door.
		mid := at(x+w+off+.03, y, h.z+doorTall+.6)
		for i := range 5 {
			a, b := math.Pi*(float64(i)+.1)/5, math.Pi*(float64(i)+.9)/5
			h.fill(mid, at(mid.X, y+3*math.Cos(a), mid.Z+1.4*math.Sin(a)), at(mid.X, y+3*math.Cos(b), mid.Z+1.4*math.Sin(b)), h.Pieces, 1)
		}
	case Sign:
		edge := x + w + 1.9
		for i := range 4 { // A zigzag along the eaves.
			v := y - 8 + 4*float64(i)
			h.front(edge, h.Pieces, 1, v, h.top+6, v+2, h.top+4.4, v+4, h.top+6, v+2, h.top+7)
		}
		h.tube([]underslop.Vec{at(x, y+w-2, h.top+3), at(x+1, y+w-2, h.top+16)}, []float64{.25, .1}, 4, h.Pieces)
	}
	for n := range h.Chimneys {
		h.claw(n)
	}
}

func (h *houseMaker) round() {
	n, rad := h.Round, h.half-1
	corner := func(i int) underslop.Point {
		sin, cos := math.Sincos(2 * math.Pi * (float64(i) + .5) / float64(n))
		return underslop.Point{X: rad * cos, Y: rad * sin}
	}
	for i := range n {
		p, q := corner(i-1), corner(i)
		switch i {
		case 0: // The door.
			h.add(underslop.Wall(p, q, houseWall, h.z+doorTall, h.top, h.Wall))
		case n / 2:
			h.add(underslop.Wall(p, q, houseWall, h.z, h.z+3, h.Wall), underslop.Wall(p, q, houseWall, h.z+7, h.top, h.Wall))
		default:
			h.add(underslop.Wall(p, q, houseWall, h.z, h.top, h.Wall))
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(n))
			// Slots with boards over them.
			h.boarded(func(along, up, out float64) underslop.Vec {
				d := h.doorAt() + out
				return at(d*cos-along*sin, d*sin+along*cos, h.z+up)
			}, h.between(-.5, .5), h.between(4.6, 6), h.between(1, 1.6), h.between(2.6, 4))
		}
	}
	for _, k := range [][3]float64{{0, 2, 1.04}, {2, 4, .9}, {4, 5.5, .68}, {5.5, 6.6, .4}} {
		h.add(underslop.Pillar(0, 0, rad*k[2]+.4, n, h.top+k[0], h.top+k[1], h.Tiles))
	}
	h.tube([]underslop.Vec{at(0, 0, h.top+6.6), at(h.between(-1, 1), 0, h.top+10), at(h.between(-3, 3), 2, h.top+13)}, []float64{.5, .3, .1}, 5, h.Pieces)
}

// tube is a bent pipe through some places, of a width at each.
func (h *houseMaker) tube(path []underslop.Vec, wide []float64, sides int, colour underslop.Colour) {
	ring := func(n, i int) underslop.Vec {
		a, b := path[max(0, n-1)], path[min(len(path)-1, n+1)]
		dx, dy, dz := b.X-a.X, b.Y-a.Y, b.Z-a.Z
		// Two directions square to the way it goes, one of them level.
		ux, uy := 1.0, 0.0
		if l := math.Hypot(dx, dy); l > .01 {
			ux, uy = -dy/l, dx/l
		}
		l := math.Sqrt(dx*dx + dy*dy + dz*dz)
		vx, vy, vz := -uy*dz/l, ux*dz/l, (uy*dx-ux*dy)/l
		s, k := math.Sincos(2 * math.Pi * float64(i) / float64(sides))
		s, k = s*wide[n], k*wide[n]
		p := path[n]
		return at(p.X+ux*k+vx*s, p.Y+uy*k+vy*s, p.Z+vz*s)
	}
	for n := range len(path) - 1 {
		for i := range sides {
			h.four(ring(n, i), ring(n, i+1), ring(n+1, i+1), ring(n+1, i), colour, .7+.25*math.Abs(math.Sin(2*float64(i))))
		}
	}
}

// claw is a chimney bent over like a claw, with three hooked fingers.
func (h *houseMaker) claw(n int) {
	x, y, w := h.storey(h.floors - 1)
	cx, cy := x-w*.45, y+float64(1-2*(n%2))*w*.55
	foot := h.top + 7.5
	h.add(underslop.Pillar(cx, cy, 1.1, 5, h.top+.4, foot, h.Wall)) // Its foot is in the roof, not in the ceiling.
	lean := h.between(1, 2.5)
	path := []underslop.Vec{at(cx, cy, foot), at(cx-.6, cy, foot+3), at(cx+lean*.4, cy, foot+6), at(cx+lean+1.5, cy, foot+7.5)}
	h.tube(path, []float64{1.1, .9, .85, .8}, 6, h.Wall)
	tip := path[3]
	for i := range 3 {
		s := float64(i-1) * 1.1
		h.tube([]underslop.Vec{at(tip.X-.2, tip.Y+s*.5, tip.Z), at(tip.X+1.8, tip.Y+s*1.3, tip.Z+.6), at(tip.X+2.8, tip.Y+s*1.5, tip.Z-1.6)}, []float64{.4, .3, 0}, 4, h.Tiles)
	}
}

// blind gives its bare walls crooked windows, nailed over with odd boards, and
// cracks. The front never has two on a storey, since a pair of them over a
// doorway would make a face.
func (h *houseMaker) blind() {
	if h.Round > 0 {
		return // Its walls have their own.
	}
	for f := range h.floors {
		cx, cy, w := h.storey(f)
		lo := h.z + float64(f)*houseStorey
		for side := range 3 { // East, which is the front, then north and south.
			sin, cos := [3]float64{0, 1, -1}[side], [3]float64{1, 0, 0}[side]
			// at is a place on this wall: how far along it, up it and out from it.
			at := func(along, up, out float64) underslop.Vec {
				d := w + out
				return at(cx+cos*d-sin*along, cy+sin*d+cos*along, lo+up)
			}
			left := float64(1 - 2*h.r.IntN(2))
			if h.r.IntN(4) > 0 {
				h.boarded(at, left*w*h.between(.42, .6), h.between(4.6, 6), h.between(1.8, 2.8), h.between(2.6, 4))
			}
			if h.r.IntN(2) == 0 {
				h.crack(at, -left*w*h.between(.4, .7), h.between(6, 9.4))
			}
		}
	}
}

// boarded is a crooked window with boards across it, no two alike.
func (h *houseMaker) boarded(at func(along, up, out float64) underslop.Vec, along, up, wide, high float64) {
	a, b, lean := wide/2, high/2, h.between(-.4, .4)
	quad := func(out float64, colour underslop.Colour, light float64, k ...float64) {
		h.four(at(along+k[0], up+k[1], out), at(along+k[2], up+k[3], out), at(along+k[4], up+k[5], out), at(along+k[6], up+k[7], out), colour, light)
	}
	quad(.21, h.Pieces, .8, -a-.3, -b-.3, a+.3, -b-.3, a+.3+lean, b+.3, -a-.3+lean, b+.3+lean/2)
	quad(.23, gloom, 1, -a, -b, a, -b, a+lean, b, -a+lean, b+lean/2)
	boards := 2 + h.r.IntN(2)
	for i := range boards {
		mid := -b + high*(float64(i)+h.between(.3, .7))/float64(boards)
		tip, reach := h.between(-.6, .6), a+h.between(.2, .7)
		quad(.25+.02*float64(i), h.Tiles, .95-.1*float64(i%2), -reach, mid-tip-.25, reach, mid+tip-.25, reach, mid+tip+.3, -reach, mid-tip+.3)
	}
}

// crack runs down a wall from a place on it, thinner as it goes.
func (h *houseMaker) crack(at func(along, up, out float64) underslop.Vec, along, up float64) {
	const parts, out = 5, .31
	wide := h.between(.2, .4)
	for i := range parts {
		x, y := along+h.between(-.9, .9), max(.3, up-h.between(.6, 1.5))
		thin := wide * (1 - float64(i+1)/parts)
		h.four(at(along-wide, up, out), at(along+wide, up, out), at(x+thin, y, out), at(x-thin, y, out), gloom, 1)
		along, up = x, y
		if wide = thin; up <= .3 {
			break
		}
	}
}

// mouth is its doorway, with teeth and slop for some.
func (h *houseMaker) mouth() {
	const g = doorWide / 2
	door, head := h.doorAt()+.17, h.z+doorTall
	// Dark lips.
	for _, s := range []float64{-1, 1} {
		h.front(door, gloom, 1, s*(g+.6), h.z, s*g, h.z, s*g, head, s*(g+.6), head-.4)
		h.front(door, gloom, 1, s*(g+.6), head-.4, s*g, head, s*(g-1), head+.6, s*(g+.1), head+.6)
	}
	h.front(door, gloom, 1, -g, head, g, head, g-.4, head+.6, -g+.4, head+.6)
	if h.r.IntN(3) > 0 {
		for v := -g; v < g-.3; {
			to := min(g, v+h.between(.5, 1.1))
			h.fill(at(door+.02, v, head+.1), at(door+.02, to, head+.1), at(door+.02, v+(to-v)*h.between(.2, .8), head-h.between(.6, 1.7)), bone, 1)
			v = to
		}
	}
	if h.r.IntN(3) == 0 {
		return
	}
	// Slop from the eaves, and a pool of it at the step.
	edge, long, middle, eaves := door+.5, 3.0, 0.0, h.top+.3
	if h.Round == 0 {
		x, y, w := h.storey(h.floors - 1)
		long, middle = w, y
		switch {
		case h.Roof.flat():
			edge = x + w + .34
		case h.Roof == Slanting:
			edge = x + w + 1.85
		default:
			edge = x + w + 1.05
		}
	}
	for v := -long; v < long-.5; {
		to := v + h.between(.6, 1.8)
		mid, drip := middle+(v+to)/2, eaves-h.between(1, 4.5)
		h.fill(at(edge, middle+v, eaves), at(edge, mid, eaves), at(edge, mid, drip), ooze, 1)
		h.fill(at(edge, mid, eaves), at(edge, middle+to, eaves), at(edge, mid, drip), ooze, .75)
		v = to + h.between(-.2, .6)
	}
	side, rad := h.between(-1.5, 1.5), h.between(1.2, 1.8)
	spot := func(i int) underslop.Vec {
		sin, cos := math.Sincos(2 * math.Pi * float64(i%9) / 9)
		k := rad * (1 + .25*math.Sin(3*float64(i%9)+side))
		return at(door+.9+.7*k*cos*.6, side+1.6*k*sin, h.z+.06)
	}
	for i := range 9 {
		h.fill(at(door+.9, side, h.z+.06), spot(i), spot(i+1), ooze, 1)
	}
}
