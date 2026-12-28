// SPDX-License-Identifier: GPL-3.0-or-later
package maps

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/underslop"
)

// The test's own idea of where a body fits and how it can move, kept apart from
// the engine's: a walker 2 feet wide and 6 tall on a grid of places 2 feet
// apart, who can step, jump just under 4 feet, and drop any distance.
const (
	apart = 2.0
	tall  = 6.0
	leap  = 3.98
	tiny  = 1e-3
	// bounce is as high as anyone gets by jumping as they land, again and again.
	bounce = 48.0
)

type spot struct {
	i, j int
	z    float64
}

type touching struct {
	s           *underslop.Solid
	bottom, top float64 // The top is at the nearest point to the walker.
}

type survey struct {
	m      underslop.Map
	x0, y0 float64
	w, h   int
	cells  [][]*underslop.Solid
	seen   map[[2]int][]touching
	stands map[[2]int][]float64
}

func look2(m underslop.Map, lo, hi underslop.Vec) *survey {
	s := &survey{m: m, x0: lo.X, y0: lo.Y, w: int((hi.X-lo.X)/apart) + 1, h: int((hi.Y-lo.Y)/apart) + 1,
		seen: map[[2]int][]touching{}, stands: map[[2]int][]float64{}}
	s.cells = make([][]*underslop.Solid, (s.w/8+2)*(s.h/8+2))
	for n := range m.Solids {
		o := &m.Solids[n]
		ax, ay, bx, by := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, p := range o.Corners {
			ax, ay, bx, by = min(ax, p.X), min(ay, p.Y), max(bx, p.X), max(by, p.Y)
		}
		at := func(v, from float64, most int) int {
			return int(max(0, min(float64(most), math.Floor((v-from)/(8*apart)))))
		}
		for j := at(ay-1, s.y0, s.h/8+1); j <= at(by+1, s.y0, s.h/8+1); j++ {
			for i := at(ax-1, s.x0, s.w/8+1); i <= at(bx+1, s.x0, s.w/8+1); i++ {
				k := j*(s.w/8+2) + i
				s.cells[k] = append(s.cells[k], o)
			}
		}
	}
	return s
}

// touch lists what a body at a place touches, looking from above.
func (s *survey) touch(x, y float64) []touching {
	i, j := int((x-s.x0)/(8*apart)), int((y-s.y0)/(8*apart))
	if x < s.x0 || y < s.y0 || i > s.w/8+1 || j > s.h/8+1 {
		return nil
	}
	var out []touching
	for _, o := range s.cells[j*(s.w/8+2)+i] {
		n := len(o.Corners)
		area, inside, best, bx, by := 0.0, true, math.Inf(1), x, y
		for k, a := range o.Corners {
			b := o.Corners[(k+1)%n]
			area += a.X*b.Y - b.X*a.Y
		}
		for k, a := range o.Corners {
			b := o.Corners[(k+1)%n]
			ex, ey := b.X-a.X, b.Y-a.Y
			if ((x-a.X)*ey-(y-a.Y)*ex)*area > 0 {
				inside = false
			}
			t := max(0, min(1, ((x-a.X)*ex+(y-a.Y)*ey)/(ex*ex+ey*ey)))
			px, py := a.X+t*ex, a.Y+t*ey
			if d := math.Hypot(x-px, y-py); d < best {
				best, bx, by = d, px, py
			}
		}
		if inside {
			bx, by = x, y
		} else if best >= 1-tiny {
			continue
		}
		out = append(out, touching{o, o.Bottom, o.Top + (bx-o.Corners[0].X)*o.SlopeX + (by-o.Corners[0].Y)*o.SlopeY})
	}
	return out
}

func room4(ts []touching, from, to float64) bool {
	for _, t := range ts {
		if t.top > from+tiny && t.bottom < to-tiny {
			return false
		}
	}
	return true
}

func floorsIn(ts []touching) []float64 {
	var out []float64
next:
	for _, t := range ts {
		if !room4(ts, t.top, t.top+tall) {
			continue
		}
		for _, z := range out {
			if math.Abs(z-t.top) < tiny {
				continue next
			}
		}
		out = append(out, t.top)
	}
	return out
}

func (s *survey) at(i, j int) ([]touching, []float64) {
	k := [2]int{i, j}
	if ts, ok := s.seen[k]; ok {
		return ts, s.stands[k]
	}
	ts := s.touch(s.x0+float64(i)*apart, s.y0+float64(j)*apart)
	s.seen[k], s.stands[k] = ts, floorsIn(ts)
	return ts, s.stands[k]
}

