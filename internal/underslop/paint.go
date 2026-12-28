// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"slices"
)

// Everything seen is filled with flat colour and hardly any lines
// (docs/plans/arcade-underslop.md). This makes the coloured triangles for it, as
// plain numbers. Whoever shows the picture hands them to the graphics chip: the
// page does it in web/underslop.js. The rules of the game never look in here.
// All the numbers are ours.
const (
	// DrawDistance is how far off slops are drawn, in feet.
	DrawDistance = 300.0
	viewHeight   = 62.0  // How much is seen from top to bottom, in degrees.
	widest       = 26.0  // And how much more at the most fire's speed gives.
	nearest      = 0.15  // Closer than this to the eye isn't drawn, in feet.
	furthest     = 900.0 // Nor further than this.

	paintWide = 0.3  // How wide a painted line on the floor is, in feet.
	paintUp   = 0.04 // And how far it's lifted off the floor, so that it shows.
	lineWide  = 0.05 // How wide a loose line is, in feet, and more the further off:
	lineMore  = 0.004
	rimWide   = 0.04 // The dark rim round a slop, the same way.
	rimMore   = 0.002

	// MostHomes is how many groups of slops colour the places round them at once.
	MostHomes = 8
	homeReach = 26.0 // How far round them, in feet, and more for each grade.
	homeMore  = 4.0

	quietHue  = .9   // How much of its colour a map keeps.
	quietFrom = 85.0 // Lighter than this, out of 255, it's held back,
	quietMore = .3   // to this much of what's over.
	homeLight = .8   // How light the slops' colour is on the places round them.
)

// ground is the colour behind everything if a map gives none: a green like the
// town page's. rim is what goes round slops and what's in the hand.
var (
	ground = Colour{0x1e, 0x40, 0x38}
	rim    = Colour{0x0c, 0x0e, 0x12}
)

// Camera is where a picture is seen from.
type Camera struct {
	Eye        Vec
	Face, Tilt Turn
	// Wide is how much wider than usual the view is, from 0 to 1.
	Wide float64
}

// Matrix takes places measured from the eye to the picture, as graphics chips
// want it: four columns of four. Aspect is the picture's width over its height.
func (c Camera) Matrix(aspect float64) [16]float32 {
	sf, cf := c.Face.sincos()
	st, ct := c.Tilt.sincos()
	right, up, ahead := Vec{cf, -sf, 0}, Vec{-sf * st, -cf * st, ct}, Vec{sf * ct, cf * ct, st}
	tall := 1 / math.Tan((viewHeight+widest*c.Wide)*math.Pi/360)
	wide := tall / aspect
	a, b := (furthest+nearest)/(furthest-nearest), -2*furthest*nearest/(furthest-nearest)
	var m [16]float32
	for i, v := range [3][3]float64{{right.X, up.X, ahead.X}, {right.Y, up.Y, ahead.Y}, {right.Z, up.Z, ahead.Z}} {
		m[i*4], m[i*4+1], m[i*4+2], m[i*4+3] = float32(v[0]*wide), float32(v[1]*tall), float32(v[2]*a), float32(v[2])
	}
	m[14] = float32(b)
	return m
}

// Dot is a corner of a triangle. Three together make one, going round
// anticlockwise as it's seen. Light is how bright the colour is there, or, for
// what's drawn over the picture, how solid.
type Dot struct {
	X, Y, Z        float32
	R, G, B, Light uint8
}

// mesh is triangles being made. Places are measured from its origin.
type mesh struct {
	origin Vec
	out    []Dot
}

func (m *mesh) dot(v Vec, c Colour, light float64) {
	m.out = append(m.out, Dot{float32(v.X - m.origin.X), float32(v.Y - m.origin.Y), float32(v.Z - m.origin.Z), c.R, c.G, c.B, uint8(max(0, min(1, light)) * 255)})
}

func (m *mesh) triangle(a, b, c Vec, colour Colour, light float64) {
	m.dot(a, colour, light)
	m.dot(b, colour, light)
	m.dot(c, colour, light)
}

