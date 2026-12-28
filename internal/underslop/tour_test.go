// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "testing"

// The view behind the opening screen drifts smoothly near the start, never
// inside anything, and the game doesn't move on for it.
func TestTour(t *testing.T) {
	t.Parallel()
	g := game(t, TestRoom(), 1)
	c := NewClock(g, 0)
	c.Tour = NewTour(g, 3)
	start, was, furthest := g.Players[0].Feet, c.Camera(), 0.0
	for range 120 * 30 {
		c.Tour.Advance(1.0 / 30)
		now := c.Camera()
		if d := now.Eye.sub(was.Eye).length(); d > .5 {
			t.Fatalf("it jumped %.1f feet to %.1f", d, now.Eye)
		}
		if turn := (now.Face - was.Face) & (fullTurn - 1); turn > 400 && turn < fullTurn-400 {
			t.Fatalf("it turned %d at once", turn)
		}
		if _, _, on := g.ray(was.Eye, now.Eye, 0); on != nil {
			t.Fatalf("it went into something at %.1f", now.Eye)
		}
		furthest, was = max(furthest, now.Eye.sub(start).length()), now
	}
	if furthest < tourNear/2 || furthest > tourFar+10 {
		t.Errorf("it went %.0f feet from the start", furthest)
	}
	if g.Steps != 0 || g.Players[0].Feet != start {
		t.Error("the game moved on")
	}
	if len(c.Scene().Slops) == 0 && len(g.Creatures) == 0 {
		t.Error("there's nothing to see")
	}
}