type move struct {
	to   spot
	walk bool
	hard bool // Only for someone bouncing.
}

func (s *survey) moves(a spot) []move {
	var out []move
	here, _ := s.at(a.i, a.j)
	for d := range 4 {
		i, j := a.i+[4]int{1, 0, -1, 0}[d], a.j+[4]int{0, 1, 0, -1}[d]
		there, zs := s.at(i, j)
		var half []float64
		for _, z := range zs {
			if math.Abs(z-a.z) < 2.5 {
				if half == nil {
					half = floorsIn(s.touch(s.x0+float64(a.i+i)*apart/2, s.y0+float64(a.j+j)*apart/2))
				}
				ok := false
				for _, h := range half {
					ok = ok || math.Abs(h-a.z) < 1.45 && math.Abs(h-z) < 1.45
				}
				if ok {
					out = append(out, move{to: spot{i, j, z}, walk: true})
					continue
				}
			}
			if z-a.z > bounce {
				continue
			}
			top := max(z, a.z)
			if room4(here, a.z, top+tall) && room4(there, z, top+tall) {
				out = append(out, move{to: spot{i, j, z}, hard: z-a.z > leap})
			}
		}
	}
	return out
}

func (s *survey) spotAt(v underslop.Vec) spot {
	return spot{int(math.Round((v.X - s.x0) / apart)), int(math.Round((v.Y - s.y0) / apart)), v.Z}
}

func (s *survey) where(a spot) underslop.Vec {
	return underslop.Vec{X: s.x0 + float64(a.i)*apart, Y: s.y0 + float64(a.j)*apart, Z: a.z}
}

func round(a spot) spot { a.z = math.Round(a.z*1e4) / 1e4; return a }

// roomy says there's a little to spare either side, more than a tight squeeze.
func (s *survey) roomy(a spot) bool {
	v := s.where(a)
	for d := range 4 {
		x, y := v.X+[4]float64{.4, 0, -.4, 0}[d], v.Y+[4]float64{0, .4, 0, -.4}[d]
		if !room4(s.touch(x, y), a.z+1.5, a.z+tall) {
			return false
		}
	}
	return true
}

// flood finds everywhere that can be got to, and how.
func (s *survey) flood(from spot, keep func(move) bool) map[spot]spot {
	came := map[spot]spot{round(from): from}
	for queue := []spot{round(from)}; len(queue) > 0; queue = queue[1:] {
		for _, m := range s.moves(queue[0]) {
			to := round(m.to)
			if _, been := came[to]; !been && keep(m) {
				came[to] = queue[0]
				queue = append(queue, to)
			}
		}
	}
	return came
}

// survey the whole of an area, with all its floors reachable and nowhere to get
// stuck, and give the way through it on foot.
func check(t *testing.T, name string, m underslop.Map, l look, start, end underslop.Vec, lo, hi underslop.Vec) []underslop.Vec {
	t.Helper()
	s := look2(m, lo, hi)
	from, to := round(s.spotAt(start)), round(s.spotAt(end))
	walked := s.flood(from, func(m move) bool { return m.walk && s.roomy(m.to) })
	if _, ok := walked[to]; !ok {
		s.sketch(t, walked, to)
		t.Errorf("%s: you can't walk from the way in to the way out", name)
		return nil
	}
	been := s.flood(from, func(m move) bool { return !m.hard })
	stood := map[*underslop.Solid]bool{}
	for a := range been {
		ts, _ := s.at(a.i, a.j)
		for _, k := range ts {
			if math.Abs(k.top-a.z) < 1e-3 {
				stood[k.s] = true
			}
		}
	}
	for i := range m.Solids {
		o := &m.Solids[i]
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, p := range o.Corners {
			x0, y0, x1, y1 = min(x0, p.X), min(y0, p.Y), max(x1, p.X), max(y1, p.Y)
		}
		if min(x1-x0, y1-y0) < apart || x1 <= lo.X || y1 <= lo.Y {
			continue // A step too narrow for the grid to be sure of, or the passage here.
		}
		if (o.Colour == l.floor || o.Colour == l.rise || o.Colour == l.ledge) && !stood[o] {
			t.Errorf("%s: nobody can get onto solid %d: %+v", name, i, *o)
		}
	}
	// Everywhere even a bounce of any height could put someone, they can get
	// back from on foot.
	anywhere := s.flood(from, func(move) bool { return true })
	back := map[spot][]spot{}
	for a := range anywhere {
		v := s.where(a)
		if v.X < lo.X || v.X > hi.X || v.Y < lo.Y || v.Y > hi.Y {
			t.Errorf("%s: someone can get outside, to %+v", name, v)
			return nil
		}
		for _, m := range s.moves(a) {
			if !m.hard {
				back[round(m.to)] = append(back[round(m.to)], a)
			}
		}
	}
	free := map[spot]bool{to: true}
	for queue := []spot{to}; len(queue) > 0; queue = queue[1:] {
		for _, a := range back[queue[0]] {
			if !free[a] {
				free[a] = true
				queue = append(queue, a)
			}
		}
	}
	stuck := 0
	for a := range anywhere {
		if !free[a] {
			if stuck++; stuck < 4 {
				t.Errorf("%s: stuck at %+v (from the corner: %.0f, %.0f, %.1f)", name, s.where(a), s.where(a).X-lo.X, s.where(a).Y-lo.Y, a.z-lo.Z)
			}
		}
	}
	if stuck > 0 {
		s.sketch(t, been, to)
	}
	var way []underslop.Vec
	for a := to; a != from; a = walked[a] {
		way = append(way, s.where(a))
	}
	for i, j := 0, len(way)-1; i < j; i, j = i+1, j-1 {
		way[i], way[j] = way[j], way[i]
	}
	return way
}

