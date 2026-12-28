// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import "math"

// mostCatchUp is the most steps taken for one picture. A computer too slow to
// keep up plays slower, not in jumps. Ours, not the plan's.
const mostCatchUp = StepsPerSecond / 4

// Clock fits a game's fixed steps to pictures drawn at any rate, for one
// player at one screen.
type Clock struct {
	Game *Game
	Me   int

	// Calm keeps the view from widening at fire's speed.
	Calm bool
	wide float64

	// Tour, if there is one, is where the view is from instead of the player's
	// eyes, before a game begins.
	Tour *Tour

	owed   float64 // Seconds not yet played.
	asked  Input   // Asked for since the last step.
	before []Fighter
	// slopsBefore is where the slops were a step ago.
	slopsBefore []slopAt
	// Whom the player is looking at and for how many steps, and whose name shows and
	// for how many more. IDs, or 0.
	looking, looked, named, lost int
}

type slopAt struct {
	id   int
	feet Vec
}

// NewClock starts a clock on a game for one of its players.
func NewClock(g *Game, me int) *Clock {
	return &Clock{Game: g, Me: me, before: append([]Fighter(nil), g.Players...)}
}

// Advance plays the steps that fit in the seconds since the last picture. The
// keys are as they are now; the look and tilt are how far the mouse has moved
// since the last call. Nothing is lost between steps, however quick the tap.
func (c *Clock) Advance(seconds float64, in Input) {
	held := in
	c.asked = in.with(c.asked)
	if !(seconds > 0) {
		return
	}
	c.owed = min(c.owed+seconds, mostCatchUp*dt)
	stepped := c.owed >= dt
	for c.owed >= dt {
		c.owed -= dt
		copy(c.before, c.Game.Players)
		c.slopsBefore = c.slopsBefore[:0]
		for i := range c.Game.Creatures {
			f := &c.Game.Creatures[i].Fighter
			c.slopsBefore = append(c.slopsBefore, slopAt{f.ID, f.Feet})
		}
		var inputs [MaxPlayers]Input
		inputs[c.Me] = c.asked
		c.Game.Step(inputs[:len(c.Game.Players)])
		c.name()
		if want := c.Game.Players[c.Me].Rush(); c.Calm {
			c.wide = 0
		} else {
			c.wide += (want - c.wide) * 6 * dt // Over a moment, so that a wall doesn't jolt it.
		}
		c.asked = held
		c.asked.Look, c.asked.Tilt = 0, 0
	}
	if stepped {
		c.asked = Input{} // It's all been played, so the same key can be pressed again at once.
	}
}

// with adds what was asked for before and hasn't been played yet. Only the keys
// that are pressed, not held, are kept, and how far the mouse has moved.
func (in Input) with(was Input) Input {
	in.Look += was.Look
	in.Tilt += was.Tilt
	for _, k := range [][2]*bool{{&in.Jump, &was.Jump}, {&in.Cast, &was.Cast}, {&in.Swing, &was.Swing}, {&in.Dodge, &was.Dodge},
		{&in.Power, &was.Power}, {&in.Next, &was.Next}, {&in.LetGo, &was.LetGo}, {&in.DrinkHealth, &was.DrinkHealth}, {&in.DrinkShield, &was.DrinkShield}} {
		*k[0] = *k[0] || *k[1]
	}
	if in.Magic == NoMagic {
		in.Magic = was.Magic
	}
	return in
}

// Camera is what the player sees now, part way between the last two steps. The
// mouse is answered at once, without waiting for a step.
func (c *Clock) Camera() Camera {
	if c.Tour != nil {
		return c.Tour.Camera()
	}
	p := &c.Game.Players[c.Me]
	face, tilt := turned(p, c.asked.Look, c.asked.Tilt)
	if p.swing > 0 { // On its way round after a wall.
		left := float64(p.swing)
		face += Turn(p.swung(left-c.owed*StepsPerSecond) - p.swung(left))
	}
	return Camera{Eye: c.eye(c.Me), Face: face, Tilt: tilt, Wide: c.wide}
}

func (c *Clock) between(i int) Vec {
	a, b := c.before[i].Feet, c.Game.Players[i].Feet
	if b.sub(a).length() > 5 {
		return b // Put back at the start: don't slide there.
	}
	return a.toward(b, c.owed*StepsPerSecond)
}

func (c *Clock) eye(i int) Vec {
	at := c.between(i)
	a, b := c.before[i].Eye, c.Game.Players[i].Eye
	at.Z += a + (b-a)*c.owed*StepsPerSecond
	return at
}

// playerColours tell players apart until magic gives each their own.
var playerColours = [MaxPlayers]Colour{{255, 207, 128}, {127, 214, 220}, {169, 219, 162}, {224, 176, 230}}

// Figure is a plain standing shape for a player: a body and a head.
func Figure(feet Vec, height float64, c Colour) []Solid {
	neck := feet.Z + math.Max(height-1.4, height/2)
	return []Solid{
		Pillar(feet.X, feet.Y, bodyRadius, 6, feet.Z, neck, c),
		Pillar(feet.X, feet.Y, 0.5, 6, neck, feet.Z+height, c),
	}
}
