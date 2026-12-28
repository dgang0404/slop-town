// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// ways is where a body can stand on a map and how it can get about: a grid of
// places, on as many floors as there are, each linked to those beside it that
// can be reached by walking, by a jump, or by dropping. It's worked out from the
// map's solids alone, so any map from outside gets one.
type ways struct {
	size         float64
	x0, y0       float64
	across, down int
	first        []int32 // The first place in each square; the next square's first ends it.
	square       []int32
	z            []float32
	head         []float32 // How much room there is above each, up to mostHead.
	link         [][8]int32
	hop          []uint8 // Which of the links take a jump.
	rim          []bool  // Those beside a drop too high to jump back up.
	entry        field   // How far everywhere is from the first start, going there.
	reached      []bool  // Everywhere that can be got to on foot from the main ground.
}

// Ours, not the plan's. The jump falls just short of the most there is.
const (
	waysSize   = 2.0
	mostSquare = 1 << 20 // A bigger map gets bigger squares, and may miss a door.
	hopHeight  = 3.9
	mostHead   = 40.0
	// waysPerSolid is how many squares count as much work as trimming one solid.
	waysPerSolid = 16
)

var beside = [8][2]int{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}

func (n *ways) pos(p int32) Vec {
	q := int(n.square[p])
	return Vec{n.x0 + (float64(q%n.across)+.5)*n.size, n.y0 + (float64(q/n.across)+.5)*n.size, float64(n.z[p])}
}

// in lists the places in one square.
func (n *ways) in(i, j int) (from, to int32) {
	if i < 0 || j < 0 || i >= n.across || j >= n.down {
		return 0, 0
	}
	q := j*n.across + i
	return n.first[q], n.first[q+1]
}

// at is the place someone is standing on or over, or -1.
func (n *ways) at(v Vec) int32 {
	i, j := int(math.Floor((v.X-n.x0)/n.size)), int(math.Floor((v.Y-n.y0)/n.size))
	under := func(i, j int) (best int32) {
		best = -1
		for p, end := n.in(i, j); p < end; p++ {
			if z := float64(n.z[p]); z <= v.Z+stepUp+.5 && (best < 0 || n.z[p] > n.z[best]) {
				best = p
			}
		}
		return best
	}
	if p := under(i, j); p >= 0 && float64(n.z[p]) > v.Z-hopHeight {
		return p
	}
	best, far := int32(-1), math.Inf(1)
	for _, d := range beside {
		if p := under(i+d[0], j+d[1]); p >= 0 {
			if at := n.pos(p); at.sub(v).length() < far {
				best, far = p, at.sub(v).length()
			}
		}
	}
	if p := under(i, j); p >= 0 && (best < 0 || n.pos(p).sub(v).length() < far) {
		return p
	}
	return best
}

// straight says whether you can walk from one place to another without turning,
// jumping or dropping.
func (n *ways) straight(a, b int32) bool {
	ax, ay := int(n.square[a])%n.across, int(n.square[a])/n.across
	bx, by := int(n.square[b])%n.across, int(n.square[b])/n.across
	dx, dy := bx-ax, by-ay
	steps := max(dx, -dx, dy, -dy)
	x, y := ax, ay
	for i := 1; i <= steps; i++ {
		// The nearest square to the line.
		tx, ty := ax+roundDiv(dx*i, steps), ay+roundDiv(dy*i, steps)
		k := -1
		for d, s := range beside {
			if s[0] == tx-x && s[1] == ty-y {
				k = d
			}
		}
		if k < 0 || n.link[a][k] < 0 || n.hop[a]>>k&1 == 1 || float64(n.z[n.link[a][k]]) < float64(n.z[a])-2.9 {
			return false
		}
		a, x, y = n.link[a][k], tx, ty
	}
	return a == b
}

func roundDiv(a, b int) int { return int(math.Round(float64(a) / float64(b))) }

// surveyor works out a map's ways a bit at a time.
type surveyor struct {
	n     *ways
	g     Game
	stage int
	next  int
	down  bool // It started somewhere with no way back.
	// What a body at the middle of each square would touch.
	touch []span
	from  []int32
	half  []span
	tops  []float64
}

// span is the bottom and top of something a body touches from where it is.
type span struct{ bottom, top float64 }

func newSurveyor(w *World) *surveyor {
	n := &ways{size: waysSize, x0: w.x0, y0: w.y0}
	if most := (w.x1 - w.x0) * (w.y1 - w.y0) / mostSquare; most > n.size*n.size {
		n.size = math.Sqrt(most)
	}
	n.across, n.down = int((w.x1-w.x0)/n.size)+1, int((w.y1-w.y0)/n.size)+1
	return &surveyor{n: n, g: Game{ground: []loaded{{0, w}}}}
}

