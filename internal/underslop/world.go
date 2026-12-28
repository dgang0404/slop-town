// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"fmt"
	"math"
)

// World is one map made ready to walk in and draw. It never changes, so any
// number of games and pictures can share one.
type World struct {
	Map    Map
	shapes []shape
	marks  []shape // One edge each and no faces, so they hide nothing.
	lowest float64
	// The ground is cut into squares, each listing what stands on it, so a big
	// map costs no more than what's close by.
	x0, y0, x1, y1 float64
	square         float64
	across, down   int
	solidsIn       [][]int32
	marksIn        [][]int32
	ways           *ways
}

const (
	// squareSize is the side of one of those squares, in feet, and mostSquares
	// the most along one side of a map. Ours, for speed only.
	squareSize  = 16.0
	mostSquares = 256
)

// NewWorld checks a map from outside and makes it ready.
func NewWorld(m Map) (*World, error) {
	made, err := newMaker(m)
	if err != nil {
		return nil, err
	}
	return made.finish(), nil
}

// maker makes a map ready a bit at a time. Finding the joins that shouldn't show
// is most of the work, and that's what is shared out.
type maker struct {
	n       int
	w       *World
	find    finder
	trimmed [][]edge
	survey  *surveyor
}

func newMaker(m Map) (*maker, error) {
	if len(m.Solids) == 0 {
		return nil, fmt.Errorf("the map %q is empty", m.Name)
	}
	w := &World{Map: m, lowest: math.Inf(1)}
	w.Map.Solids = make([]Solid, len(m.Solids))
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for i, s := range m.Solids {
		tidy, err := s.tidy()
		if err != nil {
			return nil, fmt.Errorf("solid %d of the map %q: %w", i, m.Name, err)
		}
		w.Map.Solids[i] = tidy
		sh := makeShape(&w.Map.Solids[i])
		w.shapes = append(w.shapes, sh)
		w.lowest = min(w.lowest, sh.lo.Z)
		x0, y0, x1, y1 = min(x0, sh.lo.X), min(y0, sh.lo.Y), max(x1, sh.hi.X), max(y1, sh.hi.Y)
	}
	for i, k := range m.Marks {
		if !finite(k.From.X, k.From.Y, k.From.Z, k.To.X, k.To.Y, k.To.Z) || k.From == k.To {
			return nil, fmt.Errorf("mark %d of the map %q isn't a line in range", i, m.Name)
		}
		w.marks = append(w.marks, shape{
			colour: k.Colour, edges: []edge{{k.From, k.To, -1, -1}},
			lo: Vec{min(k.From.X, k.To.X), min(k.From.Y, k.To.Y), min(k.From.Z, k.To.Z)},
			hi: Vec{max(k.From.X, k.To.X), max(k.From.Y, k.To.Y), max(k.From.Z, k.To.Z)},
		})
	}
	w.x0, w.y0, w.x1, w.y1 = x0, y0, x1, y1
	w.square = max(squareSize, (x1-x0)/mostSquares, (y1-y0)/mostSquares)
	w.across, w.down = int((x1-x0)/w.square)+1, int((y1-y0)/w.square)+1
	w.solidsIn, w.marksIn = w.sortInto(w.shapes), w.sortInto(w.marks)

	stands := append([]Start(nil), m.Starts...)
	for _, l := range m.Lairs {
		for _, name := range l.Slops {
			if BreedNamed(name) < 0 {
				return nil, fmt.Errorf("there's no slop called %q, in the map %q", name, m.Name)
			}
		}
		stands = append(stands, l.Start)
	}
	for i, s := range stands {
		g := Game{ground: []loaded{{0, w}}}
		if !finite(s.At.X, s.At.Y, s.At.Z) || !g.fits(nil, s.At.X, s.At.Y, s.At.Z, standHeight) {
			return nil, fmt.Errorf("nobody can stand at start or lair %d of the map %q", i, m.Name)
		}
	}
	return &maker{w: w}, nil
}

// work does the next few solids, and says when the world is ready.
func (k *maker) work(count int) bool {
	w := k.w
	for ; count > 0 && len(k.trimmed) < len(w.shapes); count-- {
		s := &w.shapes[len(k.trimmed)]
		var beside []*shape
		for _, j := range k.find.solids(w, s.lo.X-1, s.lo.Y-1, s.hi.X+1, s.hi.Y+1) {
			o := &w.shapes[j]
			if o.lo.X <= s.hi.X+.1 && o.hi.X >= s.lo.X-.1 && o.lo.Y <= s.hi.Y+.1 && o.hi.Y >= s.lo.Y-.1 && o.lo.Z <= s.hi.Z+.1 && o.hi.Z >= s.lo.Z-.1 {
				beside = append(beside, o)
			}
		}
		k.trimmed = append(k.trimmed, dropSeams(s, beside))
	}
	if len(k.trimmed) < len(w.shapes) {
		return false
	}
	if k.survey == nil {
		for i := range k.trimmed {
			w.shapes[i].edges = k.trimmed[i]
		}
		k.survey = newSurveyor(w)
	}
	if count > 0 && k.survey.work(count*waysPerSolid) {
		w.ways = k.survey.n
	}
	return w.ways != nil
}

func (k *maker) finish() *World {
	for !k.work(1 << 24) {
	}
	return k.w
}

func (w *World) squares(x0, y0, x1, y1 float64) (i0, j0, i1, j1 int) {
	at := func(v, from float64, most int) int {
		return int(max(0, min(float64(most-1), math.Floor((v-from)/w.square))))
	}
	return at(x0, w.x0, w.across), at(y0, w.y0, w.down), at(x1, w.x0, w.across), at(y1, w.y0, w.down)
}

func (w *World) sortInto(shapes []shape) [][]int32 {
	out := make([][]int32, w.across*w.down)
	for n := range shapes {
		s := &shapes[n]
		i0, j0, i1, j1 := w.squares(s.lo.X, s.lo.Y, s.hi.X, s.hi.Y)
		for j := j0; j <= j1; j++ {
			for i := i0; i <= i1; i++ {
				out[j*w.across+i] = append(out[j*w.across+i], int32(n))
			}
		}
	}
	return out
}

// finder lists what's near a place, each thing once and always in the same
// order. It keeps its own working space, so each user of a World has their own.
type finder struct {
	seen  []uint32
	round uint32
	found []int32
}

func (f *finder) look(w *World, in [][]int32, count int, x0, y0, x1, y1 float64) []int32 {
	if len(f.seen) < count {
		f.seen, f.round = make([]uint32, count), 0
	}
	f.round++
	if f.round == 0 {
		clear(f.seen)
		f.round = 1
	}
	f.found = f.found[:0]
	i0, j0, i1, j1 := w.squares(x0, y0, x1, y1)
	for j := j0; j <= j1; j++ {
		for i := i0; i <= i1; i++ {
			for _, n := range in[j*w.across+i] {
				if f.seen[n] != f.round {
					f.seen[n] = f.round
					f.found = append(f.found, n)
				}
			}
		}
	}
	return f.found
}

func (f *finder) solids(w *World, x0, y0, x1, y1 float64) []int32 {
	return f.look(w, w.solidsIn, len(w.shapes), x0, y0, x1, y1)
}
