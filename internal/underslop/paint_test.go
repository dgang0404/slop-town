// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"slices"
	"testing"
)

func (d Dot) at() Vec { return Vec{float64(d.X), float64(d.Y), float64(d.Z)} }

// Every face is closed and is seen from outside, whatever the shape, and the rim
// round it from inside.
func TestFacesPointOutward(t *testing.T) {
	for _, s := range []Solid{Box(3, 4, 9, 6, -2, 5, grey), RampEast(0, 0, 10, 4, 0, 0, 5, grey), RampNorth(0, 0, 4, 10, 0, 6, 1, grey),
		Pillar(0, 0, 2, 3, 0, 4, grey), Pillar(5, 5, 3, 9, 1, 2, grey), Wall(Point{1, 1}, Point{7, 9}, 1, 0, 8, grey)} {
		tidy, err := s.tidy()
		if err != nil {
			t.Fatal(err)
		}
		sh := makeShape(&tidy)
		mid := sh.low[0].add(sh.high[0]).add(sh.low[len(sh.low)/2]).add(sh.high[len(sh.low)/2]).scale(.25)
		for name, sign := range map[string]float64{"solid": 1, "rim": -1} {
			var m mesh
			if name == "solid" {
				m.solid(&sh)
			} else {
				m.rim(&sh, .1)
			}
			if len(m.out) != 12*len(sh.low)-12 {
				t.Fatalf("%s: %d corners", name, len(m.out))
			}
			var all Vec
			for i := 0; i < len(m.out); i += 3 {
				a, b, c := m.out[i].at(), m.out[i+1].at(), m.out[i+2].at()
				n := cross(b.sub(a), c.sub(a))
				all = all.add(n)
				if n.dot(a.sub(mid))*sign < -1e-6 {
					t.Errorf("%s: a face of %v points the wrong way", name, s)
				}
			}
			if all.length() > 1e-3 {
				t.Errorf("%s: %v has a hole in it", name, s)
			}
		}
	}
}

func TestTheCameraSeesWhatItShould(t *testing.T) {
	see := func(c Camera, v Vec) (x, y, depth, w float64) {
		m := c.Matrix(16.0 / 9)
		at := func(row int) float64 {
			return float64(m[row])*v.X + float64(m[4+row])*v.Y + float64(m[8+row])*v.Z + float64(m[12+row])
		}
		w = at(3)
		return at(0) / w, at(1) / w, at(2) / w, w
	}
	for _, turn := range []float64{0, 37, 90, 200, 300} {
		for _, tilt := range []float64{0, 30, -50} {
			c := Camera{Face: Degrees(turn), Tilt: Degrees(tilt)}
			p := Fighter{Face: c.Face, Tilt: c.Tilt}
			sin, cos := c.Face.sincos()
			ahead, right := p.aim(), Vec{cos, -sin, 0}
			if x, y, d, w := see(c, ahead.scale(20)); math.Abs(x)+math.Abs(y) > 1e-4 || d < -1 || d > 1 || math.Abs(w-20) > .01 {
				t.Errorf("facing %v, %v: what it looks at is at %v, %v, %v", turn, tilt, x, y, d)
			}
			if x, y, _, _ := see(c, ahead.scale(20).add(right)); x < .01 || math.Abs(y) > 1e-4 {
				t.Errorf("facing %v, %v: what's to the right is at %v, %v", turn, tilt, x, y)
			}
			if _, y, _, _ := see(c, ahead.scale(20).add(Vec{0, 0, 1})); y < .01 {
				t.Errorf("facing %v, %v: what's above is at %v", turn, tilt, y)
			}
			if _, _, near, _ := see(c, ahead.scale(5)); near >= func() float64 { _, _, d, _ := see(c, ahead.scale(20)); return d }() {
				t.Error("near things are behind far ones")
			}
		}
	}
	// Wider at fire's speed.
	still, _, _, _ := see(Camera{}, Vec{5, 20, 0})
	fast, _, _, _ := see(Camera{Wide: 1}, Vec{5, 20, 0})
	if fast >= still {
		t.Error("the view isn't any wider at speed")
	}
}

// The whole map is painted, the same each time, and every slop and weapon has
// something to show.
func TestPaint(t *testing.T) {
	t.Parallel()
	w, err := NewWorld(TestRoom())
	if err != nil {
		t.Fatal(err)
	}
	a := w.Paint()
	want := 12*len(w.Map.Marks) + 6*len(w.Map.Trim)
	for i := range w.shapes {
		want += 12*len(w.shapes[i].low) - 12
	}
	if len(a) != want || !slices.Equal(a, w.Paint()) {
		t.Errorf("%d corners, not %d, or not the same twice", len(a), want)
	}
	for i := range Breeds {
		g := game(t, plain(), 1)
		g.Creatures = append(g.Creatures, Creature{Fighter: standAt(Start{At: Vec{0, 12, 0}}), Breed: i})
		g.Creatures[0].become(i)
		clock := NewClock(g, 0)
		scene := clock.Scene()
		if out := scene.Paint(nil, clock.Camera().Eye); len(scene.Slops) != 1+len(carried(nil, &g.Creatures[0], Vec{}, 0, Vec{})) || len(out)%3 != 0 {
			t.Errorf("%s: %d models and %d corners", Breeds[i].Name, len(scene.Slops), len(out))
		}
		g.Players[0].Face, g.Creatures[0].Feet = Degrees(180), Vec{0, 60, 0}
		if len(clock.Scene().Slops) != 0 {
			t.Errorf("%s is drawn while it's behind", Breeds[i].Name)
		}
		g.Players[0].Face = 0
		if homes := g.Homes(nil, Vec{}); len(homes) != 1 || homes[0].Colour != homeColour(Breeds[i].Magic) {
			t.Errorf("%s: homes %v", Breeds[i].Name, homes)
		}
		g.Creatures[0].Health = 0
		if len(g.Homes(nil, Vec{})) != 0 {
			t.Error("a beaten slop still colours the place")
		}
	}
	for weapon := Sword; weapon <= BareHands; weapon++ {
		for _, p := range []Fighter{{}, {Combat: Combat{Guarding: true}}, {Combat: Combat{Held: 20}}, {Combat: Combat{Swung: 5}}, {Combat: Combat{Drinking: 30}}} {
			p.Health, p.Magic = 10, Fire
			p.Hold(weapon)
			out := p.Front(nil, 0, 1.6, false)
			if len(out) < 30 || len(out)%3 != 0 {
				t.Errorf("%v: %d corners", weapon, len(out))
			}
			for i := 0; i+2 < len(out); i += 3 {
				if cross(out[i+1].at().sub(out[i].at()), out[i+2].at().sub(out[i].at())).Z == 0 {
					t.Errorf("%v: a piece of nothing", weapon)
				}
			}
		}
	}
}