// both is a triangle seen from either side.
func (m *mesh) both(a, b, c Vec, colour Colour, light float64) {
	m.triangle(a, b, c, colour, light)
	m.triangle(a, c, b, colour, light)
}

// facing is how bright a face is by which way it points, so that shapes read
// without any lines: tops the brightest, undersides the darkest, and no two
// sides of a corner the same.
func facing(n Vec) float64 {
	if n.Z > .3 {
		return .8 + .2*n.Z - .1*math.Abs(n.X) - .05*n.Y
	}
	if n.Z < -.3 {
		return .58
	}
	return .82 + .13*n.X - .07*n.Y
}

// solid fills a shape's faces.
func (m *mesh) solid(s *shape) {
	n := len(s.low)
	for i := range n {
		j := (i + 1) % n
		light := facing(s.planes[i].n)
		a, b, c, d := s.low[i], s.low[j], s.high[j], s.high[i]
		foot := light * .9 // A little darker at the foot, so that tall walls show their height.
		m.dot(a, s.colour, foot)
		m.dot(b, s.colour, foot)
		m.dot(c, s.colour, light)
		m.dot(a, s.colour, foot)
		m.dot(c, s.colour, light)
		m.dot(d, s.colour, light)
	}
	top, under := facing(s.planes[n].n), facing(s.planes[n+1].n)
	for i := 2; i < n; i++ {
		m.triangle(s.high[0], s.high[i-1], s.high[i], s.colour, top)
		m.triangle(s.low[0], s.low[i], s.low[i-1], s.colour, under)
	}
}

// rim is a dark shape a little bigger than a solid, of which only the far faces
// are drawn, so that it shows as a dark edge round it.
func (m *mesh) rim(s *shape, by float64) {
	n := len(s.low)
	mid := Vec{}
	for _, v := range s.low {
		mid = mid.add(v.scale(1 / float64(n)))
	}
	out := func(v Vec, up float64) Vec {
		d := Vec{v.X - mid.X, v.Y - mid.Y, 0}
		if l := d.length(); l > 0 {
			v = v.add(d.scale(by / l))
		}
		v.Z += up
		return v
	}
	for i := range n {
		j := (i + 1) % n
		a, b, c, d := out(s.low[i], -by), out(s.low[j], -by), out(s.high[j], by), out(s.high[i], by)
		m.triangle(a, c, b, rim, 1)
		m.triangle(a, d, c, rim, 1)
		if i >= 2 {
			m.triangle(out(s.high[0], by), out(s.high[i], by), out(s.high[i-1], by), rim, 1)
			m.triangle(out(s.low[0], -by), out(s.low[i-1], -by), out(s.low[i], -by), rim, 1)
		}
	}
}

// painted is a line on a floor or wall, as a strip lying on it.
func (m *mesh) painted(k Mark) {
	d := k.To.sub(k.From)
	side := Vec{d.Y, -d.X, 0}
	up := Vec{0, 0, paintUp}
	if l := side.length(); l < .01 {
		side = Vec{paintWide / 2, 0, 0}
	} else {
		side = side.scale(paintWide / 2 / l)
	}
	a, b := k.From.add(up), k.To.add(up)
	m.both(a.add(side), b.add(side), b.sub(side), k.Colour, 1)
	m.both(a.add(side), b.sub(side), a.sub(side), k.Colour, 1)
}

// loose is a line in the air, as a strip that always faces the eye.
func (m *mesh) loose(k Mark) {
	d, to := k.To.sub(k.From), k.From.sub(m.origin)
	side := Vec{d.Y*to.Z - d.Z*to.Y, d.Z*to.X - d.X*to.Z, d.X*to.Y - d.Y*to.X}
	l := side.length()
	if l < 1e-9 {
		return
	}
	side = side.scale(1 / l)
	a := side.scale(lineWide/2 + lineMore/2*to.length())
	b := side.scale(lineWide/2 + lineMore/2*k.To.sub(m.origin).length())
	m.both(k.From.add(a), k.To.add(b), k.To.sub(b), k.Colour, 1)
	m.both(k.From.add(a), k.To.sub(b), k.From.sub(a), k.Colour, 1)
}

