// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// Overlay draws what's on the player's own side of the picture, after Draw: the
// sword in hand, and the marks at the edges when they're hit. Shield damage is
// blue and cracked like glass; health damage is red and in jagged streaks, so
// they differ in shape as well as colour (docs/plans/mods.md, "The magic
// shooter").
func (r *Renderer) Overlay(p *Fighter) {
	f := r.frame
	if f == nil || f.Width < 2 || f.Height < 2 || p.Health <= 0 {
		return
	}
	w, h := float64(f.Width), float64(f.Height)
	line := func(x0, y0, x1, y1, bright float64, c Colour) {
		// Lines are kept inside the picture along their longer way by stroke.
		r.stroke(x0*h+w/2, y0*h+h/2, x1*h+w/2, y1*h+h/2, bright, bright, c)
	}
	r.sword(p, line)

	wide := w / h / 2 // The picture runs from -wide to wide and -½ to ½.
	for side := range 4 {
		// A place at the edge: how far along it, from -1 to 1, and how far in.
		at := func(along, in float64) (x, y float64) {
			switch side {
			case 0:
				return along * wide * .7, -.5 + in
			case 1:
				return wide - in, along * .42
			case 2:
				return along * wide * .7, .5 - in
			}
			return -wide + in, along * .42
		}
		if left := p.HurtShield[side]; left > 0 {
			b := float64(left) / hurtSteps
			c := Colour{0x60, 0xb0, 0xff}
			var lastX, lastY float64
			for i := range 9 {
				a := -1 + float64(i)/4
				x, y := at(a, .07+.05*jag(i+side*9))
				ex, ey := at(a+.06*jag(i+40), 0)
				line(ex, ey, x, y, b, c)
				if i > 0 {
					line(lastX, lastY, x, y, b, c)
				}
				lastX, lastY = x, y
			}
		}
		if left := p.HurtHealth[side]; left > 0 {
			b := float64(left) / hurtSteps
			c := Colour{0xff, 0x50, 0x50}
			for i := range 8 {
				a := -.9 + float64(i)*.257
				x, y := at(a, 0)
				for k := 1; k <= 3; k++ {
					nx, ny := at(a+.05*jag(i*5+k+side), float64(k)*(.05+.02*jag(i+70)))
					line(x, y, nx, ny, b, c)
					x, y = nx, ny
				}
			}
		}
	}
}

// sword draws the sword: held low, raised as a heavy blow is readied, across the
// view when guarding, and sweeping when it strikes.
func (r *Renderer) sword(p *Fighter, line func(x0, y0, x1, y1, bright float64, c Colour)) {
	if !p.Sword || p.Drinking > 0 {
		if p.Drinking > 0 { // A bottle, tipping up.
			c := Colour{0xff, 0x80, 0x80}
			if p.drink != Slop {
				c = Colour{0x60, 0xb0, 0xff}
			}
			y := .3 - .1*(1-float64(p.Drinking)/StepsPerSecond)
			for _, l := range [][4]float64{{-.05, .2, -.05, 0}, {.05, .2, .05, 0}, {-.05, .2, .05, .2}, {-.05, 0, -.02, -.05}, {.05, 0, .02, -.05}, {-.02, -.05, -.02, -.1}, {.02, -.05, .02, -.1}, {-.02, -.1, .02, -.1}, {-.05, .08, .05, .08}} {
				line(.2+l[0], y+l[1], .2+l[2], y+l[3], 1, c)
			}
		}
		return
	}
	// The hand's place, and which way the blade points: 0 is up, a quarter turn
	// is to the left.
	x, y, lean := .38, .46, .35
	switch {
	case p.Guarding:
		x, y, lean = .27, .3, 1.35
	case p.Held > 0:
		k := min(1, float64(p.Held)/heavySteps)
		x, y, lean = .38+.06*k, .46-.16*k, .35-.75*k
	case p.Swung > 0:
		k := 1 - float64(p.Swung)/swingSteps
		x, y, lean = .42-.5*k, .34+.08*k, -.3+2*k
	}
	sin, cos := math.Sincos(lean)
	at := func(along, across float64) (float64, float64) {
		return x - sin*along + cos*across, y - cos*along - sin*across
	}
	c := Colour{0xe0, 0xe4, 0xd8}
	for _, l := range [][4]float64{{.05, -.014, .4, -.012}, {.05, .014, .4, .012}, {.4, -.012, .45, 0}, {.4, .012, .45, 0},
		{.05, -.05, .05, .05}, {-.05, -.008, .05, -.008}, {-.05, .008, .05, .008}} {
		x0, y0 := at(l[0], l[1])
		x1, y1 := at(l[2], l[3])
		line(x0, y0, x1, y1, .9, c)
	}
	// A ring of the magic in hand, by the hilt.
	ring := p.Magic.Colour()
	for i := range 6 {
		a, b := float64(i)*math.Pi/3, float64(i+1)*math.Pi/3
		line(x+.022*math.Cos(a), y+.022*math.Sin(a), x+.022*math.Cos(b), y+.022*math.Sin(b), 1, ring)
	}
}
