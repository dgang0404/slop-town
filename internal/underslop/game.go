// SPDX-License-Identifier: GPL-3.0-or-later
package underslop

import (
	"errors"
	"fmt"
	"math"
)

// The rules' numbers. Those marked "plan" are in docs/plans/mods.md, under
// "Movement and melee in both views" and "Trampoline landings".
const (
	walkSpeed  = 5.0  // Plan: walk 5 feet a second.
	runSpeed   = 12.0 // Plan: run 12 feet a second.
	jumpHeight = 4.0  // Plan: a jump rises 4 feet above where it began.
	gravity    = 32.0 // Plan: falling speeds up by 32 feet per second squared.
	bounceBack = 0.5  // Plan: a bounce rises half the distance just fallen.
	settleDrop = 4.0  // Plan: a drop of 4 feet or less just lands.
	// MaxPlayers is how many can play at once. Plan: "Built for one to four".
	MaxPlayers = 4
)

// The numbers the plan doesn't give. These are ours, chosen to suit the plan's
// speeds, and are free to change after playing it.
const (
	// StepsPerSecond is the fixed step the rules run at, whatever the frame rate.
	StepsPerSecond = 60
	bodyRadius     = 1.0
	standHeight    = 6.0
	standEye       = 5.5
	duckHeight     = 3.0
	duckEye        = 2.6
	stepUp         = 1.5               // The tallest stair walked up or down without a jump.
	eyeSpeed       = 12.0              // How fast the eye rises and sinks when ducking or on stairs.
	maxTilt        = quarterTurn - 182 // Straight up or down, less one degree.
	lostBelow      = 50.0              // Falling this far under a map puts you back at your start.
)

const (
	dt       = 1.0 / StepsPerSecond
	hair     = 1e-6 // Rounding allowed when two heights should be the same.
	mostMove = bodyRadius / 2
)

// Turn is an angle in 65536ths of a full turn, clockwise from north when it's
// a direction to face and upward when it's a tilt. Whole numbers keep every
// computer's answer the same.
type Turn int32

const (
	fullTurn    Turn = 1 << 16
	quarterTurn Turn = fullTurn / 4
)

// Degrees makes a Turn.
func Degrees(d float64) Turn { return Turn(math.Round(d * float64(fullTurn) / 360)) }

func (t Turn) sincos() (float64, float64) {
	return math.Sincos(float64(t) * (2 * math.Pi / float64(fullTurn)))
}

// Input is what one player asks for in one step.
type Input struct {
	// Forward and Side are 1, 0 or -1: forward or back, right or left.
	Forward, Side int8
	Run           bool
	Jump          bool
	Duck          bool
	// Look and Tilt are how far to turn right and up since the last step.
	Look, Tilt Turn
}

// Player is where one player is and what they're doing.
type Player struct {
	Feet     Vec // The middle of the ground under them.
	Speed    Vec // In feet a second.
	Face     Turn
	Tilt     Turn
	Height   float64 // How tall they are now, less when ducking.
	Eye      float64 // How high their eye is above their feet.
	Grounded bool
	Ducking  bool
	// Peak is the highest the feet have been since leaving the ground, so a
	// landing knows how far they fell.
	Peak float64
	// Bounces counts the bounces since they last stood still on the ground.
	Bounces int
	// Area is the number of the area they're in.
	Area     int
	jumpHeld bool
}

// Game is one go. The same land, seed and inputs always give the same game.
// Everyone in a browser runs the same WebAssembly, so rounding is the same for
// them all; a build for another kind of processor may round the last digit
// another way.
type Game struct {
	// Seed is for everything drawn by chance. Nothing in the engine is yet.
	Seed    int64
	Steps   int64
	Players []Player
	// Reached is how many areas anyone has come into, the first included. An
	// area is reached when someone's feet are first past its entrance; the
	// passage leading to it doesn't count.
	Reached int
	// Err says why an area couldn't be made ready. The game shouldn't go on.
	Err error

	land   Land
	ground []loaded // In order, the areas near anyone.
	worlds []*World
	find   finder
	close  []*Solid
}

