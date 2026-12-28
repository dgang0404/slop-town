// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"slices"
)

// How the picture looks. The plan asks for a coloured wireframe with only the
// visible edges and no light or shadow; these numbers are ours.
const (
	// DrawDistance is how far off things are drawn, in feet, so a map as big
	// as a town costs no more than what's near.
	DrawDistance = 300.0
	viewHeight   = 62.0 // How much is seen from top to bottom, in degrees.
	widest       = 26.0 // And how much more at the most fire's speed gives.
	nearest      = 0.05 // Closer than this to the eye isn't drawn, in feet.
	faintest     = 0.25 // How bright the furthest lines are, next to the nearest.
	skin         = 1e-3 // Lines lying on a face are in front of it by this much.
	speck        = 0.75 // Shorter pieces of line than this, in dots, are left out.
)

// ground is the colour behind everything: the town page's dark green.
var ground = Colour{0x11, 0x1a, 0x17}

// Camera is where a picture is seen from.
type Camera struct {
	Eye        Vec
	Face, Tilt Turn
	// Wide is how much wider than usual the view is, from 0 to 1.
	Wide float64
}

// Frame is a picture: four bytes a dot, red, green, blue and solid.
type Frame struct {
	Width, Height int
	Dots          []byte
}

// NewFrame makes an empty picture.
func NewFrame(width, height int) *Frame {
	return &Frame{Width: width, Height: height, Dots: make([]byte, width*height*4)}
}

func (f *Frame) wipe() {
	if len(f.Dots) < 4 {
		return
	}
	f.Dots[0], f.Dots[1], f.Dots[2], f.Dots[3] = ground.R, ground.G, ground.B, 255
	for n := 4; n < len(f.Dots); n *= 2 {
		copy(f.Dots[n:], f.Dots[:n])
	}
}

// standing is a shape that may be in the picture.
type standing struct {
	*shape
	over           []float64 // How far the eye is outside each face.
	x0, y0, x1, y1 float64   // The part of the picture it's in, in dots.
	close          float64   // The least distance ahead of the eye.
	order          int
	still          bool // Part of a map, and not of someone moving about.
}

type piece struct{ from, to float64 }

// Renderer draws pictures. It holds only working space, so it changes nothing
// in the world it draws and can be thrown away at any time.
type Renderer struct {
	find    finder
	things  []standing
	over    []float64
	visible []piece
	spare   []piece
	// keepHidden is for a test that dropping hidden things changes nothing.
	keepHidden bool
	// Calm leaves out what's only there for the feeling of speed.
	Calm      bool
	bareWalls bool // For a test, and to time drawing without the grid.

	frame             *Frame
	eye               Vec
	right, up, ahead  Vec
	zoom, midX, midY  float64
	tanX, tanY, thick float64
}

// Draw fills a picture with what the camera sees of some worlds, and of
// whatever is moving about in them.
//
// Each edge is tested against the solids in front of it, working out exactly
// which stretch each one hides, so the work goes by the number of edges and
// not the size of the picture.
func (r *Renderer) Draw(worlds []*World, scene Scene, cam Camera, f *Frame) {
	r.frame, r.eye = f, cam.Eye
	f.wipe()
	if f.Width < 2 || f.Height < 2 {
		return
	}
	sf, cf := cam.Face.sincos()
	st, ct := cam.Tilt.sincos()
	r.ahead = Vec{sf * ct, cf * ct, st}
	r.right = Vec{cf, -sf, 0}
	r.up = Vec{-sf * st, -cf * st, ct}
	r.tanY = math.Tan((viewHeight + widest*cam.Wide) / 2 * math.Pi / 180)
	r.tanX = r.tanY * float64(f.Width) / float64(f.Height)
	r.midX, r.midY = float64(f.Width)/2, float64(f.Height)/2
	r.zoom = r.midY / r.tanY
	r.thick = max(1.2, float64(f.Height)/600)

	r.things, r.over = r.things[:0], r.over[:0]
	x0, y0, x1, y1 := r.eye.X-DrawDistance, r.eye.Y-DrawDistance, r.eye.X+DrawDistance, r.eye.Y+DrawDistance
	for _, w := range worlds {
		for _, n := range r.find.solids(w, x0, y0, x1, y1) {
			r.consider(&w.shapes[n], true)
		}
	}
	for i := range scene.Solids {
		if s, err := scene.Solids[i].tidy(); err == nil {
			sh := makeShape(&s)
			r.consider(&sh, false)
		}
	}
	solid := len(r.things)
	// The nearest things hide the most, so try them first.
	slices.SortFunc(r.things, func(a, b standing) int {
		if a.close != b.close {
			if a.close < b.close {
				return -1
			}
			return 1
		}
		return a.order - b.order
	})
	if !r.keepHidden {
		solid = r.dropHidden()
	}
	for i := range r.things[:solid] {
		t := &r.things[i]
		for j := range t.edges {
			if e := &t.edges[j]; t.over[e.f1] > 0 || t.over[e.f2] > 0 {
				r.line(e.a, e.b, t.colour, solid, i)
			}
		}
		if t.still && !r.bareWalls {
			r.grid(t, solid, i)
		}
	}
	for _, w := range worlds {
		for _, n := range r.find.look(w, w.marksIn, len(w.marks), x0, y0, x1, y1) {
			m := &w.marks[n]
			r.line(m.edges[0].a, m.edges[0].b, m.colour, solid, -1)
		}
	}
	for i := range scene.Lines {
		m := &scene.Lines[i]
		r.line(m.From, m.To, m.Colour, solid, -1)
	}
}

