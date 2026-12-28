// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "testing"

func TestFrameRateDoesNotChangeTheGame(t *testing.T) {
	// 60 steps' worth of time, given out in different-sized pieces.
	play := func(pictures int) Fighter {
		c := NewClock(game(t, quiet(TestRoom()), 1), 0)
		for range pictures {
			c.Advance(4.0/float64(pictures), Input{Forward: 1, Run: true})
		}
		for c.Game.Steps < 4*StepsPerSecond {
			c.Advance(dt, Input{Forward: 1, Run: true})
		}
		return c.Game.Players[0]
	}
	if a, b := play(100), play(700); a != b {
		t.Fatalf("different frame rates gave different games:\n%+v\n%+v", a, b)
	}
}

func TestATapBetweenStepsStillJumps(t *testing.T) {
	c := NewClock(game(t, flat(Vec{}), 1), 0)
	c.Advance(0.001, Input{Jump: true})
	c.Advance(0.03, Input{})
	if c.Game.Players[0].Grounded {
		t.Error("a quick tap was lost")
	}
}

// Q can be pressed as fast as pictures come, at any rate, and goes through every
// magic without missing a press.
func TestFlippingFast(t *testing.T) {
	for _, rate := range []float64{20, 30, 60, 144} {
		g := game(t, quiet(flat(Vec{})), 1)
		c := NewClock(g, 0)
		p := &g.Players[0]
		for i := range 18 {
			from := p.Magic
			c.Advance(1/rate, Input{Next: true})
			for step := g.Steps; g.Steps < step+2; {
				c.Advance(1/rate, Input{})
			}
			if want := from%Slop + 1; p.Magic != want {
				t.Fatalf("press %d at %.0f pictures a second: %s after %s", i+1, rate, p.Magic, from)
			}
		}
	}
}