// NewGame puts one to four players at the starts of a land's first area.
func NewGame(land Land, seed int64, players int) (*Game, error) {
	if players < 1 || players > MaxPlayers {
		return nil, fmt.Errorf("%d players, not 1 to %d", players, MaxPlayers)
	}
	g := &Game{Seed: seed, Reached: 1, land: land, Players: make([]Player, players)}
	if err := g.makeReady(); err != nil {
		return nil, err
	}
	first := g.area(0)
	if first == nil {
		return nil, errors.New("the land has no first area")
	}
	starts := first.Map.Starts
	if len(starts) < players {
		return nil, fmt.Errorf("the map %q has %d starts for %d players", first.Map.Name, len(starts), players)
	}
	g.Players = g.Players[:0]
	for i := range players {
		s := starts[i]
		if !g.fits(-1, s.At.X, s.At.Y, s.At.Z, standHeight) {
			return nil, fmt.Errorf("start %d of the map %q is on top of another", i, first.Map.Name)
		}
		g.Players = append(g.Players, newPlayer(s))
	}
	return g, nil
}

func newPlayer(s Start) Player {
	return Player{Feet: s.At, Face: s.Face & (fullTurn - 1), Height: standHeight, Eye: standEye, Peak: s.At.Z, Grounded: true}
}

// Step moves the game on by one fixed step, one input for each player in
// order. A missing input is a player doing nothing.
func (g *Game) Step(inputs []Input) {
	for i := range g.Players {
		var in Input
		if i < len(inputs) {
			in = inputs[i]
		}
		g.move(i, in)
	}
	g.arrive()
	g.Steps++
}

func turned(p *Player, look, tilt Turn) (Turn, Turn) {
	return (p.Face + look) & (fullTurn - 1), max(-maxTilt, min(maxTilt, p.Tilt+tilt))
}

func (g *Game) move(i int, in Input) {
	p := &g.Players[i]
	p.Face, p.Tilt = turned(p, in.Look, in.Tilt)

	jump := in.Jump && !p.jumpHeld && p.Grounded
	p.jumpHeld = in.Jump

	// Duck on the ground only, and stand again as soon as there's room.
	if in.Duck && p.Grounded && !jump {
		p.Ducking, p.Height = true, duckHeight
	} else if p.Ducking && g.fits(i, p.Feet.X, p.Feet.Y, p.Feet.Z, standHeight) {
		p.Ducking, p.Height = false, standHeight
	}

	// Steering works in the air too. With no key held there, keep going.
	f, s := float64(sign(in.Forward)), float64(sign(in.Side))
	if f != 0 || s != 0 {
		speed := walkSpeed
		if in.Run && !p.Ducking {
			speed = runSpeed
		}
		speed /= math.Sqrt(f*f + s*s)
		sin, cos := p.Face.sincos()
		p.Speed.X, p.Speed.Y = (sin*f+cos*s)*speed, (cos*f-sin*s)*speed
	} else if p.Grounded {
		p.Speed.X, p.Speed.Y = 0, 0
	}

	if jump {
		p.Grounded, p.Peak, p.Bounces = false, p.Feet.Z, 0
		p.Speed.Z = math.Sqrt(2 * gravity * jumpHeight)
	}

	before := p.Feet
	g.across(i)
	if p.Grounded {
		g.keepToGround(i, before)
	} else {
		g.fall(i)
	}

	eye := standEye
	if p.Ducking {
		eye = duckEye
	}
	if p.Grounded {
		// A stair moves the feet at once, and the eye follows smoothly.
		p.Eye -= p.Feet.Z - before.Z
	}
	most := eyeSpeed * dt
	p.Eye += max(-most, min(most, eye-p.Eye))
	p.Eye = max(0.5, min(p.Height-0.1, p.Eye))

	if here := g.area(p.Area); here != nil && p.Feet.Z < g.lowest()-lostBelow && i < len(here.Map.Starts) {
		area := p.Area
		*p = newPlayer(here.Map.Starts[i])
		p.Area = area
	}
}

func (g *Game) lowest() float64 {
	z := math.Inf(1)
	for _, l := range g.ground {
		z = min(z, l.world.lowest)
	}
	return z
}

func sign(v int8) int8 { return max(-1, min(1, v)) }