// follow walks the real engine along a way, running.
func follow(t *testing.T, name string, g *underslop.Game, way []underslop.Vec) bool {
	t.Helper()
	p := &g.Players[0]
	for _, v := range way {
		for n := 0; ; n++ {
			dx, dy := v.X-p.Feet.X, v.Y-p.Feet.Y
			if math.Hypot(dx, dy) < .3 {
				break
			}
			if n > 120 {
				t.Errorf("%s: the engine stops at %+v on the way to %+v", name, p.Feet, v)
				return false
			}
			look := underslop.Turn(math.Round(math.Atan2(dx, dy)/(2*math.Pi)*65536)) - p.Face
			g.Step([]underslop.Input{{Forward: 1, Run: true, Look: look}})
		}
	}
	return true
}

// quiet is a land with its slops taken out, for tests that only walk.
type quiet struct{ underslop.Land }

func (q quiet) Area(n int) (underslop.Map, bool) {
	m, ok := q.Land.Area(n)
	m.Slopless = true
	return m, ok
}

func TestEveryAreaCanBeWalked(t *testing.T) {
	const seeds, areas = 36, 3
	for seed := range int64(seeds) {
		t.Run("seed "+itoa(seed), func(t *testing.T) {
			t.Parallel()
			u := NewUnderslop(seed)
			g, err := underslop.NewGame(quiet{NewUnderslop(seed)}, seed, 1)
			if err != nil {
				t.Fatal(err)
			}
			at := g.Players[0].Feet
			for n := range areas {
				m, _ := u.Area(n)
				p := u.planOf(n)
				name := "seed " + itoa(seed) + ", area " + itoa(int64(n)) + ", " + m.Name
				lo, hi := m.Inside.Lo, m.Inside.Hi
				start := m.Starts[0].At
				start.X, start.Y = p.at.X+square/2, p.at.Y+square/2
				end := p.exitAt // Just inside the way out.
				if p.out == east {
					end.X -= 4
				} else {
					end.Y -= 4
				}
				way := check(t, name, closed(m, p), looks[p.kind], start, end, lo, hi)
				if way == nil {
					break
				}
				if n > 0 { // Through the passage, straight on.
					way = append([]underslop.Vec{at, start}, way...)
					for d := 2.0; d < passage+square/2; d += 2 {
						way = append(way, underslop.Vec{})
						copy(way[2:], way[1:])
						way[1] = toward(at, start, 1-(d/(passage+square/2)))
					}
				}
				if !follow(t, name, g, way) {
					break
				}
				if g.Err != nil || g.Reached != n+1 {
					t.Fatalf("%s: reached %d, %v", name, g.Reached, g.Err)
				}
				at = p.exitAt
			}
		})
	}
}

func toward(a, b underslop.Vec, k float64) underslop.Vec {
	return underslop.Vec{X: a.X + (b.X-a.X)*k, Y: a.Y + (b.Y-a.Y)*k}
}