func (s *surveyor) touching(to []span, x, y float64) []span {
	for _, o := range s.g.around(x, y) {
		if cx, cy, _, _, away := o.nearest(x, y); away < bodyRadius {
			to = append(to, span{o.Bottom, o.topAt(cx, cy)})
		}
	}
	return to
}

// open says whether there's room between two heights.
func open(spans []span, low, high float64) bool {
	for _, t := range spans {
		if t.top > low+hair && t.bottom < high-hair {
			return false
		}
	}
	return true
}

// floors lists where a body could stand among some things.
func (s *surveyor) floors(spans []span) []float64 {
	s.tops = s.tops[:0]
next:
	for _, t := range spans {
		for _, had := range s.tops {
			if math.Abs(had-t.top) < .01 {
				continue next
			}
		}
		if open(spans, t.top, t.top+standHeight) {
			s.tops = append(s.tops, t.top)
		}
	}
	return s.tops
}

// work does so many more squares, and says when it's all done.
func (s *surveyor) work(count int) bool {
	n := s.n
	squares := n.across * n.down
	switch s.stage {
	case 0:
		for ; count > 0 && s.next < squares; count-- {
			n.first = append(n.first, int32(len(n.z)))
			s.from = append(s.from, int32(len(s.touch)))
			s.touch = s.touching(s.touch, n.x0+(float64(s.next%n.across)+.5)*n.size, n.y0+(float64(s.next/n.across)+.5)*n.size)
			here := s.touch[s.from[s.next]:]
			for _, z := range s.floors(here) {
				roof := z + mostHead
				for _, t := range here {
					if t.bottom >= z+standHeight-hair {
						roof = min(roof, t.bottom)
					}
				}
				n.square = append(n.square, int32(s.next))
				n.z = append(n.z, float32(z))
				n.head = append(n.head, float32(roof-z))
			}
			s.next++
		}
		if s.next == squares {
			n.first, s.from = append(n.first, int32(len(n.z))), append(s.from, int32(len(s.touch)))
			n.link = make([][8]int32, len(n.z))
			for i := range n.link {
				n.link[i] = [8]int32{-1, -1, -1, -1, -1, -1, -1, -1}
			}
			n.hop, n.rim = make([]uint8, len(n.z)), make([]bool, len(n.z))
			s.stage, s.next = 1, 0
		}
	case 1:
		for ; count > 0 && s.next < squares; count-- {
			for k := range 4 {
				s.join(s.next, k)
			}
			s.next++
		}
		if s.next == squares {
			s.stage = 2
			goal := int32(-1)
			if starts := s.g.ground[0].world.Map.Starts; len(starts) > 0 {
				goal = n.at(starts[0].At)
			}
			n.entry.begin(n, goal, nil)
		}
	case 2:
		if n.entry.work(n, count*8) {
			s.stage = 3
			s.flood(n.entry.goal)
		}
	case 3:
		for count *= 8; count > 0 && len(s.from) > 0; count-- {
			p := s.from[len(s.from)-1]
			s.from = s.from[:len(s.from)-1]
			for _, to := range n.link[p] {
				if to >= 0 && !n.reached[to] {
					n.reached[to] = true
					s.from = append(s.from, to)
				}
			}
		}
		if len(s.from) > 0 {
			break
		}
		s.stage = 4
		// Someone can start somewhere with no way back up to it, like a roof. Then
		// the main ground is where they come down.
		all, back, down := 0, 0, int32(-1)
		for p, ok := range n.reached {
			if ok {
				all++
				if n.entry.far[p] < unreached {
					back++
				} else {
					down = int32(p)
				}
			}
		}
		if !s.down && back*2 < all {
			s.stage, s.down = 3, true
			s.flood(down)
		}
	}
	return s.stage == 4
}

// flood starts marking everywhere that can be got to from a place.
func (s *surveyor) flood(p int32) {
	s.n.reached, s.from = make([]bool, len(s.n.z)), s.from[:0]
	if p >= 0 {
		s.n.reached[p] = true
		s.from = append(s.from, p)
	}
}

