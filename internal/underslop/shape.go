// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"slices"
)

// plane is one face of a shape. Points inside have n·p <= d.
type plane struct {
	n Vec
	d float64
}

func (p plane) over(v Vec) float64 { return p.n.dot(v) - p.d }

// edge is a line between two faces of a shape. A mark has no faces (-1).
type edge struct {
	a, b   Vec
	f1, f2 int
}

// shape is a solid made ready for drawing.
type shape struct {
	planes []plane
	edges  []edge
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
	top, bottom := n, n+1
	out.planes = append(out.planes, plane{up, up.dot(high[0])}, plane{Vec{0, 0, -1}, -s.Bottom})
	out.low, out.high = low, high
	line := func(a, b Vec, f1, f2 int) {
		if b.sub(a).length() > 1e-6 {
			out.edges = append(out.edges, edge{a, b, f1, f2})
		}
	}
	for i := range n {
		j := (i + 1) % n
		line(low[i], low[j], i, bottom)
		line(high[i], high[j], i, top)
		line(low[i], high[i], (i+n-1)%n, i)
	}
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

// dropSeams takes out the parts of a shape's edges that lie in the middle of a
// flat face, where a neighbour of the same colour carries the face on. A wall
// built from several solids then looks like one wall.
func dropSeams(s *shape, neighbours []*shape) []edge {
	// How far to look past an edge, and to each side of the face, in feet. The
	// second is much less, so a blunt corner isn't taken for a flat face.
	const near, skim = 0.01, 0.0005
	var out []edge
	for _, e := range s.edges {
		dir := e.b.sub(e.a)
		length := dir.length()
		dir = dir.scale(1 / length)
		cuts := []float64{0, 1}
		for _, o := range neighbours {
			for _, p := range o.planes {
				a, b := p.over(e.a), p.over(e.b)
				if a*b < 0 {
					cuts = append(cuts, a/(a-b))
				}
			}
		}
		slices.Sort(cuts)
		inside := func(p Vec) bool {
			for _, o := range neighbours {
				if o.colour == s.colour && o.holds(p) {
					return true
				}
			}
			return false
		}
		n1, n2 := s.planes[e.f1].n, s.planes[e.f2].n
		// carriesOn: the face with this normal goes on past the edge.
		carriesOn := func(mid, n, other Vec) bool {
			past := other.sub(n.scale(n.dot(other)))
			past = past.scale(near / past.length())
			q := mid.add(past)
			return inside(q.sub(n.scale(skim))) && !inside(q.add(n.scale(skim)))
		}
		from := 0.0
		open := false
		for i := 1; i < len(cuts); i++ {
			if (cuts[i]-cuts[i-1])*length < 1e-6 {
				continue
			}
			mid := e.a.toward(e.b, (cuts[i]+cuts[i-1])/2)
			seam := carriesOn(mid, n1, n2) || carriesOn(mid, n2, n1)
			if !seam && !open {
				from, open = cuts[i-1], true
			}
			if seam && open {
				out = append(out, edge{e.a.toward(e.b, from), e.a.toward(e.b, cuts[i-1]), e.f1, e.f2})
				open = false
			}
		}
		if open {
			out = append(out, edge{e.a.toward(e.b, from), e.b, e.f1, e.f2})
		}
	}
	return out
}
