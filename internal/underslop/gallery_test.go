// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"testing"
)

// All thirty have a line to say what they do, and are shown inside their places.
func TestGallery(t *testing.T) {
	t.Parallel()
	said := map[string]string{}
	const aspect = 1.8
	for i := range Breeds {
		b := &Breeds[i]
		if had := said[b.Does()]; b.Does() == "" || had != "" {
			t.Errorf("%s says %q, like %q", b.Name, b.Does(), had)
		}
		said[b.Does()] = b.Name
		q := Spot{Breed: i, X: .4, Y: -.3, Wide: .3, High: .35}
		for turn := Turn(0); turn < fullTurn; turn += fullTurn / 8 {
			q.Face = turn
			cam, s := Gallery([]Spot{q}, int64(turn/100), aspect)
			m := cam.Matrix(aspect)
			for _, p := range s.Slops {
				for _, k := range Model(int(p.Model)) {
					v := p.place(&k)
					to := func(n int) float64 {
						return float64(m[n])*v.X + float64(m[4+n])*v.Y + float64(m[8+n])*v.Z + float64(m[12+n])
					}
					x, y := to(0)/to(3), to(1)/to(3)
					if math.Abs(x-q.X) > q.Wide*.62 || y < q.Y-.05 || y > q.Y+q.High*1.12 {
						t.Fatalf("%s sticks out of its place: %.2f, %.2f", b.Name, x, y)
					}
				}
			}
		}
	}
}

// A name shows once a slop has been looked straight at for a moment, and never
// through a wall.
func TestNames(t *testing.T) {
	t.Parallel()
	m := TestRoom()
	m.Lairs[0].Slops = []string{"Sentry"}
	g := game(t, m, 1)
	g.quiet = true
	c, p, s := NewClock(g, 0), &g.Players[0], &g.Creatures[0]
	s.Feet = p.Feet.add(Vec{0, 20, 0})
	face := func(v Vec) {
		for range 60 {
			look, tilt := p.turnTo(v)
			p.Face, p.Tilt = (p.Face+look)&(fullTurn-1), p.Tilt+tilt
		}
	}
	face(s.Feet.add(Vec{0, 0, 2}))
	c.name()
	if c.Named() >= 0 {
		t.Error("the name shows at once")
	}
	for range namedAfter {
		c.name()
	}
	if n := c.Named(); n != s.Breed {
		t.Errorf("it's called %d, not %d", n, s.Breed)
	}
	p.Face = (p.Face + fullTurn/2) & (fullTurn - 1)
	for range namedFor {
		c.name()
	}
	if c.Named() >= 0 {
		t.Error("the name stays")
	}
	s.Feet = Vec{50, 100, 0} // Behind the room's north wall.
	face(s.Feet.add(Vec{0, 0, 2}))
	for range 2 * namedAfter {
		c.name()
	}
	if c.Named() >= 0 {
		t.Error("the name shows through a wall")
	}
}
