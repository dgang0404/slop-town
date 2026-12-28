// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// plane is one face of a shape. Points inside have n·p <= d.
type plane struct {
	n Vec
	d float64
}

func (p plane) over(v Vec) float64 { return p.n.dot(v) - p.d }

// shape is a solid made ready for drawing.
type shape struct {
	planes []plane
	lo, hi Vec
	colour Colour
	// The corners at the bottom and the top. Side i runs from corner i to the
	// next.
	low, high []Vec
}

func makeShape(s *Solid) shape {
	n := len(s.Corners)
	out := shape{colour: s.Colour, lo: Vec{math.Inf(1), math.Inf(1), s.Bottom}, hi: Vec{math.Inf(-1), math.Inf(-1), math.Inf(-1)}}
	low, high := make([]Vec, n), make([]Vec, n)
	for i, p := range s.Corners {
		low[i], high[i] = Vec{p.X, p.Y, s.Bottom}, Vec{p.X, p.Y, s.topAt(p.X, p.Y)}
		out.lo.X, out.lo.Y = min(out.lo.X, p.X), min(out.lo.Y, p.Y)
		out.hi.X, out.hi.Y, out.hi.Z = max(out.hi.X, p.X), max(out.hi.Y, p.Y), max(out.hi.Z, high[i].Z)
		q := s.Corners[(i+1)%n]
		l := math.Hypot(q.X-p.X, q.Y-p.Y)
		normal := Vec{(q.Y - p.Y) / l, -(q.X - p.X) / l, 0}
		out.planes = append(out.planes, plane{normal, normal.dot(low[i])})
	}
	up := Vec{-s.SlopeX, -s.SlopeY, 1}
	up = up.scale(1 / up.length())
	out.planes = append(out.planes, plane{up, up.dot(high[0])}, plane{Vec{0, 0, -1}, -s.Bottom})
	out.low, out.high = low, high
	return out
}

func (s *shape) holds(p Vec) bool {
	for i := range s.planes {
		if s.planes[i].over(p) > 1e-9 {
			return false
		}
	}
	return true
}