// consider keeps a shape if any of it could be in the picture.
func (r *Renderer) consider(s *shape, still bool) {
	middle, half := s.lo.add(s.hi).scale(.5), s.hi.sub(s.lo).scale(.5)
	to := middle.sub(r.eye)
	gap := Vec{max(0, math.Abs(to.X)-half.X), max(0, math.Abs(to.Y)-half.Y), max(0, math.Abs(to.Z)-half.Z)}
	if gap.dot(gap) > DrawDistance*DrawDistance {
		return
	}
	reach := func(n Vec) float64 {
		return n.dot(to) + math.Abs(n.X)*half.X + math.Abs(n.Y)*half.Y + math.Abs(n.Z)*half.Z
	}
	sideways, upright := r.ahead.scale(r.tanX), r.ahead.scale(r.tanY)
	if reach(r.ahead) < nearest || reach(sideways.add(r.right)) < 0 || reach(sideways.sub(r.right)) < 0 ||
		reach(upright.add(r.up)) < 0 || reach(upright.sub(r.up)) < 0 {
		return
	}
	t := standing{shape: s, still: still, order: len(r.things), x0: math.Inf(1), y0: math.Inf(1), x1: math.Inf(-1), y1: math.Inf(-1), close: math.Inf(1)}
	for c := range 8 {
		p := s.lo
		if c&1 != 0 {
			p.X = s.hi.X
		}
		if c&2 != 0 {
			p.Y = s.hi.Y
		}
		if c&4 != 0 {
			p.Z = s.hi.Z
		}
		p = p.sub(r.eye)
		z := r.ahead.dot(p)
		t.close = min(t.close, z)
		if z < nearest { // Partly behind the eye: it could be anywhere.
			t.x0, t.y0, t.x1, t.y1 = math.Inf(-1), math.Inf(-1), math.Inf(1), math.Inf(1)
			continue
		}
		x, y := r.midX+r.zoom*r.right.dot(p)/z, r.midY-r.zoom*r.up.dot(p)/z
		t.x0, t.y0, t.x1, t.y1 = min(t.x0, x), min(t.y0, y), max(t.x1, x), max(t.y1, y)
	}
	from := len(r.over)
	for i := range s.planes {
		r.over = append(r.over, s.planes[i].over(r.eye))
	}
	t.over = r.over[from:len(r.over):len(r.over)]
	r.things = append(r.things, t)
}

// dropHidden takes out everything wholly behind one nearer thing, such as all
// that's on the far side of a wall. What a hidden thing hides is hidden too, so
// the picture is just the same, and says how many are left.
func (r *Renderer) dropHidden() int {
	kept := 0
	for i := range r.things {
		t := r.things[i]
		hidden := false
		if !math.IsInf(t.x0, -1) {
			for j := range r.things[:kept] {
				o := &r.things[j]
				if o.x0 <= t.x0 && o.x1 >= t.x1 && o.y0 <= t.y0 && o.y1 >= t.y1 && o.hidesAll(t.lo, t.hi) {
					hidden = true
					break
				}
			}
		}
		if !hidden {
			r.things[kept] = t
			kept++
		}
	}
	return kept
}

