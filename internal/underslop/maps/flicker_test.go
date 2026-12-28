// SPDX-License-Identifier: GPL-3.0-or-later
package maps

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/dgang0404/slop-town/internal/underslop"
)

// Two flat pieces nearer than this to each other, looking the same way, flicker
// where they overlap: the graphics chip can't tell which is in front.
const flickers = .015

// piece is a flat piece of what's drawn.
type piece struct {
	at     []underslop.Vec // Its corners, going round.
	n      underslop.Vec   // The way it looks.
	d      float64
	colour underslop.Colour
	name   string
}

func less(a, b underslop.Vec) underslop.Vec { return at(a.X-b.X, a.Y-b.Y, a.Z-b.Z) }
func dot(a, b underslop.Vec) float64        { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func cross(a, b underslop.Vec) underslop.Vec {
	return at(a.Y*b.Z-a.Z*b.Y, a.Z*b.X-a.X*b.Z, a.X*b.Y-a.Y*b.X)
}

// flat works out which way it looks, unless it's too small to see. It gives its
// size.
func (p *piece) flat() float64 {
	n := underslop.Vec{}
	for i := 2; i < len(p.at); i++ {
		c := cross(less(p.at[i-1], p.at[0]), less(p.at[i], p.at[0]))
		n = at(n.X+c.X, n.Y+c.Y, n.Z+c.Z)
	}
	l := math.Sqrt(dot(n, n))
	if l < 1e-6 {
		return 0
	}
	p.n = at(n.X/l, n.Y/l, n.Z/l)
	p.d = dot(p.n, p.at[0])
	return l / 2
}

func topOf(s *underslop.Solid, x, y float64) float64 {
	return s.Top + (x-s.Corners[0].X)*s.SlopeX + (y-s.Corners[0].Y)*s.SlopeY
}

// piecesOf is every flat piece of a map.
func piecesOf(m *underslop.Map) []piece {
	var out []piece
	lowest := math.Inf(1) // Nobody can get under the whole map to look up at it.
	for i := range m.Solids {
		lowest = min(lowest, m.Solids[i].Bottom)
	}
	keep := func(name string, colour underslop.Colour, corners ...underslop.Vec) {
		if p := (piece{at: corners, colour: colour, name: name}); p.flat() > 0 {
			out = append(out, p)
		}
	}
	for i := range m.Solids {
		s := &m.Solids[i]
		n, area := len(s.Corners), 0.0
		for i, p := range s.Corners {
			q := s.Corners[(i+1)%n]
			area += p.X*q.Y - q.X*p.Y
		}
		low, high, under := make([]underslop.Vec, n), make([]underslop.Vec, n), make([]underslop.Vec, n)
		for i, p := range s.Corners {
			k := i
			if area < 0 {
				k = n - 1 - i
			}
			low[k], high[k] = at(p.X, p.Y, s.Bottom), at(p.X, p.Y, topOf(s, p.X, p.Y))
			under[n-1-k] = low[k]
		}
		keep("a top", s.Colour, high...)
		if s.Bottom > lowest {
			keep("an underside", s.Colour, under...)
		}
		for i := range n {
			j := (i + 1) % n
			keep("a side", s.Colour, low[i], low[j], high[j], high[i])
		}
	}
	for _, f := range m.Trim { // Seen from both sides.
		keep("trim", f.Colour, f.A, f.B, f.C)
		keep("trim", f.Colour, f.C, f.B, f.A)
	}
	return out
}

// overlap is the part of a that lies over b, seen square on.
func overlap(a, b *piece) []underslop.Vec {
	part := a.at
	for i := range b.at {
		p, q := b.at[i], b.at[(i+1)%len(b.at)]
		in := cross(b.n, less(q, p))
		var kept []underslop.Vec
		for k, v := range part {
			w := part[(k+1)%len(part)]
			x, y := dot(in, less(v, p)), dot(in, less(w, p))
			if x >= 0 {
				kept = append(kept, v)
			}
			if (x >= 0) != (y >= 0) {
				t := x / (x - y)
				kept = append(kept, at(v.X+(w.X-v.X)*t, v.Y+(w.Y-v.Y)*t, v.Z+(w.Z-v.Z)*t))
			}
		}
		if part = kept; len(part) < 3 {
			return nil
		}
	}
	return part
}

// flickering finds where two pieces of different colours lie in the same place
// and can be seen.
func flickering(m *underslop.Map) (found []string) {
	pieces := piecesOf(m)
	keyOf := func(p *piece, off int) [4]int {
		r := func(v float64) int { return int(math.Round(v * 50)) }
		return [4]int{r(p.n.X), r(p.n.Y), r(p.n.Z), int(math.Floor(p.d*4)) + off}
	}
	inside := func(v underslop.Vec) bool {
		for i := range m.Solids {
			if s := &m.Solids[i]; v.Z > s.Bottom && v.Z < topOf(s, v.X, v.Y) && covers(s, v.X, v.Y) {
				return true
			}
		}
		return false
	}
	near, told := map[[4]int][]int{}, map[string]bool{}
	for i := range pieces {
		p := &pieces[i]
		for off := -1; off <= 1; off++ {
			for _, j := range near[keyOf(p, off)] {
				q := &pieces[j]
				if p.colour == q.colour || dot(p.n, q.n) < .9999 {
					continue
				}
				both := piece{at: overlap(p, q)}
				size := both.flat()
				if size < .02 {
					continue
				}
				mid, n := underslop.Vec{}, float64(len(both.at))
				for _, v := range both.at {
					mid = at(mid.X+v.X/n, mid.Y+v.Y/n, mid.Z+v.Z/n)
				}
				if math.Abs(dot(q.n, mid)-q.d) > flickers {
					continue
				}
				// Look at its middle and near each corner, from just in front.
				open := false
				for _, v := range append(both.at, mid) {
					open = open || !inside(at(mid.X+(v.X-mid.X)*.8+p.n.X*.03, mid.Y+(v.Y-mid.Y)*.8+p.n.Y*.03, mid.Z+(v.Z-mid.Z)*.8+p.n.Z*.03))
				}
				words := fmt.Sprintf("%s %v and %s %v, looking %.1f", q.name, q.colour, p.name, p.colour, p.n)
				if open && !told[words] {
					told[words] = true
					found = append(found, fmt.Sprintf("%s, %.2f square feet at %.1f", words, size, mid))
				}
			}
		}
		near[keyOf(p, 0)] = append(near[keyOf(p, 0)], i)
	}
	return found
}

// No two pieces of different colours lie in the same place, in any house or
// opening the map maker makes: the doorway of a slop house flickered so.
func TestNothingFlickers(t *testing.T) {
	t.Parallel()
	tell := func(name string, m underslop.Map) {
		for i, f := range flickering(&m) {
			if i == 6 {
				t.Errorf("%s: and more", name)
				break
			}
			t.Errorf("%s: %s", name, f)
		}
	}
	both := underslop.Map{Solids: []underslop.Solid{underslop.Box(0, 0, 9, 9, -2, 0, c(9, 9, 9)), underslop.Box(4, 4, 12, 5, -1, 0, c(200, 0, 0))}}
	if len(flickering(&both)) != 1 {
		t.Fatalf("a wall's top level with a floor: %q", flickering(&both))
	}
	for e := range Eras {
		for seed := range uint64(60) {
			h := House(&Eras[e], []float64{11, 12, 13}[seed%3], 0, looks[City], rand.New(rand.NewPCG(seed, uint64(e))))
			solids := append([]underslop.Solid{underslop.Box(-40, -40, 40, 40, -5, 0, looks[City].floor)}, h.Solids...)
			tell(fmt.Sprintf("%s house %d", Eras[e].Name, seed), underslop.Map{Solids: solids, Trim: h.Trim})
		}
	}
	tell("the street", Street())
	for seed := range int64(8) {
		u := NewUnderslop(seed + 1)
		for n := 1; n <= 7; n++ {
			if m, ok := u.Area(n); ok {
				tell(fmt.Sprintf("seed %d, area %d, %s", seed+1, n, m.Name), m)
			}
		}
	}
}