// across moves a player over the ground, sliding along whatever is in the way.
func (g *Game) across(i int) {
	p := &g.Players[i]
	mx, my := p.Speed.X*dt, p.Speed.Y*dt
	if p.Grounded {
		// Distance is measured along the path, so a ramp takes longer.
		if s := g.standingOn(i); s != nil && s.sloped() && (mx != 0 || my != 0) {
			rise := (mx*s.SlopeX + my*s.SlopeY) / math.Hypot(mx, my)
			slow := 1 / math.Sqrt(1+rise*rise)
			mx, my = mx*slow, my*slow
		}
	}
	parts := int(math.Ceil(math.Hypot(mx, my) / mostMove))
	for range parts {
		x, y := p.Feet.X+mx/float64(parts), p.Feet.Y+my/float64(parts)
		free := false
		for range 6 {
			nx, ny, deep := g.deepest(i, x, y)
			if deep <= 0 {
				free = true
				break
			}
			x, y = x+nx*(deep+1e-7), y+ny*(deep+1e-7)
		}
		if !free {
			return
		}
		p.Feet.X, p.Feet.Y = x, y
	}
}

// nearest is the closest point of a solid to a place, seen from above, with
// the way out of it and how far away its side is (negative when inside).
func (s *Solid) nearest(x, y float64) (cx, cy, nx, ny, away float64) {
	n := len(s.Corners)
	best, side := math.Inf(1), math.Inf(-1)
	for i, a := range s.Corners {
		b := s.Corners[(i+1)%n]
		ex, ey := b.X-a.X, b.Y-a.Y
		l := math.Hypot(ex, ey)
		if out := ((x-a.X)*ey - (y-a.Y)*ex) / l; out > side {
			side = out
			if out <= 0 {
				nx, ny = ey/l, -ex/l
			}
		}
		t := max(0, min(1, ((x-a.X)*ex+(y-a.Y)*ey)/(l*l)))
		px, py := a.X+ex*t, a.Y+ey*t
		if d := (x-px)*(x-px) + (y-py)*(y-py); d < best {
			best, cx, cy = d, px, py
		}
	}
	if side <= 0 {
		return x, y, nx, ny, side
	}
	away = math.Sqrt(best)
	if away > 0 {
		nx, ny = (x-cx)/away, (y-cy)/away
	}
	return cx, cy, nx, ny, away
}

// around lists the solids close enough to a place to matter to a body there.
func (g *Game) around(x, y float64) []*Solid {
	g.close = g.close[:0]
	for _, l := range g.ground {
		w := l.world
		if x+bodyRadius < w.x0 || y+bodyRadius < w.y0 || x-bodyRadius > w.x1 || y-bodyRadius > w.y1 {
			continue
		}
		for _, n := range g.find.solids(w, x-bodyRadius, y-bodyRadius, x+bodyRadius, y+bodyRadius) {
			g.close = append(g.close, &w.Map.Solids[n])
		}
	}
	return g.close
}

// deepest finds what a player's body would be furthest into at a place, and
// the way out. Low steps don't count, and nor does ground sloping up in front
// of someone landing on it.
func (g *Game) deepest(i int, x, y float64) (nx, ny, deep float64) {
	p := &g.Players[i]
	for _, s := range g.around(x, y) {
		if s.Bottom >= p.Feet.Z+p.Height-hair {
			continue
		}
		cx, cy, ox, oy, away := s.nearest(x, y)
		over := hair
		if p.Grounded || s.sloped() {
			over = stepUp
		}
		if d := bodyRadius - away; d > deep && s.topAt(cx, cy) > p.Feet.Z+over {
			nx, ny, deep = ox, oy, d
		}
	}
	// Plan: fighters occupy space and can't push one another aside.
	for j := range g.Players {
		o := &g.Players[j]
		if j == i || o.Feet.Z >= p.Feet.Z+p.Height-hair || o.Feet.Z+o.Height <= p.Feet.Z+hair {
			continue
		}
		dx, dy := x-o.Feet.X, y-o.Feet.Y
		away := math.Hypot(dx, dy)
		if d := 2*bodyRadius - away; d > deep {
			if away == 0 {
				dx, away = 1, 1
			}
			nx, ny, deep = dx/away, dy/away, d
		}
	}
	return nx, ny, deep
}

// fits says whether a body of some height has room at a place.
func (g *Game) fits(i int, x, y, z, height float64) bool {
	for _, s := range g.around(x, y) {
		if s.Bottom >= z+height-hair {
			continue
		}
		if cx, cy, _, _, away := s.nearest(x, y); away < bodyRadius && s.topAt(cx, cy) > z+hair {
			return false
		}
	}
	for j := range g.Players {
		o := &g.Players[j]
		if j != i && o.Feet.Z < z+height-hair && o.Feet.Z+o.Height > z+hair && math.Hypot(x-o.Feet.X, y-o.Feet.Y) < 2*bodyRadius {
			return false
		}
	}
	return true
}

