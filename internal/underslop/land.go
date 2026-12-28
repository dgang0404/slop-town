// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "fmt"

// Land gives a game its ground, an area at a time. Areas are numbered from 0
// and all share one set of coordinates, so each joins onto the ones either
// side of it. Area must always give the same map for the same number, and says
// false when there's no such area.
//
// Whoever makes a place to walk round is one of these: the Underslop's map
// maker, a town's streets, or a single room.
type Land interface {
	Area(n int) (Map, bool)
}

// Only is a land of one area.
func Only(m Map) Land { return only{m} }

type only struct{ m Map }

func (o only) Area(n int) (Map, bool) { return o.m, n == 0 }

// Space is an upright box of room.
type Space struct{ Lo, Hi Vec }

func (s Space) holds(p Vec) bool {
	return p.X >= s.Lo.X && p.X < s.Hi.X && p.Y >= s.Lo.Y && p.Y < s.Hi.Y && p.Z >= s.Lo.Z && p.Z < s.Hi.Z
}

// loaded is an area that's ready to walk in.
type loaded struct {
	n     int
	world *World
}

// Worlds lists the areas that are ready now, for drawing.
func (g *Game) Worlds() []*World {
	g.worlds = g.worlds[:0]
	for _, l := range g.ground {
		g.worlds = append(g.worlds, l.world)
	}
	return g.worlds
}

// Inside is the area a player is in, for drawing.
func (g *Game) Inside(i int) *World { return g.area(g.Players[i].Area) }

func (g *Game) area(n int) *World {
	for _, l := range g.ground {
		if l.n == n {
			return l.world
		}
	}
	return nil
}

// away is how many areas the nearest player is from one.
func (g *Game) away(n int) int {
	best := 1 << 30
	for i := range g.Players {
		d := n - g.Players[i].Area
		best = min(best, max(d, -d))
	}
	return best
}

// makeReady keeps the area each player is in and those either side of it, and
// drops the rest. The ground a player can see or reach is then always there,
// and a land without end takes no more memory than a small one.
func (g *Game) makeReady() error {
	last := 0
	for i := range g.Players {
		last = max(last, g.Players[i].Area+1)
	}
	had := append(append([]loaded(nil), g.ground...), g.ahead...)
	var next, spare []loaded
	for n := range last + 2 {
		away := g.away(n)
		if away > 2 {
			continue
		}
		var w *World
		for _, l := range had {
			if l.n == n {
				w = l.world
			}
		}
		if away == 2 {
			if w != nil {
				spare = append(spare, loaded{n, w})
			}
			continue
		}
		if w == nil && g.making != nil && g.making.n == n {
			w = g.making.finish()
			g.making = nil
		}
		if w == nil {
			m, ok := g.land.Area(n)
			if !ok {
				continue
			}
			var err error
			if w, err = NewWorld(m); err != nil {
				return fmt.Errorf("area %d: %w", n, err)
			}
		}
		next = append(next, loaded{n, w})
	}
	g.ground, g.ahead = next, spare
	if g.making != nil && g.away(g.making.n) > 2 {
		g.making = nil
	}
	return nil
}

// aheadPerStep is how many solids of the area after next are made ready in a
// step, so that no one step has much to do. Ours, for speed only: how it's
// shared out never changes the game.
const aheadPerStep = 8

// prepare gets the areas two away ready, a little at a time.
func (g *Game) prepare() {
	if g.making != nil {
		if g.making.work(aheadPerStep) {
			g.ahead = append(g.ahead, loaded{g.making.n, g.making.w})
			g.making = nil
		}
		return
	}
	for i := range g.Players {
		for _, n := range [2]int{g.Players[i].Area + 2, g.Players[i].Area - 2} {
			if n < 0 || g.ended && n > g.Players[i].Area || g.area(n) != nil {
				continue
			}
			ready := false
			for _, l := range g.ahead {
				ready = ready || l.n == n
			}
			if ready {
				continue
			}
			m, ok := g.land.Area(n)
			if !ok {
				g.ended = true
				continue
			}
			made, err := newMaker(m)
			if err != nil {
				g.Err = fmt.Errorf("area %d: %w", n, err)
				return
			}
			made.n = n
			g.making = made
			return
		}
	}
}

// arrive notices when a player has come into another area. Someone in a
// passage between two still belongs to the one they left.
func (g *Game) arrive() {
	moved := false
	come := func(p *Fighter) bool {
		for _, l := range g.ground {
			if l.n != p.Area && l.world.Map.Inside.holds(p.Feet) {
				p.Area = l.n
				return true
			}
		}
		return false
	}
	for i := range g.Players {
		if p := &g.Players[i]; come(p) {
			moved = true
			g.Reached = max(g.Reached, p.Area+1)
		}
	}
	for i := range g.Creatures {
		come(&g.Creatures[i].Fighter)
	}
	if moved && g.Err == nil {
		g.Err = g.makeReady()
		g.hatch()
	}
}