// Origin is where the places in a world's Paint are measured from.
func (w *World) Origin() Vec { return Vec{(w.x0 + w.x1) / 2, (w.y0 + w.y1) / 2, w.lowest} }

// soften gives a colour as a map shows it: full, but softer than any slop's, so that
// slops always stand out.
func soften(c Colour) Colour {
	grey := .3*float64(c.R) + .59*float64(c.G) + .11*float64(c.B)
	light := 1.0
	if grey > quietFrom {
		light = (quietFrom + (grey-quietFrom)*quietMore) / grey
	}
	soft := func(v uint8) uint8 { return uint8(max(0, min(255, (grey+(float64(v)-grey)*quietHue)*light))) }
	return Colour{soft(c.R), soft(c.G), soft(c.B)}
}

// Paint is the whole of a map in triangles, which never change.
func (w *World) Paint() []Dot {
	m := mesh{origin: w.Origin()}
	count := len(w.Map.Marks)*12 + len(w.Map.Trim)*6
	for i := range w.shapes {
		count += len(w.shapes[i].low)*12 - 12
	}
	m.out = make([]Dot, 0, count)
	for i := range w.shapes {
		m.solid(&w.shapes[i])
	}
	for _, k := range w.Map.Marks {
		m.painted(k)
	}
	for _, f := range w.Map.Trim {
		m.both(f.A, f.B, f.C, f.Colour, f.Light)
	}
	for i := range m.out {
		d := &m.out[i]
		c := soften(Colour{d.R, d.G, d.B})
		d.R, d.G, d.B = c.R, c.G, c.B
	}
	return m.out
}

// Air is the colour that far things fade towards.
func (w *World) Air() Colour {
	if w.Map.Air == (Colour{}) {
		return ground
	}
	return w.Map.Air
}

// Paint is everything that moves about, in triangles measured from the eye. It
// goes on the end of the list given, to save making a new one each time.
func (s *Scene) Paint(out []Dot, eye Vec) []Dot {
	m := mesh{origin: eye, out: out}
	for i := range s.Solids {
		tidy, err := s.Solids[i].tidy()
		if err != nil {
			continue // Too thin to see.
		}
		sh := makeShape(&tidy)
		m.rim(&sh, rimWide+rimMore*sh.low[0].sub(eye).length())
		m.solid(&sh)
	}
	for _, f := range s.Fills {
		m.both(f.A, f.B, f.C, f.Colour, f.Light)
	}
	for _, k := range s.Lines {
		m.loose(k)
	}
	return m.out
}

// Home is where a group of slops lives. The places round it take on the colour
// of their magic, for as long as any of them is left.
type Home struct {
	At     Vec
	Reach  float64
	Colour Colour
}

// Homes lists the nearest homes to a place.
func (g *Game) Homes(out []Home, eye Vec) []Home {
	type group struct {
		area, number int
		magic        Magic
	}
	var seen []group
	out = out[:0]
	for i := range g.Creatures {
		c := &g.Creatures[i]
		k := group{c.Home, c.Group, c.Magic}
		if c.Health <= 0 || slices.Contains(seen, k) {
			continue
		}
		seen = append(seen, k)
		out = append(out, Home{c.post, homeReach + homeMore*float64(Breeds[c.Breed].Grade), homeColour(c.Magic)})
	}
	slices.SortStableFunc(out, func(a, b Home) int {
		return cmpFloat(a.At.sub(eye).length()-a.Reach, b.At.sub(eye).length()-b.Reach)
	})
	return out[:min(len(out), MostHomes)]
}

// homeColour is what a kind of magic turns the places round its slops.
func homeColour(m Magic) Colour {
	c := soften(m.Colour())
	return Colour{uint8(float64(c.R) * homeLight), uint8(float64(c.G) * homeLight), uint8(float64(c.B) * homeLight)}
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