// hidesAll says whether a solid hides the whole of a box. The space behind a
// solid bulges outward everywhere, as the solid does, so it's enough that all
// eight corners are in it.
func (t *standing) hidesAll(lo, hi Vec) bool {
	for c := range 8 {
		p := lo
		if c&1 != 0 {
			p.X = hi.X
		}
		if c&2 != 0 {
			p.Y = hi.Y
		}
		if c&4 != 0 {
			p.Z = hi.Z
		}
		// The way from the eye to the corner has to pass through every face's
		// inside at once.
		from, to := 0.0, 1.0
		for i := range t.planes {
			e, v := t.over[i]+skin, t.planes[i].over(p)+skin
			if e > 0 && v > 0 {
				return false
			}
			if e > 0 {
				from = max(from, e/(e-v))
			} else if v > 0 {
				to = min(to, e/(e-v))
			}
		}
		if from >= to {
			return false
		}
	}
	return true
}

// line draws what can be seen of one edge. Things from own onward in the list
// of solids are checked too, except own itself, which can't hide its own front.
func (r *Renderer) line(a, b Vec, c Colour, solids, own int) {
	a, b = a.sub(r.eye), b.sub(r.eye)
	ax, ay, az := r.right.dot(a), r.up.dot(a), r.ahead.dot(a)
	bx, by, bz := r.right.dot(b), r.up.dot(b), r.ahead.dot(b)
	// Cut the edge to what's in front of the eye and inside the picture.
	from, to := 0.0, 1.0
	keep := func(p, q float64) bool { // Keep where the value is above nought.
		if p < 0 && q < 0 {
			return false
		}
		if p < 0 {
			from = max(from, p/(p-q))
		} else if q < 0 {
			to = min(to, p/(p-q))
		}
		return from < to
	}
	if !keep(az-nearest, bz-nearest) || !keep(az*r.tanX-ax, bz*r.tanX-bx) || !keep(az*r.tanX+ax, bz*r.tanX+bx) ||
		!keep(az*r.tanY-ay, bz*r.tanY-by) || !keep(az*r.tanY+ay, bz*r.tanY+by) {
		return
	}
	at := func(t float64) (x, y, z float64) {
		z = az + (bz-az)*t
		return r.midX + r.zoom*(ax+(bx-ax)*t)/z, r.midY - r.zoom*(ay+(by-ay)*t)/z, z
	}
	x0, y0, z0 := at(from)
	x1, y1, z1 := at(to)
	if math.Hypot(x1-x0, y1-y0) < speck {
		return
	}
	left, right, high, low, far := min(x0, x1), max(x0, x1), min(y0, y1), max(y0, y1), max(z0, z1)
	p, q := a.toward(b, from).add(r.eye), a.toward(b, to).add(r.eye)

	r.visible = append(r.visible[:0], piece{0, 1})
	for i := range r.things[:solids] {
		t := &r.things[i]
		if t.close > far {
			break // Everything after this is further off still.
		}
		if i == own || t.x0 > right || t.x1 < left || t.y0 > low || t.y1 < high {
			continue
		}
		h0, h1, hides := t.hides(p, q)
		if !hides {
			continue
		}
		r.spare = r.spare[:0]
		for _, v := range r.visible {
			if h0 > v.from {
				r.spare = append(r.spare, piece{v.from, min(v.to, h0)})
			}
			if h1 < v.to {
				r.spare = append(r.spare, piece{max(v.from, h1), v.to})
			}
			if n := len(r.spare); n > 1 && r.spare[n-1] == r.spare[n-2] {
				r.spare = r.spare[:n-1]
			}
		}
		r.visible, r.spare = r.spare, r.visible
		if len(r.visible) == 0 {
			return
		}
	}
	bright := func(t, z float64) float64 {
		x, y := (ax+(bx-ax)*t)/DrawDistance, (ay+(by-ay)*t)/DrawDistance
		return max(faintest, 1-math.Sqrt(x*x+y*y+z*z/(DrawDistance*DrawDistance)))
	}
	for _, v := range r.visible {
		t0, t1 := from+(to-from)*v.from, from+(to-from)*v.to
		x0, y0, z0 := at(t0)
		x1, y1, z1 := at(t1)
		if math.Hypot(x1-x0, y1-y0) >= speck {
			r.stroke(x0, y0, x1, y1, bright(t0, z0), bright(t1, z1), c)
		}
	}
}

