// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math/rand/v2"

// Rouse tells every slop where the first player is.
func (g *Game) Rouse() {
	g.notice(0)
	for i := range g.Creatures {
		c := &g.Creatures[i]
		if !c.awake {
			c.awake, c.prey = true, 0
		}
		c.noticed = g.Steps
	}
}

// GotThere says whether a slop is next to the first player or has a clear shot.
func (g *Game) GotThere(i int) bool {
	c, p := &g.Creatures[i], &g.Players[0]
	d := c.Feet.sub(p.Feet).length()
	return d < 15 || d < castReach && g.sees(c.eyeAt(), p.eyeAt())
}

// Waits says whether a slop's group stays put by its nature: a Sentry keeps to
// its place, and those with a Lure lie in wait for it.
func (g *Game) Waits(i int) bool {
	c := &g.Creatures[i]
	if Breeds[c.Breed].trade == stands {
		return true
	}
	for j := range g.Creatures {
		if o := &g.Creatures[j]; o.Group == c.Group && Breeds[o.Breed].trade == lures {
			return true
		}
	}
	return false
}

// Crowd puts the slops of somewhere so deep in the areas that are ready.
func (g *Game) Crowd(deep int) {
	g.Creatures, g.groups = nil, nil
	for _, l := range g.ground {
		g.people(l, deep)
	}
}

// Fill puts slops of every kind all over the areas that are ready, up to so many
// in each, and sets them all after the players.
func (g *Game) Fill(count int) {
	g.Creatures, g.groups = nil, nil
	r := rand.New(rand.NewPCG(4, 2))
	for _, l := range g.ground {
		n := l.world.ways
		home := n.at(l.world.Map.Starts[0].At)
		p := &group{area: l.n, at: n.pos(home)}
		p.home.begin(n, home, nil)
		g.groups = append(g.groups, p)
		for i := 0; i < count; {
			q := int32(r.IntN(len(n.z)))
			at := n.pos(q)
			if n.entry.far[q] == unreached || !g.fits(nil, at.X, at.Y, at.Z, standHeight) {
				continue
			}
			g.nextID++
			c := Creature{Fighter: standAt(Start{At: at}), Home: l.n, bit: 1 << i, post: at, was: at, spot: at}
			c.become(i % len(Breeds))
			c.ID, c.Area = g.nextID, l.n
			g.Creatures = append(g.Creatures, c)
			g.gather()
			i++
		}
	}
}

// Ground says how many areas are ready and how many places to stand they have.
func (g *Game) Ground() (areas, places int) {
	for _, l := range g.ground {
		places += len(l.world.ways.z)
	}
	return len(g.ground), places
}

// Alarm keeps every slop awake and after somebody.
func (g *Game) Alarm() {
	for i := range g.Players {
		g.notice(i)
	}
	for i := range g.Creatures {
		c := &g.Creatures[i]
		if !c.awake {
			c.awake, c.prey = true, i%len(g.Players)
		}
		c.noticed = g.Steps
	}
}

// Top is the highest place to stand at a spot in the first player's area.
func (g *Game) Top(x, y float64) Vec {
	w := g.area(g.Players[0].Area)
	return w.ways.pos(w.ways.at(Vec{x, y, 1e3}))
}

// MakingFor is where slops after a player are going.
func (g *Game) MakingFor(i int) Vec {
	t := &g.tracks[i]
	return t.in.pos(t.goal)
}

// Queues says whether a slop is right by where it's going, with someone on the
// spot already.
func (g *Game) Queues(i int) bool {
	t, c := &g.tracks[0], &g.Creatures[i]
	if !t.outOfReach || c.Feet.sub(t.in.pos(t.goal)).length() > 10 {
		return false
	}
	for j := range g.Creatures {
		if j != i && g.Creatures[j].Feet.sub(t.in.pos(t.goal)).length() < lookoutNear {
			return true
		}
	}
	return false
}