// join links the places in a square both ways with those in the one beside it.
func (s *surveyor) join(q, k int) {
	n := s.n
	i, j := q%n.across, q/n.across
	from, to := n.in(i, j)
	from2, to2 := n.in(i+beside[k][0], j+beside[k][1])
	if from == to || from2 == to2 {
		return
	}
	// beyond says whether a square has a floor at about the height of two others.
	beyond := func(i, j int, a, b float64) bool {
		for p, end := n.in(i, j); p < end; p++ {
			if z := float64(n.z[p]); z > min(a, b)-stepUp && z < max(a, b)+stepUp {
				return true
			}
		}
		return false
	}
	link := func(a, b int32, k int, hop bool) {
		// Of two floors in the next square, the one nearer in height wins.
		if had := n.link[a][k]; had >= 0 && math.Abs(float64(n.z[had]-n.z[a])) < math.Abs(float64(n.z[b]-n.z[a])) {
			return
		}
		n.link[a][k] = b
		n.hop[a] &^= 1 << k
		if hop {
			n.hop[a] |= 1 << k
		}
	}
	q2 := int(n.square[from2])
	s.half = s.touching(s.half[:0], n.x0+(float64(i)+.5+float64(beside[k][0])/2)*n.size, n.y0+(float64(j)+.5+float64(beside[k][1])/2)*n.size)
	between := s.floors(s.half)
	for a := from; a < to; a++ {
		for b := from2; b < to2; b++ {
			az, bz := float64(n.z[a]), float64(n.z[b])
			// Going cornerwise mustn't cut the corner of a drop or a wall, and
			// nobody jumps or drops cornerwise.
			if k&1 == 1 && !(beyond(i+beside[k][0], j, az, bz) && beyond(i, j+beside[k][1], az, bz)) {
				continue
			}
			walk := false
			for _, z := range between {
				walk = walk || math.Abs(z-az) < stepUp-.02 && math.Abs(z-bz) < stepUp-.02
			}
			if walk {
				link(a, b, k, false)
				link(b, a, k+4, false)
				continue
			}
			if k&1 == 1 {
				continue
			}
			low, high, lowQ, top, foot, upK, downK := az, bz, q, b, a, k, k+4
			if az > bz {
				low, high, lowQ, top, foot, upK, downK = bz, az, q2, a, b, k+4, k
			}
			// Clear air over the lower one, and across at the higher.
			if !open(s.half, high, high+standHeight) || !open(s.touch[s.from[lowQ]:s.from[lowQ+1]], low, high+standHeight) {
				continue
			}
			if high-low <= hopHeight {
				link(foot, top, upK, true)
			} else {
				n.rim[top] = true
			}
			link(top, foot, downK, false)
		}
	}
}

// field is how far everywhere is from one place, going there, so that anyone
// can find their way by always going somewhere nearer. It's filled in a bit at a
// time, nearest first.
type field struct {
	ways  *ways
	goal  int32
	far   []int32
	rings [64][]int32 // Places waiting, by how far they are.
	ring  int
	idle  int
	done  bool
	shun  shun
}

// shun makes the ground in front of someone dear to cross, so that the way to
// them goes round behind.
type shun struct {
	on   bool
	at   Vec
	x, y float64
}

const (
	unreached = int32(1 << 30)
	shunReach = 70.0 // Ours.
)

func (f *field) begin(n *ways, goal int32, s *shun) {
	f.ways, f.goal, f.ring, f.idle, f.done = n, goal, 0, 0, false
	f.shun = shun{}
	if s != nil {
		f.shun = *s
	}
	if cap(f.far) < len(n.z) {
		f.far = make([]int32, len(n.z))
	}
	f.far = f.far[:len(n.z)]
	for i := range f.far {
		f.far[i] = unreached
	}
	for i := range f.rings {
		f.rings[i] = f.rings[i][:0]
	}
	if goal < 0 {
		f.done = true
		return
	}
	f.far[goal] = 0
	f.rings[0] = append(f.rings[0], goal)
}

// work fills in so many more places, and says when it's finished.
func (f *field) work(n *ways, count int) bool {
	for count > 0 && !f.done {
		q := f.rings[f.ring%64]
		if len(q) == 0 {
			f.ring++
			if f.idle++; f.idle > 64 {
				f.done = true
			}
			continue
		}
		f.idle = 0
		b := q[len(q)-1]
		f.rings[f.ring%64] = q[:len(q)-1]
		if f.far[b] != int32(f.ring) {
			continue // A shorter way has been found since.
		}
		count--
		at := int(n.square[b])
		for k, d := range beside {
			for a, end := n.in(at%n.across-d[0], at/n.across-d[1]); a < end; a++ {
				if n.link[a][k] != b {
					continue
				}
				cost := int32(5 + 2*(k&1))
				if n.hop[a]>>k&1 == 1 {
					cost += 8
				} else if n.z[a]-n.z[b] > 3 {
					cost += 3
				}
				if n.rim[b] {
					cost += 4 // Room to spare is better.
				}
				if f.shun.on {
					v := n.pos(a).sub(f.shun.at)
					if l := math.Hypot(v.X, v.Y); l < shunReach && v.X*f.shun.x+v.Y*f.shun.y > .5*l {
						cost *= 4
					}
				}
				if to := int32(f.ring) + min(cost, 63); to < f.far[a] {
					f.far[a] = to
					f.rings[to%64] = append(f.rings[to%64], a)
				}
			}
		}
	}
	return f.done
}

// next is where to go from a place to get nearer, and whether it takes a jump.
// It gives the same place when there's no way or it's there.
func (f *field) next(p int32) (int32, bool) {
	best, hop := p, false
	for k, to := range f.ways.link[p] {
		if to >= 0 && f.far[to] < f.far[best] {
			best, hop = to, f.ways.hop[p]>>k&1 == 1
		}
	}
	return best, hop
}
