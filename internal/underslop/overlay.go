// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

// Overlay draws what's on the player's own side of the picture, after Draw: the
// weapon in hand, and the marks at the edges when they're hit. Shield damage is
// blue and cracked like glass; health damage is red and in jagged streaks, so
// they differ in shape as well as colour (docs/plans/mods.md, "The magic
// shooter").
func (r *Renderer) Overlay(p *Fighter, steps int64) {
	f := r.frame
	if f == nil || f.Width < 2 || f.Height < 2 || p.Health <= 0 {
		return
	}
	w, h := float64(f.Width), float64(f.Height)
	line := func(x0, y0, x1, y1, bright float64, c Colour) {
		// Lines are kept inside the picture along their longer way by stroke.
		r.stroke(x0*h+w/2, y0*h+h/2, x1*h+w/2, y1*h+h/2, bright, bright, c)
	}
	if !r.Calm {
		r.streaks(p, steps, w/h/2, line)
	}
	if p.Drinking > 0 {
		r.bottle(p, line)
	} else {
		r.weapon(p, line)
	}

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

// bottle draws a potion tipping up as it's drunk.
func (r *Renderer) bottle(p *Fighter, line func(x0, y0, x1, y1, bright float64, c Colour)) {
	c := Colour{0xff, 0x80, 0x80}
	if p.drink != Slop {
		c = Colour{0x60, 0xb0, 0xff}
	}
	y := .3 - .1*(1-float64(p.Drinking)/StepsPerSecond)
	for _, l := range [][4]float64{{-.05, .2, -.05, 0}, {.05, .2, .05, 0}, {-.05, .2, .05, .2}, {-.05, 0, -.02, -.05}, {.05, 0, .02, -.05}, {-.02, -.05, -.02, -.1}, {.02, -.05, .02, -.1}, {-.02, -.1, .02, -.1}, {-.05, .08, .05, .08}} {
		line(.2+l[0], y+l[1], .2+l[2], y+l[3], 1, c)
	}
}
