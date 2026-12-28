// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"testing"
)

// Jumping as you land adds a jump to the bounce, a little early or late as well,
// or by holding the key, and a run of them goes higher and higher up to a limit.
func TestJumpingWithABounce(t *testing.T) {
	// first gives how high the first bounce from 10 feet goes, with the key pressed
	// so many steps after landing (before, if it's less than nought).
	first := func(when int, hold bool) float64 {
		land := 0
		for try := range 2 {
			g := game(t, plain(), 1)
			g.ground[0].world.highest = 1000
			p := &g.Players[0]
			p.Feet.Z, p.Peak, p.Grounded = 10, 10, false
			for n := 0; ; n++ {
				alone(g, 1, Input{Jump: try == 1 && (n == land+when || hold && n >= land+when)})
				if p.Bounces > 0 && try == 0 {
					land = n
					break
				}
				if p.Bounces > 0 && n > land+springLate+2 && p.Speed.Z <= 0 {
					return p.Peak
				}
			}
		}
		return 0
	}
	timed := math.Pow(math.Sqrt(5)+math.Sqrt(jumpHeight), 2)
	near(t, "right on landing", first(0, false), timed, .01)
	near(t, "just before", first(-8, false), timed, .01)
	near(t, "held", first(-25, true), timed, .01)
	if high := first(5, false); high < timed-2 || high > timed {
		t.Errorf("just after: %.1f feet, and %.1f on landing", high, timed)
	}
	near(t, "far too early", first(-14, false), 5, .01)
	near(t, "too late", first(springLate+1, false), 5, .01)

	// A run of them, and then with a low top to the world.
	for _, c := range []struct{ highest, least, most float64 }{{1000, 40, springMost + .1}, {30, 20, 30 - springClear + .1}} {
		g := game(t, plain(), 1)
		g.ground[0].world.highest = c.highest
		p := &g.Players[0]
		p.Feet.Z, p.Peak, p.Grounded = 5, 5, false
		last, high := 0.0, 0.0
		for range 60 * StepsPerSecond {
			was := p.Bounces
			alone(g, 1, Input{Jump: true})
			if high = max(high, p.Feet.Z); p.Bounces > was {
				if was > 0 && high < min(last, c.most-3) {
					t.Errorf("it stopped building at %.1f, after %.1f", high, last)
				}
				last, high = high, 0
			}
		}
		if last < c.least || last > c.most {
			t.Errorf("a run of them got to %.1f feet, not %.0f to %.0f", last, c.least, c.most)
		}
	}
	g := game(t, plain(), 1)
	if alone(g, 300, Input{Jump: true}); !g.Players[0].Grounded {
		t.Error("holding the key on the level goes on jumping")
	}
}

// A wall turns the view of somebody racing the way it throws them, within a
// quarter of a second and never the long way round, unless they only brushed it
// or don't want it to.
func TestAWallTurnsYouRound(t *testing.T) {
	for _, c := range []struct {
		name        string
		angle, back float64 // Racing at a wall to the north: which way, and which way after.
		follows     bool
		mouse       Turn
	}{
		{"straight on", 0, 180, true, 0}, {"at a slant", 30, 150, true, 0}, {"the other way", -30, -150, true, 0},
		{"a brush", 75, 75, true, 0}, {"not wanted", 0, 0, false, 0}, {"with the mouse", 0, 180, true, 100},
	} {
		g := game(t, plain(Box(-500, 80, 500, 81, 0, 60, grey)), 1)
		p := &g.Players[0]
		p.Face = Degrees(c.angle) & (fullTurn - 1)
		flatOut(g)
		p.powerLeft = runSteps
		in := Input{Forward: 1, Run: true, Follows: c.follows}
		for n := 0; p.throws == 0 && n < 600; n++ {
			alone(g, 1, in)
		}
		if p.throws == 0 && c.name != "a brush" {
			t.Errorf("%s: never thrown", c.name)
			continue
		}
		speed := math.Hypot(p.Speed.X, p.Speed.Y)
		in.Look = c.mouse
		turned, way := Turn(0), Turn(0)
		for range swingFor {
			was := p.Face
			alone(g, 1, in)
			d := shortest(p.Face - was)
			if turned += d; way*d < 0 {
				t.Errorf("%s: it turned back on itself", c.name)
			}
			way = max(-1, min(1, way+d))
		}
		mouse := Turn(swingFor) * c.mouse
		if turned > fullTurn/2+mouse+1 || turned < -fullTurn/2-1 {
			t.Errorf("%s: went the long way round", c.name)
		}
		if d := shortest(p.Face - Degrees(c.back) - mouse); d > 200 || d < -200 {
			t.Errorf("%s: looking %.0f degrees, not %.0f", c.name, float64(p.Face)*360/float64(fullTurn), c.back)
		}
		if c.name == "straight on" {
			if p.Speed.Y > -45 || speed < 50 {
				t.Errorf("thrown back at %.0f and then %.0f", speed, p.Speed.Y)
			}
			if alone(g, 60, in); p.Speed.Y > -raceSpeed || p.Feet.Y > 40 {
				t.Errorf("a second later it isn't racing the other way: %+v at %+v", p.Speed, p.Feet)
			}
		}
	}
}

// In corners and narrow ways nobody is spun about, or gets inside a wall.
func TestNobodyIsShakenAbout(t *testing.T) {
	for name, walls := range map[string][]Solid{
		"a narrow way": {Box(-6, -400, -5, 400, 0, 60, grey), Box(5, -400, 6, 400, 0, 60, grey)},
		"a corner":     {Box(-400, 60, 60, 61, 0, 60, grey), Box(60, -400, 61, 61, 0, 60, grey)},
	} {
		most := 0
		for angle := 0.0; angle < 360; angle += 15 {
			g := game(t, plain(walls...), 1)
			p := &g.Players[0]
			p.Face = Degrees(angle)
			flatOut(g)
			p.powerLeft = runSteps
			back, way, when := 0, Turn(0), 0
			for n := range 6 * StepsPerSecond {
				was := p.Face
				alone(g, 1, Input{Forward: 1, Run: true, Follows: true})
				if d := shortest(p.Face - was); d != 0 {
					if d*way < 0 && n-when < StepsPerSecond/2 {
						back++
					}
					way, when = max(-1, min(1, d)), n
				}
				for i := range g.ground[0].world.Map.Solids {
					s := &g.ground[0].world.Map.Solids[i]
					if _, _, _, _, away := s.nearest(p.Feet.X, p.Feet.Y); s.Top > 1 && away < bodyRadius-1e-4 {
						t.Fatalf("%s at %.0f degrees: inside a wall at %+v", name, angle, p.Feet)
					}
				}
			}
			most = max(most, back)
		}
		t.Logf("%s: the view went back and forth at most %d times in 6 seconds", name, most)
		if most > 3 {
			t.Errorf("%s: too often", name)
		}
	}
}