// closed is an area with its two ways out bricked up on the outside, so that the
// survey stays in it.
func closed(m underslop.Map, p plan) underslop.Map {
	x0, y0 := p.at.X, p.at.Y
	x1, y1 := x0+float64(p.wide)*square, y0+float64(p.far)*square
	c := underslop.Colour{}
	m.Solids = append(m.Solids[:len(m.Solids):len(m.Solids)],
		underslop.Box(x0-9, y0-9, x0-1, y1+9, p.at.Z-200, p.at.Z+200, c), underslop.Box(x1+1, y0-9, x1+9, y1+9, p.at.Z-200, p.at.Z+200, c),
		underslop.Box(x0-9, y0-9, x1+9, y0-1, p.at.Z-200, p.at.Z+200, c), underslop.Box(x0-9, y1+1, x1+9, y1+9, p.at.Z-200, p.at.Z+200, c))
	return m
}

func itoa(n int64) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + itoa(n%10)
}

func TestTheStreetCanBeWalked(t *testing.T) {
	t.Parallel()
	m := Street()
	l := look{wall: m.Solids[1].Colour, floor: m.Solids[0].Colour, rise: c(0xff, 0xcf, 0x80), ledge: c(0xe0, 0x90, 0x80)}
	way := check(t, "the street", m, l, m.Starts[0].At, underslop.Vec{X: 234, Y: 58}, underslop.Vec{}, underslop.Vec{X: 240, Y: 116})
	g, err := underslop.NewGame(quiet{underslop.Only(m)}, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	follow(t, "the street", g, way)
}

func TestTheSameSeedGivesTheSameUnderslop(t *testing.T) {
	a, b, other := NewUnderslop(12), NewUnderslop(12), NewUnderslop(13)
	// In another order, too: an area made again after being dropped is the same.
	m5, _ := b.Area(5)
	for n := range 6 {
		x, _ := a.Area(n)
		y, _ := b.Area(n)
		if !reflect.DeepEqual(x, y) {
			t.Errorf("area %d differs", n)
		}
		if z, _ := other.Area(n); reflect.DeepEqual(x, z) {
			t.Errorf("area %d is the same for another seed", n)
		}
	}
	if again, _ := a.Area(5); !reflect.DeepEqual(again, m5) {
		t.Error("area 5 differs when asked for first")
	}
}

func TestAreasNeverShareGround(t *testing.T) {
	seen := map[Kind]int{}
	for seed := range int64(20) {
		u := NewUnderslop(seed)
		var all []underslop.Space
		for n := range 60 {
			p := u.planOf(n)
			seen[p.kind]++
			s := underslop.Space{Lo: p.at, Hi: underslop.Vec{X: p.at.X + float64(p.wide)*square, Y: p.at.Y + float64(p.far)*square}}
			for i, o := range all {
				if s.Lo.X < o.Hi.X && s.Hi.X > o.Lo.X && s.Lo.Y < o.Hi.Y && s.Hi.Y > o.Lo.Y {
					t.Fatalf("seed %d: areas %d and %d overlap", seed, i, n)
				}
			}
			all = append(all, s)
		}
	}
	for k := range kinds {
		if seen[k] < 100 {
			t.Errorf("only %d areas in 1200 are %s", seen[k], k)
		}
	}
}

// TestNobodyFallsOut sends four players about at random, mostly forward, and
// checks that there's always a floor under them.
func TestNobodyFallsOut(t *testing.T) {
	t.Parallel()
	for seed := range int64(12) {
		g, err := underslop.NewGame(quiet{NewUnderslop(seed)}, seed, 4)
		if err != nil {
			t.Fatal(err)
		}
		r := rand.New(rand.NewPCG(uint64(seed), 2))
		in := make([]underslop.Input, 4)
		for n := range 12_000 {
			if n%30 == 0 {
				for i := range in {
					in[i] = underslop.Input{Forward: 1, Side: int8(r.IntN(3) - 1), Run: true, Jump: r.IntN(2) == 0, Duck: r.IntN(9) == 0, Look: underslop.Turn(r.IntN(1601) - 800)}
				}
			}
			g.Step(in)
			if n%10 != 0 {
				continue
			}
			for i := range g.Players {
				p := &g.Players[i]
				under := false
				for _, w := range g.Worlds() {
					for k := range w.Map.Solids {
						o := &w.Map.Solids[k]
						if o.Bottom < p.Feet.Z && covers(o, p.Feet.X, p.Feet.Y) {
							under = true
							break
						}
					}
				}
				if !under {
					t.Fatalf("seed %d, step %d: nothing under player %d: %+v", seed, n, i, *p)
				}
			}
			if g.Err != nil {
				t.Fatal(g.Err)
			}
		}
	}
}

func covers(o *underslop.Solid, x, y float64) bool {
	left, right := false, false
	for k, a := range o.Corners {
		b := o.Corners[(k+1)%len(o.Corners)]
		v := (b.X-a.X)*(y-a.Y) - (b.Y-a.Y)*(x-a.X)
		left, right = left || v > 0, right || v < 0
	}
	return !left || !right
}

// sketch prints the heights got to, for finding out what went wrong.
func (s *survey) sketch(t *testing.T, been map[spot]spot, to spot) {
	if os.Getenv("UNDERSLOP_SKETCH") == "" {
		return
	}
	for j := s.h - 1; j >= 0; j-- {
		line := ""
		for i := range s.w {
			mark := "   ."
			if _, zs := s.at(i, j); len(zs) > 0 {
				mark = "   ?"
			}
			for a := range been {
				if a.i == i && a.j == j {
					mark = fmt.Sprintf("%4.0f", a.z-to.z)
					break
				}
			}
			line += mark
		}
		t.Log(line)
	}
}

// biggest is the area with the most solids among a few, of the kinds wanted.
func biggest(b *testing.B, seeds int64, city bool) (*Underslop, int) {
	var best *Underslop
	most, which := 0, 0
	for seed := range seeds {
		u := NewUnderslop(seed)
		for n := range 5 {
			if m, _ := u.Area(n); u.planOf(n).city == city && len(m.Solids) > most {
				best, which, most = u, n, len(m.Solids)
			}
		}
	}
	b.Logf("%d solids", most)
	return best, which
}

func BenchmarkPaintBiggestCity(b *testing.B) {
	u, n := biggest(b, 30, true)
	m, _ := u.Area(n)
	w, err := underslop.NewWorld(m)
	if err != nil {
		b.Fatal(err)
	}
	b.Logf("%d corners", len(w.Paint()))
	for b.Loop() {
		w.Paint()
	}
}

// Slops stand out by being brighter than anything in the places they live, and
// the parts of a place differ from each other.
func TestSlopsAreTheBrightest(t *testing.T) {
	bright := func(c underslop.Colour) float64 { return .3*float64(c.R) + .59*float64(c.G) + .11*float64(c.B) }
	for k, l := range looks {
		all := []underslop.Colour{l.floor, l.wall, l.post, l.cover, l.ledge, l.rise}
		for i, a := range all {
			for m := underslop.Fire; m <= underslop.Slop; m++ {
				// What leads up is gold, and next to it are a slop's rim and shape.
				if a != l.rise && bright(a) >= bright(m.Colour()) {
					t.Errorf("%s: %v is as bright as a slop of %s", Kind(k), a, m)
				}
			}
			for _, b := range all[i+1:] {
				if d := math.Abs(float64(a.R)-float64(b.R)) + math.Abs(float64(a.G)-float64(b.G)) + math.Abs(float64(a.B)-float64(b.B)); d < 40 {
					t.Errorf("%s: %v and %v look the same", Kind(k), a, b)
				}
			}
		}
	}
}

// Each of the thirty is easy to tell from everything a map is made of, near and
// far, in plain light and in the light round its own home: by how bright it
// is, and not only by its colour, which some people can't tell. This works the colours out as page/web/draw.js does.
func TestSlopsStandOut(t *testing.T) {
	type colour [3]float64
	bright := func(c colour) float64 { return .3*c[0] + .59*c[1] + .11*c[2] }
	mix := func(a, b colour, k float64) (c colour) {
		for i := range c {
			c[i] = a[i] + (b[i]-a[i])*k
		}
		return c
	}
	type backdrop struct {
		name string
		c    colour
		air  colour
	}
	var all []backdrop
	gather := func(name string, w *underslop.World) {
		d := w.Paint()
		area, sum := map[colour]float64{}, 0.0
		for i := 0; i < len(d); i += 3 {
			k := float64(d[i].Light) / 255
			u, v := [3]float32{d[i+1].X - d[i].X, d[i+1].Y - d[i].Y, d[i+1].Z - d[i].Z}, [3]float32{d[i+2].X - d[i].X, d[i+2].Y - d[i].Y, d[i+2].Z - d[i].Z}
			x, y, z := float64(u[1]*v[2]-u[2]*v[1]), float64(u[2]*v[0]-u[0]*v[2]), float64(u[0]*v[1]-u[1]*v[0])
			c := colour{math.Round(float64(d[i].R) * k), math.Round(float64(d[i].G) * k), math.Round(float64(d[i].B) * k)}
			a := math.Sqrt(x*x+y*y+z*z) / 2
			area[c], sum = area[c]+a, sum+a
		}
		air := w.Air()
		for c, a := range area {
			if a > sum/500 { // Not the smallest trimmings.
				all = append(all, backdrop{name, c, colour{float64(air.R), float64(air.G), float64(air.B)}})
			}
		}
	}
	for seed := range int64(32) {
		m, _ := NewUnderslop(seed).Area(0)
		w, err := underslop.NewWorld(m)
		if err != nil {
			t.Fatal(err)
		}
		gather(m.Name, w)
	}
	for _, m := range []underslop.Map{Street(), underslop.TestRoom()} {
		w, err := underslop.NewWorld(m)
		if err != nil {
			t.Fatal(err)
		}
		gather(m.Name, w)
	}
	for i := range underslop.Breeds {
		name := underslop.Breeds[i].Name
		land, _ := Named("room "+name, 1)
		g, err := underslop.NewGame(land, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		g.Players[0].Face = underslop.Degrees(0)
		homes := g.Homes(nil, underslop.Vec{})
		home := colour{float64(homes[0].Colour.R), float64(homes[0].Colour.G), float64(homes[0].Colour.B)}
		var slop colour
		seen := false
		for turn := 0; turn < 360 && !seen; turn += 45 {
			g.Players[0].Face = underslop.Degrees(float64(turn))
			for _, p := range underslop.NewClock(g, 0).Scene().Slops {
				if seen {
					break // What it carries comes after it.
				}
				seen = true
				shade, n := 0.0, 0.0
				for _, c := range underslop.Model(int(p.Model)) {
					if c.Tone == 0 {
						shade, n = shade+float64(c.Shade)/100, n+1
					}
				}
				for k := range slop {
					slop[k] = min(255, float64(p.Colour[k])*255*shade/n*(.35+.75*.84))
				}
			}
		}
		if !seen {
			t.Fatalf("%s can't be seen in its room", name)
		}
		least, where := math.Inf(1), "" // How far apart in light alone, out of 255.
		for _, b := range all {
			for _, tint := range []float64{0, .3, .6} {
				for _, fog := range []float64{0, .5, 1} {
					s, m := mix(slop, b.air, .3*fog), mix(mix(b.c, home, tint), b.air, .85*fog)
					apart := math.Abs(bright(s) - bright(m))
					if apart < least {
						least, where = apart, fmt.Sprintf("%s %.0f, tint %.1f, far %.1f", b.name, m, tint, fog)
					}
				}
			}
		}
		t.Logf("%-20s %.0f: %s", name, least, where)
		if least < 25 {
			t.Errorf("%s hardly shows: %.0f, against %s", name, least, where)
		}
	}
}

func BenchmarkMakeBiggestCity(b *testing.B) {
	u, n := biggest(b, 30, true)
	for b.Loop() {
		m, _ := u.Area(n)
		if _, err := underslop.NewWorld(m); err != nil {
			b.Fatal(err)
		}
	}
}

// Every area has slops in it, the first the fewest, and the same seed always has
// the same ones.
func TestSlopsWaitInEveryArea(t *testing.T) {
	t.Parallel()
	first, second, most := 0, 0, 0
	for seed := range int64(24) {
		who := func() (list []string, in [2]int) {
			g, err := underslop.NewGame(NewUnderslop(seed), seed, 1)
			if err != nil {
				t.Fatal(err)
			}
			for i := range g.Creatures { // The first area and the next are ready.
				c := &g.Creatures[i]
				in[c.Home]++
				list = append(list, fmt.Sprint(c.Home, c.Group, underslop.Breeds[c.Breed].Name, c.Feet))
			}
			return list, in
		}
		a, in := who()
		if b, _ := who(); !slices.Equal(a, b) {
			t.Errorf("seed %d: not the same twice", seed)
		}
		if in[0] == 0 || in[1] == 0 {
			t.Errorf("seed %d: %v slops", seed, in)
		}
		first, second, most = first+in[0], second+in[1], max(most, in[0], in[1])
	}
	t.Logf("%.1f in the first area, %.1f in the second, and never more than %d", float64(first)/24, float64(second)/24, most)
}
