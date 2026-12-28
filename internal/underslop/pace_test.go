// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"math"
	"testing"
)

// Fire's speed builds up over a moment, sweeps round a turn, and dies down.
func TestRacing(t *testing.T) {
	t.Parallel()
	g := game(t, plain(), 1)
	p := &g.Players[0]
	at := func() float64 { return math.Hypot(p.Speed.X, p.Speed.Y) }
	alone(g, 1, Input{Power: true})
	alone(g, 15, Input{Forward: 1})
	if v := at(); v < moveSpeed || v > 35 {
		t.Errorf("%.1f after a quarter of a second", v)
	}
	alone(g, 45, Input{Forward: 1})
	near(t, "racing", at(), raceSpeed, .5)
	alone(g, 30, Input{Forward: 1, Run: true})
	near(t, "racing with the sprint on", at(), raceSprint, .5)
	if p.Rush() < .99 {
		t.Errorf("rush is %.2f", p.Rush())
	}
	was := p.Feet
	alone(g, 10, Input{Side: 1, Run: true}) // Now go right: it can't at once.
	if went := p.Feet.sub(was); went.Y < 4 || went.X < .5 {
		t.Errorf("a turn went %+v", went)
	}
	alone(g, 60, Input{Side: 1, Run: true})
	if p.Speed.X < 40 || p.Speed.Y > 6 {
		t.Errorf("a second later: %+v", p.Speed)
	}
	alone(g, 60, Input{})
	if at() != 0 {
		t.Errorf("still going at %.1f a second after letting go", at())
	}
	if alone(g, 60, Input{Forward: 1, Run: true}); at() < 40 {
		t.Errorf("only %.1f after setting off again", at())
	}
	p.powerLeft = 1
	alone(g, 90, Input{Forward: 1, Run: true})
	near(t, "after the power ends", at(), sprintSpeed, .01)
}

// Nobody goes through anything at the most speed there is: not the thinnest
// wall, nor a slop, nor when the computer is so slow that many steps come at
// once.
func TestRacingStopsAtThings(t *testing.T) {
	t.Parallel()
	for _, thick := range []float64{.02, 1} {
		for _, angle := range []float64{0, 20, 45, 70} {
			for _, pictures := range []float64{60, 4} {
				g := game(t, plain(Box(-500, 60, 500, 60+thick, 0, 60, grey)), 1)
				p := &g.Players[0]
				p.Face = Degrees(angle)
				c := NewClock(g, 0)
				c.Advance(dt, Input{Power: true})
				fastest := 0.0
				for range int(4 * pictures) {
					c.Advance(1/pictures, Input{Forward: 1, Run: true})
					fastest = max(fastest, math.Hypot(p.Speed.X, p.Speed.Y))
					if p.Feet.Y > 59+1e-6 {
						t.Fatalf("%.2f feet thick, %.0f degrees, %.0f pictures: went through to %+v", thick, angle, pictures, p.Feet)
					}
				}
				if pictures == 60 && fastest < 45 {
					t.Errorf("%.0f degrees: only got to %.1f", angle, fastest)
				}
			}
		}
	}
	for breed := range Breeds {
		g, p, o := duel(t, 60, Fire)
		g.Creatures[0].become(breed)
		o.Health = 1000
		at, touched := o.Feet, false
		p.Face = p.Face + p.bearing(at)
		alone(g, 1, Input{Power: true})
		for range 90 {
			alone(g, 1, Input{Forward: 1, Run: true})
			d := p.Feet.sub(at)
			if d.length() < 1.99 || d.X > 0 {
				t.Fatalf("raced into a %s: %+v", Breeds[breed].Name, d)
			}
			touched = touched || d.length() < 2.1
		}
		if !touched {
			t.Errorf("never got to the %s", Breeds[breed].Name)
		}
	}
}

// Between two walls somebody can go from one to the other and back, again and
// again, always at half the speed they hit it with.
func TestWallsCanBeChained(t *testing.T) {
	g := game(t, plain(Box(-30, -500, -29, 500, 0, 60, grey), Box(29, -500, 30, 500, 0, 60, grey)), 1)
	p := &g.Players[0]
	p.Face = Degrees(90)
	alone(g, 1, Input{Power: true})
	side, throws := int8(1), 0
	for range 10 * StepsPerSecond {
		was, before := p.ping, math.Hypot(p.Speed.X, p.Speed.Y)
		alone(g, 1, Input{Forward: side, Run: true})
		if p.ping == pingSteps && was < pingSteps {
			throws++
			side = -side // Go with it, to the other wall.
			if now := math.Hypot(p.Speed.X, p.Speed.Y); now > before/2+1 {
				t.Errorf("thrown at %.1f after hitting at %.1f", now, before)
			}
		}
	}
	if throws < 6 {
		t.Errorf("only %d throws in ten seconds", throws)
	}
	t.Logf("%d throws in ten seconds", throws)
}

// The quick slops catch somebody who isn't sprinting, the slow ones can't, and
// only fire's speed catches a sprint.
func TestWhoCanCatchYou(t *testing.T) {
	quick, slow := 0, 0
	for i := range Breeds {
		var c Creature
		c.become(i)
		run := c.quickest(true)
		if run >= sprintSpeed {
			t.Errorf("a %s runs at %.1f without fire's speed", Breeds[i].Name, run)
		}
		if run > moveSpeed {
			quick++
		} else {
			slow++
		}
	}
	t.Logf("%d quick, %d slow", quick, slow)
	if quick < 8 || slow < 8 {
		t.Errorf("%d quick and %d slow", quick, slow)
	}
	var c Creature
	c.become(BreedNamed("Pursuer"))
	if c.powerLeft = 1; c.quickest(true) <= sprintSpeed {
		t.Errorf("a Pursuer at fire's speed goes %.1f", c.quickest(true))
	}
}