// floor is the highest thing to stand on under a player, no more than reach
// above their feet, or minus infinity. Sloping ground may be a step higher.
func (g *Game) floor(i int, reach float64) (z float64, on *Solid) {
	p := &g.Players[i]
	z = math.Inf(-1)
	for _, s := range g.around(p.Feet.X, p.Feet.Y) {
		cx, cy, _, _, away := s.nearest(p.Feet.X, p.Feet.Y)
		if away >= bodyRadius {
			continue
		}
		most := reach
		if s.sloped() {
			most = stepUp
		}
		if top := s.topAt(cx, cy); top > z && top <= p.Feet.Z+most {
			z, on = top, s
		}
	}
	for j := range g.Players {
		o := &g.Players[j]
		if top := o.Feet.Z + o.Height; j != i && top > z && top <= p.Feet.Z+reach && math.Hypot(p.Feet.X-o.Feet.X, p.Feet.Y-o.Feet.Y) < 2*bodyRadius {
			z, on = top, nil
		}
	}
	return z, on
}

func (g *Game) standingOn(i int) *Solid {
	_, on := g.floor(i, hair)
	return on
}

// ceiling is the lowest thing above a player's head.
func (g *Game) ceiling(i int) float64 {
	p := &g.Players[i]
	head := p.Feet.Z + p.Height - hair
	low := math.Inf(1)
	for _, s := range g.around(p.Feet.X, p.Feet.Y) {
		if s.Bottom >= head && s.Bottom < low {
			if _, _, _, _, away := s.nearest(p.Feet.X, p.Feet.Y); away < bodyRadius {
				low = s.Bottom
			}
		}
	}
	for j := range g.Players {
		o := &g.Players[j]
		if j != i && o.Feet.Z >= head && math.Hypot(p.Feet.X-o.Feet.X, p.Feet.Y-o.Feet.Y) < 2*bodyRadius {
			low = min(low, o.Feet.Z)
		}
	}
	return low
}

// keepToGround takes someone walking up and down ramps and stairs, or lets
// them walk off an edge.
func (g *Game) keepToGround(i int, before Vec) {
	p := &g.Players[i]
	z, _ := g.floor(i, stepUp)
	if z > p.Feet.Z && !g.fits(i, p.Feet.X, p.Feet.Y, z, p.Height) {
		p.Feet = before // No headroom up there.
		z, _ = g.floor(i, hair)
	}
	if z < p.Feet.Z-stepUp {
		p.Grounded, p.Speed.Z, p.Peak, p.Bounces = false, 0, p.Feet.Z, 0
		g.fall(i)
		return
	}
	p.Feet.Z = z
}

// fall moves someone in the air up or down, and lands or bounces them.
func (g *Game) fall(i int) {
	p := &g.Players[i]
	from, speed := p.Feet.Z, p.Speed.Z
	to := from + speed*dt - gravity*dt*dt/2 // Exact for a steady pull.
	next := speed - gravity*dt
	if speed > 0 {
		// The top of the rise can come between two steps.
		top := to
		if next <= 0 {
			top = from + speed*speed/(2*gravity)
		}
		if roof := g.ceiling(i) - p.Height; top >= roof {
			// Plan: a low ceiling stops the rise, and the next bounce is
			// measured from the height reached.
			top, to, next = max(from, roof), max(from, roof), 0
		}
		p.Peak = max(p.Peak, top)
	}
	z, _ := g.floor(i, hair)
	if z < to || (next > 0 && z <= from) {
		p.Feet.Z, p.Speed.Z = to, next
		return
	}
	if z > from && !g.fits(i, p.Feet.X, p.Feet.Y, z, p.Height) {
		z = from // Wedged between a ramp and a low roof: rest where they are.
	}
	p.Feet.Z = z
	if next > 0 { // Rising along a ramp that rises faster.
		p.Speed.Z, p.Peak = next, max(p.Peak, z)
		return
	}
	drop := p.Peak - z
	p.Peak = z
	if drop <= settleDrop+hair {
		p.Grounded, p.Speed.Z, p.Bounces = true, 0, 0
		return
	}
	// Falling never hurts: up again, half as high as the drop.
	p.Speed.Z = math.Sqrt(2 * gravity * drop * bounceBack)
	p.Bounces++
}
