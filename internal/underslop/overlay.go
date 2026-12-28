// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// front makes the flat shapes drawn over the picture. The picture runs from
// -wide to wide across and from -½ at its top to ½.
type front struct {
	mesh
	wide float64
}

// Front draws what's on the player's own side of the picture: the weapon in
// hand, and the marks at the edges when they're hit. Shield damage is blue and
// cracked like glass; health damage is red and in jagged streaks, so they differ
// in shape as well as colour (docs/plans/mods.md, "The magic shooter"). Aspect
// is the picture's width over its height. The places are in the picture: X and Y
// from -1 to 1, the right and the top the most. Calm leaves out what's there
// only for the feeling of speed.
func (p *Fighter) Front(out []Dot, steps int64, aspect float64, calm bool) []Dot {
	f := front{mesh{out: out}, aspect / 2}
	if p.Health <= 0 {
		return out
	}
	if !calm {
		f.streaks(p, steps)
	}
	if p.Drinking > 0 {
		f.bottle(p)
	} else {
		f.weapon(p)
	}
	for side := range 4 {
		// A place at the edge: how far along it, from -1 to 1, and how far in.
		at := func(along, in float64) Point {
			switch side {
			case 0:
				return Point{along * f.wide * .7, -.5 + in}
			case 1:
				return Point{f.wide - in, along * .42}
			case 2:
				return Point{along * f.wide * .7, .5 - in}
			}
			return Point{-f.wide + in, along * .42}
		}
		if left := p.HurtShield[side]; left > 0 {
			b := float64(left) / hurtSteps
			for i := range 8 { // Splinters with their points inward.
				a := -1 + float64(i)/4
				from, to, tip := at(a, 0), at(a+.24, 0), at(a+.12+.06*jag(i+40), .09+.05*jag(i+side*9))
				mid := at(a+.12, 0)
				f.shape(Colour{0x60, 0xb0, 0xff}, b*.85, from, mid, tip)
				f.shape(Colour{0xb0, 0xdc, 0xff}, b*.85, mid, to, tip)
			}
		}
		if left := p.HurtHealth[side]; left > 0 {
			b := float64(left) / hurtSteps
			for i := range 8 { // Jagged streaks.
				a := -.9 + float64(i)*.257
				from := at(a, 0)
				for k := 1; k <= 3; k++ {
					to := at(a+.05*jag(i*5+k+side), float64(k)*(.05+.02*jag(i+70)))
					f.line(from, to, .014-.003*float64(k), Colour{0xff, 0x40, 0x40}, b)
					from = to
				}
			}
		}
	}
	return f.out
}

// shape fills a shape that bulges outward at every corner.
func (f *front) shape(c Colour, solid float64, corners ...Point) {
	at := func(q Point) Vec { return Vec{q.X / f.wide, -2 * q.Y, 0} }
	for i := 2; i < len(corners); i++ {
		f.triangle(at(corners[0]), at(corners[i-1]), at(corners[i]), c, solid)
	}
}

// edged is the dark edge round a shape, drawn before it.
func (f *front) edged(corners []Point) {
	const by = .005
	for i, a := range corners {
		b := corners[(i+1)%len(corners)]
		f.line(a, b, 2*by, rim, 1)
		f.shape(rim, 1, Point{a.X - by, a.Y}, Point{a.X, a.Y - by}, Point{a.X + by, a.Y}, Point{a.X, a.Y + by})
	}
}

func (f *front) line(a, b Point, thick float64, c Colour, solid float64) {
	dx, dy := b.X-a.X, b.Y-a.Y
	l := math.Hypot(dx, dy)
	if l < 1e-9 {
		return
	}
	dx, dy = dx/l*thick/2, dy/l*thick/2
	f.shape(c, solid, Point{a.X - dy, a.Y + dx}, Point{b.X - dy, b.Y + dx}, Point{b.X + dy, b.Y - dx}, Point{a.X + dy, a.Y - dx})
}

// bottle draws a potion tipping up as it's drunk.
func (f *front) bottle(p *Fighter) {
	c := Colour{0xff, 0x70, 0x70}
	if p.drink != Slop {
		c = Colour{0x60, 0xb0, 0xff}
	}
	left := float64(p.Drinking) / StepsPerSecond
	y := .3 - .1*(1-left)
	box := func(x0, y0, x1, y1 float64) []Point {
		return []Point{{.2 + x0, y + y0}, {.2 + x1, y + y0}, {.2 + x1, y + y1}, {.2 + x0, y + y1}}
	}
	glass, neck := box(-.06, 0, .06, .2), box(-.02, -.1, .02, 0)
	f.edged(glass)
	f.edged(neck)
	f.shape(Colour{0xd8, 0xe8, 0xe8}, 1, glass...)
	f.shape(Colour{0xd8, 0xe8, 0xe8}, 1, neck...)
	f.shape(c, 1, box(-.05, .19-.17*max(0, min(1, left)), .05, .19)...)
	f.shape(wood, 1, box(-.024, -.12, .024, -.09)...)
}