// hides works out which stretch of the line from a to b a solid hides.
//
// Every point between the eye E and the line is E + u(a-E) + w(b-a), with u
// from 0 to 1 and w from 0 to u, and w/u says how far along the line it is.
// That's a triangle in u and w. Cutting it by each face of the solid leaves
// the part inside the solid, and its least and greatest w/u are the answer.
func (t *standing) hides(a, b Vec) (from, to float64, hides bool) {
	type spot struct{ u, w float64 }
	var one, two [maxCorners + 8]spot
	poly, next := one[:0], two[:0]
	poly = append(poly, spot{0, 0}, spot{1, 0}, spot{1, 1})
	// First, the quick way out: one face with all three corners outside it.
	var va, vb [maxCorners + 2]float64
	for i := range t.planes {
		va[i], vb[i] = t.planes[i].over(a)+skin, t.planes[i].over(b)+skin
		if t.over[i]+skin >= 0 && va[i] >= 0 && vb[i] >= 0 {
			return 0, 0, false
		}
	}
	for i := range t.planes {
		e, pa, pb := t.over[i]+skin, va[i], vb[i]
		if e <= 0 && pa <= 0 && pb <= 0 {
			continue
		}
		value := func(s spot) float64 { return e + s.u*(pa-e) + s.w*(pb-pa) }
		next = next[:0]
		last := poly[len(poly)-1]
		lastValue := value(last)
		for _, s := range poly {
			v := value(s)
			if (v < 0) != (lastValue < 0) {
				k := lastValue / (lastValue - v)
				next = append(next, spot{last.u + (s.u-last.u)*k, last.w + (s.w-last.w)*k})
			}
			if v < 0 {
				next = append(next, s)
			}
			last, lastValue = s, v
		}
		poly, next = next, poly
		if len(poly) < 3 {
			return 0, 0, false
		}
	}
	from, to = 1, 0
	for _, s := range poly {
		if s.u > 1e-12 {
			from, to = min(from, s.w/s.u), max(to, s.w/s.u)
		}
	}
	return from, to, to > from
}

// stroke draws a smooth-edged line, brighter or fainter toward one end.
func (r *Renderer) stroke(x0, y0, x1, y1, b0, b1 float64, c Colour) {
	f := r.frame
	steep := math.Abs(y1-y0) > math.Abs(x1-x0)
	wide, tall, along, over := f.Width, f.Height, 4, f.Width*4
	if steep {
		x0, y0, x1, y1 = y0, x0, y1, x1
		wide, tall, along, over = tall, wide, over, along
	}
	if x0 > x1 {
		x0, y0, x1, y1, b0, b1 = x1, y1, x0, y0, b1, b0
	}
	if x1 == x0 {
		return
	}
	slope, dim := (y1-y0)/(x1-x0), (b1-b0)/(x1-x0)
	half := r.thick / 2 * math.Sqrt(1+slope*slope)
	// From here it's whole numbers, 65536 to a dot, since this runs for every
	// dot of every line.
	const one, middle = 1 << 16, 1 << 15
	red, green, blue := int(c.R)-int(ground.R), int(c.G)-int(ground.G), int(c.B)-int(ground.B)
	reach := int(half*one) + middle
	for x := max(0, int(x0)); x <= min(wide-1, int(x1)); x++ {
		m := max(x0, min(x1, float64(x)+.5)) - x0
		y, b := int((y0+slope*m)*one), int((b0+dim*m)*256)
		at := x * along
		for n := max(0, (y-reach)>>16); n <= min(tall-1, (y+reach)>>16); n++ {
			gap := n*one + middle - y
			if gap < 0 {
				gap = -gap
			}
			cover := min(one, reach-gap) * b >> 8 // 65536 is full.
			if cover <= 0 {
				continue
			}
			dot := f.Dots[at+n*over : at+n*over+3 : at+n*over+3]
			dot[0] = blend(dot[0], ground.R, red*cover>>16)
			dot[1] = blend(dot[1], ground.G, green*cover>>16)
			dot[2] = blend(dot[2], ground.B, blue*cover>>16)
		}
	}
}

// blend keeps whichever is further from the ground colour, so lines that
// cross or lie on each other don't dim or double.
func blend(now, back uint8, add int) uint8 {
	was, will := int(now)-int(back), add
	if was < 0 {
		was = -was
	}
	if will < 0 {
		will = -will
	}
	if will > was {
		return uint8(int(back) + add)
	}
	return now
}
