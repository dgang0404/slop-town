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

func (g *Game) area(n int) *World {
	for _, l := range g.ground {
		if l.n == n {
			return l.world
		}
	}
	return nil
}

// makeReady keeps the area each player is in and those either side of it, and
// drops the rest. The ground a player can see or reach is then always there,
// and a land without end takes no more memory than a small one.
func (g *Game) makeReady() error {
	needed := func(n int) bool {
		for i := range g.Players {
			if d := n - g.Players[i].Area; d >= -1 && d <= 1 {
				return true
			}
		}
		return false
	}
	var next []loaded
	last := 0
	for i := range g.Players {
		last = max(last, g.Players[i].Area+1)
	}
	for n := range last + 1 {
		if !needed(n) {
			continue
		}
		if w := g.area(n); w != nil {
			next = append(next, loaded{n, w})
			continue
		}
		m, ok := g.land.Area(n)
		if !ok {
			continue
		}
		w, err := NewWorld(m)
		if err != nil {
			return fmt.Errorf("area %d: %w", n, err)
		}
		next = append(next, loaded{n, w})
	}
	g.ground = next
	return nil
}

// arrive notices when a player has come into another area. Someone in a
// passage between two still belongs to the one they left.
func (g *Game) arrive() {
	moved := false
	for i := range g.Players {
		p := &g.Players[i]
		for _, l := range g.ground {
			if l.n != p.Area && l.world.Map.Inside.holds(p.Feet) {
				p.Area, moved = l.n, true
				g.Reached = max(g.Reached, l.n+1)
				break
			}
		}
	}
	if moved && g.Err == nil {
		g.Err = g.makeReady()
	}
}
